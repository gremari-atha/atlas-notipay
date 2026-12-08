ALTER TABLE provider_connections DROP CONSTRAINT provider_connections_provider_check;
ALTER TABLE provider_connections ADD CONSTRAINT provider_connections_provider_check CHECK(provider IN ('shopeepay','gopay'));
ALTER TABLE provider_connections
    ADD COLUMN auth_state text NOT NULL DEFAULT 'legacy' CHECK(auth_state IN ('legacy','ready','refreshing','reauth_required','temporary_failure')),
    ADD COLUMN provider_account_id text NOT NULL DEFAULT '',
    ADD COLUMN provider_merchant_id text NOT NULL DEFAULT '',
    ADD COLUMN provider_store_id text NOT NULL DEFAULT '',
	ADD COLUMN refresh_generation bigint NOT NULL DEFAULT 0,
	ADD COLUMN refresh_pending_validation boolean NOT NULL DEFAULT false,
    ADD COLUMN refresh_lease_until timestamptz;

CREATE TABLE provider_auth_attempts (
    id text PRIMARY KEY,
    actor text NOT NULL,
    start_key text NOT NULL,
    provider text NOT NULL CHECK(provider IN ('shopeepay','gopay')),
    connection_id text REFERENCES provider_connections(id),
	connection_version integer,
    state text NOT NULL,
    failure text NOT NULL DEFAULT '',
    encrypted bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    lease_until timestamptz,
    generation bigint NOT NULL DEFAULT 1,
    attempts integer NOT NULL DEFAULT 0,
    same_account_confirmed boolean NOT NULL DEFAULT false,
    UNIQUE(actor,start_key)
);
CREATE INDEX provider_auth_actor_time ON provider_auth_attempts(actor,created_at DESC);
