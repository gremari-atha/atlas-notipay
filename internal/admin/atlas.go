package admin

import (
	"atlas-notipay/internal/merchant"
	"context"
	"github.com/jackc/pgx/v5"
)

// ProviderSessionGuard fences slow HTTP authentication against Admin logout,
// expiry or TOTP generation changes before any platform credential is stored.
func (s *Service) ProviderSessionGuard(opaque string) merchant.AuthGuard {
	return func(ctx context.Context, tx pgx.Tx) error { return s.authorize(ctx, tx, opaque) }
}

func (s *Service) ReadAtlas(ctx context.Context, opaque string, merchants *merchant.Service) (*merchant.Merchant, error) {
	if _, err := s.ReadDashboard(ctx, opaque); err != nil {
		return nil, err
	}
	return merchants.ReadAtlas(ctx)
}

func (s *Service) SaveAtlas(ctx context.Context, opaque string, merchants *merchant.Service, input merchant.AtlasInput) (*merchant.Merchant, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return nil, err
	}
	if err = merchants.SaveAtlas(ctx, tx, input, s.now().UTC()); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return merchants.ReadAtlas(ctx)
}
