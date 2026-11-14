// Package merchant owns local Merchant configuration and provider connections.
// Saving configuration never tests credentials or contacts a provider.
package merchant

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/provider"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool    *pgxpool.Pool
	secrets cipher.AEAD
}

// An absent key disables secret writes, never falls back to plaintext. Existing
// public configuration can still be read. A malformed configured key is fatal.
func New(pool *pgxpool.Pool, key string) (*Service, error) {
	s := &Service{pool: pool}
	if key == "" {
		return s, nil
	}
	decoded, err := hex.DecodeString(key)
	if err != nil || len(decoded) != 32 {
		return nil, errors.New("SECRETS_ENCRYPTION_KEY must contain 32 bytes encoded as 64 hex characters")
	}
	block, err := aes.NewCipher(decoded)
	if err != nil {
		return nil, err
	}
	s.secrets, err = cipher.NewGCMWithRandomNonce(block)
	return s, err
}

func (s *Service) seal(value, purpose string) []byte {
	// Versioned AES-256-GCM envelope; nonce generated and prepended by Go. AAD
	// binds each secret to its record/owner/purpose, preventing ciphertext swaps.
	return append([]byte{1}, s.secrets.Seal(nil, nil, []byte(value), []byte(purpose))...)
}

// OpenProviderToken is for the worker only; configuration read APIs never call
// it. The envelope is bound to the same persistent owner/connection as at write.
func (s *Service) OpenProviderToken(userID, connectionID string, envelope []byte) (string, error) {
	if s.secrets == nil || len(envelope) < 2 || envelope[0] != 1 {
		return "", errors.New("provider credential unavailable")
	}
	plain, err := s.secrets.Open(nil, nil, envelope[1:], []byte("provider_token/"+userID+"/"+connectionID))
	if err != nil {
		return "", errors.New("provider credential unavailable")
	}
	return string(plain), nil
}

type Input struct {
	Name          string `json:"name"`
	Code          string `json:"code"`
	QRISPayload   string `json:"qris_payload"`
	Provider      string `json:"provider"`
	ProviderToken string `json:"provider_token"`
	OutletFilter  string `json:"outlet_filter"`
	UniqueCodeMin *int64 `json:"unique_code_min"`
	UniqueCodeMax *int64 `json:"unique_code_max"`
	WhatsApp      string `json:"whatsapp"`
	WebhookURL    string `json:"webhook_url"`
}

type Connection struct {
	ID                   string               `json:"id"`
	Provider             string               `json:"provider"`
	Status               string               `json:"status"`
	Token                string               `json:"token"`
	LastCheckedAt        *time.Time           `json:"last_checked_at"`
	LastFailure          string               `json:"last_failure"`
	Diagnostic           *provider.Diagnostic `json:"diagnostic"`
	DiagnosticState      string               `json:"diagnostic_state"`
	DiagnosticRecordedAt *time.Time           `json:"diagnostic_recorded_at"`
	DiagnosticExpiresAt  *time.Time           `json:"diagnostic_expires_at"`
}

type Merchant struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Code          string     `json:"code"`
	QRISPayload   string     `json:"qris_payload"`
	Connection    Connection `json:"connection"`
	OutletFilter  string     `json:"outlet_filter"`
	UniqueCodeMin int64      `json:"unique_code_min,string"`
	UniqueCodeMax int64      `json:"unique_code_max,string"`
	WhatsApp      string     `json:"whatsapp"`
	WebhookURL    string     `json:"webhook_url"`
	WebhookSecret string     `json:"webhook_secret"`
	Archived      bool       `json:"archived"`
}

func (s *Service) CompleteOnboarding(ctx context.Context, user identity.User, input Input) (Merchant, error) {
	var m Merchant
	if err := identity.RequireVerified(user); err != nil {
		return m, err
	}
	if err := input.validate(); err != nil {
		return m, err
	}
	if s.secrets == nil {
		return m, &identity.Error{Status: 503, Code: "secrets_unconfigured", Message: "Penyimpanan rahasia belum dikonfigurasi. Hubungi Atlas; Merchant belum disimpan."}
	}
	m = Merchant{
		ID: rand.Text(), Name: input.Name, Code: input.Code, QRISPayload: input.QRISPayload,
		Connection:   Connection{ID: rand.Text(), Provider: input.Provider, Status: "untested", Token: "********", DiagnosticState: "unavailable"},
		OutletFilter: input.OutletFilter, UniqueCodeMin: *input.UniqueCodeMin, UniqueCodeMax: *input.UniqueCodeMax,
		WhatsApp: input.WhatsApp, WebhookURL: input.WebhookURL, WebhookSecret: "********",
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return m, err
	}
	defer tx.Rollback(context.Background())
	var complete, verified, frozen bool
	if err := tx.QueryRow(ctx, `SELECT onboarding_completed_at IS NOT NULL,email_verified_at IS NOT NULL,access_frozen FROM users WHERE id=$1 FOR UPDATE`, user.ID).Scan(&complete, &verified, &frozen); err != nil {
		return m, err
	}
	if frozen {
		return m, &identity.Error{Status: 403, Code: "account_frozen", Message: "Akses akun dibekukan. Hubungi Atlas."}
	}
	if !verified {
		return m, &identity.Error{Status: 403, Code: "email_unverified", Message: "Verifikasi email terlebih dahulu."}
	}
	if complete {
		return m, &identity.Error{Status: 409, Code: "onboarding_complete", Message: "Merchant pertama sudah tersimpan. Buka dashboard."}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO provider_connections(id,user_id,provider,token_encrypted) VALUES($1,$2,$3,$4)`, m.Connection.ID, user.ID, input.Provider, s.seal(input.ProviderToken, "provider_token/"+user.ID+"/"+m.Connection.ID)); err != nil {
		return m, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO merchants(id,user_id,name,code,qris_payload,connection_id,outlet_filter,unique_code_min,unique_code_max,whatsapp,webhook_url,webhook_secret_encrypted) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, m.ID, user.ID, m.Name, m.Code, m.QRISPayload, m.Connection.ID, m.OutletFilter, m.UniqueCodeMin, m.UniqueCodeMax, m.WhatsApp, m.WebhookURL, s.seal(rand.Text(), "webhook_secret/"+user.ID+"/"+m.ID)); err != nil {
		var conflict *pgconn.PgError
		if errors.As(err, &conflict) && conflict.Code == "23505" && conflict.ConstraintName == "merchants_user_id_code_key" {
			return m, &identity.Error{Status: 409, Code: "merchant_code_taken", Message: "Kode Merchant sudah digunakan dalam akun Anda.", Fields: map[string]string{"code": "Pilih kode lain; kode Merchant yang diarsipkan tetap disimpan."}}
		}
		return m, err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET onboarding_completed_at=now() WHERE id=$1`, user.ID); err != nil {
		return m, err
	}
	return m, tx.Commit(ctx)
}
