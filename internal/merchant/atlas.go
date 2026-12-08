package merchant

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5"
)

type AtlasInput struct {
	Input
	Reason               string `json:"reason"`
	SameAccountConfirmed bool   `json:"same_account_confirmed"`
	NewConnection        bool   `json:"new_connection"`
}

// ReadAtlas is Admin-only. It deliberately exposes no reusable secrets.
func (s *Service) ReadAtlas(ctx context.Context) (*Merchant, error) {
	var m Merchant
	m.WebhookSecret, m.Connection.Token = "********", "********"
	m.Connection.DiagnosticState = "unavailable"
	err := s.pool.QueryRow(ctx, `SELECT m.id,m.name,m.code,m.qris_payload,m.outlet_filter,m.unique_code_min,m.unique_code_max,m.whatsapp,c.id,c.provider,c.status,EXISTS(SELECT 1 FROM payments p WHERE p.merchant_id=m.id AND p.status IN ('pending','verifying')) FROM merchants m JOIN provider_connections c ON c.id=m.connection_id AND c.owner_kind='atlas' WHERE m.owner_kind='atlas'`).Scan(&m.ID, &m.Name, &m.Code, &m.QRISPayload, &m.OutletFilter, &m.UniqueCodeMin, &m.UniqueCodeMax, &m.WhatsApp, &m.Connection.ID, &m.Connection.Provider, &m.Connection.Status, &m.HasActivePayments)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m.ConfigurationReady = m.Connection.Status != "credentials_rejected"
	if err = s.ConnectionAuth(ctx, &m.Connection); err != nil {
		return nil, err
	}
	if !m.ConfigurationReady {
		m.UnreadyReason = "credentials_rejected"
	}
	return &m, nil
}

