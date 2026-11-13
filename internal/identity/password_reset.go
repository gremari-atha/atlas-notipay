package identity

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
)

// RequestPasswordReset issues a recovery credential, never a session. Unknown
// addresses receive an acknowledgement without reserving an identity.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var userID, method string
	var frozen bool
	err = tx.QueryRow(ctx, `SELECT id,login_method,access_frozen FROM users WHERE email=$1 FOR UPDATE`, email).Scan(&userID, &method, &frozen)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if method != "password" {
		return failure(409, "login_method_mismatch", "Email ini menggunakan metode login Google. Masuk dengan Google; password tidak dapat ditambahkan.")
	}
	if frozen {
		return failure(403, "account_frozen", "Akses akun dibekukan. Hubungi Atlas.")
	}
	now := s.now().UTC()
	var recent bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM password_resets WHERE user_id=$1 AND created_at>$2)`, userID, now.Add(-time.Minute)).Scan(&recent); err != nil {
		return err
	}
	if recent {
		return failure(429, "reset_rate_limited", "Tunggu satu menit sebelum meminta tautan reset baru.")
	}
	token := rand.Text()
	if _, err := tx.Exec(ctx, `INSERT INTO password_resets(token_hash,user_id,created_at,expires_at) VALUES($1,$2,$3,$4)`, digest(token), userID, now, now.Add(time.Hour)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	// No outbox/plaintext token at rest; don't hold locks during delivery.
	if s.sender == nil || s.sender.SendPasswordReset(ctx, email, s.origin+"/reset-password?token="+url.QueryEscape(token), fmt.Sprintf("reset/%x", digest(token))) != nil {
		return failure(503, "email_send_failed", "Email reset belum berhasil dikirim. Minta tautan baru; password Anda belum berubah.")
	}
	return nil
}

func resetInvalid() error {
	return failure(400, "reset_invalid", "Tautan reset tidak valid, kedaluwarsa, atau sudah digunakan. Minta tautan baru.")
}

func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	if token == "" || len(token) > 256 {
		return resetInvalid()
	}
	if err := validatePassword(password); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var userID, method string
	var frozen bool
	// All credential changes and session issuance serialize on the account, even
	// when different reset links are presented concurrently.
	err = tx.QueryRow(ctx, `SELECT u.id,u.login_method,u.access_frozen FROM users u JOIN password_resets p ON p.user_id=u.id WHERE p.token_hash=$1 FOR UPDATE OF u`, digest(token)).Scan(&userID, &method, &frozen)
	if errors.Is(err, pgx.ErrNoRows) {
		return resetInvalid()
	}
	if err != nil {
		return err
	}
	var expiry time.Time
	var used *time.Time
	if err := tx.QueryRow(ctx, `SELECT expires_at,used_at FROM password_resets WHERE token_hash=$1`, digest(token)).Scan(&expiry, &used); err != nil {
		return err
	}
	if method != "password" || used != nil || !s.now().UTC().Before(expiry) {
		return resetInvalid()
	}
	if frozen {
		return failure(403, "account_frozen", "Akses akun dibekukan. Hubungi Atlas.")
	}
	hashed, err := s.hashPassword(ctx, password)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	if !now.Before(expiry) {
		return resetInvalid()
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash=$2 WHERE id=$1`, userID, hashed); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE user_sessions SET revoked_at=$2 WHERE user_id=$1 AND revoked_at IS NULL`, userID, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE password_resets SET used_at=$2 WHERE user_id=$1 AND used_at IS NULL`, userID, now); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
