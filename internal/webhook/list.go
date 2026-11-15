package webhook

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var InvalidFilter = errors.New("invalid webhook filter")

type RunInspection struct {
	Run
	EventID    string `json:"event_id"`
	PaymentID  string `json:"payment_id"`
	MerchantID string `json:"merchant_id"`
	UserID     string `json:"user_id"`
}
type RunPage struct {
	Items      []RunInspection `json:"items"`
	NextCursor string          `json:"next_cursor"`
}
type RunFilter struct {
	EventID, PaymentID, MerchantID, UserID, Status, Cursor string
	Window                                                 *time.Time
}
type runCursor struct {
	At time.Time `json:"at"`
	ID string    `json:"id"`
}

// ListRuns requires caller authorization; UserID scopes the owner-facing list.
// Both support inspection and the failure inbox link use this exact projection.
func ListRuns(ctx context.Context, tx pgx.Tx, f RunFilter, now time.Time) (RunPage, error) {
	p := RunPage{Items: []RunInspection{}}
	anchor := runCursor{}
	if f.Status != "" && f.Status != "failed" && f.Status != "pending" && f.Status != "delivered" {
		return p, InvalidFilter
	}
	for _, v := range []string{f.EventID, f.PaymentID, f.MerchantID, f.UserID} {
		if len(v) > 128 {
			return p, InvalidFilter
		}
	}
	if f.Cursor != "" {
		b, e := base64.RawURLEncoding.DecodeString(f.Cursor)
		if len(f.Cursor) > 512 || e != nil || json.Unmarshal(b, &anchor) != nil || anchor.ID == "" || len(anchor.ID) > 128 || anchor.At.IsZero() {
			return p, InvalidFilter
		}
	}
	rows, err := tx.Query(ctx, `SELECT r.id,r.created_at,r.deadline,r.next_attempt_at,r.attempts,r.status,r.kind,r.status='pending' AND r.deadline>$1,r.pruned_attempts,
		e.id,p.id,m.id,p.user_id,
		coalesce((SELECT jsonb_agg(jsonb_build_object('number',a.number,'started_at',a.started_at,'finished_at',a.finished_at,'destination',a.destination,
		'configuration_version',a.configuration_version,'http_status',a.http_status,'outcome',a.outcome) ORDER BY a.number) FROM webhook_attempts a WHERE a.run_id=r.id),'[]')
		FROM webhook_runs r JOIN payment_events e ON e.id=r.event_id JOIN payments p ON p.id=e.payment_id JOIN merchants m ON m.id=p.merchant_id
		WHERE ($2='' OR e.id=$2) AND ($3='' OR p.id=$3) AND ($4='' OR m.id=$4) AND ($5='' OR p.user_id=$5)
		AND ($6='' OR r.status=$6) AND ($7::timestamptz IS NULL OR (r.deadline >= $7 AND r.deadline < $7+interval '1 hour'))
		AND ($8 OR (r.created_at,r.id)<($9,$10)) ORDER BY r.created_at DESC,r.id DESC LIMIT 21`, now, f.EventID, f.PaymentID, f.MerchantID, f.UserID, f.Status, f.Window, f.Cursor == "", anchor.At, anchor.ID)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var item RunInspection
		var history []byte
		if err = rows.Scan(&item.ID, &item.CreatedAt, &item.Deadline, &item.NextAttemptAt, &item.Attempts, &item.Status, &item.Kind, &item.Active, &item.PrunedAttempts, &item.EventID, &item.PaymentID, &item.MerchantID, &item.UserID, &history); err != nil {
			return p, err
		}
		if err = json.Unmarshal(history, &item.History); err != nil {
			return p, err
		}
		p.Items = append(p.Items, item)
	}
	if err = rows.Err(); err != nil {
		return p, err
	}
	if len(p.Items) > 20 {
		p.Items = p.Items[:20]
		last := p.Items[19]
		b, _ := json.Marshal(runCursor{last.CreatedAt, last.ID})
		p.NextCursor = base64.RawURLEncoding.EncodeToString(b)
	}
	return p, nil
}
