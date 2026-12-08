package dispatch

import (
	"atlas-notipay/internal/provider"
	"context"
)

type Adapters map[string]provider.Adapter

func (a Adapters) Fetch(ctx context.Context, r provider.Request) (provider.Page, provider.Failure) {
	adapter, ok := a[r.Provider]
	if !ok || adapter == nil {
		return provider.Page{}, provider.Unclassified
	}
	return adapter.Fetch(ctx, r)
}
