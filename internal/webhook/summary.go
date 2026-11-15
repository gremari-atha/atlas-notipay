package webhook

import (
	"context"
	"crypto/rand"
	"fmt"
	"sort"
	"time"
)

// summarize is a bounded restart-safe job. The marker and inbox upsert commit
// together; concurrent workers can never count a failed run twice. The bucket is
// the absolute deadline hour, not the time a delayed worker happened to restart.
func (w *Worker) summarize(ctx context.Context) error {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	rows, err := tx.Query(ctx, `SELECT r.id,m.id,m.user_id,r.deadline FROM webhook_runs r
		JOIN payment_events e ON e.id=r.event_id JOIN payments p ON p.id=e.payment_id JOIN merchants m ON m.id=p.merchant_id
		WHERE r.status='failed' AND NOT r.failure_summarized ORDER BY r.deadline,r.id LIMIT 100 FOR UPDATE OF r SKIP LOCKED`)
	if err != nil {
		return err
	}
	type group struct {
		merchant, user string
		window         time.Time
		count          int64
	}
	groups := map[string]*group{}
	ids := []string{}
	for rows.Next() {
		var id, m, u string
		var deadline time.Time
		if err = rows.Scan(&id, &m, &u, &deadline); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
		window := deadline.UTC().Truncate(time.Hour)
		key := m + "/" + window.Format(time.RFC3339)
		if groups[key] == nil {
			groups[key] = &group{merchant: m, user: u, window: window}
		}
		groups[key].count++
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	keys := []string{}
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		g := groups[key]
		_, err = tx.Exec(ctx, `INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,created_at,object_type,object_id,failure_window,failure_count)
			VALUES($1,$2,'webhook_failed',$3,'Ringkasan webhook gagal',$4,$5,'merchant',$6,$7,$8)
			ON CONFLICT(user_id,source_id) DO UPDATE SET failure_count=user_notifications.failure_count+EXCLUDED.failure_count,
			body=(user_notifications.failure_count+EXCLUDED.failure_count)::text||' run webhook gagal setelah deadline retry. Periksa daftar kegagalan Merchant; replay tetap memakai event yang sama.'`,
			rand.Text(), g.user, "webhook_failure/"+key, fmt.Sprintf("%d run webhook gagal setelah deadline retry. Periksa daftar kegagalan Merchant; replay tetap memakai event yang sama.", g.count), w.now().UTC(), g.merchant, g.window, g.count)
		if err != nil {
			return err
		}
	}
	if len(ids) > 0 {
		if _, err = tx.Exec(ctx, `UPDATE webhook_runs SET failure_summarized=true WHERE id=ANY($1)`, ids); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
