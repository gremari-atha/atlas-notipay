// Package notification owns the user's persistent inbox. Producers join their
// domain transaction; reading the inbox never schedules provider work.
package notification

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var InvalidCursor = errors.New("invalid notification cursor")

type Item struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	Link        string     `json:"link"`
	CreatedAt   time.Time  `json:"created_at"`
	ReadAt      *time.Time `json:"read_at"`
	ObjectState string     `json:"object_state"`
}

type Page struct {
	Items       []Item `json:"items"`
	UnreadCount int64  `json:"unread_count"`
	NextCursor  string `json:"next_cursor"`
	PrunedCount int64  `json:"pruned_count"`
}

type cursor struct {
	At time.Time `json:"at"`
	ID string    `json:"id"`
}

func List(ctx context.Context, pool *pgxpool.Pool, userID, after string, unread bool) (Page, error) {
	page := Page{Items: []Item{}}
	anchor := cursor{}
	if after != "" {
		if len(after) > 512 {
			return page, InvalidCursor
		}
		body, err := base64.RawURLEncoding.DecodeString(after)
		if err != nil || json.Unmarshal(body, &anchor) != nil || anchor.At.IsZero() || anchor.ID == "" || len(anchor.ID) > 128 {
			return page, InvalidCursor
		}
	}
	// One snapshot keeps the badge and list consistent even while worker inserts
	// or another tab marks items read. Cursors do not depend on retained rows.
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return page, err
	}
	defer tx.Rollback(context.Background())
	if err = tx.QueryRow(ctx, `SELECT notifications_pruned FROM users WHERE id=$1`, userID).Scan(&page.PrunedCount); err != nil {
		return page, err
	}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM user_notifications WHERE user_id=$1 AND read_at IS NULL`, userID).Scan(&page.UnreadCount); err != nil {
		return page, err
	}
	rows, err := tx.Query(ctx, `SELECT n.id,n.kind,n.title,n.body,
		CASE WHEN p.id IS NOT NULL THEN '/transaksi/'||p.id
		     WHEN c.id IS NOT NULL THEN '/koneksi#connection-'||c.id
		     WHEN m.id IS NOT NULL AND n.kind='webhook_failed' THEN '/webhook-gagal?merchant_id='||m.id||'&window='||to_char(n.failure_window AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"')
		     WHEN m.id IS NOT NULL THEN '/merchant#merchant-'||m.id
		     WHEN n.object_type='account' AND n.object_id='credit_history' THEN '/dashboard#kredit'
		     WHEN n.object_type='account' AND n.object_id='restrictions' THEN '/dashboard' ELSE '' END,
		n.created_at,n.read_at,
		CASE WHEN m.archived_at IS NOT NULL THEN 'archived'
		     WHEN p.id IS NOT NULL OR c.id IS NOT NULL OR m.id IS NOT NULL OR (n.object_type='account' AND n.object_id IN ('credit_history','restrictions')) THEN 'available'
		     ELSE 'unavailable' END
		FROM (SELECT * FROM user_notifications WHERE user_id=$1 AND (NOT $2 OR read_at IS NULL)
		      AND ($3='' OR (created_at,id)<($4,$5)) ORDER BY created_at DESC,id DESC LIMIT 21) n
		LEFT JOIN payments p ON n.object_type='payment' AND p.id=n.object_id AND p.user_id=n.user_id
		LEFT JOIN provider_connections c ON n.object_type='connection' AND c.id=n.object_id AND c.user_id=n.user_id
		LEFT JOIN merchants m ON n.object_type='merchant' AND m.id=n.object_id AND m.user_id=n.user_id
		ORDER BY n.created_at DESC,n.id DESC`, userID, unread, after, anchor.At, anchor.ID)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		var item Item
		if err = rows.Scan(&item.ID, &item.Kind, &item.Title, &item.Body, &item.Link, &item.CreatedAt, &item.ReadAt, &item.ObjectState); err != nil {
			rows.Close()
			return page, err
		}
		page.Items = append(page.Items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	if len(page.Items) > 20 {
		page.Items = page.Items[:20]
		last := page.Items[19]
		body, _ := json.Marshal(cursor{At: last.CreatedAt, ID: last.ID})
		page.NextCursor = base64.RawURLEncoding.EncodeToString(body)
	}
	return page, tx.Commit(ctx)
}

func Count(ctx context.Context, pool *pgxpool.Pool, userID string) (int64, error) {
	var count int64
	err := pool.QueryRow(ctx, `SELECT count(*) FROM user_notifications WHERE user_id=$1 AND read_at IS NULL`, userID).Scan(&count)
	return count, err
}

func MarkRead(ctx context.Context, pool *pgxpool.Pool, userID, id string) error {
	result, err := pool.Exec(ctx, `UPDATE user_notifications SET read_at=COALESCE(read_at,$3) WHERE user_id=$1 AND id=$2`, userID, id, time.Now().UTC())
	if err == nil && result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func MarkAllRead(ctx context.Context, pool *pgxpool.Pool, userID string) error {
	_, err := pool.Exec(ctx, `UPDATE user_notifications SET read_at=$2 WHERE user_id=$1 AND read_at IS NULL`, userID, time.Now().UTC())
	return err
}
