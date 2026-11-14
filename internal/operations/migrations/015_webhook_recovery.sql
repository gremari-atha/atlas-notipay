ALTER TABLE webhook_runs ADD COLUMN kind text NOT NULL DEFAULT 'automatic' CHECK (kind IN ('automatic','manual'));

-- A manual request remains bound even after delivery/deadline and across restart.
CREATE TABLE webhook_replay_intents (
    user_id text NOT NULL REFERENCES users(id),
    key text NOT NULL CHECK (length(key) BETWEEN 1 AND 128),
    event_id text NOT NULL REFERENCES payment_events(id),
    run_id text NOT NULL REFERENCES webhook_runs(id),
    PRIMARY KEY (user_id, key)
);
