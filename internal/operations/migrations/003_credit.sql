CREATE TABLE credit_accounts (
    user_id text PRIMARY KEY REFERENCES users(id),
    balance bigint NOT NULL DEFAULT 0
);
INSERT INTO credit_accounts(user_id) SELECT id FROM users;

CREATE TABLE credit_ledger (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES credit_accounts(user_id),
    kind text NOT NULL CHECK (kind IN ('registration_bonus','credit_purchase','admin_grant','service_fee','credit_adjustment')),
    source_id text NOT NULL UNIQUE,
    delta bigint NOT NULL,
    balance_after bigint NOT NULL,
    created_at timestamptz NOT NULL
);
CREATE INDEX credit_ledger_owner_time ON credit_ledger(user_id, created_at DESC, id DESC);
