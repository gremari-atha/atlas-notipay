package merchant

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"atlas-notipay/internal/identity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Lock the same owner row as payment creation before examining configuration.
// This serializes configuration snapshots and changes, including connection moves.
func lockOwner(ctx context.Context, tx pgx.Tx, user identity.User) error {
	var verified, onboarded, frozen bool
	if err := tx.QueryRow(ctx, `SELECT email_verified_at IS NOT NULL,onboarding_completed_at IS NOT NULL,access_frozen FROM users WHERE id=$1 FOR UPDATE`, user.ID).Scan(&verified, &onboarded, &frozen); err != nil {
		return err
	}
	if frozen {
		return &identity.Error{Status: 403, Code: "account_frozen", Message: "Akses akun dibekukan. Hubungi Atlas."}
	}
	user.EmailVerified, user.OnboardingComplete = verified, onboarded
	return identity.RequireDashboard(user, false)
}

func (s *Service) Create(ctx context.Context, user identity.User, input Input) (Merchant, error) {
	var m Merchant
	if err := input.validate(); err != nil {
		return m, err
	}
	if s.secrets == nil {
		return m, secretsUnavailable()
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return m, err
	}
	defer tx.Rollback(context.Background())
	if err = lockOwner(ctx, tx, user); err != nil {
		return m, err
	}
	m, err = s.insert(ctx, tx, user.ID, input)
	if err != nil {
		return m, err
	}
	if err = tx.Commit(ctx); err != nil {
		return m, err
	}
	items, err := s.ReadMerchants(ctx, user.ID, m.ID, "")
	if err != nil {
		return m, err
	}
	return items[0], nil
}

