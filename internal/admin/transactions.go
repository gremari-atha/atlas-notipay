package admin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"atlas-notipay/internal/credit"
	"github.com/jackc/pgx/v5"
)

// A self-contained keyset remains usable after retention removes its anchor.
type pageCursor struct {
	At time.Time `json:"at"`
	ID string    `json:"id"`
}

func decodeCursor(value string) (pageCursor, error) {
	var c pageCursor
	if value == "" {
		return c, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(value)
	if len(value) > 512 || err != nil || json.Unmarshal(b, &c) != nil || c.At.IsZero() || c.ID == "" || len(c.ID) > 256 || !plainText(c.ID, false) {
		return c, invalidField("cursor", "Cursor tidak valid.")
	}
	return c, nil
}

func encodeCursor(at time.Time, id string) string {
	b, _ := json.Marshal(pageCursor{at, id})
	return base64.RawURLEncoding.EncodeToString(b)
}

type TransactionPage struct {
	Items      []PurchaseInspection `json:"items"`
	NextCursor string               `json:"next_cursor"`
}

func (s *Service) SearchTransactions(ctx context.Context, opaque string, filters url.Values) (TransactionPage, error) {
	page := TransactionPage{Items: []PurchaseInspection{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return page, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return page, err
	}
	q, kind, status, user, connection := strings.TrimSpace(filters.Get("q")), filters.Get("kind"), filters.Get("status"), filters.Get("user_id"), filters.Get("connection_id")
	for _, v := range []string{q, user, connection} {
		if len(v) > 254 || !plainText(v, false) {
			return page, invalidField("q", "Filter pencarian tidak valid, maksimal 254 byte teks biasa.")
		}
	}
	if kind != "" && kind != "payment" && kind != "credit_purchase" {
		return page, invalidField("kind", "Jenis transaksi tidak valid.")
	}
	if status != "" && status != "pending" && status != "verifying" && status != "expired" && status != "success" && status != "active" {
		return page, invalidField("status", "Status transaksi tidak valid.")
	}
	c, err := decodeCursor(filters.Get("cursor"))
	if err != nil {
		return page, err
	}
	rows, err := tx.Query(ctx, inspectionQuery+`WHERE ($1='' OR p.id=$1 OR p.user_id=$1 OR strpos(u.email,lower($1))>0 OR p.snapshot->>'reference_id'=$1)
		AND ($2='' OR p.kind=$2) AND ($3='' OR p.status=$3 OR ($3='active' AND p.status IN ('pending','verifying')))
		AND ($4='' OR p.user_id=$4) AND ($5='' OR p.connection_id=$5)
		AND ($6 OR (p.created_at,p.id)<($7,$8)) ORDER BY p.created_at DESC,p.id DESC LIMIT 51`, q, kind, status, user, connection, filters.Get("cursor") == "", c.At, c.ID)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		p, e := scanInspection(rows)
		if e != nil {
			rows.Close()
			return page, e
		}
		page.Items = append(page.Items, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	if len(page.Items) > 50 {
		page.Items = page.Items[:50]
		last := page.Items[49].Payment
		page.NextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	return page, tx.Commit(ctx)
}

type InspectionEvent struct {
	ID            string    `json:"id"`
	StatusVersion int       `json:"status_version"`
	OccurredAt    time.Time `json:"occurred_at"`
	Body          string    `json:"body"`
}

type TransactionInspection struct {
	PurchaseInspection
	MerchantID string            `json:"merchant_id"`
	Events     []InspectionEvent `json:"events"`
	Postings   []credit.Entry    `json:"postings"`
	Adjustment *Adjustment       `json:"adjustment,omitempty"`
}

func (s *Service) InspectTransaction(ctx context.Context, opaque, id string) (TransactionInspection, error) {
	p := TransactionInspection{Events: []InspectionEvent{}, Postings: []credit.Entry{}}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return p, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return p, err
	}
	p.PurchaseInspection, err = scanInspection(tx.QueryRow(ctx, inspectionQuery+`WHERE p.id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return p, &Error{404, "not_found", "Transaksi tidak ditemukan."}
	}
	if err != nil {
		return p, err
	}
	if err = tx.QueryRow(ctx, `SELECT merchant_id FROM payments WHERE id=$1`, id).Scan(&p.MerchantID); err != nil {
		return p, err
	}
	var adjustment []byte
	err = tx.QueryRow(ctx, `SELECT result FROM credit_adjustments WHERE payment_id=$1`, id).Scan(&adjustment)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return p, err
	}
	if len(adjustment) > 0 {
		if err = json.Unmarshal(adjustment, &p.Adjustment); err != nil {
			return p, err
		}
	}
	// At most four immutable lifecycle events; delivery runs are independently paged.
	rows, err := tx.Query(ctx, `SELECT id,status_version,occurred_at,body FROM payment_events WHERE payment_id=$1 ORDER BY status_version`, id)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var e InspectionEvent
		if err = rows.Scan(&e.ID, &e.StatusVersion, &e.OccurredAt, &e.Body); err != nil {
			rows.Close()
			return p, err
		}
		p.Events = append(p.Events, e)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	rows, err = tx.Query(ctx, `SELECT l.id,l.kind,l.source_id,l.delta,l.balance_after,l.created_at,coalesce(a.id,''),coalesce(a.source_reference,''),$1::text
		FROM credit_ledger l LEFT JOIN credit_adjustments a ON a.ledger_id=l.id
		WHERE l.source_id IN ('service_fee/'||$1,'credit_purchase/'||$1) OR a.payment_id=$1 ORDER BY l.created_at,l.id`, id)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var e credit.Entry
		if err = rows.Scan(&e.ID, &e.Kind, &e.SourceID, &e.Delta, &e.BalanceAfter, &e.CreatedAt, &e.AdjustmentID, &e.SourceReference, &e.PaymentID); err != nil {
			rows.Close()
			return p, err
		}
		p.Postings = append(p.Postings, e)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	return p, tx.Commit(ctx)
}
