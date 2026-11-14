package admin

import (
	"atlas-notipay/internal/payment"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

// PurchaseInspection keeps platform credentials and other buyers' diagnostics
// outside the Admin support projection. Source identity is historical, not live.
type PurchaseInspection struct {
	Payment      payment.Payment `json:"payment"`
	UserID       string          `json:"user_id"`
	Email        string          `json:"email"`
	Provider     string          `json:"provider"`
	ConnectionID string          `json:"connection_id"`
}

type PurchasePage struct {
	Items      []PurchaseInspection `json:"items"`
	NextCursor string               `json:"next_cursor"`
}

const inspectionQuery = `SELECT d.snapshot,p.status,p.status_version,p.user_id,u.email,c.provider,p.connection_id FROM payments p JOIN payment_details d ON d.id=p.id JOIN users u ON u.id=p.user_id JOIN provider_connections c ON c.id=p.connection_id `

func scanInspection(row pgx.Row) (PurchaseInspection, error) {
	var p PurchaseInspection
	var body []byte
	var status string
	var version int
	err := row.Scan(&body, &status, &version, &p.UserID, &p.Email, &p.Provider, &p.ConnectionID)
	if err != nil {
		return p, err
	}
	err = json.Unmarshal(body, &p.Payment)
	p.Payment.Status, p.Payment.StatusVersion = status, version
	return p, err
}

func (s *Service) ReadPurchase(ctx context.Context, opaque, id string) (PurchaseInspection, error) {
	var p PurchaseInspection
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return p, err
	}
	p, err = scanInspection(tx.QueryRow(ctx, inspectionQuery+`WHERE p.id=$1 AND p.kind='credit_purchase'`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return p, &Error{404, "not_found", "Pembelian Kredit tidak ditemukan."}
	}
	if err != nil {
		return p, err
	}
	return p, tx.Commit(ctx)
}

func (s *Service) SearchPurchases(ctx context.Context, opaque, query, status, cursor string) (PurchasePage, error) {
	page := PurchasePage{Items: []PurchaseInspection{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return page, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return page, err
	}
	query = strings.TrimSpace(query)
	if len(query) > 254 || !plainText(query, false) || len(cursor) > 128 || !plainText(cursor, false) {
		return page, invalidField("q", "Cari email atau ID pembelian dengan teks biasa, maksimal 254 byte.")
	}
	if status != "" && status != "expired" && status != "pending" && status != "verifying" && status != "success" {
		return page, invalidField("status", "Status pembelian tidak valid.")
	}
	rows, err := tx.Query(ctx, inspectionQuery+`WHERE p.kind='credit_purchase' AND ($1='' OR strpos(u.email,lower($1))>0 OR p.id=$1 OR p.user_id=$1) AND ($2='' OR p.status=$2) AND ($3='' OR (p.created_at,p.id)<(SELECT created_at,id FROM payments WHERE id=$3 AND kind='credit_purchase')) ORDER BY p.created_at DESC,p.id DESC LIMIT 51`, query, status, cursor)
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
		page.NextCursor = page.Items[49].Payment.ID
	}
	return page, tx.Commit(ctx)
}
