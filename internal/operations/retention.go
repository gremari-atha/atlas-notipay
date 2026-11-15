package operations

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RetentionWorker commits at most 100 rows per category per tick. The job row
// and cleanup commit together: interruption rolls both back, restart resumes
// from persisted due times. There is no network I/O or process-local cursor.
type RetentionWorker struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewRetentionWorker(pool *pgxpool.Pool, now func() time.Time) *RetentionWorker {
	if now == nil {
		now = time.Now
	}
	return &RetentionWorker{pool: pool, now: now}
}

func (w *RetentionWorker) Poll(ctx context.Context) error {
	var result error
	for _, kind := range []string{"webhook_attempts", "notifications", "provider_diagnostics"} {
		if ctx.Err() != nil {
			return errors.Join(result, ctx.Err())
		}
		result = errors.Join(result, w.clean(ctx, kind))
	}
	return result
}

func (w *RetentionWorker) clean(ctx context.Context, kind string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	now := w.now().UTC()
	var id string
	err = tx.QueryRow(ctx, `SELECT id FROM retention_jobs WHERE id=$1 AND due_at<=$2 FOR UPDATE SKIP LOCKED`, kind, now).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var cleaned int
	// Lock runs in the same order as delivery (run before attempt). Even an
	// overdue pending run needs its sending attempt for crash recovery; only
	// terminal, unleased runs are eligible. Run/event/replay identities remain.
	switch kind {
	case "webhook_attempts":
		err = tx.QueryRow(ctx, `WITH batch AS (
		SELECT a.run_id,a.number FROM webhook_attempts a JOIN webhook_runs r ON r.id=a.run_id
		WHERE a.started_at<=$1 AND r.status<>'pending' AND (r.lease_until IS NULL OR r.lease_until<=$2)
		ORDER BY a.started_at,a.run_id,a.number LIMIT 100 FOR UPDATE OF r,a SKIP LOCKED
	), deleted AS (
		DELETE FROM webhook_attempts a USING batch b WHERE a.run_id=b.run_id AND a.number=b.number RETURNING a.run_id
	), counts AS (SELECT run_id,count(*)::integer n FROM deleted GROUP BY run_id), marked AS (
		UPDATE webhook_runs r SET pruned_attempts=r.pruned_attempts+c.n FROM counts c WHERE r.id=c.run_id RETURNING c.n
	) SELECT coalesce(sum(n),0)::integer FROM marked`, now.Add(-30*24*time.Hour), now).Scan(&cleaned)
	case "notifications":
		err = tx.QueryRow(ctx, `WITH batch AS (
			SELECT id FROM user_notifications WHERE created_at<=$1 ORDER BY created_at,id LIMIT 100 FOR UPDATE SKIP LOCKED
		), deleted AS (
			DELETE FROM user_notifications n USING batch b WHERE n.id=b.id RETURNING n.user_id
		), counts AS (SELECT user_id,count(*) n FROM deleted GROUP BY user_id), marked AS (
			UPDATE users u SET notifications_pruned=u.notifications_pruned+c.n FROM counts c WHERE u.id=c.user_id RETURNING c.n
		) SELECT coalesce(sum(n),0)::integer FROM marked`, now.Add(-90*24*time.Hour)).Scan(&cleaned)
	case "provider_diagnostics":
		result, updateErr := tx.Exec(ctx, `WITH batch AS (
			SELECT id FROM provider_connections WHERE diagnostic IS NOT NULL AND diagnostic_expires_at<=$1
			ORDER BY diagnostic_expires_at,id LIMIT 100 FOR UPDATE SKIP LOCKED
		) UPDATE provider_connections c SET diagnostic=NULL FROM batch b WHERE c.id=b.id`, now)
		err, cleaned = updateErr, int(result.RowsAffected())
	}
	if err != nil {
		return err
	}
	due := now.Add(time.Minute)
	if cleaned == 100 {
		due = now // More backlog may remain; release locks before the next tick.
	}
	_, err = tx.Exec(ctx, `UPDATE retention_jobs SET due_at=$2,batches=batches+1,last_completed_at=$3,last_cleaned=$4::integer,total_cleaned=total_cleaned+$4::integer WHERE id=$1`, kind, due, now, cleaned)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (w *RetentionWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := w.Poll(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("retention cleanup failed; persisted jobs will be retried")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
