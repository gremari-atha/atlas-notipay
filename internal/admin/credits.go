package admin

import (
	"context"
	"net/url"

	"atlas-notipay/internal/credit"
)

type CreditPage struct {
	Items      []credit.Entry `json:"items"`
	NextCursor string         `json:"next_cursor"`
}

// UserCredits exposes the full ledger via bounded pages, including old entries
// outside the user detail's compatibility preview. Reads never change balance.
func (s *Service) UserCredits(ctx context.Context, opaque, userID string, filters url.Values) (CreditPage, error) {
	page := CreditPage{Items: []credit.Entry{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return page, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return page, err
	}
	if _, err = scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM users u JOIN credit_accounts c ON c.user_id=u.id WHERE u.id=$1`, userID)); err != nil {
		return page, err
	}
	kind := filters.Get("kind")
	switch kind {
	case "", "registration_bonus", "credit_purchase", "admin_grant", "service_fee", "credit_adjustment":
	default:
		return page, invalidField("kind", "Jenis posting Kredit tidak valid.")
	}
	cursor, err := decodeCursor(filters.Get("cursor"))
	if err != nil {
		return page, err
	}
	rows, err := tx.Query(ctx, `SELECT l.id,l.kind,l.source_id,l.delta,l.balance_after,l.created_at,coalesce(a.id,''),coalesce(a.source_reference,''),
		coalesce(a.payment_id,CASE WHEN l.kind IN ('service_fee','credit_purchase') THEN split_part(l.source_id,'/',2) ELSE '' END)
		FROM credit_ledger l LEFT JOIN credit_adjustments a ON a.ledger_id=l.id
		WHERE l.user_id=$1 AND ($2='' OR l.kind=$2) AND ($3 OR (l.created_at,l.id)<($4,$5))
		ORDER BY l.created_at DESC,l.id DESC LIMIT 51`, userID, kind, filters.Get("cursor") == "", cursor.At, cursor.ID)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		var item credit.Entry
		if err = rows.Scan(&item.ID, &item.Kind, &item.SourceID, &item.Delta, &item.BalanceAfter, &item.CreatedAt, &item.AdjustmentID, &item.SourceReference, &item.PaymentID); err != nil {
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
	if len(page.Items) > 50 {
		page.Items = page.Items[:50]
		last := page.Items[49]
		page.NextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	return page, tx.Commit(ctx)
}
