package merchant

import (
	"context"

	"atlas-notipay/internal/identity"
)

// Public projections select no encrypted fields. Ownership is part of every
// query, including the connection join; a caller never supplies an owner ID.
func (s *Service) ReadMerchants(ctx context.Context, userID, id, after string) ([]Merchant, error) {
	items := []Merchant{}
	rows, err := s.pool.Query(ctx, `SELECT m.id,m.name,m.code,m.qris_payload,m.outlet_filter,m.unique_code_min,m.unique_code_max,m.whatsapp,m.webhook_url,m.archived_at IS NOT NULL,c.id,c.provider,c.status,c.last_checked_at,c.last_failure,c.active_diagnostic,c.diagnostic_state,c.diagnostic_recorded_at,c.diagnostic_expires_at,c.credential_incident,EXISTS(SELECT 1 FROM payments p WHERE p.merchant_id=m.id AND p.status IN ('pending','verifying')),a.auth_state,a.provider_merchant_id,a.provider_store_id FROM merchants m JOIN provider_connection_details c ON c.id=m.connection_id AND c.user_id=m.user_id JOIN provider_connections a ON a.id=c.id WHERE m.user_id=$1 AND ($2='' OR m.id=$2) AND ($3='' OR (m.created_at,m.id)>(SELECT anchor.created_at,anchor.id FROM merchants anchor WHERE anchor.id=$3 AND anchor.user_id=$1)) ORDER BY m.created_at,m.id LIMIT 100`, userID, id, after)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		m := Merchant{WebhookSecret: "********", Connection: Connection{Token: "********"}}
		if err := rows.Scan(&m.ID, &m.Name, &m.Code, &m.QRISPayload, &m.OutletFilter, &m.UniqueCodeMin, &m.UniqueCodeMax, &m.WhatsApp, &m.WebhookURL, &m.Archived, &m.Connection.ID, &m.Connection.Provider, &m.Connection.Status, &m.Connection.LastCheckedAt, &m.Connection.LastFailure, &m.Connection.Diagnostic, &m.Connection.DiagnosticState, &m.Connection.DiagnosticRecordedAt, &m.Connection.DiagnosticExpiresAt, &m.Connection.CredentialIncident, &m.HasActivePayments, &m.Connection.AuthState, &m.Connection.SourceMerchantID, &m.Connection.SourceStoreID); err != nil {
			return items, err
		}
		m.ConfigurationReady = true
		if m.Archived {
			m.ConfigurationReady = false
			m.UnreadyReason = "archived"
		} else if m.Connection.Status == "credentials_rejected" {
			m.ConfigurationReady = false
			m.UnreadyReason = "credentials_rejected"
		} else if m.Connection.Provider != "gopay" {
			m.ConfigurationReady = false
			m.UnreadyReason = "unsupported_provider"
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (s *Service) ReadConnections(ctx context.Context, userID, id, after string) ([]Connection, error) {
	items := []Connection{}
	rows, err := s.pool.Query(ctx, `SELECT c.id,c.provider,c.status,c.last_checked_at,c.last_failure,c.active_diagnostic,c.diagnostic_state,c.diagnostic_recorded_at,c.diagnostic_expires_at,c.credential_incident,ARRAY(SELECT m.code FROM merchants m WHERE m.connection_id=c.id AND m.user_id=c.user_id ORDER BY m.code),a.auth_state,a.provider_merchant_id,a.provider_store_id,EXISTS(SELECT 1 FROM merchants m WHERE m.owner_kind='atlas' AND m.connection_source='internal_user' AND m.connection_id=c.id) FROM provider_connection_details c JOIN provider_connections a ON a.id=c.id WHERE c.user_id=$1 AND ($2='' OR c.id=$2) AND ($3='' OR (c.created_at,c.id)>(SELECT anchor.created_at,anchor.id FROM provider_connections anchor WHERE anchor.id=$3 AND anchor.user_id=$1)) ORDER BY c.created_at,c.id LIMIT 100`, userID, id, after)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		c := Connection{Token: "********"}
		if err := rows.Scan(&c.ID, &c.Provider, &c.Status, &c.LastCheckedAt, &c.LastFailure, &c.Diagnostic, &c.DiagnosticState, &c.DiagnosticRecordedAt, &c.DiagnosticExpiresAt, &c.CredentialIncident, &c.MerchantCodes, &c.AuthState, &c.SourceMerchantID, &c.SourceStoreID, &c.UsedByAtlas); err != nil {
			return items, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func NotFound() error {
	return &identity.Error{Status: 404, Code: "not_found", Message: "Konfigurasi tidak ditemukan."}
}
