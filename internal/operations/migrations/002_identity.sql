CREATE TABLE users (
    id text PRIMARY KEY,
    email text NOT NULL UNIQUE CHECK (email = lower(btrim(email))),
    login_method text NOT NULL CHECK (login_method IN ('password', 'google')),
    password_hash text,
    google_subject text UNIQUE,
    email_verified_at timestamptz,
    onboarding_completed_at timestamptz,
    payments_blocked boolean NOT NULL DEFAULT false,
    access_frozen boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL,
    CHECK ((login_method = 'password' AND password_hash IS NOT NULL AND google_subject IS NULL)
        OR (login_method = 'google' AND password_hash IS NULL AND google_subject IS NOT NULL))
);

CREATE TABLE user_sessions (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    user_id text NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    CHECK (expires_at > created_at AND expires_at <= created_at + interval '7 days')
);
CREATE INDEX user_sessions_owner ON user_sessions(user_id);

CREATE TABLE email_verifications (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    user_id text NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    CHECK (expires_at = created_at + interval '24 hours')
);
CREATE INDEX email_verifications_owner ON email_verifications(user_id);
