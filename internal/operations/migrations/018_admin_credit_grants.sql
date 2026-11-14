-- One durable action/result for an individual recipient. The operation key is
-- scoped to the single Admin's grant operation, independent of browser/session.
CREATE TABLE admin_credit_grants (
    id text PRIMARY KEY,
    operation_key text NOT NULL UNIQUE CHECK (char_length(operation_key) BETWEEN 1 AND 128),
    user_id text NOT NULL REFERENCES users(id),
    email text NOT NULL,
    actor text NOT NULL CHECK (actor='admin'),
    amount bigint NOT NULL CHECK (amount>0),
    reason text NOT NULL CHECK (btrim(reason)<>'' AND octet_length(reason)<=1000),
    title text NOT NULL DEFAULT '' CHECK (octet_length(title)<=200),
    body text NOT NULL DEFAULT '' CHECK (octet_length(body)<=4000),
    status text NOT NULL CHECK (status='success'),
    ledger_id text NOT NULL UNIQUE REFERENCES credit_ledger(id),
    balance_after bigint NOT NULL,
    created_at timestamptz NOT NULL,
    CHECK ((title='' AND body='') OR (btrim(title)<>'' AND btrim(body)<>''))
);
CREATE INDEX admin_credit_grants_recipient ON admin_credit_grants(user_id,created_at DESC,id DESC);
