-- A narrow exception for the singleton Merchant Atlas; never a general ACL.
ALTER TABLE merchants ADD COLUMN connection_source text NOT NULL DEFAULT 'dedicated'
    CHECK (connection_source IN ('dedicated','internal_user'));
ALTER TABLE merchants ADD CHECK (owner_kind='atlas' OR connection_source='dedicated');
ALTER TABLE admin_audit ADD COLUMN details jsonb NOT NULL DEFAULT '{}';

-- A permanent privacy marker: historical feed diagnostics can contain other
-- buyers even after Atlas stops using the connection. No credentials are copied.
CREATE TABLE atlas_shared_connections (
    connection_id text PRIMARY KEY REFERENCES provider_connections(id),
    first_used_at timestamptz NOT NULL DEFAULT now()
);
CREATE FUNCTION preserve_shared_connection_privacy() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'Shared connection privacy history is immutable';
END $$;
CREATE TRIGGER preserve_shared_connection_privacy BEFORE UPDATE OR DELETE ON atlas_shared_connections
    FOR EACH ROW EXECUTE FUNCTION preserve_shared_connection_privacy();

CREATE OR REPLACE FUNCTION enforce_merchant_connection_owner() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM provider_connections c WHERE c.id=NEW.connection_id AND (
            (NEW.connection_source='dedicated' AND c.owner_kind=NEW.owner_kind AND c.user_id IS NOT DISTINCT FROM NEW.user_id)
            OR (NEW.owner_kind='atlas' AND NEW.user_id IS NULL AND NEW.connection_source='internal_user'
                AND c.owner_kind='user' AND c.user_id IS NOT NULL AND c.provider='gopay')
        )
    ) THEN
        RAISE EXCEPTION 'Merchant connection owner mismatch';
    END IF;
    IF NEW.connection_source='internal_user' THEN
        INSERT INTO atlas_shared_connections(connection_id) VALUES(NEW.connection_id) ON CONFLICT DO NOTHING;
    END IF;
    RETURN NEW;
END $$;

CREATE FUNCTION preserve_provider_connection_owner() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.id IS DISTINCT FROM OLD.id OR NEW.user_id IS DISTINCT FROM OLD.user_id
        OR NEW.owner_kind IS DISTINCT FROM OLD.owner_kind OR NEW.provider IS DISTINCT FROM OLD.provider THEN
        RAISE EXCEPTION 'Provider connection identity is immutable';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER zz_preserve_provider_connection_owner BEFORE UPDATE ON provider_connections
    FOR EACH ROW EXECUTE FUNCTION preserve_provider_connection_owner();

-- Keep the original view column order; never expose shared diagnostic record
-- bodies in any existing caller, including historical payment projections.
CREATE OR REPLACE VIEW provider_connection_details AS
SELECT c.id,c.user_id,c.owner_kind,c.provider,c.token_encrypted,c.credential_version,c.status,c.created_at,
    c.last_checked_at,c.last_failure,c.diagnostic,c.diagnostic_recorded_at,c.diagnostic_expires_at,
    CASE WHEN diagnostic_expires_at > now() THEN
        CASE WHEN EXISTS(SELECT 1 FROM atlas_shared_connections a WHERE a.connection_id=c.id)
             THEN jsonb_build_object('source',diagnostic->'source','http_status',diagnostic->'http_status',
                 'failure',diagnostic->'failure','codes',diagnostic->'codes','body',NULL)
             ELSE diagnostic END ELSE NULL END AS active_diagnostic,
    CASE WHEN diagnostic_recorded_at IS NULL THEN 'unavailable'
         WHEN diagnostic IS NULL OR diagnostic_expires_at <= now() THEN 'expired'
         ELSE 'available' END AS diagnostic_state,
    (SELECT jsonb_build_object('id',i.id,'opened_at',i.opened_at) FROM provider_credential_incidents i
     WHERE i.connection_id=c.id AND i.user_id=c.user_id AND i.recovered_at IS NULL) AS credential_incident
FROM provider_connections c;