// SaveAtlas joins the authenticated Admin transaction, including its audit.
// The singleton advisory lock also serializes the first configuration save.
func (s *Service) SaveAtlas(ctx context.Context, tx pgx.Tx, input AtlasInput, at time.Time) error {
	if s.secrets == nil {
		return secretsUnavailable()
	}
	if strings.TrimSpace(input.Reason) == "" || len(input.Reason) > 1000 || hasControl(input.Reason) {
		return &identity.Error{Status: 400, Code: "validation_error", Message: "Alasan perubahan wajib diisi, maksimal 1.000 byte tanpa karakter kontrol.", Fields: map[string]string{"reason": "Isi alasan internal perubahan."}}
	}
	if input.WebhookURL != "" {
		return &identity.Error{Status: 400, Code: "validation_error", Message: "Merchant Atlas tidak memakai webhook eksternal."}
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(193701,19)`); err != nil {
		return err
	}
	var id, code, connection, payload, outlet string
	err := tx.QueryRow(ctx, `SELECT id,code,connection_id,qris_payload,outlet_filter FROM merchants WHERE owner_kind='atlas' FOR UPDATE`).Scan(&id, &code, &connection, &payload, &outlet)
	newMerchant := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !newMerchant {
		return err
	}
	if newMerchant {
		id = rand.Text()
	}
	if !newMerchant && input.Code != code {
		return &identity.Error{Status: 409, Code: "merchant_code_immutable", Message: "Kode Merchant Atlas tidak dapat diubah."}
	}
	if !newMerchant && input.ConnectionID == "" && !input.NewConnection {
		input.ConnectionID = connection
	}
	if input.NewConnection {
		input.ConnectionID = ""
	}
	if err := input.Input.validate(); err != nil {
		// A replacement token for the selected existing connection is a rotation,
		// not an ambiguous request to create a connection.
		if input.ConnectionID == "" || input.ProviderToken == "" {
			return err
		}
		validation := input.Input
		validation.ConnectionID = ""
		if err := validation.validate(); err != nil {
			return err
		}
	}
	if !newMerchant && (input.QRISPayload != payload || input.OutletFilter != outlet || input.ConnectionID != connection) {
		var active bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM payments WHERE merchant_id=$1 AND status IN ('pending','verifying'))`, id).Scan(&active); err != nil {
			return err
		}
		if active {
			return &identity.Error{Status: 409, Code: "merchant_has_active_payments", Message: "QRIS, koneksi, dan filter outlet tidak dapat diganti selama ada transaksi aktif."}
		}
	}
	if input.ConnectionID == "" {
		input.ConnectionID = rand.Text()
		if _, err := tx.Exec(ctx, `INSERT INTO provider_connections(id,owner_kind,provider,token_encrypted) VALUES($1,'atlas',$2,$3)`, input.ConnectionID, input.Provider, s.seal(input.ProviderToken, "provider_token//"+input.ConnectionID)); err != nil {
			return err
		}
	} else {
		var owned string
		if err := tx.QueryRow(ctx, `SELECT id FROM provider_connections WHERE id=$1 AND owner_kind='atlas' AND user_id IS NULL FOR UPDATE`, input.ConnectionID).Scan(&owned); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return NotFound()
			}
			return err
		}
		var actual string
		if err := tx.QueryRow(ctx, `SELECT provider FROM provider_connections WHERE id=$1`, input.ConnectionID).Scan(&actual); err != nil {
			return err
		}
		if actual != input.Provider {
			return &identity.Error{Status: 400, Code: "validation_error", Message: "Provider tidak sesuai Koneksi provider yang dipilih."}
		}
		if input.ProviderToken != "" {
			if input.Provider != "shopeepay" {
				return &identity.Error{Status: 400, Code: "validation_error", Message: "Gunakan alur sesi GoPay untuk menghubungkan ulang."}
			}
			if !input.SameAccountConfirmed {
				return &identity.Error{Status: 400, Code: "validation_error", Message: "Konfirmasikan token berasal dari akun provider yang sama.", Fields: map[string]string{"same_account_confirmed": "Akun berbeda memerlukan koneksi baru."}}
			}
			if _, err := tx.Exec(ctx, `UPDATE provider_connections SET token_encrypted=$2,credential_version=credential_version+1,status='untested',auth_state='legacy',provider_account_id='',provider_merchant_id='',provider_store_id='',refresh_lease_until=NULL,refresh_pending_validation=false WHERE id=$1`, input.ConnectionID, s.seal(input.ProviderToken, "provider_token//"+input.ConnectionID)); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE connection_jobs SET due_at=$2,lease_until=NULL,generation=generation+1,attempts=0 WHERE connection_id=$1`, input.ConnectionID, at); err != nil {
				return err
			}
		}
	}
	if newMerchant {
		_, err = tx.Exec(ctx, `INSERT INTO merchants(id,owner_kind,name,code,qris_payload,connection_id,outlet_filter,unique_code_min,unique_code_max,whatsapp,webhook_secret_encrypted) VALUES($1,'atlas',$2,$3,$4,$5,$6,$7,$8,$9,$10)`, id, input.Name, input.Code, input.QRISPayload, input.ConnectionID, input.OutletFilter, *input.UniqueCodeMin, *input.UniqueCodeMax, input.WhatsApp, s.seal(rand.Text(), "webhook_secret//"+id))
	} else {
		_, err = tx.Exec(ctx, `UPDATE merchants SET name=$2,qris_payload=$3,connection_id=$4,outlet_filter=$5,unique_code_min=$6,unique_code_max=$7,whatsapp=$8 WHERE id=$1`, id, input.Name, input.QRISPayload, input.ConnectionID, input.OutletFilter, *input.UniqueCodeMin, *input.UniqueCodeMax, input.WhatsApp)
	}
	if err != nil {
		return err
	}
	return operations.AppendAudit(ctx, tx, operations.Audit{Actor: "admin", Action: "atlas_merchant_configured", OccurredAt: at, Target: id, Reason: strings.TrimSpace(input.Reason), Result: "success"})
}
