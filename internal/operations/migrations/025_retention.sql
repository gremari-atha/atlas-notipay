ALTER TABLE webhook_runs ADD COLUMN pruned_attempts integer NOT NULL DEFAULT 0 CHECK (pruned_attempts >= 0 AND pruned_attempts <= attempts);

CREATE TABLE retention_jobs (
    id text PRIMARY KEY CHECK (id IN ('webhook_attempts','notifications','provider_diagnostics')),
    due_at timestamptz NOT NULL,
    batches integer NOT NULL DEFAULT 0,
    last_completed_at timestamptz,
    last_cleaned integer NOT NULL DEFAULT 0,
    total_cleaned bigint NOT NULL DEFAULT 0
);
INSERT INTO retention_jobs(id,due_at) VALUES ('webhook_attempts','1970-01-01T00:00:00Z');
INSERT INTO retention_jobs(id,due_at) VALUES ('notifications','1970-01-01T00:00:00Z'),('provider_diagnostics','1970-01-01T00:00:00Z');
CREATE INDEX user_notifications_retention ON user_notifications(created_at,id);
ALTER TABLE users ADD COLUMN notifications_pruned bigint NOT NULL DEFAULT 0 CHECK (notifications_pruned >= 0);
