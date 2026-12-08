package merchant

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5"
)

type AtlasInput struct {
	Input
	Reason            string `json:"reason"`
	ConnectionSource  string `json:"connection_source"`
	ConnectionOwnerID string `json:"connection_owner_id"`
	InternalConfirmed bool   `json:"internal_confirmed"`
}

// ReadAtlas is Admin-only. It deliberately exposes no reusable secrets.
func (s *Service) ReadAtlas(ctx context.Context) (*Merchant, error) {
	var m Merchant
	m.WebhookSecret, m.Connection.Token = "********", "********"
	m.Connection.DiagnosticState = "unavailable"
	var verified, onboarded, frozen bool
	err := s.pool.QueryRow(ctx, `SELECT m.id,m.name,m.code,m.qris_payload,m.outlet_filter,m.unique_code_min,m.unique_code_max,m.whatsapp,c.id,c.provider,c.status,EXISTS(SELECT 1 FROM payments p WHERE p.merchant_id=m.id AND p.status IN ('pending','verifying')),m.connection_source,COALESCE(c.user_id,''),COALESCE(u.email,''),c.auth_state,c.provider_merchant_id,c.provider_store_id,COALESCE(u.email_verified_at IS NOT NULL,false),COALESCE(u.onboarding_completed_at IS NOT NULL,false),COALESCE(u.access_frozen,false) FROM merchants m JOIN provider_connections c ON c.id=m.connection_id LEFT JOIN users u ON u.id=c.user_id WHERE m.owner_kind='atlas'`).Scan(&m.ID, &m.Name, &m.Code, &m.QRISPayload, &m.OutletFilter, &m.UniqueCodeMin, &m.UniqueCodeMax, &m.WhatsApp, &m.Connection.ID, &m.Connection.Provider, &m.Connection.Status, &m.HasActivePayments, &m.ConnectionSource, &m.ConnectionOwnerID, &m.ConnectionOwnerEmail, &m.Connection.AuthState, &m.Connection.SourceMerchantID, &m.Connection.SourceStoreID, &verified, &onboarded, &frozen)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m.ConfigurationReady = AtlasSourceReady(m.ConnectionSource, m.Connection.Provider, m.Connection.Status, m.Connection.AuthState, m.Connection.SourceMerchantID, verified, onboarded, frozen)
	if !m.ConfigurationReady {
		m.UnreadyReason = "connection_unavailable"
	}
	if m.Connection.Provider != "gopay" {
		m.ConfigurationReady = false
		m.UnreadyReason = "unsupported_provider"
	}
	return &m, nil
}

// SaveAtlas joins the authenticated Admin transaction, including its audit.
// The singleton advisory lock also serializes the first configuration save.
func (s *Service) SaveAtlas(ctx context.Context, tx pgx.Tx, input AtlasInput, at time.Time) error {
	if s.secrets == nil {
		return secretsUnavailable()
	}
	if err := LockAtlasSource(ctx, tx, true); err != nil {
		return err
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
	var id, code, connection, payload, outlet, oldSource, oldOwner string
	err := tx.QueryRow(ctx, `SELECT m.id,m.code,m.connection_id,m.qris_payload,m.outlet_filter,m.connection_source,COALESCE(c.user_id,'') FROM merchants m JOIN provider_connections c ON c.id=m.connection_id WHERE m.owner_kind='atlas' FOR UPDATE OF m`).Scan(&id, &code, &connection, &payload, &outlet, &oldSource, &oldOwner)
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
	if !newMerchant && input.ConnectionID == "" {
		input.ConnectionID = connection
	}
	if input.ConnectionSource == "" {
		input.ConnectionSource = "dedicated"
		if !newMerchant && input.ConnectionID == connection {
			input.ConnectionSource = oldSource
		}
	}
	if input.ConnectionSource != "dedicated" && input.ConnectionSource != "internal_user" {
		return &identity.Error{Status: 400, Code: "validation_error", Message: "Pilih sumber koneksi yang valid."}
	}
	if err := input.Input.validate(); err != nil {
		return err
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
	var actual, owner, ownerKind, status, authState, merchantID string
	var verified, onboarded, frozen bool
	if err := tx.QueryRow(ctx, `SELECT c.provider,COALESCE(c.user_id,''),c.owner_kind,c.status,c.auth_state,c.provider_merchant_id,COALESCE(u.email_verified_at IS NOT NULL,false),COALESCE(u.onboarding_completed_at IS NOT NULL,false),COALESCE(u.access_frozen,false) FROM provider_connections c LEFT JOIN users u ON u.id=c.user_id WHERE c.id=$1 FOR UPDATE OF c`, input.ConnectionID).Scan(&actual, &owner, &ownerKind, &status, &authState, &merchantID, &verified, &onboarded, &frozen); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NotFound()
		}
		return err
	}
	if (input.ConnectionSource == "dedicated" && ownerKind != "atlas") || (input.ConnectionSource == "internal_user" && (ownerKind != "user" || (input.ConnectionOwnerID != "" && input.ConnectionOwnerID != owner))) {
		return NotFound()
	}
	changed := newMerchant || connection != input.ConnectionID || oldSource != input.ConnectionSource
	if input.ConnectionSource == "internal_user" && changed {
		if !input.InternalConfirmed || input.ConnectionOwnerID != owner {
			return &identity.Error{Status: 400, Code: "validation_error", Message: "Konfirmasikan akun internal dan tujuan penerimaan QRIS sebelum menyimpan."}
		}
		if authState != "ready" || !AtlasSourceReady(input.ConnectionSource, actual, status, authState, merchantID, verified, onboarded, frozen) {
			return &identity.Error{Status: 409, Code: "atlas_connection_unavailable", Message: "Akun internal atau sesi GoPay belum siap digunakan."}
		}
	}
	if actual != input.Provider {
		return &identity.Error{Status: 400, Code: "validation_error", Message: "Provider tidak sesuai Koneksi provider yang dipilih."}
	}
	if newMerchant {
		_, err = tx.Exec(ctx, `INSERT INTO merchants(id,owner_kind,name,code,qris_payload,connection_id,outlet_filter,unique_code_min,unique_code_max,whatsapp,webhook_secret_encrypted,connection_source) VALUES($1,'atlas',$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, id, input.Name, input.Code, input.QRISPayload, input.ConnectionID, input.OutletFilter, *input.UniqueCodeMin, *input.UniqueCodeMax, input.WhatsApp, s.seal(rand.Text(), "webhook_secret//"+id), input.ConnectionSource)
	} else {
		_, err = tx.Exec(ctx, `UPDATE merchants SET name=$2,qris_payload=$3,connection_id=$4,outlet_filter=$5,unique_code_min=$6,unique_code_max=$7,whatsapp=$8,connection_source=$9 WHERE id=$1`, id, input.Name, input.QRISPayload, input.ConnectionID, input.OutletFilter, *input.UniqueCodeMin, *input.UniqueCodeMax, input.WhatsApp, input.ConnectionSource)
	}
	if err != nil {
		return err
	}
	var details json.RawMessage
	if changed {
		body, _ := json.Marshal(map[string]string{"old_connection_id": connection, "old_source": oldSource, "old_owner_id": oldOwner, "connection_id": input.ConnectionID, "source": input.ConnectionSource, "owner_id": owner})
		details = body
	}
	return operations.AppendAudit(ctx, tx, operations.Audit{Actor: "admin", Action: "atlas_merchant_configured", OccurredAt: at, Target: id, Reason: strings.TrimSpace(input.Reason), Result: "success", Details: details})
}
