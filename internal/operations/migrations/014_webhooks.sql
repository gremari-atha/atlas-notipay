ALTER TABLE merchants ADD COLUMN webhook_config_version bigint NOT NULL DEFAULT 1;
CREATE FUNCTION version_webhook_config() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.webhook_url IS DISTINCT FROM OLD.webhook_url OR NEW.webhook_secret_encrypted IS DISTINCT FROM OLD.webhook_secret_encrypted THEN
        NEW.webhook_config_version := OLD.webhook_config_version + 1;
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER version_webhook_config BEFORE UPDATE ON merchants FOR EACH ROW EXECUTE FUNCTION version_webhook_config();

CREATE TABLE webhook_attempts (
    run_id text NOT NULL REFERENCES webhook_runs(id),
    number integer NOT NULL CHECK (number > 0),
    generation bigint NOT NULL,
    started_at timestamptz NOT NULL,
    finished_at timestamptz,
    destination text NOT NULL,
    configuration_version bigint NOT NULL,
    http_status integer CHECK (http_status BETWEEN 100 AND 599),
    outcome text NOT NULL CHECK (outcome IN ('sending','accepted','http_error','timeout','network_error','interrupted','credential_unavailable','deadline_elapsed')),
    PRIMARY KEY (run_id, number)
);
CREATE INDEX webhook_attempts_time ON webhook_attempts(started_at);
CREATE INDEX webhook_runs_event ON webhook_runs(event_id, created_at, id);
