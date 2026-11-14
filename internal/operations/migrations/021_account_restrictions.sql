CREATE TABLE admin_account_restrictions (
    id text PRIMARY KEY,
    operation_key text NOT NULL UNIQUE,
    user_id text NOT NULL REFERENCES users(id),
    actor text NOT NULL CHECK (actor='admin'),
    action text NOT NULL CHECK (action IN ('block','unblock','freeze','unfreeze')),
    reason text NOT NULL CHECK (octet_length(reason) BETWEEN 1 AND 1000),
    changed boolean NOT NULL,
    payments_blocked boolean NOT NULL,
    access_frozen boolean NOT NULL,
    created_at timestamptz NOT NULL
);
CREATE INDEX admin_account_restrictions_user ON admin_account_restrictions(user_id,created_at DESC,id DESC);

ALTER TABLE admin_audit DROP CONSTRAINT admin_audit_result_check;
ALTER TABLE admin_audit ADD CHECK (result IN ('success','failure','unchanged'));
