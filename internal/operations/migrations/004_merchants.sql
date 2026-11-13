CREATE TABLE provider_connections (
    id text PRIMARY KEY,
    user_id text REFERENCES users(id),
    owner_kind text NOT NULL DEFAULT 'user' CHECK (owner_kind IN ('user', 'atlas')),
    provider text NOT NULL CHECK (provider = 'shopeepay'),
    token_encrypted bytea NOT NULL CHECK (octet_length(token_encrypted) > 29),
    credential_version integer NOT NULL DEFAULT 1 CHECK (credential_version > 0),
    status text NOT NULL DEFAULT 'untested' CHECK (status IN ('untested', 'healthy', 'temporary_failure', 'credentials_rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, user_id),
    CHECK ((owner_kind = 'user' AND user_id IS NOT NULL) OR (owner_kind = 'atlas' AND user_id IS NULL))
);
CREATE INDEX provider_connections_owner ON provider_connections(user_id);

CREATE TABLE merchants (
    id text PRIMARY KEY,
    user_id text REFERENCES users(id),
    owner_kind text NOT NULL DEFAULT 'user' CHECK (owner_kind IN ('user', 'atlas')),
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 100),
    code text NOT NULL CHECK (code ~ '^[A-Za-z0-9_-]{1,64}$'),
    qris_payload text NOT NULL,
    connection_id text NOT NULL REFERENCES provider_connections(id),
    outlet_filter text NOT NULL DEFAULT '',
    unique_code_min bigint NOT NULL DEFAULT 0 CHECK (unique_code_min >= 0),
    unique_code_max bigint NOT NULL DEFAULT 999 CHECK (unique_code_max >= unique_code_min),
    whatsapp text NOT NULL,
    webhook_url text NOT NULL DEFAULT '',
    webhook_secret_encrypted bytea NOT NULL CHECK (octet_length(webhook_secret_encrypted) > 29),
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (user_id, code),
    FOREIGN KEY (connection_id, user_id) REFERENCES provider_connections(id, user_id),
    CHECK ((owner_kind = 'user' AND user_id IS NOT NULL) OR (owner_kind = 'atlas' AND user_id IS NULL))
);
CREATE INDEX merchants_connection ON merchants(connection_id);

CREATE FUNCTION preserve_merchant_identity() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.code IS DISTINCT FROM OLD.code OR NEW.user_id IS DISTINCT FROM OLD.user_id OR NEW.owner_kind IS DISTINCT FROM OLD.owner_kind THEN
        RAISE EXCEPTION 'Merchant identity is immutable';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER preserve_merchant_identity BEFORE UPDATE ON merchants
    FOR EACH ROW EXECUTE FUNCTION preserve_merchant_identity();
