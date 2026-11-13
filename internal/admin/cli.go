package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp/totp"
)

// RunCLI is the server-access-only entry point. Only its explicit output stream
// receives the enrollment secret, after commit; audit and errors never do.
func RunCLI(ctx context.Context, pool *pgxpool.Pool, key, command string, out io.Writer, now func() time.Time) error {
	if command != "admin-totp-init" && command != "admin-totp-reset" {
		return errors.New("unknown Admin command")
	}
	secrets, err := encryption(key)
	if err != nil {
		return err
	}
	if secrets == nil {
		return errors.New("SECRETS_ENCRYPTION_KEY is required for Admin TOTP")
	}
	if now == nil {
		now = time.Now
	}
	enrollment, err := totp.Generate(totp.GenerateOpts{Issuer: "Atlas Notipay", AccountName: "Admin", SecretSize: 20})
	if err != nil {
		return errors.New("could not generate Admin TOTP")
	}
	encrypted := append([]byte{1}, secrets.Seal(nil, nil, []byte(enrollment.Secret()), []byte("admin_totp/v1"))...)
	tx, err := pool.Begin(ctx)
	if err != nil {
		return errors.New("Admin configuration unavailable")
	}
	defer tx.Rollback(context.Background())
	var initialized bool
	if err := tx.QueryRow(ctx, `SELECT totp_encrypted IS NOT NULL FROM admin_auth WHERE singleton FOR UPDATE`).Scan(&initialized); err != nil {
		return errors.New("Admin configuration unavailable")
	}
	if initialized && command == "admin-totp-init" {
		return errors.New("Admin TOTP already initialized; use admin-totp-reset for recovery")
	}
	if !initialized && command == "admin-totp-reset" {
		return errors.New("Admin TOTP not initialized; use admin-totp-init first")
	}
	at := now().UTC()
	if _, err := tx.Exec(ctx, `UPDATE admin_auth SET totp_encrypted=$1,generation=generation+1,last_counter=-1,failed_attempts=0,blocked_until=NULL,updated_at=$2 WHERE singleton`, encrypted, at); err != nil {
		return errors.New("Admin configuration change failed")
	}
	if _, err := tx.Exec(ctx, `DELETE FROM admin_sessions`); err != nil {
		return errors.New("Admin session revocation failed; configuration unchanged")
	}
	action, reason := "admin_totp_initialized", "Inisialisasi melalui akses server."
	if command == "admin-totp-reset" {
		action, reason = "admin_totp_reset", "Pemulihan perangkat melalui akses server; seluruh sesi lama dicabut."
	}
	if err := operations.AppendAudit(ctx, tx, operations.Audit{Actor: "server_operator", Action: action, OccurredAt: at, Target: "admin", Reason: reason, Result: "success"}); err != nil {
		return errors.New("Admin audit failed; configuration unchanged")
	}
	if err := tx.Commit(ctx); err != nil {
		return errors.New("Admin configuration commit failed; inspect state before retrying")
	}
	_, err = fmt.Fprintln(out, enrollment.URL())
	return err
}
