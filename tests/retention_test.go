package tests

import (
	"atlas-notipay/internal/operations"
	"atlas-notipay/internal/provider"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func retentionPoll(t *testing.T, f *identityFixture) {
	t.Helper()
	w := operations.NewRetentionWorker(f.pool, func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := w.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRetentionBatchesRollbackResumeAndExposePersistentSchedule(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retention-batches@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	f.h.sql(`INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,created_at)
		SELECT 'batch-'||lpad(n::text,3,'0'),id,'admin_message','batch/'||n,'Old message','Plain text','2029-01-01T00:00:00Z'
		FROM users CROSS JOIN generate_series(1,205) n;
		CREATE FUNCTION interrupt_retention_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
		IF OLD.id='batch-020' THEN RAISE EXCEPTION 'interrupted cleanup'; END IF; RETURN OLD; END $$;
		CREATE TRIGGER interrupt_retention_fixture BEFORE DELETE ON user_notifications FOR EACH ROW EXECUTE FUNCTION interrupt_retention_fixture()`)
	w := operations.NewRetentionWorker(f.pool, func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := w.Poll(context.Background()); err == nil {
		t.Fatal("cleanup fault was swallowed")
	}
	count := func(want int) {
		t.Helper()
		page := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
		if page["unread_count"] != float64(want) {
			t.Fatalf("want %d retained notices, got %v", want, page)
		}
	}
	count(205)
	f.h.sql(`DROP TRIGGER interrupt_retention_fixture ON user_notifications; DROP FUNCTION interrupt_retention_fixture()`)
	retentionPoll(t, f)
	count(105) // A tick cannot delete the entire backlog in one transaction.
	f.restart()
	c.base, a.base = f.server.URL, f.server.URL
	count(105)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := operations.NewRetentionWorker(f.pool, nil).Poll(ctx); err == nil {
		t.Fatal("canceled cleanup should stop without claiming work")
	}
	count(105)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := operations.NewRetentionWorker(f.pool, func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }).Poll(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	retentionPoll(t, f)
	count(0)
	jobs := a.call("GET", "/api/v1/admin/operations/jobs?kind=retention", "", 200)["data"].(map[string]any)["items"].([]any)
	if len(jobs) != 3 {
		t.Fatalf("missing cleanup schedules: %v", jobs)
	}
	for _, raw := range jobs {
		job := raw.(map[string]any)
		if job["id"] == "notifications" && (job["total_cleaned"] != float64(205) || job["last_cleaned"] != float64(5) || job["attempts"] != float64(3) || job["status"] != "scheduled" || job["last_completed_at"] == nil) {
			t.Fatalf("cleanup progress/schedule did not survive retry/restart: %v", job)
		}
	}
}

func TestRetentionWebhookBoundaryKeepsEventRunAndExplainsPrunedAttempts(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retention@example.test")
	input := merchantInput()
	input["webhook_url"] = "https://receiver.example.test/webhook"
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	p := paymentCall(t, c, "retained-payment", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	event := webhookEvents(c, id)[0].(map[string]any)
	runID := event["runs"].([]any)[0].(map[string]any)["id"].(string)
	f.h.sql(fmt.Sprintf(`UPDATE webhook_runs SET status='delivered',attempts=1 WHERE id='%s';
		INSERT INTO webhook_attempts(run_id,number,generation,started_at,finished_at,destination,configuration_version,http_status,outcome)
		VALUES('%s',1,1,'2029-12-02T00:00:00Z','2029-12-02T00:00:01Z','https://receiver.example.test/webhook',1,204,'accepted')`, runID, runID))
	f.clock.Add(-int64(time.Microsecond))
	retentionPoll(t, f)
	if got := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any); len(got["history"].([]any)) != 1 {
		t.Fatalf("attempt removed before 30 days: %v", got)
	}
	f.clock.Add(int64(time.Microsecond))
	f.h.sql(`UPDATE retention_jobs SET due_at='-infinity'`)
	retentionPoll(t, f)
	for range 2 {
		gotEvent := webhookEvents(c, id)[0].(map[string]any)
		got := gotEvent["runs"].([]any)[0].(map[string]any)
		if gotEvent["body"] != event["body"] || got["attempts"] != float64(1) || got["pruned_attempts"] != float64(1) || len(got["history"].([]any)) != 0 {
			t.Fatalf("retention lost event/run or did not explain removed history: %v", gotEvent)
		}
		f.clock.Add(int64(time.Microsecond))
		retentionPoll(t, f)
	}
}

func TestRetentionNotificationAndDiagnosticBoundariesUseControlledTime(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retention-inbox@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	f.h.sql(fmt.Sprintf(`INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,created_at)
		SELECT 'retention-'||n,id,'admin_message','retention/'||n,'Retained notification','Plain text',
		'2029-10-03T00:00:00Z'::timestamptz+(n-1)*interval '1 microsecond' FROM users CROSS JOIN generate_series(1,2) n;
		UPDATE provider_connections SET diagnostic='{"source":"synthetic","complete":true}',diagnostic_recorded_at='2029-12-25T00:00:00Z',diagnostic_expires_at='2030-01-01T00:00:00Z' WHERE id='%s'`, connection))
	f.clock.Add(-int64(time.Microsecond))
	for i, want := range []int{2, 1, 0} {
		f.h.sql(`UPDATE retention_jobs SET due_at='1970-01-01T00:00:00Z'`)
		retentionPoll(t, f)
		page := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
		count := c.call("GET", "/api/v1/dashboard/notifications/unread-count", "", 200)["data"].(map[string]any)
		if len(page["items"].([]any)) != want || page["unread_count"] != float64(want) || count["unread_count"] != float64(want) || page["pruned_count"] != float64(2-want) {
			t.Fatalf("90-day boundary %d: want %d notices/badge, got %v %v", i, want, page, count)
		}
		conn := c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
		if i == 0 && (conn["diagnostic"] == nil || conn["diagnostic_state"] != "available") {
			t.Fatalf("diagnostic removed before 7 days: %v", conn)
		}
		if i > 0 && (conn["diagnostic"] != nil || conn["diagnostic_state"] != "expired" || conn["diagnostic_recorded_at"] == nil) {
			t.Fatalf("7-day boundary %d: diagnostic not expired/explained: %v", i, conn)
		}
		f.clock.Add(int64(time.Microsecond))
	}
	c.call("POST", "/api/v1/dashboard/notifications/retention-1/read", `{}`, 404)
}

func TestRetentionProtectsPendingAttemptsUntilDeliveryRecoveryCompletes(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retention-active@example.test")
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	p := paymentCall(t, c, "recover-old-attempt", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	run := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	runID := run["id"].(string)
	f.h.sql(fmt.Sprintf(`UPDATE webhook_runs SET attempts=1,generation=1,lease_until='2030-01-01T00:00:30Z' WHERE id='%s';
		INSERT INTO webhook_attempts(run_id,number,generation,started_at,destination,configuration_version,outcome)
		VALUES('%s',1,1,'2029-11-01T00:00:00Z','https://receiver.example.test',1,'sending')`, runID, runID))
	retentionPoll(t, f)
	check := func(wantHistory int, wantOutcome string, wantPruned int) {
		t.Helper()
		run := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
		history := run["history"].([]any)
		if len(history) != wantHistory || history[0].(map[string]any)["outcome"] != wantOutcome || run["pruned_attempts"] != float64(wantPruned) {
			t.Fatalf("active attempt/recovery history lost: %v", run)
		}
	}
	check(1, "sending", 0)
	f.clock.Add(int64(31 * time.Second))
	f.h.sql(`UPDATE retention_jobs SET due_at='1970-01-01T00:00:00Z'`)
	retentionPoll(t, f)
	check(1, "sending", 0) // An expired lease still needs recovery, not deletion.
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	check(2, "interrupted", 0)
	f.h.sql(`UPDATE retention_jobs SET due_at='1970-01-01T00:00:00Z'`)
	// A locked run is skipped, so cleanup never waits on a payment/delivery tx.
	tx, err := f.pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(context.Background(), `SELECT id FROM webhook_runs WHERE id=$1 FOR UPDATE`, runID); err != nil {
		t.Fatal(err)
	}
	retentionPoll(t, f)
	check(2, "interrupted", 0)
	paymentCall(t, c, "payment-during-cleanup", map[string]any{"merchant_code": "toko-01_A", "amount": 101}, 201)
	if err = tx.Rollback(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.clock.Add(int64(time.Minute))
	retentionPoll(t, f)
	check(1, "accepted", 1)
}

func TestRetentionKeepsFinancialHistoryProviderIdentityIdempotencyAndOldEventReplay(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retention-financial@example.test")
	received := make(chan receivedWebhook, 8)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received <- receivedWebhook{string(body), r.Header.Get("X-Atlas-Event-Id"), r.Header.Get("X-Atlas-Timestamp"), r.Header.Get("X-Atlas-Signature")}
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL
	m := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	secret := c.call("POST", "/api/v1/dashboard/merchants/"+m["id"].(string)+"/webhook-secret", `{}`, 200)["data"].(map[string]any)["secret"].(string)
	intent := map[string]any{"merchant_code": "toko-01_A", "amount": 25100}
	p := paymentCall(t, c, "retention-paid", intent, 201)["data"].(map[string]any)
	id := p["id"].(string)
	var record atomic.Value
	record.Store(evidenceRecord(p, connection, "000900719925474099312345"))
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{record.Load().(provider.Record)}})
	}))
	defer providerServer.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, providerServer.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	events := webhookEvents(c, id)
	event := events[0].(map[string]any)
	replay := replayWebhook(t, c, id, event["id"].(string), "durable-replay", 201)["data"].(map[string]any)
	for range 3 {
		if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	a := atlasAdmin(t, f)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	adjustmentCall(t, a, "retention-adjustment", map[string]any{"user_id": uid, "delta": 25, "reason": "Koreksi tercatat", "source_reference": "support-retention"}, 201)
	credits := c.call("GET", "/api/v1/credits", "", 200)
	before := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)
	f.clock.Add(int64(91 * 24 * time.Hour))
	retentionPoll(t, f)
	f.restart()
	c.base = f.server.URL
	c.call("POST", "/api/v1/auth/login", `{"email":"retention-financial@example.test","password":"correct horse battery staple"}`, 200)
	after := paymentCall(t, c, "retention-paid", intent, 200)["data"].(map[string]any)
	if after["id"] != id || after["status"] != "success" || jsonInput(after["provider_evidence"].(map[string]any)) != jsonInput(before["provider_evidence"].(map[string]any)) || after["expires_at"] != before["expires_at"] || after["qris_payload"] != before["qris_payload"] {
		t.Fatalf("financial evidence/idempotency changed after cleanup: %v", after)
	}
	for i, raw := range webhookEvents(c, id) {
		e := raw.(map[string]any)
		if e["body"] != events[i].(map[string]any)["body"] {
			t.Fatal("cleanup changed immutable event body")
		}
		for _, rawRun := range e["runs"].([]any) {
			r := rawRun.(map[string]any)
			if r["pruned_attempts"] != r["attempts"] || len(r["history"].([]any)) != 0 {
				t.Fatalf("old attempts not cleaned: %v", r)
			}
		}
	}
	if got := replayWebhook(t, c, id, event["id"].(string), "durable-replay", 200)["data"].(map[string]any); got["run_id"] != replay["run_id"] {
		t.Fatal("cleanup lost replay idempotency")
	}
	for len(received) > 0 {
		<-received
	}
	replayWebhook(t, c, id, event["id"].(string), "replay-after-cleanup", 201)
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-received:
		if got.body != event["body"] || got.id != event["id"] || !validWebhook(secret, got, time.Unix(0, f.clock.Load())) {
			t.Fatal("old event replay lost original body or fresh signature")
		}
	default:
		t.Fatal("old event could not be replayed after pruning")
	}
	q := paymentCall(t, c, "new-payment-after-cleanup", intent, 201)["data"].(map[string]any)
	record.Store(evidenceRecord(q, connection, "000900719925474099312345"))
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, providerServer.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+q["id"].(string), "", 200)["data"].(map[string]any); got["status"] != "pending" {
		t.Fatalf("old provider ID was reused after cleanup: %v", got)
	}
	if jsonInput(c.call("GET", "/api/v1/credits", "", 200)) != jsonInput(credits) {
		t.Fatal("cleanup/replay changed ledger or adjustment")
	}
}

