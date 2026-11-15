ALTER TABLE provider_connections ADD COLUMN last_success_at timestamptz;
ALTER TABLE provider_connections ADD COLUMN last_failure_at timestamptz;
-- Do not invent a last success for legacy connections whose current state failed.
UPDATE provider_connections SET last_success_at=last_checked_at WHERE status='healthy';
UPDATE provider_connections SET last_failure_at=last_checked_at WHERE last_failure<>'';
ALTER TABLE connection_jobs ADD COLUMN last_attempt_at timestamptz;
UPDATE connection_jobs j SET last_attempt_at=c.last_checked_at FROM provider_connections c WHERE c.id=j.connection_id;

ALTER TABLE webhook_runs ADD COLUMN failure_summarized boolean NOT NULL DEFAULT false;
CREATE INDEX webhook_failure_summary_due ON webhook_runs(deadline,id) WHERE status='failed' AND NOT failure_summarized;
CREATE INDEX webhook_runs_event_history ON webhook_runs(event_id,created_at DESC,id DESC);
ALTER TABLE user_notifications ADD COLUMN failure_count bigint NOT NULL DEFAULT 0,
    ADD COLUMN failure_window timestamptz;

CREATE INDEX payments_admin_history ON payments(created_at DESC,id DESC);
CREATE INDEX admin_audit_action_history ON admin_audit(action,id DESC);
CREATE INDEX admin_audit_target_history ON admin_audit(target,id DESC);
