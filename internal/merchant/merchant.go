// Package merchant owns local Merchant configuration and provider connections.
// Saving configuration never tests credentials or contacts a provider.
package merchant

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"errors"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/providersession"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool     *pgxpool.Pool
	secrets  cipher.AEAD
	authHTTP providersession.HTTP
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
	ConnectionID  string `json:"connection_id"`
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
	MerchantCodes        []string             `json:"merchant_codes,omitempty"`
	CredentialIncident   *CredentialIncident  `json:"credential_incident"`
	AuthState            string               `json:"auth_state,omitempty"`
	SourceMerchantID     string               `json:"source_merchant_id,omitempty"`
	SourceStoreID        string               `json:"source_store_id,omitempty"`
	UsedByAtlas          bool                 `json:"used_by_atlas"`
}

type CredentialIncident struct {
	ID       string    `json:"id"`
	OpenedAt time.Time `json:"opened_at"`
}

type Merchant struct {
	ID                   string     `json:"id"`
	Name                 string     `json:"name"`
	Code                 string     `json:"code"`
	QRISPayload          string     `json:"qris_payload"`
	Connection           Connection `json:"connection"`
	OutletFilter         string     `json:"outlet_filter"`
	UniqueCodeMin        int64      `json:"unique_code_min,string"`
	UniqueCodeMax        int64      `json:"unique_code_max,string"`
	WhatsApp             string     `json:"whatsapp"`
	WebhookURL           string     `json:"webhook_url"`
	WebhookSecret        string     `json:"webhook_secret"`
	Archived             bool       `json:"archived"`
	HasActivePayments    bool       `json:"has_active_payments"`
	ConfigurationReady   bool       `json:"configuration_ready"`
	UnreadyReason        string     `json:"unready_reason"`
	ConnectionSource     string     `json:"connection_source,omitempty"`
	ConnectionOwnerID    string     `json:"connection_owner_id,omitempty"`
	ConnectionOwnerEmail string     `json:"connection_owner_email,omitempty"`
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
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return m, err
	}
	defer tx.Rollback(context.Background())
	var complete, verified, frozen bool
	if err := tx.QueryRow(ctx, `SELECT onboarding_completed_at IS NOT NULL,email_verified_at IS NOT NULL,access_frozen FROM users WHERE id=$1 FOR NO KEY UPDATE`, user.ID).Scan(&complete, &verified, &frozen); err != nil {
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
	m, err = s.insert(ctx, tx, user.ID, input)
	if err != nil {
		return m, err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET onboarding_completed_at=now() WHERE id=$1`, user.ID); err != nil {
		return m, err
	}
	return m, tx.Commit(ctx)
}