// insert persists validated configuration in the caller's owner-locked
// transaction, shared by onboarding and later Merchant creation.
func (s *Service) insert(ctx context.Context, tx pgx.Tx, userID string, input Input) (Merchant, error) {
	m := Merchant{ID: rand.Text(), Name: input.Name, Code: input.Code, QRISPayload: input.QRISPayload, OutletFilter: input.OutletFilter, UniqueCodeMin: *input.UniqueCodeMin, UniqueCodeMax: *input.UniqueCodeMax, WhatsApp: input.WhatsApp, WebhookURL: input.WebhookURL, WebhookSecret: "********", ConfigurationReady: true}
	var err error
	connection := input.ConnectionID
	if connection == "" {
		connection = rand.Text()
		_, err = tx.Exec(ctx, `INSERT INTO provider_connections(id,user_id,provider,token_encrypted) VALUES($1,$2,$3,$4)`, connection, userID, input.Provider, s.seal(input.ProviderToken, "provider_token/"+userID+"/"+connection))
	} else {
		var owned string
		err = tx.QueryRow(ctx, `SELECT id FROM provider_connections WHERE id=$1 AND user_id=$2 AND owner_kind='user' AND provider=$3 FOR UPDATE`, connection, userID, input.Provider).Scan(&owned)
		if errors.Is(err, pgx.ErrNoRows) {
			return m, NotFound()
		}
	}
	if err != nil {
		return m, err
	}
	m.Connection = Connection{ID: connection, Provider: input.Provider, Status: "untested", Token: "********", DiagnosticState: "unavailable"}
	if err = tx.QueryRow(ctx, `SELECT status,auth_state,provider_merchant_id,provider_store_id FROM provider_connections WHERE id=$1`, connection).Scan(&m.Connection.Status, &m.Connection.AuthState, &m.Connection.SourceMerchantID, &m.Connection.SourceStoreID); err != nil {
		return m, err
	}
	if m.Connection.Status == "credentials_rejected" {
		m.ConfigurationReady = false
		m.UnreadyReason = "credentials_rejected"
	}
	_, err = tx.Exec(ctx, `INSERT INTO merchants(id,user_id,name,code,qris_payload,connection_id,outlet_filter,unique_code_min,unique_code_max,whatsapp,webhook_url,webhook_secret_encrypted) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, m.ID, userID, m.Name, m.Code, m.QRISPayload, connection, m.OutletFilter, m.UniqueCodeMin, m.UniqueCodeMax, m.WhatsApp, m.WebhookURL, s.seal(rand.Text(), "webhook_secret/"+userID+"/"+m.ID))
	if err != nil {
		var conflict *pgconn.PgError
		if errors.As(err, &conflict) && conflict.Code == "23505" && conflict.ConstraintName == "merchants_user_id_code_key" {
			return m, &identity.Error{Status: 409, Code: "merchant_code_taken", Message: "Kode Merchant sudah digunakan dalam akun Anda.", Fields: map[string]string{"code": "Pilih kode lain; kode Merchant yang diarsipkan tetap disimpan."}}
		}
		return m, err
	}
	return m, nil
}

func secretsUnavailable() error {
	return &identity.Error{Status: 503, Code: "secrets_unconfigured", Message: "Penyimpanan rahasia belum dikonfigurasi. Hubungi Atlas."}
}

// UpdateInput is a partial configuration update. Code is accepted only so an
// attempted identity change can return an actionable error instead of ignoring it.
type UpdateInput struct {
	Name          *string `json:"name"`
	Code          *string `json:"code"`
	QRISPayload   *string `json:"qris_payload"`
	ConnectionID  *string `json:"connection_id"`
	OutletFilter  *string `json:"outlet_filter"`
	UniqueCodeMin *int64  `json:"unique_code_min"`
	UniqueCodeMax *int64  `json:"unique_code_max"`
	WhatsApp      *string `json:"whatsapp"`
	WebhookURL    *string `json:"webhook_url"`
}

func (s *Service) Update(ctx context.Context, user identity.User, id string, patch UpdateInput) (Merchant, error) {
	var m Merchant
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return m, err
	}
	defer tx.Rollback(context.Background())
	if err = lockOwner(ctx, tx, user); err != nil {
		return m, err
	}
	var input Input
	var low, high int64
	err = tx.QueryRow(ctx, `SELECT name,code,qris_payload,connection_id,outlet_filter,unique_code_min,unique_code_max,whatsapp,webhook_url FROM merchants WHERE id=$1 AND user_id=$2 AND owner_kind='user' FOR UPDATE`, id, user.ID).Scan(&input.Name, &input.Code, &input.QRISPayload, &input.ConnectionID, &input.OutletFilter, &low, &high, &input.WhatsApp, &input.WebhookURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return m, NotFound()
	}
	if err != nil {
		return m, err
	}
	if patch.Code != nil && *patch.Code != input.Code {
		return m, &identity.Error{Status: 409, Code: "merchant_code_immutable", Message: "Kode Merchant tidak dapat diubah.", Fields: map[string]string{"code": "Gunakan kode Merchant yang sudah tersimpan."}}
	}
	input.UniqueCodeMin, input.UniqueCodeMax = &low, &high
	oldPayload, oldConnection, oldOutlet := input.QRISPayload, input.ConnectionID, input.OutletFilter
	for _, field := range []struct {
		target *string
		value  *string
	}{{&input.Name, patch.Name}, {&input.QRISPayload, patch.QRISPayload}, {&input.ConnectionID, patch.ConnectionID}, {&input.OutletFilter, patch.OutletFilter}, {&input.WhatsApp, patch.WhatsApp}, {&input.WebhookURL, patch.WebhookURL}} {
		if field.value != nil {
			*field.target = *field.value
		}
	}
	if patch.UniqueCodeMin != nil {
		input.UniqueCodeMin = patch.UniqueCodeMin
	}
	if patch.UniqueCodeMax != nil {
		input.UniqueCodeMax = patch.UniqueCodeMax
	}
	if input.ConnectionID == "" {
		return m, &identity.Error{Status: 400, Code: "validation_error", Message: "Pilih Koneksi provider.", Fields: map[string]string{"connection_id": "Pilih koneksi milik akun Anda."}}
	}
	if err = tx.QueryRow(ctx, `SELECT provider FROM provider_connections WHERE id=$1 AND user_id=$2 AND owner_kind='user'`, input.ConnectionID, user.ID).Scan(&input.Provider); errors.Is(err, pgx.ErrNoRows) {
		return m, NotFound()
	} else if err != nil {
		return m, err
	}
	if err = input.validate(); err != nil {
		return m, err
	}
	var owned string
	err = tx.QueryRow(ctx, `SELECT id FROM provider_connections WHERE id=$1 AND user_id=$2 AND owner_kind='user' AND provider=$3`, input.ConnectionID, user.ID, input.Provider).Scan(&owned)
	if errors.Is(err, pgx.ErrNoRows) {
		return m, NotFound()
	}
	if err != nil {
		return m, err
	}
	if input.QRISPayload != oldPayload || input.ConnectionID != oldConnection || input.OutletFilter != oldOutlet {
		var active bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM payments WHERE merchant_id=$1 AND status IN ('pending','verifying'))`, id).Scan(&active); err != nil {
			return m, err
		}
		if active {
			return m, &identity.Error{Status: 409, Code: "merchant_has_active_payments", Message: "QRIS, koneksi, dan filter outlet tidak dapat diganti selama ada transaksi aktif."}
		}
	}
	_, err = tx.Exec(ctx, `UPDATE merchants SET name=$3,qris_payload=$4,connection_id=$5,outlet_filter=$6,unique_code_min=$7,unique_code_max=$8,whatsapp=$9,webhook_url=$10 WHERE id=$1 AND user_id=$2`, id, user.ID, input.Name, input.QRISPayload, input.ConnectionID, input.OutletFilter, *input.UniqueCodeMin, *input.UniqueCodeMax, input.WhatsApp, input.WebhookURL)
	if err != nil {
		return m, err
	}
	if err = tx.Commit(ctx); err != nil {
		return m, err
	}
	items, err := s.ReadMerchants(ctx, user.ID, id, "")
	if err != nil {
		return m, err
	}
	return items[0], nil
}

