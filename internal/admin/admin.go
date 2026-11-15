// Package admin owns the single Admin's authentication, independently of users.
package admin

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"time"

	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const SessionLifetime = time.Hour

type Config struct {
	Token, EncryptionKey, Origin string
	Now                          func() time.Time
}

type Service struct {
	pool      *pgxpool.Pool
	secrets   cipher.AEAD
	tokenHash [32]byte
	enabled   bool
	origin    string
	now       func() time.Time
}

type Error struct {
	Status        int
	Code, Message string
}

func (e *Error) Error() string { return e.Code }

func unauthorized() error {
	return &Error{401, "admin_unauthorized", "Token Admin, kode TOTP, atau sesi tidak valid. Masuk kembali dengan kedua faktor."}
}

func New(pool *pgxpool.Pool, config Config) (*Service, error) {
	u, err := url.Parse(config.Origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("APP_ORIGIN must be an exact http(s) origin")
	}
	secrets, err := encryption(config.EncryptionKey)
	if err != nil {
		return nil, err
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	return &Service{pool: pool, secrets: secrets, tokenHash: sha256.Sum256([]byte(config.Token)), enabled: config.Token != "", origin: config.Origin, now: config.Now}, nil
}

func encryption(key string) (cipher.AEAD, error) {
	if key == "" {
		return nil, nil
	}
	decoded, err := hex.DecodeString(key)
	if err != nil || len(decoded) != 32 {
		return nil, errors.New("SECRETS_ENCRYPTION_KEY must contain 32 bytes encoded as 64 hex characters")
	}
	block, err := aes.NewCipher(decoded)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func (s *Service) Origin() string     { return s.origin }
func (s *Service) SecureCookie() bool { return len(s.origin) >= 8 && s.origin[:8] == "https://" }

type Session struct {
	Authenticated   bool      `json:"authenticated"`
	TOTPInitialized bool      `json:"totp_initialized"`
	Generation      int64     `json:"generation"`
	ExpiresAt       time.Time `json:"expires_at"`
}

func (s *Service) Login(ctx context.Context, token, code string) (Session, string, error) {
	var session Session
	provided := sha256.Sum256([]byte(token))
	// Only a holder of the first factor can consume the global TOTP budget;
	// otherwise arbitrary callers could indefinitely lock out the sole Admin.
	if !s.enabled || s.secrets == nil || subtle.ConstantTimeCompare(s.tokenHash[:], provided[:]) != 1 {
		return session, "", unauthorized()
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return session, "", err
	}
	defer tx.Rollback(context.Background())
	var encrypted []byte
	var generation, lastCounter int64
	var failedAttempts int
	var blockedUntil *time.Time
	if err := tx.QueryRow(ctx, `SELECT totp_encrypted,generation,last_counter,failed_attempts,blocked_until FROM admin_auth WHERE singleton FOR UPDATE`).Scan(&encrypted, &generation, &lastCounter, &failedAttempts, &blockedUntil); err != nil {
		return session, "", err
	}
	now := s.now().UTC()
	if blockedUntil != nil && now.Before(*blockedUntil) {
		return session, "", &Error{429, "admin_rate_limited", "Terlalu banyak percobaan. Tunggu satu menit lalu gunakan kode TOTP baru."}
	}
	if len(encrypted) < s.secrets.Overhead()+1 || encrypted[0] != 1 {
		return session, "", unauthorized()
	}
	secret, err := s.secrets.Open(nil, nil, encrypted[1:], []byte("admin_totp/v1"))
	if err != nil {
		return session, "", errors.New("admin configuration unavailable")
	}
	counter := int64(-1)
	if len(code) == 6 {
		for _, offset := range []int64{0, -1, 1} {
			step := now.Unix()/30 + offset
			valid, _ := totp.ValidateCustom(code, string(secret), time.Unix(step*30, 0), totp.ValidateOpts{Period: 30, Skew: 0, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
			if valid && step > lastCounter && step > counter {
				counter = step
			}
		}
	}
	if counter < 0 {
		failedAttempts++
		blockedUntil = nil
		if failedAttempts >= 5 {
			until := now.Add(time.Minute)
			blockedUntil = &until
			failedAttempts = 0
		}
		if _, err := tx.Exec(ctx, `UPDATE admin_auth SET failed_attempts=$1,blocked_until=$2 WHERE singleton`, failedAttempts, blockedUntil); err != nil {
			return session, "", err
		}
		if err := tx.Commit(ctx); err != nil {
			return session, "", err
		}
		return session, "", unauthorized()
	}
	if _, err := tx.Exec(ctx, `UPDATE admin_auth SET last_counter=$1,failed_attempts=0,blocked_until=NULL WHERE singleton`, counter); err != nil {
		return session, "", err
	}
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return session, "", err
	}
	opaque := base64.RawURLEncoding.EncodeToString(random[:])
	hash := sha256.Sum256([]byte(opaque))
	session = Session{true, true, generation, now.Add(SessionLifetime)}
	if _, err := tx.Exec(ctx, `INSERT INTO admin_sessions(token_hash,login_token_hash,generation,created_at,expires_at) VALUES($1,$2,$3,$4,$5)`, hash[:], s.tokenHash[:], generation, now, session.ExpiresAt); err != nil {
		return Session{}, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return Session{}, "", err
	}
	return session, opaque, nil
}

type Dashboard struct {
	Session
	Audit   []operations.Audit `json:"audit"`
	Summary Summary            `json:"summary"`
}

func (s *Service) ReadDashboard(ctx context.Context, opaque string) (Dashboard, error) {
	var dashboard Dashboard
	if !s.enabled || opaque == "" || len(opaque) > 256 {
		return dashboard, unauthorized()
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return dashboard, err
	}
	defer tx.Rollback(context.Background())
	hash := sha256.Sum256([]byte(opaque))
	err = tx.QueryRow(ctx, `SELECT a.generation,s.expires_at FROM admin_auth a JOIN admin_sessions s ON s.generation=a.generation WHERE a.singleton AND a.totp_encrypted IS NOT NULL AND s.token_hash=$1 AND s.login_token_hash=$2 AND s.created_at <= $3 AND s.expires_at > $3 FOR SHARE OF a`, hash[:], s.tokenHash[:], s.now().UTC()).Scan(&dashboard.Generation, &dashboard.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return dashboard, unauthorized()
	}
	if err != nil {
		return dashboard, err
	}
	dashboard.Authenticated, dashboard.TOTPInitialized = true, true
	if dashboard.Summary, err = readSummary(ctx, tx); err != nil {
		return dashboard, err
	}
	dashboard.Audit, err = operations.ReadAudit(ctx, tx)
	if err != nil {
		return dashboard, err
	}
	return dashboard, tx.Commit(ctx)
}

func (s *Service) Logout(ctx context.Context, opaque string) error {
	hash := sha256.Sum256([]byte(opaque))
	_, err := s.pool.Exec(ctx, `DELETE FROM admin_sessions WHERE token_hash=$1`, hash[:])
	return err
}

// Hold the auth generation lock through a privileged mutation's commit so a
// concurrent TOTP reset cannot authorize a write from a revoked session.
func (s *Service) authorize(ctx context.Context, tx pgx.Tx, opaque string) error {
	if !s.enabled || opaque == "" || len(opaque) > 256 {
		return unauthorized()
	}
	hash := sha256.Sum256([]byte(opaque))
	var generation int64
	err := tx.QueryRow(ctx, `SELECT a.generation FROM admin_auth a JOIN admin_sessions s ON s.generation=a.generation WHERE a.singleton AND a.totp_encrypted IS NOT NULL AND s.token_hash=$1 AND s.login_token_hash=$2 AND s.created_at <= $3 AND s.expires_at > $3 FOR SHARE OF a`, hash[:], s.tokenHash[:], s.now().UTC()).Scan(&generation)
	if errors.Is(err, pgx.ErrNoRows) {
		return unauthorized()
	}
	return err
}
