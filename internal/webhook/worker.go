// Package webhook owns restart-safe external delivery. It never posts payment
// status or Kredit: retries operate only on immutable committed event bytes.
package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"atlas-notipay/internal/merchant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Concurrency int
	Timeout     time.Duration
	// Transport is the external HTTP seam for controlled receivers. Production
	// uses the default SSRF-protected transport, without environment proxies.
	Transport http.RoundTripper
}

type Worker struct {
	pool        *pgxpool.Pool
	credentials *merchant.Service
	now         func() time.Time
	client      *http.Client
	concurrency int
	timeout     time.Duration
}

func NewWorker(pool *pgxpool.Pool, credentials *merchant.Service, now func() time.Time, config Config) *Worker {
	if now == nil {
		now = time.Now
	}
	if config.Timeout <= 0 || config.Timeout > 10*time.Second {
		config.Timeout = 10 * time.Second
	}
	if config.Transport == nil {
		config.Transport = publicTransport()
	}
	return &Worker{pool: pool, credentials: credentials, now: now, concurrency: min(16, max(1, config.Concurrency)), timeout: config.Timeout,
		client: &http.Client{Transport: config.Transport, Timeout: config.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

type delivery struct {
	run, event, body, merchant, user, target string
	envelope                                 []byte
	configurationVersion, generation         int64
	number                                   int
	deadline                                 time.Time
}

// Poll processes a bounded batch using the same durable claims as Run. No DB
// connection, transaction or row lock is held during receiver HTTP.
func (w *Worker) Poll(ctx context.Context) error {
	var wg sync.WaitGroup
	errorsOut := make(chan error, w.concurrency)
	for range w.concurrency {
		wg.Go(func() {
			if err := w.deliverOne(ctx); err != nil {
				errorsOut <- err
			}
		})
	}
	wg.Wait()
	close(errorsOut)
	var err error
	for next := range errorsOut {
		err = errors.Join(err, next)
	}
	return errors.Join(err, w.summarize(ctx))
}

func (w *Worker) claim(ctx context.Context) (*delivery, error) {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	now := w.now().UTC()
	d := &delivery{}
	err = tx.QueryRow(ctx, `SELECT r.id,r.event_id,e.body,p.merchant_id,m.user_id,m.webhook_url,m.webhook_secret_encrypted,m.webhook_config_version,r.attempts,r.deadline
		FROM webhook_runs r JOIN payment_events e ON e.id=r.event_id JOIN payments p ON p.id=e.payment_id JOIN merchants m ON m.id=p.merchant_id
		WHERE r.status='pending' AND r.next_attempt_at<=$1 AND (r.lease_until IS NULL OR r.lease_until<=$1)
		ORDER BY r.next_attempt_at,r.id LIMIT 1 FOR UPDATE OF r SKIP LOCKED`, now).Scan(&d.run, &d.event, &d.body, &d.merchant, &d.user, &d.target, &d.envelope, &d.configurationVersion, &d.number, &d.deadline)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// A process may have died after sending but before recording its response.
	// Mark that uncertainty explicitly; the next delivery may be a duplicate.
	if _, err = tx.Exec(ctx, `UPDATE webhook_attempts SET outcome='interrupted',finished_at=$2 WHERE run_id=$1 AND outcome='sending'`, d.run, now); err != nil {
		return nil, err
	}
	if !now.Before(d.deadline) {
		_, err = tx.Exec(ctx, `UPDATE webhook_runs SET status='failed',lease_until=NULL WHERE id=$1`, d.run)
		if err != nil {
			return nil, err
		}
		return nil, tx.Commit(ctx)
	}
	if d.target == "" {
		_, err = tx.Exec(ctx, `UPDATE webhook_runs SET next_attempt_at=$2,lease_until=NULL WHERE id=$1`, d.run, minTime(now.Add(10*time.Second), d.deadline))
		if err != nil {
			return nil, err
		}
		return nil, tx.Commit(ctx)
	}
	d.number++
	err = tx.QueryRow(ctx, `UPDATE webhook_runs SET generation=generation+1,attempts=$2,lease_until=$3 WHERE id=$1 RETURNING generation`, d.run, d.number, now.Add(30*time.Second)).Scan(&d.generation)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO webhook_attempts(run_id,number,generation,started_at,destination,configuration_version,outcome) VALUES($1,$2,$3,$4,$5,$6,'sending')`, d.run, d.number, d.generation, now, safeDestination(d.target), d.configurationVersion)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return d, nil
}

func (w *Worker) deliverOne(ctx context.Context) error {
	work, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	d, err := w.claim(work)
	if err != nil || d == nil {
		return err
	}
	outcome, status := "credential_unavailable", 0
	secret, err := w.credentials.OpenWebhookSecret(d.user, d.merchant, d.envelope)
	if err == nil {
		now := w.now().UTC()
		if !now.Before(d.deadline) {
			outcome = "deadline_elapsed"
		} else {
			// Both wall-clock timeout and persisted absolute deadline bound I/O.
			requestCtx, stop := context.WithTimeout(work, min(w.timeout, d.deadline.Sub(now)))
			request, requestErr := http.NewRequestWithContext(requestCtx, "POST", d.target, strings.NewReader(d.body))
			outcome = "network_error"
			if requestErr == nil {
				timestamp := strconv.FormatInt(now.Unix(), 10)
				mac := hmac.New(sha256.New, []byte(secret))
				_, _ = io.WriteString(mac, timestamp+"."+d.body)
				request.Header.Set("Content-Type", "application/json")
				request.Header.Set("X-Atlas-Event-Id", d.event)
				request.Header.Set("X-Atlas-Timestamp", timestamp)
				request.Header.Set("X-Atlas-Signature", "v1="+hex.EncodeToString(mac.Sum(nil)))
				response, sendErr := w.client.Do(request)
				if sendErr == nil {
					status = response.StatusCode
					// No response bodies or untrusted response text enter diagnostics.
					_ = response.Body.Close()
					outcome = "http_error"
					if status >= 200 && status < 300 {
						outcome = "accepted"
					}
				} else if errors.Is(sendErr, context.DeadlineExceeded) {
					outcome = "timeout"
				}
			}
			stop()
		}
	}
	return w.finish(work, d, outcome, status)
}

func (w *Worker) finish(ctx context.Context, d *delivery, outcome string, status int) error {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var generation int64
	var lease *time.Time
	if err = tx.QueryRow(ctx, `SELECT generation,lease_until FROM webhook_runs WHERE id=$1 FOR UPDATE`, d.run).Scan(&generation, &lease); err != nil {
		return err
	}
	now := w.now().UTC()
	if generation != d.generation || lease == nil || !now.Before(*lease) {
		return nil
	}
	_, err = tx.Exec(ctx, `UPDATE webhook_attempts SET finished_at=$3,http_status=NULLIF($4,0),outcome=$5 WHERE run_id=$1 AND number=$2 AND generation=$6`, d.run, d.number, now, status, outcome, d.generation)
	if err != nil {
		return err
	}
	result := "pending"
	if outcome == "accepted" {
		result = "delivered"
	} else if !now.Before(d.deadline) {
		result = "failed"
	}
	backoff := time.Duration(10*(1<<min(d.number-1, 9))) * time.Second
	_, err = tx.Exec(ctx, `UPDATE webhook_runs SET status=$2,next_attempt_at=$3,lease_until=NULL WHERE id=$1`, d.run, result, minTime(now.Add(backoff), d.deadline))
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// Query strings commonly carry URL credentials; omit them and fragments, never
// store a secret, signature, response body or raw transport error in history.
func safeDestination(target string) string {
	u, err := url.Parse(target)
	if err != nil {
		return "[invalid destination]"
	}
	u.User = nil
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	return u.String()
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := w.Poll(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("webhook delivery failed; persisted runs will be retried")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