func (s *Service) Archive(ctx context.Context, user identity.User, id string) (Merchant, error) {
	var m Merchant
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return m, err
	}
	defer tx.Rollback(context.Background())
	if err = lockOwner(ctx, tx, user); err != nil {
		return m, err
	}
	result, err := tx.Exec(ctx, `UPDATE merchants SET archived_at=COALESCE(archived_at,now()) WHERE id=$1 AND user_id=$2 AND owner_kind='user'`, id, user.ID)
	if err != nil {
		return m, err
	}
	if result.RowsAffected() == 0 {
		return m, NotFound()
	}
	if err = tx.Commit(ctx); err != nil {
		return m, err
	}
	items, err := s.ReadMerchants(ctx, user.ID, id, "")
	if err != nil {
		return m, err
	}
	return items[0], nil
}

type TokenInput struct {
	ProviderToken        string `json:"provider_token"`
	SameAccountConfirmed bool   `json:"same_account_confirmed"`
}

// A confirmation records the caller's intent, not proof of provider identity.
// The provider contract has no authoritative account readback (ADR 0001).
// Neither credentials nor consumed evidence get a new connection namespace.
func (s *Service) RotateToken(ctx context.Context, user identity.User, id string, input TokenInput) (Connection, error) {
	var c Connection
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return c, err
	}
	defer tx.Rollback(context.Background())
	if err = lockOwner(ctx, tx, user); err != nil {
		return c, err
	}
	var owned, providerName string
	err = tx.QueryRow(ctx, `SELECT id,provider FROM provider_connections WHERE id=$1 AND user_id=$2 AND owner_kind='user' FOR UPDATE`, id, user.ID).Scan(&owned, &providerName)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, NotFound()
	}
	if err != nil {
		return c, err
	}
	input.ProviderToken = strings.TrimSpace(input.ProviderToken)
	if providerName != "shopeepay" {
		return c, &identity.Error{Status: 400, Code: "validation_error", Message: "Gunakan alur sesi GoPay untuk menghubungkan ulang."}
	}
	fields := map[string]string{}
	if !input.SameAccountConfirmed {
		fields["same_account_confirmed"] = "Token harus berasal dari akun provider yang sama; akun berbeda memerlukan koneksi baru."
	}
	if input.ProviderToken == "" || len(input.ProviderToken) > 8192 || hasControl(input.ProviderToken) {
		fields["provider_token"] = "Isi token maksimal 8.192 byte tanpa karakter kontrol."
	}
	if len(fields) > 0 {
		return c, &identity.Error{Status: 400, Code: "validation_error", Message: "Periksa token dan konfirmasi akun provider yang sama.", Fields: fields}
	}
	if s.secrets == nil {
		return c, secretsUnavailable()
	}
	_, err = tx.Exec(ctx, `UPDATE provider_connections SET token_encrypted=$3,credential_version=credential_version+1,status='untested',auth_state='legacy',provider_account_id='',provider_merchant_id='',provider_store_id='',refresh_lease_until=NULL,refresh_pending_validation=false WHERE id=$1 AND user_id=$2 AND provider='shopeepay'`, id, user.ID, s.seal(input.ProviderToken, "provider_token/"+user.ID+"/"+id))
	if err != nil {
		return c, err
	}
	// Connection -> job is the same lock order as worker apply. Fencing both
	// version and generation prevents a pre-rotation HTTP result from committing.
	_, err = tx.Exec(ctx, `UPDATE connection_jobs SET due_at=now(),lease_until=NULL,generation=generation+1,attempts=0 WHERE connection_id=$1`, id)
	if err != nil {
		return c, err
	}
	if err = tx.Commit(ctx); err != nil {
		return c, err
	}
	items, err := s.ReadConnections(ctx, user.ID, id, "")
	if err != nil {
		return c, err
	}
	return items[0], nil
}
