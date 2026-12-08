package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"time"

	"atlas-notipay/internal/operations"
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/webhook"
)

type ConnectionDiagnostic struct {
	ID                   string               `json:"id"`
	UserID               string               `json:"user_id"`
	Email                string               `json:"email"`
	OwnerKind            string               `json:"owner_kind"`
	Provider             string               `json:"provider"`
	Status               string               `json:"status"`
	LastCheckedAt        *time.Time           `json:"last_checked_at"`
	LastAttemptAt        *time.Time           `json:"last_attempt_at"`
	LastSuccessAt        *time.Time           `json:"last_success_at"`
	LastFailureAt        *time.Time           `json:"last_failure_at"`
	LastFailure          string               `json:"last_failure"`
	Diagnostic           *provider.Diagnostic `json:"diagnostic"`
	DiagnosticState      string               `json:"diagnostic_state"`
	DiagnosticRecordedAt *time.Time           `json:"diagnostic_recorded_at"`
	DiagnosticExpiresAt  *time.Time           `json:"diagnostic_expires_at"`
	IncidentOpen         bool                 `json:"incident_open"`
}
type ConnectionsPage struct {
	Items      []ConnectionDiagnostic `json:"items"`
	NextCursor string                 `json:"next_cursor"`
}

func (s *Service) Connections(ctx context.Context, opaque string, f url.Values) (ConnectionsPage, error) {
	p := ConnectionsPage{Items: []ConnectionDiagnostic{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return p, err
	}
	q, status, after := f.Get("q"), f.Get("status"), f.Get("cursor")
	if len(q) > 254 || !plainText(q, false) || len(after) > 128 || !plainText(after, false) {
		return p, invalidField("q", "Filter koneksi tidak valid.")
	}
	if status != "" && status != "problem" && status != "untested" && status != "healthy" && status != "temporary_failure" && status != "credentials_rejected" {
		return p, invalidField("status", "Kondisi koneksi tidak valid.")
	}
	rows, err := tx.Query(ctx, `SELECT c.id,coalesce(c.user_id,''),coalesce(u.email,''),c.owner_kind,c.provider,c.status,c.last_checked_at,j.last_attempt_at,b.last_success_at,b.last_failure_at,c.last_failure,
		c.active_diagnostic,c.diagnostic_state,c.diagnostic_recorded_at,c.diagnostic_expires_at,c.credential_incident IS NOT NULL
		FROM provider_connection_details c JOIN provider_connections b ON b.id=c.id LEFT JOIN connection_jobs j ON j.connection_id=c.id LEFT JOIN users u ON u.id=c.user_id
		WHERE c.id>$1 AND ($2='' OR c.id=$2 OR c.user_id=$2 OR strpos(u.email,lower($2))>0)
		AND ($3='' OR c.status=$3 OR ($3='problem' AND (c.status IN ('temporary_failure','credentials_rejected') OR c.credential_incident IS NOT NULL))) ORDER BY c.id LIMIT 51`, after, q, status)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var c ConnectionDiagnostic
		var body []byte
		if err = rows.Scan(&c.ID, &c.UserID, &c.Email, &c.OwnerKind, &c.Provider, &c.Status, &c.LastCheckedAt, &c.LastAttemptAt, &c.LastSuccessAt, &c.LastFailureAt, &c.LastFailure, &body, &c.DiagnosticState, &c.DiagnosticRecordedAt, &c.DiagnosticExpiresAt, &c.IncidentOpen); err != nil {
			rows.Close()
			return p, err
		}
		if len(body) > 0 {
			if err = json.Unmarshal(body, &c.Diagnostic); err != nil {
				rows.Close()
				return p, err
			}
		}
		p.Items = append(p.Items, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	if len(p.Items) > 50 {
		p.Items = p.Items[:50]
		p.NextCursor = p.Items[49].ID
	}
	return p, tx.Commit(ctx)
}

type Job struct {
	ID              string     `json:"id"`
	Kind            string     `json:"kind"`
	Status          string     `json:"status"`
	DueAt           time.Time  `json:"due_at"`
	Attempts        int        `json:"attempts"`
	LeaseUntil      *time.Time `json:"lease_until"`
	UserID          string     `json:"user_id"`
	PaymentID       string     `json:"payment_id"`
	EventID         string     `json:"event_id"`
	BatchID         string     `json:"batch_id"`
	LastCompletedAt *time.Time `json:"last_completed_at"`
	LastCleaned     int        `json:"last_cleaned"`
	TotalCleaned    int64      `json:"total_cleaned"`
}
type JobsPage struct {
	Items      []Job  `json:"items"`
	NextCursor string `json:"next_cursor"`
}

func (s *Service) Jobs(ctx context.Context, opaque string, f url.Values) (JobsPage, error) {
	p := JobsPage{Items: []Job{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return p, err
	}
	kind, status := f.Get("kind"), f.Get("status")
	if kind != "" && kind != "connection" && kind != "deadline" && kind != "webhook" && kind != "batch" && kind != "webhook_summary" && kind != "retention" {
		return p, invalidField("kind", "Jenis pekerjaan tidak valid.")
	}
	if status != "" && status != "due" && status != "running" && status != "retry" && status != "scheduled" && status != "paused" && status != "idle" {
		return p, invalidField("status", "Status pekerjaan tidak valid.")
	}
	c, err := decodeCursor(f.Get("cursor"))
	if err != nil {
		return p, err
	}
	rows, err := tx.Query(ctx, `WITH jobs AS (
		SELECT j.connection_id id,'connection' kind,CASE WHEN j.lease_until>$1 THEN 'running' WHEN c.status='credentials_rejected' THEN 'paused'
		WHEN NOT EXISTS(SELECT 1 FROM payments p WHERE p.connection_id=c.id AND p.status IN ('pending','verifying') AND checking_ends_at>$1) THEN 'idle'
		WHEN j.attempts>0 THEN 'retry' WHEN j.due_at<=$1 THEN 'due' ELSE 'scheduled' END status,j.due_at,j.attempts,j.lease_until,coalesce(c.user_id,'') user_id,'' payment_id,'' event_id,'' batch_id
		FROM connection_jobs j JOIN provider_connections c ON c.id=j.connection_id
		UNION ALL SELECT j.payment_id,'deadline',CASE WHEN j.due_at<=$1 THEN 'due' ELSE 'scheduled' END,j.due_at,j.attempts,NULL,p.user_id,p.id,'','' FROM payment_deadline_jobs j JOIN payments p ON p.id=j.payment_id
		UNION ALL SELECT r.id,'webhook',CASE WHEN r.lease_until>$1 THEN 'running' WHEN r.attempts>0 THEN 'retry' WHEN r.next_attempt_at<=$1 THEN 'due' ELSE 'scheduled' END,r.next_attempt_at,r.attempts,r.lease_until,p.user_id,p.id,e.id,''
		FROM webhook_runs r JOIN payment_events e ON e.id=r.event_id JOIN payments p ON p.id=e.payment_id WHERE r.status='pending'
		UNION ALL SELECT r.batch_id||'/'||r.user_id,'batch',CASE WHEN r.status='failed' THEN 'retry' WHEN r.next_attempt_at<=$1 THEN 'due' ELSE 'scheduled' END,coalesce(r.next_attempt_at,b.created_at),r.attempts,NULL,r.user_id,'','',r.batch_id
		FROM admin_credit_batch_recipients r JOIN admin_credit_batches b ON b.id=r.batch_id WHERE r.status<>'success'
		UNION ALL SELECT b.id,'batch','due',b.created_at,0,NULL,'','','',b.id FROM admin_credit_batches b WHERE NOT b.snapshot_done
		UNION ALL SELECT r.id,'webhook_summary','due',r.deadline,0,NULL,p.user_id,p.id,e.id,'' FROM webhook_runs r JOIN payment_events e ON e.id=r.event_id JOIN payments p ON p.id=e.payment_id WHERE r.status='failed' AND NOT r.failure_summarized
		UNION ALL SELECT id,'retention',CASE WHEN due_at<=$1 THEN 'due' ELSE 'scheduled' END,due_at,batches,NULL,'','','','' FROM retention_jobs
	) SELECT j.id,j.kind,j.status,j.due_at,j.attempts,j.lease_until,j.user_id,j.payment_id,j.event_id,j.batch_id,r.last_completed_at,coalesce(r.last_cleaned,0),coalesce(r.total_cleaned,0) FROM jobs j
	LEFT JOIN retention_jobs r ON j.kind='retention' AND r.id=j.id
	WHERE ($2='' OR j.kind=$2) AND ($3='' OR j.status=$3) AND ($4 OR (j.due_at,j.kind||'/'||j.id)>($5,$6)) ORDER BY j.due_at,j.kind||'/'||j.id LIMIT 51`, s.now().UTC(), kind, status, f.Get("cursor") == "", c.At, c.ID)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var j Job
		if err = rows.Scan(&j.ID, &j.Kind, &j.Status, &j.DueAt, &j.Attempts, &j.LeaseUntil, &j.UserID, &j.PaymentID, &j.EventID, &j.BatchID, &j.LastCompletedAt, &j.LastCleaned, &j.TotalCleaned); err != nil {
			rows.Close()
			return p, err
		}
		p.Items = append(p.Items, j)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	if len(p.Items) > 50 {
		p.Items = p.Items[:50]
		last := p.Items[49]
		p.NextCursor = encodeCursor(last.DueAt, last.Kind+"/"+last.ID)
	}
	return p, tx.Commit(ctx)
}

type AuditPage struct {
	Items      []operations.Audit `json:"items"`
	NextCursor string             `json:"next_cursor"`
}

func (s *Service) Audit(ctx context.Context, opaque string, f url.Values) (AuditPage, error) {
	p := AuditPage{Items: []operations.Audit{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return p, err
	}
	var after int64
	if f.Get("cursor") != "" {
		after, err = strconv.ParseInt(f.Get("cursor"), 10, 64)
		if err != nil || after <= 0 {
			return p, invalidField("cursor", "Cursor audit tidak valid.")
		}
	}
	for _, v := range []string{f.Get("action"), f.Get("target")} {
		if len(v) > 254 || !plainText(v, false) {
			return p, invalidField("action", "Filter audit tidak valid.")
		}
	}
	rows, err := tx.Query(ctx, `SELECT id,actor,action,occurred_at,target,reason,result,details FROM admin_audit WHERE ($1=0 OR id<$1) AND ($2='' OR action=$2) AND ($3='' OR target=$3) ORDER BY id DESC LIMIT 51`, after, f.Get("action"), f.Get("target"))
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var e operations.Audit
		if err = rows.Scan(&e.ID, &e.Actor, &e.Action, &e.OccurredAt, &e.Target, &e.Reason, &e.Result, &e.Details); err != nil {
			rows.Close()
			return p, err
		}
		p.Items = append(p.Items, e)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	if len(p.Items) > 50 {
		p.Items = p.Items[:50]
		p.NextCursor = strconv.FormatInt(p.Items[49].ID, 10)
	}
	return p, tx.Commit(ctx)
}

func (s *Service) WebhookRuns(ctx context.Context, opaque string, f url.Values) (webhook.RunPage, error) {
	p := webhook.RunPage{}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return p, err
	}
	p, err = webhook.ListRuns(ctx, tx, webhook.RunFilter{EventID: f.Get("event_id"), PaymentID: f.Get("payment_id"), MerchantID: f.Get("merchant_id"), UserID: f.Get("user_id"), Status: f.Get("status"), Cursor: f.Get("cursor")}, s.now().UTC())
	if errors.Is(err, webhook.InvalidFilter) {
		return p, invalidField("status", "Filter webhook tidak valid.")
	}
	if err != nil {
		return p, err
	}
	return p, tx.Commit(ctx)
}
