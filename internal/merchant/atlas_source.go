package merchant

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// LockAtlasSource orders configuration/freeze ahead of payment creation without
// locking a second user's row after the buyer. Ordinary creations share the gate;
// only source saves and restrictions take the exclusive side. No provider I/O.
func LockAtlasSource(ctx context.Context, tx pgx.Tx, exclusive bool) error {
	query := `SELECT pg_advisory_xact_lock_shared(193701,20)`
	if exclusive {
		query = `SELECT pg_advisory_xact_lock(193701,20)`
	}
	_, err := tx.Exec(ctx, query)
	return err
}

// AtlasSourceReady is the common internal-source policy for selection, public
// purchase availability and creation. Payment blocks are deliberately excluded.
func AtlasSourceReady(source, provider, status, authState, merchantID string, verified, onboarded, frozen bool) bool {
	if provider != "gopay" || status == "credentials_rejected" {
		return false
	}
	if source == "dedicated" {
		return true // Preserve the existing dedicated configuration contract.
	}
	return source == "internal_user" && verified && onboarded && !frozen &&
		(authState == "ready" || authState == "refreshing") && merchantID != ""
}

type AtlasConnectionCandidate struct {
	ID               string   `json:"id"`
	Provider         string   `json:"provider"`
	OwnerID          string   `json:"owner_id"`
	OwnerEmail       string   `json:"owner_email"`
	Status           string   `json:"status"`
	AuthState        string   `json:"auth_state"`
	SourceMerchantID string   `json:"source_merchant_id"`
	SourceStoreID    string   `json:"source_store_id"`
	Eligible         bool     `json:"eligible"`
	UnreadyReason    string   `json:"unready_reason"`
	MerchantCodes    []string `json:"merchant_codes"`
}

type AtlasCandidatePage struct {
	Items      []AtlasConnectionCandidate `json:"items"`
	NextCursor string                     `json:"next_cursor"`
}

// AtlasCandidates must only be reached after Admin authorization. Select no
// encrypted fields or feed diagnostics, and bound both connections and usage.
func (s *Service) AtlasCandidates(ctx context.Context, userID, after string) (AtlasCandidatePage, error) {
	page := AtlasCandidatePage{Items: []AtlasConnectionCandidate{}}
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)`, userID).Scan(&exists); err != nil {
		return page, err
	}
	if !exists {
		return page, NotFound()
	}
	rows, err := s.pool.Query(ctx, `SELECT c.id,c.provider,c.user_id,u.email,c.status,c.auth_state,c.provider_merchant_id,c.provider_store_id,
		u.email_verified_at IS NOT NULL,u.onboarding_completed_at IS NOT NULL,u.access_frozen,
		ARRAY(SELECT m.code FROM merchants m WHERE m.connection_id=c.id AND m.user_id=u.id ORDER BY m.code LIMIT 10)
		FROM provider_connections c JOIN users u ON u.id=c.user_id
		WHERE c.owner_kind='user' AND c.user_id=$1 AND c.provider='gopay' AND ($2='' OR c.id>$2) ORDER BY c.id LIMIT 51`, userID, after)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var c AtlasConnectionCandidate
		var verified, onboarded, frozen bool
		if err = rows.Scan(&c.ID, &c.Provider, &c.OwnerID, &c.OwnerEmail, &c.Status, &c.AuthState, &c.SourceMerchantID, &c.SourceStoreID, &verified, &onboarded, &frozen, &c.MerchantCodes); err != nil {
			return page, err
		}
		c.Eligible = AtlasSourceReady("internal_user", c.Provider, c.Status, c.AuthState, c.SourceMerchantID, verified, onboarded, frozen)
		c.Eligible = c.Eligible && c.AuthState == "ready"
		if !c.Eligible {
			c.UnreadyReason = "Akun harus terverifikasi, selesai penyiapan, tidak dibekukan, dan sesi GoPay siap dengan scope Merchant."
		}
		page.Items = append(page.Items, c)
	}
	if err = rows.Err(); err != nil {
		return page, err
	}
	if len(page.Items) > 50 {
		page.Items = page.Items[:50]
		page.NextCursor = page.Items[49].ID
	}
	return page, nil
}

// Dedicated candidates are also Admin-only and let operators return to an
// existing Atlas session rather than creating another provider login.
func (s *Service) AtlasDedicatedCandidates(ctx context.Context, after string) (AtlasCandidatePage, error) {
	page := AtlasCandidatePage{Items: []AtlasConnectionCandidate{}}
	rows, err := s.pool.Query(ctx, `SELECT id,provider,status,auth_state,provider_merchant_id,provider_store_id FROM provider_connections WHERE owner_kind='atlas' AND provider='gopay' AND ($1='' OR id>$1) ORDER BY id LIMIT 51`, after)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var c AtlasConnectionCandidate
		if err = rows.Scan(&c.ID, &c.Provider, &c.Status, &c.AuthState, &c.SourceMerchantID, &c.SourceStoreID); err != nil {
			return page, err
		}
		c.Eligible = true
		c.MerchantCodes = []string{}
		page.Items = append(page.Items, c)
	}
	if err = rows.Err(); err != nil {
		return page, err
	}
	if len(page.Items) > 50 {
		page.Items = page.Items[:50]
		page.NextCursor = page.Items[49].ID
	}
	return page, nil
}
