package admin

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"atlas-notipay/internal/credit"
	"atlas-notipay/internal/notification"
	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BatchWorker holds only short, database-local transactions. Row locks are the
// claim and fence: disconnect/crash rolls back the claim and all recipient effects.
// No lease is needed because no external I/O happens between claim and commit.
type BatchWorker struct{ pool *pgxpool.Pool }

func NewBatchWorker(pool *pgxpool.Pool) *BatchWorker { return &BatchWorker{pool: pool} }

func (w *BatchWorker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		step, cancel := context.WithTimeout(ctx, 5*time.Second)
		worked, err := w.snapshotRecipients(step)
		if !worked && err == nil {
			worked, err = w.processRecipient(step)
		}
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("credit batch step deferred", "reason", "database_unavailable")
		}
		if worked && err == nil {
			continue
		}
		timer := time.NewTimer(250 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (w *BatchWorker) snapshotRecipients(ctx context.Context) (bool, error) {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())
	var id, snapshot string
	var cursor, upper int64
	err = tx.QueryRow(ctx, `SELECT id,recipient_snapshot::text,snapshot_cursor,snapshot_upper FROM admin_credit_batches WHERE NOT snapshot_done ORDER BY created_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id, &snapshot, &cursor, &upper)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Bound scanned records too, not just inserted recipients. In-flight records
	// at the original cut remain excluded even after they eventually commit.
	_, err = tx.Exec(ctx, `WITH chunk AS MATERIALIZED (
		SELECT sequence,user_id,email,pg_visible_in_snapshot(verified_xid,$4::pg_snapshot) AS eligible
		FROM verified_credit_recipients WHERE sequence>$2 AND sequence<=$3 ORDER BY sequence LIMIT 100
	), inserted AS (
		INSERT INTO admin_credit_batch_recipients(batch_id,user_id,email,next_attempt_at)
		SELECT $1,user_id,email,now() FROM chunk WHERE eligible RETURNING 1
	)
	UPDATE admin_credit_batches SET snapshot_cursor=COALESCE((SELECT max(sequence) FROM chunk),snapshot_cursor),
		total=total+(SELECT count(*) FROM inserted),
		snapshot_done=(SELECT count(*) FROM chunk)<100 OR COALESCE((SELECT max(sequence) FROM chunk),$3)>=$3
	WHERE id=$1`, id, cursor, upper, snapshot)
	if err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

func (w *BatchWorker) processRecipient(ctx context.Context) (bool, error) {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())
	var batchID, userID, previous, reason, title, body string
	var amount int64
	var attempts int
	err = tx.QueryRow(ctx, `SELECT r.batch_id,r.user_id,r.status,r.attempts,b.amount,b.reason,b.title,b.body
		FROM admin_credit_batch_recipients r JOIN admin_credit_batches b ON b.id=r.batch_id
		WHERE b.snapshot_done AND r.status<>'success' AND r.next_attempt_at<=now()
		ORDER BY r.next_attempt_at,r.batch_id,r.user_id LIMIT 1 FOR UPDATE OF r SKIP LOCKED`).Scan(&batchID, &userID, &previous, &attempts, &amount, &reason, &title, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Keep the claim outside the savepoint so a failed recipient can retain a
	// sanitized result while every posting/notification/audit effect rolls back.
	posting, err := tx.Begin(ctx)
	if err != nil {
		return false, err
	}
	at := time.Now().UTC()
	source := "batch/" + batchID + "/" + userID
	entry, postErr := credit.PostAdminGrant(ctx, posting, userID, source, amount, at)
	if postErr == nil && title != "" {
		postErr = notification.Record(ctx, posting, userID, notification.Message{Kind: "admin_grant", Source: "admin_grant/" + source, Title: title, Body: body, Target: notification.Target{Type: notification.TargetAccount, ID: "credit_history"}}, at)
	}
	if postErr == nil {
		_, postErr = posting.Exec(ctx, `UPDATE admin_credit_batch_recipients SET status='success',ledger_id=$3,balance_after=$4,attempts=attempts+1,error_code='',next_attempt_at=NULL,processed_at=$5 WHERE batch_id=$1 AND user_id=$2`, batchID, userID, entry.ID, entry.BalanceAfter, at)
	}
	if postErr == nil {
		postErr = operations.AppendAudit(ctx, posting, operations.Audit{Actor: "admin", Action: "admin_credit_batch_recipient_granted", OccurredAt: at, Target: batchID + "/" + userID, Reason: reason, Result: "success"})
	}
	if postErr == nil {
		postErr = posting.Commit(ctx)
	} else {
		_ = posting.Rollback(ctx)
	}
	wasFailed := int64(0)
	if previous == "failed" {
		wasFailed = 1
	}
	if postErr != nil {
		code := "recipient_unavailable"
		if errors.Is(postErr, credit.ErrBalanceOverflow) {
			code = "credit_balance_overflow"
		}
		// Automatic retries are bounded in frequency, not in recipient lifetime.
		backoff := time.Duration(1<<min(attempts, 6)) * 5 * time.Second
		_, err = tx.Exec(ctx, `UPDATE admin_credit_batch_recipients SET status='failed',attempts=attempts+1,error_code=$3,next_attempt_at=$4,processed_at=$5 WHERE batch_id=$1 AND user_id=$2`, batchID, userID, code, at.Add(backoff), at)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE admin_credit_batches SET failed=failed+$2 WHERE id=$1`, batchID, 1-wasFailed)
		}
	} else {
		_, err = tx.Exec(ctx, `UPDATE admin_credit_batches SET succeeded=succeeded+1,failed=failed-$2 WHERE id=$1`, batchID, wasFailed)
	}
	if err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}
