CREATE TABLE google_login_flows (
    state_hash bytea PRIMARY KEY CHECK (octet_length(state_hash) = 32),
    browser_hash bytea NOT NULL CHECK (octet_length(browser_hash) = 32),
    expires_at timestamptz NOT NULL
);
CREATE INDEX google_login_flows_expiry ON google_login_flows(expires_at);
