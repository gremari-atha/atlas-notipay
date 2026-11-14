package payment

import (
	"context"
	"github.com/jackc/pgx/v5"
)

func purchaseUnavailable() error {
	return failure(409, "credit_purchase_unavailable", "Pembelian Kredit belum tersedia. Merchant Atlas belum siap; hubungi Atlas.")
}

type PurchaseAvailability struct {
	Available    bool   `json:"available"`
	MerchantName string `json:"merchant_name"`
	WhatsApp     string `json:"whatsapp"`
}

// The user sees only checkout readiness/contact, never platform credentials or
// an option to select this Merchant for receiving their own payments.
func (s *Service) PurchaseAvailability(ctx context.Context) (PurchaseAvailability, error) {
	var a PurchaseAvailability
	err := s.pool.QueryRow(ctx, `SELECT m.name,m.whatsapp,m.archived_at IS NULL AND c.status<>'credentials_rejected' FROM merchants m JOIN provider_connections c ON c.id=m.connection_id AND c.owner_kind='atlas' AND c.user_id IS NULL WHERE m.owner_kind='atlas' AND m.user_id IS NULL`).Scan(&a.MerchantName, &a.WhatsApp, &a.Available)
	if err == pgx.ErrNoRows {
		return a, nil
	}
	return a, err
}
