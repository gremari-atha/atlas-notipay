// Package identity owns account identity, credentials and persistent access.
package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"atlas-notipay/internal/credit"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

const SessionLifetime = 7 * 24 * time.Hour

type Error struct {
	Status        int
	Code, Message string
	Fields        map[string]string
}

func (e *Error) Error() string { return e.Code }

func failure(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

type AccountSender interface {
	SendVerification(context.Context, string, string, string) error
	SendPasswordReset(context.Context, string, string, string) error
}

type Config struct {
	Origin string
	Sender AccountSender
	Now    func() time.Time
	Google *Google
}

type Service struct {
	pool          *pgxpool.Pool
	origin        string
	sender        AccountSender
	now           func() time.Time
	passwordSlots chan struct{}
	google        *Google
}

func New(pool *pgxpool.Pool, config Config) (*Service, error) {
	u, err := url.Parse(config.Origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("APP_ORIGIN must be an http(s) origin without path, query or credentials")
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	return &Service{pool: pool, origin: strings.TrimSuffix(config.Origin, "/"), sender: config.Sender, now: config.Now, google: config.Google, passwordSlots: make(chan struct{}, 2)}, nil
}

func (s *Service) Origin() string     { return s.origin }
func (s *Service) SecureCookie() bool { return strings.HasPrefix(s.origin, "https://") }

type User struct {
	ID                 string `json:"id"`
	Email              string `json:"email"`
	LoginMethod        string `json:"login_method"`
	EmailVerified      bool   `json:"email_verified"`
	OnboardingComplete bool   `json:"onboarding_complete"`
	PaymentsBlocked    bool   `json:"payments_blocked"`
	CreditBalance      int64  `json:"credit_balance"`
	NextPath           string `json:"next_path"`
	credentialHash     []byte
	apiKey             bool
}

func (u *User) route() {
	u.NextPath = "/dashboard"
	if !u.OnboardingComplete {
		u.NextPath = "/onboarding"
	}
	if !u.EmailVerified {
		u.NextPath = "/verifikasi-email"
	}
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 || !strings.Contains(email, ".") {
		return "", &Error{400, "validation_error", "Periksa email Anda.", map[string]string{"email": "Masukkan alamat email yang valid."}}
	}
	return email, nil
}

func validatePassword(password string) error {
	if !utf8.ValidString(password) || utf8.RuneCountInString(password) < 12 || len(password) > 1024 {
		return &Error{400, "validation_error", "Periksa password Anda.", map[string]string{"password": "Gunakan minimal 12 karakter, maksimal 1.024 byte."}}
	}
	return nil
}

// Argon2id's RFC 9106 memory-constrained profile: 64 MiB, 3 passes, 4 lanes.
// Bound concurrent password work so unauthenticated requests cannot allocate
// unbounded hashing memory. Password parameters are encoded in PHC format.
func (s *Service) passwordWork(ctx context.Context, work func()) error {
	select {
	case s.passwordSlots <- struct{}{}:
		defer func() { <-s.passwordSlots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	work()
	return ctx.Err()
}

func (s *Service) hashPassword(ctx context.Context, password string) (string, error) {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	var key []byte
	err := s.passwordWork(ctx, func() { key = argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32) })
	return "$argon2id$v=19$m=65536,t=3,p=4$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), err
}

func (s *Service) matchesPassword(ctx context.Context, encoded, password string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=65536,t=3,p=4" {
		return false, nil
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != 16 {
		return false, nil
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) != 32 {
		return false, nil
	}
	var got []byte
	err = s.passwordWork(ctx, func() { got = argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32) })
	return err == nil && subtle.ConstantTimeCompare(want, got) == 1, err
}

func digest(token string) []byte { sum := sha256.Sum256([]byte(token)); return sum[:] }

func (s *Service) createSession(ctx context.Context, tx pgx.Tx, userID string) (string, error) {
	token := rand.Text()
	now := s.now().UTC()
	_, err := tx.Exec(ctx, `INSERT INTO user_sessions(token_hash,user_id,created_at,expires_at) VALUES($1,$2,$3,$4)`, digest(token), userID, now, now.Add(SessionLifetime))
	return token, err
}

func (s *Service) createVerification(ctx context.Context, tx pgx.Tx, userID string) (string, error) {
	token := rand.Text()
	now := s.now().UTC()
	_, err := tx.Exec(ctx, `INSERT INTO email_verifications(token_hash,user_id,created_at,expires_at) VALUES($1,$2,$3,$4)`, digest(token), userID, now, now.Add(24*time.Hour))
	return token, err
}

func (s *Service) sendVerification(ctx context.Context, email, token string) error {
	if s.sender == nil || s.sender.SendVerification(ctx, email, s.origin+"/verifikasi?token="+url.QueryEscape(token), fmt.Sprintf("verify/%x", digest(token))) != nil {
		return failure(503, "email_send_failed", "Email belum berhasil dikirim. Akun tetap tersimpan; masuk lalu kirim ulang verifikasi.")
	}
	return nil
}

func (s *Service) Register(ctx context.Context, email, password string) (User, string, error) {
	u := User{ID: rand.Text(), LoginMethod: "password"}
	var err error
	u.Email, err = normalizeEmail(email)
	if err != nil {
		return u, "", err
	}
	if err := validatePassword(password); err != nil {
		return u, "", err
	}
	hashed, err := s.hashPassword(ctx, password)
	if err != nil {
		return u, "", err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return u, "", err
	}
	defer tx.Rollback(context.Background())
	_, err = tx.Exec(ctx, `INSERT INTO users(id,email,login_method,password_hash,created_at) VALUES($1,$2,'password',$3,$4)`, u.ID, u.Email, hashed, s.now().UTC())
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			_ = tx.Rollback(ctx)
			var method string
			if lookup := s.pool.QueryRow(ctx, `SELECT login_method FROM users WHERE email=$1`, u.Email).Scan(&method); lookup != nil {
				return u, "", lookup
			}
			if method != "password" {
				return u, "", failure(409, "login_method_mismatch", "Email ini menggunakan metode login Google.")
			}
			return u, "", failure(409, "email_registered", "Email sudah terdaftar. Silakan masuk.")
		}
		return u, "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO credit_accounts(user_id) VALUES($1)`, u.ID); err != nil {
		return u, "", err
	}
	session, err := s.createSession(ctx, tx, u.ID)
	if err != nil {
		return u, "", err
	}
	verification, err := s.createVerification(ctx, tx, u.ID)
	if err != nil {
		return u, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return u, "", err
	}
	u.route()
	return u, session, s.sendVerification(ctx, u.Email, verification)
}