func TestRetentionConcurrentHistoryNeverLosesAttemptOrPruningExplanation(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retention-history-race@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	p := paymentCall(t, c, "concurrent-retention-history", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	eventID := webhookEvents(c, id)[0].(map[string]any)["id"].(string)
	f.h.sql(fmt.Sprintf(`INSERT INTO webhook_runs(id,event_id,created_at,deadline,next_attempt_at,attempts,status)
		SELECT 'history-race-'||lpad(n::text,3,'0'),'%s','2029-11-01T00:00:00Z','2029-11-01T01:00:00Z','2029-11-01T00:00:00Z',1,'delivered' FROM generate_series(1,250) n;
		INSERT INTO webhook_attempts(run_id,number,generation,started_at,finished_at,destination,configuration_version,http_status,outcome)
		SELECT id,1,1,'2029-11-01T00:00:00Z','2029-11-01T00:00:01Z','https://receiver.example.test',1,204,'accepted' FROM webhook_runs WHERE event_id='%s'`, eventID, eventID))
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		<-start
		for range 4 {
			retentionPoll(t, f)
		}
	})
	defer wg.Wait()
	close(start)
	for range 6 {
		runs := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)
		if len(runs) != 250 {
			t.Fatalf("cleanup removed durable runs: %d", len(runs))
		}
		for _, raw := range runs {
			run := raw.(map[string]any)
			if len(run["history"].([]any)) == 0 && run["pruned_attempts"] != float64(1) {
				t.Errorf("response lost both attempt and retention explanation: %v", run)
				return
			}
			if len(run["history"].([]any)) > 0 && run["pruned_attempts"] != float64(0) {
				t.Errorf("response mixed retained history and post-cleanup counter: %v", run)
				return
			}
		}
	}
}
