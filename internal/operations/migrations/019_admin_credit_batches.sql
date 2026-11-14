-- This append-only cohort records the top-level transaction that first verified
-- an account. An ordinary persisted pg_snapshot can later test visibility of
-- these immutable records; no exported/live MVCC snapshot or vacuum pin is held.
CREATE TABLE verified_credit_recipients (
    sequence bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id text NOT NULL UNIQUE REFERENCES users(id),
    email text NOT NULL,
    verified_xid xid8 NOT NULL
);
INSERT INTO verified_credit_recipients(user_id,email,verified_xid)
    SELECT id,email,pg_current_xact_id() FROM users WHERE email_verified_at IS NOT NULL;
CREATE FUNCTION record_verified_credit_recipient() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.email_verified_at IS NOT NULL THEN
        INSERT INTO verified_credit_recipients(user_id,email,verified_xid)
            VALUES(NEW.id,NEW.email,pg_current_xact_id()) ON CONFLICT(user_id) DO NOTHING;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER verified_credit_recipient AFTER INSERT OR UPDATE OF email_verified_at ON users
    FOR EACH ROW EXECUTE FUNCTION record_verified_credit_recipient();

CREATE TABLE admin_credit_batches (
    id text PRIMARY KEY,
    operation_key text NOT NULL UNIQUE CHECK (char_length(operation_key) BETWEEN 1 AND 128),
    audience text NOT NULL CHECK (audience IN ('selected','all_verified')),
    input_ids text[] NOT NULL,
    amount bigint NOT NULL CHECK (amount>0 AND amount<=9007199254740991),
    reason text NOT NULL CHECK (btrim(reason)<>'' AND octet_length(reason)<=1000),
    title text NOT NULL CHECK (octet_length(title)<=200),
    body text NOT NULL CHECK (octet_length(body)<=4000),
    created_at timestamptz NOT NULL,
    snapshot_done boolean NOT NULL DEFAULT true,
    recipient_snapshot pg_snapshot,
    snapshot_upper bigint NOT NULL DEFAULT 0,
    snapshot_cursor bigint NOT NULL DEFAULT 0,
    total bigint NOT NULL DEFAULT 0,
    succeeded bigint NOT NULL DEFAULT 0,
    failed bigint NOT NULL DEFAULT 0,
    CHECK (total>=0 AND succeeded>=0 AND failed>=0 AND succeeded+failed<=total),
    CHECK ((title='' AND body='') OR (btrim(title)<>'' AND btrim(body)<>''))
);
CREATE INDEX admin_credit_batches_history ON admin_credit_batches(created_at DESC,id DESC);
CREATE INDEX admin_credit_batch_snapshots ON admin_credit_batches(created_at,id) WHERE NOT snapshot_done;

CREATE TABLE admin_credit_batch_recipients (
    batch_id text NOT NULL REFERENCES admin_credit_batches(id),
    user_id text NOT NULL REFERENCES users(id),
    email text NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','success','failed')),
    ledger_id text UNIQUE REFERENCES credit_ledger(id),
    balance_after bigint,
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts>=0),
    error_code text NOT NULL DEFAULT '',
    next_attempt_at timestamptz,
    processed_at timestamptz,
    PRIMARY KEY(batch_id,user_id),
    CHECK ((status='success' AND ledger_id IS NOT NULL AND balance_after IS NOT NULL AND processed_at IS NOT NULL)
        OR (status<>'success' AND ledger_id IS NULL AND balance_after IS NULL))
);
CREATE INDEX admin_credit_batch_work ON admin_credit_batch_recipients(next_attempt_at,batch_id,user_id) WHERE status<>'success';
