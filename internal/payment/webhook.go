package payment

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"atlas-notipay/internal/identity"
	"github.com/jackc/pgx/v5"
)

type WebhookReplay struct {
	RunID             string    `json:"run_id"`
	Deadline          time.Time `json:"deadline"`
	Status            string    `json:"status"`
	WebhookConfigured bool      `json:"webhook_configured"`
}

// ReplayWebhook queues committed event bytes only. It never invokes settlement
// or changes a payment, provider evidence, or Kredit posting.
func (s *Service) ReplayWebhook(ctx context.Context, user identity.User, paymentID, eventID, key string) (WebhookReplay, bool, error) {
	var result WebhookReplay
	if err := identity.RequireDashboard(user, false); err != nil {
		return result, false, err
	}
	if !utf8.ValidString(key) || strings.ContainsRune(key, 0) || strings.TrimSpace(key) == "" || utf8.RuneCountInString(key) > 128 {
		return result, false, failure(400, "validation_error", "Idempotency-Key wajib diisi, maksimal 128 karakter UTF-8 tanpa NUL.")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, false, err
	}
	defer tx.Rollback(context.Background())
	// Use the same owner lock as configuration mutations, rechecking freeze after
	// authentication and serializing concurrent replay intents for this owner.
	var frozen bool
	if err = tx.QueryRow(ctx, `SELECT access_frozen,email_verified_at IS NOT NULL,onboarding_completed_at IS NOT NULL FROM users WHERE id=$1 FOR UPDATE`, user.ID).Scan(&frozen, &user.EmailVerified, &user.OnboardingComplete); err != nil {
		return result, false, err
	}
	if frozen {
		return result, false, failure(403, "account_frozen", "Akses akun dibekukan.")
	}
	if err = identity.RequireDashboard(user, false); err != nil {
		return result, false, err
	}
	err = tx.QueryRow(ctx, `SELECT m.webhook_url<>'' AND octet_length(m.webhook_secret_encrypted)>1
		FROM payment_events e JOIN payments p ON p.id=e.payment_id JOIN merchants m ON m.id=p.merchant_id
		WHERE e.id=$1 AND p.id=$2 AND p.user_id=$3`, eventID, paymentID, user.ID).Scan(&result.WebhookConfigured)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, false, notFound()
	}
	if err != nil {
		return result, false, err
	}
	var boundEvent string
	err = tx.QueryRow(ctx, `SELECT i.event_id,r.id,r.deadline,r.status FROM webhook_replay_intents i JOIN webhook_runs r ON r.id=i.run_id WHERE i.user_id=$1 AND i.key=$2`, user.ID, key).Scan(&boundEvent, &result.RunID, &result.Deadline, &result.Status)
	if err == nil {
		if boundEvent != eventID {
			return result, false, failure(409, "idempotency_conflict", "Key sudah terikat pada event webhook berbeda.")
		}
		result.Deadline = result.Deadline.UTC()
		return result, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return result, false, err
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	// Different keys (multiple tabs/double clicks) join any still-active run,
	// including an automatic one. No reset of attempts, lease, or deadline.
	err = tx.QueryRow(ctx, `SELECT id,deadline,status FROM webhook_runs WHERE event_id=$1 AND status='pending' AND deadline>$2 ORDER BY created_at,id LIMIT 1`, eventID, now).Scan(&result.RunID, &result.Deadline, &result.Status)
	created := errors.Is(err, pgx.ErrNoRows)
	if created {
		result.RunID, result.Deadline, result.Status = rand.Text(), now.Add(time.Hour), "pending"
		if _, err = tx.Exec(ctx, `INSERT INTO webhook_runs(id,event_id,created_at,deadline,next_attempt_at,kind) VALUES($1,$2,$3,$4,$3,'manual')`, result.RunID, eventID, now, result.Deadline); err != nil {
			return result, false, err
		}
	} else if err != nil {
		return result, false, err
	}
	result.Deadline = result.Deadline.UTC()
	if _, err = tx.Exec(ctx, `INSERT INTO webhook_replay_intents(user_id,key,event_id,run_id) VALUES($1,$2,$3,$4)`, user.ID, key, eventID, result.RunID); err != nil {
		return result, false, err
	}
	return result, created, tx.Commit(ctx)
}
