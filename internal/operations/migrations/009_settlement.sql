ALTER TABLE provider_connections ADD COLUMN last_checked_at timestamptz;
ALTER TABLE provider_connections ADD COLUMN last_failure text NOT NULL DEFAULT '' CHECK(last_failure IN ('','temporary','credential_rejected','incomplete','unclassified'));

CREATE TABLE provider_consumptions (
    provider text NOT NULL,
    connection_id text NOT NULL REFERENCES provider_connections(id),
    provider_id text NOT NULL CHECK (btrim(provider_id) <> ''),
    payment_id text NOT NULL UNIQUE REFERENCES payments(id),
    evidence jsonb NOT NULL,
    consumed_at timestamptz NOT NULL,
    PRIMARY KEY(provider, connection_id, provider_id)
);
CREATE TRIGGER immutable_provider_consumption BEFORE UPDATE OR DELETE ON provider_consumptions FOR EACH ROW EXECUTE FUNCTION immutable_payment_event();

CREATE TABLE user_notifications (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES users(id),
    kind text NOT NULL,
    source_id text NOT NULL UNIQUE,
    title text NOT NULL,
    body text NOT NULL,
    link text NOT NULL,
    created_at timestamptz NOT NULL,
    read_at timestamptz
);
CREATE INDEX user_notifications_owner ON user_notifications(user_id, created_at DESC, id DESC);
CREATE INDEX user_notifications_unread ON user_notifications(user_id) WHERE read_at IS NULL;

CREATE VIEW payment_details AS
SELECT p.id,p.user_id,p.created_at,p.status,p.status_version,
       p.snapshot || jsonb_build_object('provider_evidence',c.evidence) AS snapshot
FROM payments p LEFT JOIN provider_consumptions c ON c.payment_id=p.id;
