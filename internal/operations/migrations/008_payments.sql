CREATE TABLE payments (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES users(id),
    merchant_id text NOT NULL REFERENCES merchants(id),
    connection_id text NOT NULL REFERENCES provider_connections(id),
    public_token text NOT NULL UNIQUE,
    kind text NOT NULL DEFAULT 'payment' CHECK (kind IN ('payment','credit_purchase')),
    status text NOT NULL CHECK (status IN ('pending','verifying','success','expired')),
    status_version integer NOT NULL CHECK (status_version > 0),
    amount bigint NOT NULL CHECK (amount > 0),
    unique_code bigint NOT NULL CHECK (unique_code >= 0),
    total bigint NOT NULL CHECK (total = amount + unique_code AND total <= 10000000),
    snapshot jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    checking_ends_at timestamptz NOT NULL CHECK (checking_ends_at = expires_at + interval '2 minutes'),
    UNIQUE (id, connection_id, total)
);
CREATE INDEX payments_owner_time ON payments(user_id, created_at DESC, id DESC);
CREATE INDEX payments_merchant_time ON payments(merchant_id, created_at DESC, id DESC);
CREATE INDEX payments_active_connection ON payments(connection_id, created_at) WHERE status IN ('pending','verifying');

CREATE TABLE payment_allocations (
    connection_id text NOT NULL,
    total bigint NOT NULL,
    payment_id text NOT NULL UNIQUE,
    PRIMARY KEY (connection_id, total),
    FOREIGN KEY (payment_id, connection_id, total) REFERENCES payments(id, connection_id, total)
);
CREATE TABLE payment_intents (
    user_id text NOT NULL REFERENCES users(id),
    operation text NOT NULL CHECK (operation = 'create_payment'),
    key text NOT NULL CHECK (length(key) BETWEEN 1 AND 128),
    intent jsonb NOT NULL,
    payment_id text NOT NULL REFERENCES payments(id),
    PRIMARY KEY (user_id, operation, key)
);
CREATE TABLE payment_events (
    id text PRIMARY KEY,
    payment_id text NOT NULL REFERENCES payments(id),
    status_version integer NOT NULL,
    occurred_at timestamptz NOT NULL,
    body text NOT NULL CHECK (body::jsonb IS NOT NULL),
    UNIQUE (payment_id, status_version)
);
CREATE TABLE webhook_runs (
    id text PRIMARY KEY,
    event_id text NOT NULL REFERENCES payment_events(id),
    created_at timestamptz NOT NULL,
    deadline timestamptz NOT NULL,
    next_attempt_at timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','delivered','failed')),
    lease_until timestamptz,
    generation bigint NOT NULL DEFAULT 0
);
CREATE INDEX webhook_runs_due ON webhook_runs(next_attempt_at) WHERE status = 'pending';
CREATE TABLE payment_deadline_jobs (
    payment_id text PRIMARY KEY REFERENCES payments(id),
    due_at timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0
);
CREATE INDEX payment_deadline_jobs_due ON payment_deadline_jobs(due_at);
-- Future provider work is shared per persistent connection, never per browser.
CREATE TABLE connection_jobs (
    connection_id text PRIMARY KEY REFERENCES provider_connections(id),
    due_at timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    lease_until timestamptz,
    generation bigint NOT NULL DEFAULT 0
);
CREATE INDEX connection_jobs_due ON connection_jobs(due_at);

CREATE FUNCTION preserve_payment_snapshot() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF (to_jsonb(NEW) - 'status' - 'status_version') IS DISTINCT FROM (to_jsonb(OLD) - 'status' - 'status_version') THEN
        RAISE EXCEPTION 'Payment snapshot is immutable';
    END IF;
    IF NEW.status IS DISTINCT FROM OLD.status THEN
        IF OLD.status IN ('success','expired') OR NEW.status_version <> OLD.status_version + 1 OR
           NOT ((OLD.status='pending' AND NEW.status IN ('verifying','success')) OR
                (OLD.status='verifying' AND NEW.status IN ('expired','success'))) THEN
            RAISE EXCEPTION 'Invalid payment transition';
        END IF;
    ELSIF NEW.status_version <> OLD.status_version THEN
        RAISE EXCEPTION 'Status version requires a transition';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER preserve_payment_snapshot BEFORE UPDATE ON payments FOR EACH ROW EXECUTE FUNCTION preserve_payment_snapshot();
CREATE FUNCTION immutable_payment_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Payment events are immutable'; END $$;
CREATE TRIGGER immutable_payment_event BEFORE UPDATE OR DELETE ON payment_events FOR EACH ROW EXECUTE FUNCTION immutable_payment_event();
