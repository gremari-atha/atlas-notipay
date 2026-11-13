CREATE TABLE admin_auth (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    totp_encrypted bytea,
    generation bigint NOT NULL DEFAULT 0 CHECK (generation >= 0),
    last_counter bigint NOT NULL DEFAULT -1,
    failed_attempts integer NOT NULL DEFAULT 0 CHECK (failed_attempts >= 0),
    blocked_until timestamptz,
    updated_at timestamptz
);
INSERT INTO admin_auth(singleton) VALUES(true);

CREATE TABLE admin_sessions (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    login_token_hash bytea NOT NULL CHECK (octet_length(login_token_hash) = 32),
    generation bigint NOT NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    CHECK (expires_at > created_at AND expires_at <= created_at + interval '1 hour')
);

CREATE TABLE admin_audit (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor text NOT NULL CHECK (actor <> ''),
    action text NOT NULL CHECK (action <> ''),
    occurred_at timestamptz NOT NULL,
    target text NOT NULL CHECK (target <> ''),
    reason text NOT NULL DEFAULT '',
    result text NOT NULL CHECK (result IN ('success', 'failure'))
);