func (s *Service) Login(ctx context.Context, email, password string) (User, string, error) {
	var u User
	email, err := normalizeEmail(email)
	if err != nil {
		return u, "", err
	}
	if len(password) > 1024 {
		return u, "", failure(401, "invalid_credentials", "Email atau password salah.")
	}
	var hashed *string
	var frozen bool
	err = s.pool.QueryRow(ctx, `SELECT u.id,u.email,u.login_method,u.password_hash,u.email_verified_at IS NOT NULL,u.onboarding_completed_at IS NOT NULL,u.payments_blocked,u.access_frozen,c.balance FROM users u JOIN credit_accounts c ON c.user_id=u.id WHERE u.email=$1`, email).Scan(&u.ID, &u.Email, &u.LoginMethod, &hashed, &u.EmailVerified, &u.OnboardingComplete, &u.PaymentsBlocked, &frozen, &u.CreditBalance)
	if errors.Is(err, pgx.ErrNoRows) {
		// Same work factor for unknown identities; avoid an inexpensive timing oracle.
		if _, err := s.hashPassword(ctx, password); err != nil {
			return u, "", err
		}
		return u, "", failure(401, "invalid_credentials", "Email atau password salah.")
	}
	if err != nil {
		return u, "", err
	}
	if u.LoginMethod != "password" {
		return u, "", failure(409, "login_method_mismatch", "Email ini menggunakan metode login Google.")
	}
	matched := false
	if hashed != nil {
		matched, err = s.matchesPassword(ctx, *hashed, password)
	}
	if err != nil {
		return u, "", err
	}
	if !matched {
		return u, "", failure(401, "invalid_credentials", "Email atau password salah.")
	}
	if frozen {
		return u, "", failure(403, "account_frozen", "Akses akun dibekukan. Hubungi Atlas.")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return u, "", err
	}
	defer tx.Rollback(context.Background())
	// A reset may have changed the password while Argon2 ran. Serialize session
	// issuance with reset and recheck the credential before creating any session.
	var currentHash *string
	if err := tx.QueryRow(ctx, `SELECT password_hash,access_frozen FROM users WHERE id=$1 FOR UPDATE`, u.ID).Scan(&currentHash, &frozen); err != nil {
		return u, "", err
	}
	if currentHash == nil || *currentHash != *hashed {
		return u, "", failure(401, "invalid_credentials", "Email atau password salah.")
	}
	if frozen {
		return u, "", failure(403, "account_frozen", "Akses akun dibekukan. Hubungi Atlas.")
	}
	token, err := s.createSession(ctx, tx, u.ID)
	if err != nil {
		return u, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return u, "", err
	}
	u.route()
	return u, token, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	var u User
	if token == "" || len(token) > 256 {
		return u, failure(401, "unauthenticated", "Silakan masuk kembali.")
	}
	u, err := authenticatedUser(s.pool.QueryRow(ctx, `SELECT u.id,u.email,u.login_method,u.email_verified_at IS NOT NULL,u.onboarding_completed_at IS NOT NULL,u.payments_blocked,u.access_frozen,c.balance FROM user_sessions s JOIN users u ON u.id=s.user_id JOIN credit_accounts c ON c.user_id=u.id WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>$2`, digest(token), s.now().UTC()))
	u.credentialHash = digest(token)
	return u, err
}

