package payment

import (
	"atlas-notipay/internal/credit"
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/notification"
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/providersession"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

type WorkerConfig struct{ Concurrency int }
type Worker struct {
	payments    *Service
	credentials *merchant.Service
	adapter     provider.Adapter
	concurrency int
}

func NewWorker(payments *Service, credentials *merchant.Service, adapter provider.Adapter, config WorkerConfig) *Worker {
	return &Worker{payments, credentials, adapter, min(32, max(1, config.Concurrency))}
}

type claim struct {
	connection, user, provider string
	sourceMerchant, outlet     string
	version                    int
	generation                 int64
	envelope                   []byte
	from, until                time.Time
	attempts                   int
}

// Poll claims at most Concurrency connections, each at most once per due time.
// It is also the harness entry to the exact same production loop and DB fencing.
func (w *Worker) Poll(ctx context.Context) error {
	if w.adapter == nil {
		return nil
	} // No adapter means no provider work, never a fake success fallback.
	var wg sync.WaitGroup
	errorsOut := make(chan error, w.concurrency)
	for range w.concurrency {
		wg.Go(func() {
			if err := w.pollOne(ctx); err != nil {
				errorsOut <- err
			}
		})
	}
	wg.Wait()
	close(errorsOut)
	var result error
	for err := range errorsOut {
		result = errors.Join(result, err)
	}
	return result
}

func (w *Worker) pollOne(ctx context.Context) error {
	// Bound the whole claim/search/apply attempt, including database lock waits.
	// The HTTP sub-budget is shorter and the persisted lease is longer.
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	s := w.payments
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var c claim
	now := s.now().UTC()
	err = tx.QueryRow(ctx, `SELECT j.connection_id,COALESCE(c.user_id,''),c.provider,c.credential_version,c.token_encrypted,j.attempts,
		(SELECT min(created_at) FROM payments WHERE connection_id=j.connection_id AND status IN ('pending','verifying') AND checking_ends_at>$1),
		(SELECT max(expires_at) FROM payments WHERE connection_id=j.connection_id AND status IN ('pending','verifying') AND checking_ends_at>$1)
		FROM connection_jobs j JOIN provider_connections c ON c.id=j.connection_id
		WHERE c.provider='gopay' AND j.due_at <= $1 AND (j.lease_until IS NULL OR j.lease_until <= $1) AND c.status <> 'credentials_rejected'
		AND EXISTS(SELECT 1 FROM payments WHERE connection_id=j.connection_id AND status IN ('pending','verifying') AND checking_ends_at>$1)
		ORDER BY j.due_at,j.connection_id LIMIT 1 FOR UPDATE OF j SKIP LOCKED`, now).Scan(&c.connection, &c.user, &c.provider, &c.version, &c.envelope, &c.attempts, &c.from, &c.until)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = tx.QueryRow(ctx, `UPDATE connection_jobs SET lease_until=$2,generation=generation+1,attempts=attempts+1,last_attempt_at=$3 WHERE connection_id=$1 RETURNING generation`, c.connection, now.Add(30*time.Second), now).Scan(&c.generation); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	// No acquired DB connection, transaction, or row lock survives into HTTP.
	token, err := w.credentials.OpenProviderToken(c.user, c.connection, c.envelope)
	var result provider.Result
	if err == nil {
		work, cancel := context.WithTimeout(ctx, 20*time.Second)
		session, decodeErr := providersession.Decode(token, c.provider)
		if decodeErr == nil {
			c.sourceMerchant, c.outlet = session.MerchantID, session.StoreID
			result = provider.Search(work, w.adapter, provider.Request{Provider: c.provider, ConnectionID: c.connection, Credential: session.AccessToken, SourceMerchantID: session.MerchantID, OutletID: session.StoreID, DeviceID: session.DeviceID, From: c.from.Add(-time.Second), Until: c.until.Add(time.Second)})
			if result.Failure == provider.CredentialRejected && session.Version == 1 {
				refreshErr := w.credentials.RefreshProvider(work, c.user, c.connection, c.version)
				if refreshErr == nil {
					slog.Info("provider session refreshed", "provider", c.provider, "connection_id", c.connection)
					cancel()
					return nil
				} // New version/generation owns the next poll.
				var domain *identity.Error
				if !errors.As(refreshErr, &domain) || domain.Code != "provider_reauth_required" {
					result = sessionFailure(c, provider.Temporary, "session_refresh_failed")
				} else {
					result = sessionFailure(c, provider.CredentialRejected, "session_reauth_required")
				}
			}
		} else {
			result = sessionFailure(c, provider.Temporary, "session_decode_failed")
		}
		cancel()
	} else {
		result = sessionFailure(c, provider.Temporary, "session_decrypt_failed")
	}
	return w.apply(ctx, c, result)
}

// Reasons are fixed call-site labels, never raw decryption/refresh errors.
func sessionFailure(c claim, failure provider.Failure, reason string) provider.Result {
	slog.Warn("provider session check failed", "provider", c.provider, "connection_id", c.connection, "failure", string(failure), "reason", reason)
	return provider.Result{Failure: failure, Diagnostic: &provider.Diagnostic{Source: "provider_session", Failure: failure, Codes: []string{reason}}}
}

func (w *Worker) apply(ctx context.Context, c claim, result provider.Result) error {
	s := w.payments
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	// Lock order agrees with creation (connection before job) and expiry
	// (deadline job before payment). Never hold these locks across HTTP.
	var version int
	var previousStatus, previousFailure string
	if err = tx.QueryRow(ctx, `SELECT credential_version,status,last_failure FROM provider_connections WHERE id=$1 FOR UPDATE`, c.connection).Scan(&version, &previousStatus, &previousFailure); err != nil {
		return err
	}
	var generation int64
	var leaseUntil *time.Time
	if err = tx.QueryRow(ctx, `SELECT generation,lease_until FROM connection_jobs WHERE connection_id=$1 FOR UPDATE`, c.connection).Scan(&generation, &leaseUntil); err != nil {
		return err
	}
	now := s.now().UTC()
	if version != c.version || generation != c.generation || leaseUntil == nil || !now.Before(*leaseUntil) {
		return nil
	}
	until := *leaseUntil
	status := "healthy"
	backoff := 10 * time.Second
	if !result.Complete || result.Failure != "" {
		if result.Failure == "" {
			result.Failure = provider.Incomplete
		}
		status = "temporary_failure"
		backoff = time.Duration(10*(1<<min(c.attempts, 5))) * time.Second
		if result.Failure == provider.CredentialRejected {
			status = "credentials_rejected"
		}
	} else if err = w.settle(ctx, tx, c, result.Records, &until); err != nil {
		return err
	}
	if err = notification.ConnectionResult(ctx, tx, c.user, c.connection, status, now); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE provider_connections SET status=$2,last_checked_at=$3,last_failure=$4,last_success_at=CASE WHEN $2='healthy' THEN $3 ELSE last_success_at END,last_failure_at=CASE WHEN $4<>'' THEN $3 ELSE last_failure_at END,refresh_pending_validation=CASE WHEN $2='healthy' THEN false ELSE refresh_pending_validation END WHERE id=$1`, c.connection, status, s.now().UTC(), string(result.Failure)); err != nil {
		return err
	}
	if result.Diagnostic != nil {
		result.Diagnostic.Failure = result.Failure
		body, encodeErr := json.Marshal(result.Diagnostic)
		if encodeErr != nil {
			return encodeErr
		}
		if _, err = tx.Exec(ctx, `UPDATE provider_connections SET diagnostic=$2,diagnostic_recorded_at=$3,diagnostic_expires_at=$4 WHERE id=$1 AND (diagnostic IS DISTINCT FROM $2::jsonb OR diagnostic_expires_at<=$3)`, c.connection, body, now, now.Add(7*24*time.Hour)); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE connection_jobs SET lease_until=NULL,due_at=$2,attempts=CASE WHEN $3 THEN 0 ELSE attempts END WHERE connection_id=$1`, c.connection, now.Add(backoff), result.Complete && result.Failure == "")
	if err != nil {
		return err
	}
	// Any balance/event lock may have blocked after the initial checks. All
	// writes are now complete: recheck the lease and every settled window at
	// the commit boundary. A stale result rolls back *all* its effects.
	if !s.now().Before(until) {
		return nil
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	if status == "healthy" && (previousFailure != "" || previousStatus == "temporary_failure" || previousStatus == "credentials_rejected") {
		slog.Info("provider feed recovered", "provider", c.provider, "connection_id", c.connection)
	}
	return nil
}

func validRecord(r provider.Record, c claim, p Payment) bool {
	hash, err := hex.DecodeString(r.Evidence.BodySHA256)
	if err != nil || len(hash) != 32 {
		return false
	}
	return r.Provider == c.provider && r.ConnectionID == c.connection && provider.ValidID(r.ID) && r.Currency == "IDR" && r.AmountBasis == "gross" && r.Amount == p.Total && r.Status == "success" && r.RawStatus != "" &&
		(c.sourceMerchant == "" || r.SourceMerchantID == c.sourceMerchant) && (c.outlet == "" || r.OutletID == c.outlet) &&
		!r.ReceivedAt.Before(p.CreatedAt) && r.ReceivedAt.Before(p.ExpiresAt) && r.TimeMeaning == "provider_received" && r.TimePrecision != "" && r.RawTime != "" &&
		(p.OutletFilter == "" || r.OutletName == p.OutletFilter) && (r.Evidence.Kind == "synthetic" || r.Evidence.Kind == "authorized_capture" || r.Evidence.Kind == "provider_http") && r.Evidence.Reference != "" && len(r.Evidence.BodySHA256) == 64
}

func (w *Worker) settle(ctx context.Context, tx pgx.Tx, c claim, records []provider.Record, validUntil *time.Time) error {
	sort.SliceStable(records, func(i, j int) bool {
		if !records[i].ReceivedAt.Equal(records[j].ReceivedAt) {
			return records[i].ReceivedAt.Before(records[j].ReceivedAt)
		}
		return records[i].ID < records[j].ID
	})
	rows, err := tx.Query(ctx, `SELECT d.payment_id FROM payment_deadline_jobs d JOIN payments p ON p.id=d.payment_id WHERE p.connection_id=$1 AND p.status IN ('pending','verifying') ORDER BY d.payment_id FOR UPDATE OF d`, c.connection)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, id := range ids {
		var buyer string
		if err := tx.QueryRow(ctx, `SELECT user_id FROM payments WHERE id=$1`, id).Scan(&buyer); err != nil {
			return err
		}
		p, err := scan(tx.QueryRow(ctx, `SELECT snapshot,status,status_version FROM payments WHERE id=$1 FOR UPDATE`, id))
		if err != nil {
			return err
		}
		if (p.Status != "pending" && p.Status != "verifying") || !w.payments.now().Before(p.CheckingEndsAt) {
			continue
		}
		for _, r := range records {
			if !validRecord(r, c, p) {
				continue
			}
			body, err := json.Marshal(r)
			if err != nil {
				return err
			}
			at := w.payments.now().UTC()
			if !at.Before(p.CheckingEndsAt) {
				break
			}
			inserted, err := tx.Exec(ctx, `INSERT INTO provider_consumptions(provider,connection_id,provider_id,payment_id,evidence,consumed_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(provider,connection_id,provider_id) DO NOTHING`, c.provider, c.connection, r.ID, p.ID, body, at)
			if err != nil {
				return err
			}
			if inserted.RowsAffected() == 0 {
				continue
			}
			if p.CheckingEndsAt.Before(*validUntil) {
				*validUntil = p.CheckingEndsAt
			}
			if p.Kind == "credit_purchase" {
				err = credit.PostPurchase(ctx, tx, buyer, p.ID, p.Amount, at)
			} else {
				err = credit.PostServiceFee(ctx, tx, buyer, p.ID, p.Fee, at)
			}
			if err != nil {
				return err
			}
			p.ProviderEvidence = &r
			if err = transition(ctx, tx, &p, "success", at); err != nil {
				return err
			}
			if err = releaseFinal(ctx, tx, p.ID); err != nil {
				return err
			}
			break
		}
	}
	return nil
}

// Run keeps deadline work independent from provider latency. A bounded set of
// network workers polls shared due connections, not one goroutine per payment.
func (w *Worker) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() { w.payments.Run(ctx) })
	defer wg.Wait()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := w.Poll(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("provider work failed; persisted jobs will be retried")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
