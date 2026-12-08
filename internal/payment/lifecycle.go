package payment

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
)

// AdvanceDeadlines processes a bounded batch with the production clock seam.
// Each job is claimed/finished in one short DB transaction: row locks fence
// concurrent workers and process death rolls back the claim and all effects.
// No lease can expire mid-HTTP because this worker never performs network I/O.
func (s *Service) AdvanceDeadlines(ctx context.Context, limit int) error {
	for range limit {
		worked, err := s.advanceOne(ctx)
		if err != nil {
			return err
		}
		if !worked {
			return nil
		}
	}
	return nil
}

func (s *Service) advanceOne(ctx context.Context) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())
	var id string
	err = tx.QueryRow(ctx, `SELECT payment_id FROM payment_deadline_jobs WHERE due_at <= $1 ORDER BY due_at,payment_id LIMIT 1 FOR UPDATE SKIP LOCKED`, s.now().UTC()).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	p, err := scan(tx.QueryRow(ctx, `SELECT snapshot,status,status_version FROM payments WHERE id=$1 FOR UPDATE`, id))
	if err != nil {
		return false, err
	}
	now := s.now().UTC()
	if p.Status == "pending" && !now.Before(p.ExpiresAt) {
		if err := transition(ctx, tx, &p, "verifying", p.ExpiresAt); err != nil {
			return false, err
		}
	}
	if p.Status == "verifying" && !now.Before(p.CheckingEndsAt) {
		if err := transition(ctx, tx, &p, "expired", p.CheckingEndsAt); err != nil {
			return false, err
		}
	}
	if p.Status == "expired" || p.Status == "success" {
		if err := releaseFinal(ctx, tx, id); err != nil {
			return false, err
		}
	} else {
		if _, err := tx.Exec(ctx, `UPDATE payment_deadline_jobs SET due_at=$2,attempts=attempts+1 WHERE payment_id=$1`, id, p.CheckingEndsAt); err != nil {
			return false, err
		}
	}
	return true, tx.Commit(ctx)
}

// Both expiry and provider settlement use the same status/event finalization
// inside their caller-owned transaction. Financial effects remain in settlement.
func transition(ctx context.Context, tx pgx.Tx, p *Payment, status string, at time.Time) error {
	var webhook bool
	if err := tx.QueryRow(ctx, `SELECT m.webhook_url<>'' FROM merchants m JOIN payments p ON p.merchant_id=m.id WHERE p.id=$1`, p.ID).Scan(&webhook); err != nil {
		return err
	}
	p.Status, p.StatusVersion = status, p.StatusVersion+1
	if status == "success" {
		p.SettledAt = &at
	}
	if _, err := tx.Exec(ctx, `UPDATE payments SET status=$2,status_version=$3 WHERE id=$1`, p.ID, p.Status, p.StatusVersion); err != nil {
		return err
	}
	return recordEvent(ctx, tx, *p, at, webhook)
}

func releaseFinal(ctx context.Context, tx pgx.Tx, id string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM payment_allocations WHERE payment_id=$1`, id); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM payment_deadline_jobs WHERE payment_id=$1`, id)
	return err
}

// Run resumes overdue persisted work immediately on every process start. The
// caller owns cancellation and should wait for this loop before closing the pool.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		work, cancel := context.WithTimeout(ctx, 8*time.Second)
		if err := s.AdvanceDeadlines(work, 100); err != nil && ctx.Err() == nil {
			// Raw PostgreSQL errors can contain credentials or snapshot data.
			slog.Warn("payment deadline work failed; persisted jobs will be retried")
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
