package payment

import (
	"atlas-notipay/internal/merchant"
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
	err := s.pool.QueryRow(ctx, `SELECT m.name,m.whatsapp FROM merchants m WHERE m.owner_kind='atlas' AND m.user_id IS NULL`).Scan(&a.MerchantName, &a.WhatsApp)
	if err == pgx.ErrNoRows {
		return a, nil
	}
	if err != nil {
		return a, err
	}
	a.Available, err = atlasPurchaseReady(ctx, s.pool)
	return a, err
}

type atlasReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func atlasPurchaseReady(ctx context.Context, db atlasReader) (bool, error) {
	var source, provider, status, authState, merchantID string
	var verified, onboarded, frozen, archived bool
	err := db.QueryRow(ctx, `SELECT m.connection_source,c.provider,c.status,c.auth_state,c.provider_merchant_id,COALESCE(u.email_verified_at IS NOT NULL,false),COALESCE(u.onboarding_completed_at IS NOT NULL,false),COALESCE(u.access_frozen,false),m.archived_at IS NOT NULL FROM merchants m JOIN provider_connections c ON c.id=m.connection_id LEFT JOIN users u ON u.id=c.user_id WHERE m.owner_kind='atlas'`).Scan(&source, &provider, &status, &authState, &merchantID, &verified, &onboarded, &frozen, &archived)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return !archived && merchant.AtlasSourceReady(source, provider, status, authState, merchantID, verified, onboarded, frozen), err
}
