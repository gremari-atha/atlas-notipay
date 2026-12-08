-- Durable confirmation time is the success event, including pre-change events.
-- One projection keeps GET, list and identical creation retries consistent.
CREATE OR REPLACE VIEW payment_details AS
SELECT p.id,p.user_id,p.created_at,p.status,p.status_version,
    p.snapshot || jsonb_build_object('provider_evidence',e.evidence,'connection',
        CASE WHEN c.owner_kind='user' AND c.user_id=p.user_id THEN
        jsonb_build_object('id',c.id,'provider',c.provider,'status',c.status,'token','********',
            'last_checked_at',c.last_checked_at,'last_failure',c.last_failure,
            'diagnostic',c.active_diagnostic,'diagnostic_state',c.diagnostic_state,
            'diagnostic_recorded_at',c.diagnostic_recorded_at,'diagnostic_expires_at',c.diagnostic_expires_at,
            'credential_incident',c.credential_incident,'auth_state',ca.auth_state,
            'source_merchant_id',ca.provider_merchant_id,'source_store_id',ca.provider_store_id) ELSE NULL END,
        'credit_adjustment',CASE WHEN a.id IS NOT NULL THEN jsonb_build_object('id',a.id,'delta',a.delta,'ledger_id',a.ledger_id,'created_at',a.created_at) ELSE NULL END,
        'settled_at',(SELECT pe.occurred_at FROM payment_events pe WHERE pe.payment_id=p.id
            AND pe.body::jsonb->>'type'='payment.success' ORDER BY pe.status_version DESC LIMIT 1)) AS snapshot
FROM payments p JOIN provider_connection_details c ON c.id=p.connection_id
JOIN provider_connections ca ON ca.id=p.connection_id
LEFT JOIN provider_consumptions e ON e.payment_id=p.id AND e.adjustment_id IS NULL
LEFT JOIN credit_adjustments a ON a.payment_id=p.id;
