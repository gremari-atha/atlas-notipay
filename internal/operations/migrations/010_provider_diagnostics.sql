-- One bounded sanitized snapshot per persistent connection, never request data.
-- Minimum payment evidence and consumed IDs live in separate immutable records.
ALTER TABLE provider_connections
    ADD COLUMN diagnostic jsonb CHECK (diagnostic IS NULL OR octet_length(diagnostic::text) <= 8192),
    ADD COLUMN diagnostic_recorded_at timestamptz,
    ADD COLUMN diagnostic_expires_at timestamptz;
CREATE INDEX provider_diagnostic_retention ON provider_connections(diagnostic_expires_at) WHERE diagnostic IS NOT NULL;

CREATE VIEW provider_connection_details AS
SELECT c.*,
    CASE WHEN diagnostic_expires_at > now() THEN diagnostic ELSE NULL END AS active_diagnostic,
    CASE WHEN diagnostic_recorded_at IS NULL THEN 'unavailable'
         WHEN diagnostic IS NULL OR diagnostic_expires_at <= now() THEN 'expired'
         ELSE 'available' END AS diagnostic_state
FROM provider_connections c;

-- Live owner-only connection projection, not added to immutable event snapshots
-- or the deliberately separate PublicPayment DTO. No encrypted fields selected.
CREATE OR REPLACE VIEW payment_details AS
SELECT p.id,p.user_id,p.created_at,p.status,p.status_version,
       p.snapshot || jsonb_build_object('provider_evidence',e.evidence,'connection',
           jsonb_build_object('id',c.id,'provider',c.provider,'status',c.status,'token','********',
               'last_checked_at',c.last_checked_at,'last_failure',c.last_failure,
               'diagnostic',c.active_diagnostic,'diagnostic_state',c.diagnostic_state,
               'diagnostic_recorded_at',c.diagnostic_recorded_at,'diagnostic_expires_at',c.diagnostic_expires_at)) AS snapshot
FROM payments p JOIN provider_connection_details c ON c.id=p.connection_id
LEFT JOIN provider_consumptions e ON e.payment_id=p.id;
