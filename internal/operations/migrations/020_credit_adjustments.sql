CREATE TABLE credit_adjustments (
    id text PRIMARY KEY,
    operation_key text NOT NULL UNIQUE CHECK (length(operation_key) BETWEEN 1 AND 128),
    intent jsonb NOT NULL,
    user_id text NOT NULL REFERENCES users(id),
    actor text NOT NULL CHECK (actor='admin'),
    delta bigint NOT NULL CHECK (delta<>0),
    reason text NOT NULL CHECK (btrim(reason)<>''),
    source_reference text NOT NULL CHECK (btrim(source_reference)<>''),
    payment_id text UNIQUE REFERENCES payments(id),
    ledger_id text NOT NULL UNIQUE REFERENCES credit_ledger(id),
    balance_after bigint NOT NULL,
    result jsonb NOT NULL,
    created_at timestamptz NOT NULL
);
CREATE INDEX credit_adjustments_owner ON credit_adjustments(user_id,created_at DESC,id DESC);
CREATE TRIGGER immutable_credit_adjustment BEFORE UPDATE OR DELETE ON credit_adjustments FOR EACH ROW EXECUTE FUNCTION immutable_payment_event();

ALTER TABLE credit_adjustments ADD UNIQUE(id,payment_id);
ALTER TABLE provider_consumptions ADD COLUMN adjustment_id text;
ALTER TABLE provider_consumptions ADD FOREIGN KEY(adjustment_id,payment_id) REFERENCES credit_adjustments(id,payment_id) DEFERRABLE INITIALLY DEFERRED;

-- Manual review is not normalized provider evidence or a success transition.
-- Both paths still consume the same permanent (provider, connection, ID) key.
CREATE OR REPLACE VIEW payment_details AS
SELECT p.id,p.user_id,p.created_at,p.status,p.status_version,
    p.snapshot || jsonb_build_object('provider_evidence',e.evidence,'connection',
        CASE WHEN c.owner_kind='user' AND c.user_id=p.user_id THEN
        jsonb_build_object('id',c.id,'provider',c.provider,'status',c.status,'token','********',
            'last_checked_at',c.last_checked_at,'last_failure',c.last_failure,
            'diagnostic',c.active_diagnostic,'diagnostic_state',c.diagnostic_state,
            'diagnostic_recorded_at',c.diagnostic_recorded_at,'diagnostic_expires_at',c.diagnostic_expires_at,
            'credential_incident',c.credential_incident) ELSE NULL END,
        'credit_adjustment',CASE WHEN a.id IS NOT NULL THEN jsonb_build_object('id',a.id,'delta',a.delta,'ledger_id',a.ledger_id,'created_at',a.created_at) ELSE NULL END) AS snapshot
FROM payments p JOIN provider_connection_details c ON c.id=p.connection_id
LEFT JOIN provider_consumptions e ON e.payment_id=p.id AND e.adjustment_id IS NULL
LEFT JOIN credit_adjustments a ON a.payment_id=p.id;
