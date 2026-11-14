CREATE UNIQUE INDEX merchants_one_atlas ON merchants(owner_kind) WHERE owner_kind='atlas';

ALTER TABLE payment_intents DROP CONSTRAINT payment_intents_operation_check;
ALTER TABLE payment_intents ADD CHECK (operation IN ('create_payment','credit_purchase'));
ALTER TABLE payments ADD CHECK (kind <> 'credit_purchase' OR (amount BETWEEN 10000 AND 5000000 AND amount % 1000=0 AND (snapshot->>'fee')::bigint=0));
CREATE INDEX payments_purchase_history ON payments(user_id,created_at DESC,id DESC) WHERE kind='credit_purchase';

-- NULL user_id skips the old composite FK for platform records. Enforce the
-- owner kind explicitly, including updates, instead of trusting a UI selector.
CREATE FUNCTION enforce_merchant_connection_owner() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM provider_connections c WHERE c.id=NEW.connection_id AND c.owner_kind=NEW.owner_kind AND c.user_id IS NOT DISTINCT FROM NEW.user_id) THEN
        RAISE EXCEPTION 'Merchant connection owner mismatch';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER enforce_merchant_connection_owner BEFORE INSERT OR UPDATE ON merchants FOR EACH ROW EXECUTE FUNCTION enforce_merchant_connection_owner();

-- A buyer owns the purchase, not the shared platform connection. Its diagnostic
-- list can contain other buyers' records; only expose user-owned diagnostics.
CREATE OR REPLACE VIEW payment_details AS
SELECT p.id,p.user_id,p.created_at,p.status,p.status_version,
    p.snapshot || jsonb_build_object('provider_evidence',e.evidence,'connection',
        CASE WHEN c.owner_kind='user' AND c.user_id=p.user_id THEN
        jsonb_build_object('id',c.id,'provider',c.provider,'status',c.status,'token','********',
            'last_checked_at',c.last_checked_at,'last_failure',c.last_failure,
            'diagnostic',c.active_diagnostic,'diagnostic_state',c.diagnostic_state,
            'diagnostic_recorded_at',c.diagnostic_recorded_at,'diagnostic_expires_at',c.diagnostic_expires_at,
            'credential_incident',c.credential_incident) ELSE NULL END) AS snapshot
FROM payments p JOIN provider_connection_details c ON c.id=p.connection_id
LEFT JOIN provider_consumptions e ON e.payment_id=p.id;