// RevalidateCredential joins a sensitive mutation after its account row lock.
// An HTTP authentication result is not a reusable capability: freeze/unfreeze,
// password reset or key revocation may have invalidated it while the body read.
func RevalidateCredential(ctx context.Context, tx pgx.Tx, u User, now time.Time) error {
	var id string
	var err error
	if u.apiKey {
		err = tx.QueryRow(ctx, `SELECT id FROM api_keys WHERE user_id=$1 AND token_hash=$2 AND revoked_at IS NULL FOR SHARE`, u.ID, u.credentialHash).Scan(&id)
	} else {
		err = tx.QueryRow(ctx, `SELECT user_id FROM user_sessions WHERE user_id=$1 AND token_hash=$2 AND revoked_at IS NULL AND expires_at>$3 FOR SHARE`, u.ID, u.credentialHash, now).Scan(&id)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return failure(401, "unauthenticated", "Kredensial tidak berlaku. Silakan masuk kembali atau periksa API key.")
	}
	return err
}

// Both credential types load current account state, including freeze and signed
// credit balance, through the same account projection on every request.
func authenticatedUser(row pgx.Row) (User, error) {
	var u User
	var frozen bool
	err := row.Scan(&u.ID, &u.Email, &u.LoginMethod, &u.EmailVerified, &u.OnboardingComplete, &u.PaymentsBlocked, &frozen, &u.CreditBalance)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, failure(401, "unauthenticated", "Silakan masuk kembali.")
	}
	if err != nil {
		return u, err
	}
	if frozen {
		return u, failure(403, "account_frozen", "Akses akun dibekukan. Hubungi Atlas.")
	}
	u.route()
	return u, nil
}

func (s *Service) Verify(ctx context.Context, token string) error {
	if token == "" || len(token) > 256 {
		return failure(400, "verification_invalid", "Tautan verifikasi tidak valid. Masuk untuk mengirim ulang email.")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var userID string
	// Lock the account first, even across two different valid resend tokens.
	err = tx.QueryRow(ctx, `SELECT u.id FROM users u JOIN email_verifications v ON v.user_id=u.id WHERE v.token_hash=$1 FOR UPDATE OF u`, digest(token)).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return failure(400, "verification_invalid", "Tautan verifikasi tidak valid. Masuk untuk mengirim ulang email.")
	}
	if err != nil {
		return err
	}
	var expiry time.Time
	var used *time.Time
	if err := tx.QueryRow(ctx, `SELECT expires_at,used_at FROM email_verifications WHERE token_hash=$1`, digest(token)).Scan(&expiry, &used); err != nil {
		return err
	}
	if used != nil {
		return tx.Commit(ctx)
	}
	now := s.now().UTC()
	if !now.Before(expiry) {
		return failure(410, "verification_expired", "Tautan verifikasi kedaluwarsa setelah 24 jam. Masuk untuk mengirim ulang email.")
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET email_verified_at=COALESCE(email_verified_at,$2) WHERE id=$1`, userID, now); err != nil {
		return err
	}
	if err := credit.PostRegistrationBonus(ctx, tx, userID, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE email_verifications SET used_at=$2 WHERE token_hash=$1`, digest(token), now); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func RequireVerified(u User) error {
	if !u.EmailVerified {
		return failure(403, "email_unverified", "Verifikasi email terlebih dahulu.")
	}
	return nil
}

func (s *Service) ResendVerification(ctx context.Context, userID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var email string
	var verified, frozen bool
	if err := tx.QueryRow(ctx, `SELECT email,email_verified_at IS NOT NULL,access_frozen FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&email, &verified, &frozen); err != nil {
		return err
	}
	if frozen {
		return failure(403, "account_frozen", "Akses akun dibekukan. Hubungi Atlas.")
	}
	if verified {
		return tx.Commit(ctx)
	}
	var recent bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM email_verifications WHERE user_id=$1 AND created_at>$2)`, userID, s.now().UTC().Add(-time.Minute)).Scan(&recent); err != nil {
		return err
	}
	if recent {
		return failure(429, "verification_rate_limited", "Tunggu satu menit sebelum mengirim ulang email verifikasi.")
	}
	token, err := s.createVerification(ctx, tx, userID)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	// Do not hold account/database locks while waiting for an external service.
	return s.sendVerification(ctx, email, token)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx, `UPDATE user_sessions SET revoked_at=COALESCE(revoked_at,$2) WHERE token_hash=$1`, digest(token), s.now().UTC())
	return err
}

// RequireDashboard is shared by dashboard reads and payment creation; callers
// cannot opt out of verification/onboarding. Freeze is checked by Authenticate.
func RequireDashboard(u User, creatingPayment bool) error {
	if err := RequireVerified(u); err != nil {
		return err
	}
	if !u.OnboardingComplete {
		return failure(403, "onboarding_incomplete", "Selesaikan konfigurasi Merchant pertama sebelum membuka dashboard.")
	}
	if creatingPayment && u.PaymentsBlocked {
		return failure(403, "payments_blocked", "Pembuatan transaksi baru diblokir. Riwayat tetap tersedia.")
	}
	return nil
}
