package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func batchCall(t *testing.T, c *identityClient, path, key string, input map[string]any, status int) map[string]any {
	t.Helper()
	req, _ := http.NewRequest("POST", c.base+"/api/v1/admin/credit-batches"+path, strings.NewReader(jsonInput(input)))
	req.Header.Set("Origin", "http://atlas.example.test")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	if err = json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if status != 0 && res.StatusCode != status || status == 0 && res.StatusCode != 200 && res.StatusCode != 201 {
		t.Fatalf("batch: want %d got %d: %v", status, res.StatusCode, body)
	}
	return body
}

// Database locks only coordinate fault injection; all domain assertions use HTTP.
func waitBatchFault(t *testing.T, f *identityFixture) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		var waiting bool
		err := f.pool.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND wait_event='advisory' AND datname=current_database())`).Scan(&waiting)
		if err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("worker did not reach injected pre-commit boundary")
}

func killBatchWorker(t *testing.T, h *harness, mode string) {
	t.Helper()
	cmd := h.processes[mode]
	if cmd == nil {
		t.Fatal("worker process missing")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	delete(h.processes, mode)
}

func TestAdminCreditBatchParallelClaimsAndCrashesAtCommitBoundaries(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "batch-crash@example.test")
	one.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := one.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	two := verifiedOwner(t, f, "batch-parallel@example.test")
	twoID := two.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	for i, boundary := range []struct{ table, condition string }{
		{"credit_ledger", "NEW.user_id='" + id + "' AND NEW.kind='admin_grant'"},
		{"user_notifications", "NEW.user_id='" + id + "' AND NEW.kind='admin_grant'"},
		{"admin_credit_batch_recipients", "NEW.user_id='" + id + "' AND NEW.status='success'"},
		{"admin_audit", "NEW.target LIKE '%/" + id + "' AND NEW.action='admin_credit_batch_recipient_granted'"},
	} {
		conn, err := pgx.Connect(context.Background(), f.h.databaseURL)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = conn.Exec(context.Background(), `SELECT pg_advisory_lock(212100)`); err != nil {
			t.Fatal(err)
		}
		f.h.sql(fmt.Sprintf(`CREATE FUNCTION batch_pause() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF %s THEN PERFORM pg_advisory_xact_lock(212100); END IF; RETURN NEW; END $$;
			CREATE TRIGGER batch_pause BEFORE INSERT OR UPDATE ON %s FOR EACH ROW EXECUTE FUNCTION batch_pause()`, boundary.condition, boundary.table))
		input := map[string]any{"audience": "selected", "user_ids": []string{id, twoID}, "amount": 100, "reason": "Crash recovery", "title": "Bonus", "body": "Satu pesan per posting"}
		b := batchCall(t, a, "", fmt.Sprintf("crash-%d", i), input, 201)["data"].(map[string]any)
		batchID := b["id"].(string)
		f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
		f.h.processes["blocked-worker"] = f.h.processes["worker"]
		delete(f.h.processes, "worker")
		waitBatchFault(t, f)
		// A second production process skips the claimed row, rather than granting
		// it twice or being prevented from completing the independent recipient.
		f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
		waitBatch(t, a, batchID, func(b map[string]any) bool { return b["succeeded"] == float64(1) && b["remaining"] == float64(1) })
		killBatchWorker(t, f.h, "blocked-worker")
		f.h.stop("worker")
		credits := one.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
		if credits["balance_exact"] != fmt.Sprint(1000+i*100) || len(credits["entries"].([]any)) != i+1 {
			t.Fatalf("crash committed partial posting at %s: %v", boundary.table, credits)
		}
		conn.Close(context.Background())
		f.h.sql(fmt.Sprintf(`DROP TRIGGER batch_pause ON %s;DROP FUNCTION batch_pause()`, boundary.table))
		f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
		waitBatch(t, a, batchID, func(b map[string]any) bool { return b["status"] == "completed" })
		// Termination after the visible commit must leave that success untouched.
		killBatchWorker(t, f.h, "worker")
		f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
		batchCall(t, a, "/"+batchID+"/resume", "", map[string]any{}, 200)
		batchCall(t, a, "", fmt.Sprintf("crash-%d", i), input, 200)
		f.h.stop("worker")
		notices := one.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any)
		if len(notices) != i+1 {
			t.Fatalf("restart duplicated or lost message: %v", notices)
		}
		results := a.call("GET", "/api/v1/admin/credit-batches/"+batchID+"/recipients", "", 200)["data"].(map[string]any)["items"].([]any)
		for _, raw := range results {
			r := raw.(map[string]any)
			if r["attempts"] != float64(1) || r["status"] != "success" {
				t.Fatalf("crash/restart did not recover exactly once: %v", r)
			}
		}
	}
	f.restart()
	a.base = f.server.URL
	one.base = f.server.URL
	credits := one.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "1400" || len(credits["entries"].([]any)) != 5 {
		t.Fatalf("PostgreSQL restart lost results: %v", credits)
	}
}

func TestAdminCreditBatchValidationAuthorizationAndConcurrentSubmission(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "batch-validate@example.test")
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	for i, change := range []map[string]any{
		{"audience": ""}, {"audience": "everyone"}, {"user_ids": []string{}}, {"user_ids": []string{"missing"}}, {"user_ids": []string{id, "missing"}},
		{"amount": 0}, {"amount": -1}, {"amount": 1.5}, {"amount": "100"}, {"amount": 9007199254740992},
		{"reason": " "}, {"reason": "line\nforged"}, {"reason": strings.Repeat("a", 1001)},
		{"title": "title"}, {"body": "body"}, {"title": " ", "body": "body"}, {"title": "title", "body": "\n\t"},
		{"title": "bad\x00", "body": "body"}, {"title": strings.Repeat("x", 201), "body": "body"}, {"title": "title", "body": strings.Repeat("x", 4001)},
		{"audience": "all_verified", "user_ids": []string{id}}, {"token": "do-not-record"},
	} {
		input := map[string]any{"audience": "selected", "user_ids": []string{id}, "amount": 100, "reason": "Internal"}
		for k, v := range change {
			input[k] = v
		}
		batchCall(t, a, "", fmt.Sprintf("invalid-%d", i), input, 400)
	}
	input := map[string]any{"audience": "selected", "user_ids": []string{id}, "amount": 100, "reason": " Internal "}
	for _, key := range []string{"", " ", strings.Repeat("x", 129)} {
		batchCall(t, a, "", key, input, 400)
	}
	var wg sync.WaitGroup
	ids := make(chan string, 12)
	for range 12 {
		wg.Go(func() {
			b := batchCall(t, a, "", strings.Repeat("界", 128), input, 0)["data"].(map[string]any)
			ids <- b["id"].(string)
		})
	}
	wg.Wait()
	close(ids)
	batchID := ""
	for candidate := range ids {
		if batchID != "" && batchID != candidate {
			t.Fatal("concurrent submission duplicated batch")
		}
		batchID = candidate
	}
	for _, change := range []map[string]any{{"amount": 101}, {"reason": "Other"}, {"title": "Hi", "body": "Text"}, {"audience": "all_verified", "user_ids": []string{}}} {
		changed := map[string]any{}
		for k, v := range input {
			changed[k] = v
		}
		for k, v := range change {
			changed[k] = v
		}
		batchCall(t, a, "", strings.Repeat("界", 128), changed, 409)
	}
	assertRegistrationBonus(t, c)
	history := a.call("GET", "/api/v1/admin/credit-batches", "", 200)["data"].(map[string]any)
	if len(history["items"].([]any)) != 1 || history["items"].([]any)[0].(map[string]any)["id"] != batchID {
		t.Fatalf("admin must rediscover persisted jobs: %v", history)
	}
	for _, path := range []string{"/api/v1/admin/credit-batches/" + batchID, "/api/v1/admin/credit-batches/" + batchID + "/recipients"} {
		c.call("GET", path, "", 401)
	}
	batchCall(t, c, "/"+batchID+"/resume", "", map[string]any{}, 401)
	for _, origin := range []string{"", "null", "https://evil.example"} {
		req, _ := http.NewRequest("POST", a.base+"/api/v1/admin/credit-batches/"+batchID+"/resume", strings.NewReader("{}"))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		res, err := a.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 403 {
			t.Fatalf("untrusted origin accepted: %s %d", origin, res.StatusCode)
		}
	}
	a.call("GET", "/api/v1/admin/credit-batches/missing", "", 404)
	a.call("GET", "/api/v1/admin/credit-batches/missing/recipients", "", 404)
	batchCall(t, a, "/missing/resume", "", map[string]any{}, 404)
	f.clock.Add(int64(time.Hour))
	a.call("GET", "/api/v1/admin/credit-batches/"+batchID, "", 401)
}

func TestAdminCreditBatchRecipientFailuresAreAtomicAndRecoverWithoutRepeatingSuccess(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "batch-fail@example.test")
	one.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := one.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	two := verifiedOwner(t, f, "batch-good@example.test")
	twoID := two.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	for i, boundary := range []struct{ table, condition string }{
		{"credit_ledger", "NEW.user_id='" + id + "' AND NEW.kind='admin_grant'"},
		{"user_notifications", "NEW.user_id='" + id + "' AND NEW.kind='admin_grant'"},
		{"admin_credit_batch_recipients", "NEW.user_id='" + id + "' AND NEW.status='success'"},
		{"admin_audit", "NEW.target LIKE '%/" + id + "' AND NEW.action='admin_credit_batch_recipient_granted'"},
	} {
		f.h.sql(fmt.Sprintf(`CREATE FUNCTION batch_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF %s THEN RAISE EXCEPTION 'postgres://sensitive credential must not escape'; END IF; RETURN NEW; END $$;
			CREATE TRIGGER batch_fail BEFORE INSERT OR UPDATE ON %s FOR EACH ROW EXECUTE FUNCTION batch_fail()`, boundary.condition, boundary.table))
		input := map[string]any{"audience": "selected", "user_ids": []string{id, twoID}, "amount": 100, "reason": "Audit internal", "title": "Hadiah", "body": "Pesan sama"}
		b := batchCall(t, a, "", fmt.Sprintf("rollback-%d", i), input, 201)["data"].(map[string]any)
		batchID := b["id"].(string)
		f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
		done := waitBatch(t, a, batchID, func(b map[string]any) bool { return b["succeeded"] == float64(1) && b["failed"] == float64(1) })
		if done["remaining"] != float64(0) {
			t.Fatalf("failure erased another recipient: %v", done)
		}
		credits := one.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
		if credits["balance_exact"] != fmt.Sprint(1000+i*100) || len(credits["entries"].([]any)) != i+1 {
			t.Fatalf("failed recipient leaked posting at %s: %v", boundary.table, credits)
		}
		notices := one.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any)
		if len(notices) != i {
			t.Fatalf("failed grant sent a message: %v", notices)
		}
		results := a.call("GET", "/api/v1/admin/credit-batches/"+batchID+"/recipients", "", 200)["data"].(map[string]any)
		encoded, _ := json.Marshal(results)
		if strings.Contains(string(encoded), "credential") || strings.Contains(string(encoded), "postgres://") {
			t.Fatal("database error leaked into result")
		}
		for _, raw := range results["items"].([]any) {
			r := raw.(map[string]any)
			if r["user_id"] == id && (r["status"] != "failed" || r["error_code"] != "recipient_unavailable" || r["ledger_id"] != nil || r["balance_after_exact"] != nil) {
				t.Fatalf("failure result must be safe and without success: %v", r)
			}
		}
		f.h.stop("worker")
		f.h.sql(fmt.Sprintf(`DROP TRIGGER batch_fail ON %s; DROP FUNCTION batch_fail()`, boundary.table))
		batchCall(t, a, "/"+batchID+"/resume", "", map[string]any{}, 200)
		f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
		waitBatch(t, a, batchID, func(b map[string]any) bool { return b["succeeded"] == float64(2) && b["failed"] == float64(0) })
		f.h.stop("worker")
		good := two.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
		if good["balance_exact"] != fmt.Sprint(1100+i*100) || len(good["entries"].([]any)) != i+2 {
			t.Fatalf("recovery re-granted successful recipient: %v", good)
		}
	}
}

func TestAdminCreditBatchAllVerifiedSnapshotExcludesLaterAndInFlightVerification(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "cohort-owner@example.test")
	oneID := one.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	late := newIdentityClient(t, f.server.URL)
	late.call("POST", "/api/v1/auth/register", `{"email":"late-cohort@example.test","password":"correct horse battery staple"}`, 201)
	token := f.token()
	conn, err := pgx.Connect(context.Background(), f.h.databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	tx, err := conn.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(context.Background(), `INSERT INTO users(id,email,login_method,google_subject,email_verified_at,created_at) VALUES('inflight-cohort','inflight@example.test','google','inflight',now(),now());INSERT INTO credit_accounts(user_id) VALUES('inflight-cohort')`); err != nil {
		t.Fatal(err)
	}
	// Commit later sequence values while the earlier verification is in flight.
	// A timestamp or sequence upper bound alone would admit that in-flight user.
	f.h.sql(`INSERT INTO users(id,email,login_method,google_subject,email_verified_at,created_at)
		SELECT 'cohort-'||lpad(n::text,4,'0'),'cohort-'||n||'@example.test','google','cohort-'||n,now(),now() FROM generate_series(1,205) n;
		INSERT INTO credit_accounts(user_id) SELECT id FROM users WHERE id LIKE 'cohort-%'`)
	a := atlasAdmin(t, f)
	input := map[string]any{"audience": "all_verified", "amount": 100, "reason": "Snapshot awal"}
	b := batchCall(t, a, "", "all-cohort", input, 201)["data"].(map[string]any)
	if b["snapshot_done"] != false || b["status"] != "snapshotting" {
		t.Fatalf("HTTP must enqueue, not materialize an unbounded audience: %v", b)
	}
	if err = tx.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Same application-clock instant deliberately defeats a timestamp-only cut.
	late.call("POST", "/api/v1/auth/verify", jsonInput(map[string]any{"token": token}), 200)
	f.h.sql(`UPDATE users SET access_frozen=true,payments_blocked=true WHERE id='cohort-0001'`)
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	id := b["id"].(string)
	done := waitBatch(t, a, id, func(b map[string]any) bool { return b["status"] == "completed" })
	if done["total"] != float64(206) || done["succeeded"] != float64(206) || done["remaining"] != float64(0) {
		t.Fatalf("audience changed during staging/verification: %v", done)
	}
	seen := map[string]bool{}
	cursor := ""
	pages := 0
	for {
		page := a.call("GET", "/api/v1/admin/credit-batches/"+id+"/recipients?cursor="+url.QueryEscape(cursor), "", 200)["data"].(map[string]any)
		items := page["items"].([]any)
		if len(items) > 50 {
			t.Fatal("unbounded result page")
		}
		for _, raw := range items {
			r := raw.(map[string]any)
			uid := r["user_id"].(string)
			if seen[uid] || uid == "inflight-cohort" || r["status"] != "success" {
				t.Fatalf("duplicate, late or unsuccessful recipient: %v", r)
			}
			seen[uid] = true
		}
		pages++
		cursor = page["next_cursor"].(string)
		if cursor == "" {
			break
		}
	}
	if len(seen) != 206 || pages != 5 || !seen[oneID] || !seen["cohort-0001"] {
		t.Fatalf("snapshot lost recipients across pages: %d recipients, %d pages", len(seen), pages)
	}
	assertRegistrationBonus(t, late)
	credits := one.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "1100" {
		t.Fatalf("snapshot owner was not granted: %v", credits)
	}
	// Retrying all does not resnapshot the newly verified users.
	batchCall(t, a, "", "all-cohort", input, 200)
}

func TestAdminCreditBatchSnapshotResumesAfterCrashAndDatabaseRestart(t *testing.T) {
	f := newIdentityFixture(t)
	a := atlasAdmin(t, f)
	f.h.sql(`INSERT INTO users(id,email,login_method,google_subject,email_verified_at,created_at)
		SELECT 'stage-'||lpad(n::text,4,'0'),'stage-'||n||'@example.test','google','stage-'||n,now(),now() FROM generate_series(1,205) n;
		INSERT INTO credit_accounts(user_id) SELECT id FROM users;
		CREATE FUNCTION snapshot_pause() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.user_id='stage-0101' THEN PERFORM pg_advisory_xact_lock(212101); END IF; RETURN NEW; END $$;
		CREATE TRIGGER snapshot_pause BEFORE INSERT ON admin_credit_batch_recipients FOR EACH ROW EXECUTE FUNCTION snapshot_pause()`)
	conn, err := pgx.Connect(context.Background(), f.h.databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	if _, err = conn.Exec(context.Background(), `SELECT pg_advisory_lock(212101)`); err != nil {
		t.Fatal(err)
	}
	input := map[string]any{"audience": "all_verified", "amount": 100, "reason": "Snapshot restart"}
	b := batchCall(t, a, "", "stage-restart", input, 201)["data"].(map[string]any)
	id := b["id"].(string)
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	waitBatchFault(t, f)
	progress := a.call("GET", "/api/v1/admin/credit-batches/"+id, "", 200)["data"].(map[string]any)
	if progress["total"] != float64(100) || progress["snapshot_done"] != false {
		t.Fatalf("snapshot was not staged with durable partial progress: %v", progress)
	}
	killBatchWorker(t, f.h, "worker")
	conn.Close(context.Background())
	f.restart()
	a.base = f.server.URL
	late := verifiedOwner(t, f, "stage-late@example.test")
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	done := waitBatch(t, a, id, func(b map[string]any) bool { return b["status"] == "completed" })
	if done["total"] != float64(205) || done["succeeded"] != float64(205) {
		t.Fatalf("snapshot retry duplicated or lost recipients: %v", done)
	}
	assertRegistrationBonus(t, late)
	batchCall(t, a, "", "stage-restart", input, 200)
}

func TestAdminCreditBatchSilentSignedBalanceOverflowAndAutomaticRecovery(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "batch-debt@example.test")
	one.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := one.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	two := verifiedOwner(t, f, "batch-overflow@example.test")
	twoID := two.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	f.h.sql(fmt.Sprintf(`UPDATE credit_accounts SET balance=CASE WHEN user_id='%s' THEN -500 ELSE 9223372036854775807 END`, id))
	a := atlasAdmin(t, f)
	b := batchCall(t, a, "", "signed-batch", map[string]any{"audience": "selected", "user_ids": []string{id, twoID}, "amount": 200, "reason": "Saldo bertanda"}, 201)["data"].(map[string]any)
	batchID := b["id"].(string)
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	waitBatch(t, a, batchID, func(b map[string]any) bool { return b["succeeded"] == float64(1) && b["failed"] == float64(1) })
	credits := one.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "-300" || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("signed addition discarded debt/history: %v", credits)
	}
	results := a.call("GET", "/api/v1/admin/credit-batches/"+batchID+"/recipients", "", 200)["data"].(map[string]any)["items"].([]any)
	for _, raw := range results {
		r := raw.(map[string]any)
		if r["user_id"] == twoID && (r["error_code"] != "credit_balance_overflow" || r["balance_after_exact"] != nil) {
			t.Fatalf("overflow must not pretend success: %v", r)
		}
	}
	notices := one.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any)
	if len(notices) != 0 {
		t.Fatal("silent grant sent a message")
	}
	// Recover without an HTTP resume: restart picks up the persisted backoff.
	f.h.stop("worker")
	f.h.sql(fmt.Sprintf(`UPDATE credit_accounts SET balance=9007199254740991 WHERE user_id='%s'`, twoID))
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	waitBatch(t, a, batchID, func(b map[string]any) bool { return b["status"] == "completed" && b["failed"] == float64(0) })
	credits = two.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "9007199254741191" || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("recovery rounded or duplicated balance: %v", credits)
	}
	results = a.call("GET", "/api/v1/admin/credit-batches/"+batchID+"/recipients", "", 200)["data"].(map[string]any)["items"].([]any)
	for _, raw := range results {
		r := raw.(map[string]any)
		if r["user_id"] == twoID && (r["balance_after_exact"] != "9007199254741191" || r["attempts"] != float64(2)) {
			t.Fatalf("recovered result must preserve exact balance: %v", r)
		}
	}
}

func waitBatch(t *testing.T, a *identityClient, id string, predicate func(map[string]any) bool) map[string]any {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	var result map[string]any
	for time.Now().Before(deadline) {
		result = a.call("GET", "/api/v1/admin/credit-batches/"+id, "", 200)["data"].(map[string]any)
		if predicate(result) {
			return result
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("batch did not reach expected progress: %v", result)
	return nil
}

func TestAdminCreditBatchWorkerPostsMessagesAndPersistsPaginatedResults(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "batch-worker@example.test")
	one.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := one.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	input := map[string]any{"audience": "selected", "user_ids": []string{id, id}, "amount": 200, "reason": "Privat", "title": "Bonus <img src=x>", "body": "Terima kasih\n<script>teks</script>"}
	b := batchCall(t, a, "", "worker-batch", input, 201)["data"].(map[string]any)
	batchID := b["id"].(string)
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	completed := waitBatch(t, a, batchID, func(b map[string]any) bool { return b["status"] == "completed" })
	if completed["total"] != float64(1) || completed["succeeded"] != float64(1) || completed["failed"] != float64(0) || completed["remaining"] != float64(0) {
		t.Fatalf("wrong progress: %v", completed)
	}
	results := a.call("GET", "/api/v1/admin/credit-batches/"+batchID+"/recipients", "", 200)["data"].(map[string]any)
	items := results["items"].([]any)
	if len(items) != 1 || results["next_cursor"] != "" {
		t.Fatalf("one result per unique recipient: %v", results)
	}
	item := items[0].(map[string]any)
	if item["user_id"] != id || item["status"] != "success" || item["balance_after_exact"] != "1200" || item["ledger_id"] == "" || item["attempts"] != float64(1) {
		t.Fatalf("durable recipient result: %v", item)
	}
	credits := one.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "1200" || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("posting missing or duplicated: %v", credits)
	}
	notices := one.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any)
	if len(notices) != 1 || notices[0].(map[string]any)["title"] != input["title"] || notices[0].(map[string]any)["body"] != input["body"] {
		t.Fatalf("only explicit message should be sent once: %v", notices)
	}
	audits := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
	createdAudit, recipientAudit := false, false
	for _, raw := range audits {
		event := raw.(map[string]any)
		if event["action"] == "admin_credit_batch_created" && event["target"] == batchID && event["reason"] == "Privat" {
			createdAudit = true
		}
		if event["action"] == "admin_credit_batch_recipient_granted" && event["target"] == batchID+"/"+id && event["reason"] == "Privat" {
			recipientAudit = true
		}
	}
	if !createdAudit || !recipientAudit {
		t.Fatalf("batch and recipient audit must remain traceable: %v", audits)
	}
	encoded, _ := json.Marshal(audits)
	if strings.Contains(string(encoded), "img") || strings.Contains(string(encoded), "script") {
		t.Fatal("audit dumped the user-facing message")
	}
	f.h.stop("worker")
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	batchCall(t, a, "", "worker-batch", input, 200)
	batchCall(t, a, "/"+batchID+"/resume", "", map[string]any{}, 200)
	time.Sleep(300 * time.Millisecond)
	read := a.call("GET", "/api/v1/admin/credit-batches/"+batchID+"/recipients", "", 200)["data"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if read["ledger_id"] != item["ledger_id"] || read["attempts"] != float64(1) {
		t.Fatalf("restart/resume reprocessed success: %v", read)
	}
}

func TestAdminCreditBatchSelectedSnapshotDeduplicatesAndRecoversSubmission(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "batch-one@example.test")
	two := verifiedOwner(t, f, "batch-two@example.test")
	oneID := one.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	twoID := two.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	input := map[string]any{"audience": "selected", "user_ids": []string{twoID, oneID, twoID}, "amount": 250, "reason": "Promosi batch"}
	batchCall(t, one, "", "forbidden", input, 401)
	created := batchCall(t, a, "", "selected-batch", input, 201)["data"].(map[string]any)
	if created["total"] != float64(2) || created["remaining"] != float64(2) || created["succeeded"] != float64(0) || created["failed"] != float64(0) {
		t.Fatalf("selected snapshot must contain each recipient exactly once: %v", created)
	}
	assertRegistrationBonus(t, one)
	input["user_ids"] = []string{oneID, twoID}
	retry := batchCall(t, a, "", "selected-batch", input, 200)["data"].(map[string]any)
	if retry["id"] != created["id"] {
		t.Fatal("retry created a second batch")
	}
	input["amount"] = 251
	batchCall(t, a, "", "selected-batch", input, 409)
	read := a.call("GET", "/api/v1/admin/credit-batches/"+created["id"].(string), "", 200)["data"].(map[string]any)
	if read["total"] != float64(2) || read["reason"] != "Promosi batch" {
		t.Fatalf("snapshot and reason must be durable: %v", read)
	}
}

func TestAdminCreditBatchBoundedSelectedInputAcceptsThousandIDs(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "batch-size@example.test")
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	ids := make([]string, 1000)
	for i := range ids {
		ids[i] = id
	}
	input := map[string]any{"audience": "selected", "user_ids": ids, "amount": 1, "reason": "Bounded input", "title": "Message", "body": strings.Repeat("x", 4000)}
	b := batchCall(t, a, "", "thousand-ids", input, 201)["data"].(map[string]any)
	if b["total"] != float64(1) {
		t.Fatalf("full input was not deduplicated: %v", b)
	}
	input["user_ids"] = append(ids, id)
	batchCall(t, a, "", "too-many-ids", input, 400)
}

func TestAdminCreditBatchEmptyAudienceCreationRollbackAndHistoryPagination(t *testing.T) {
	f := newIdentityFixture(t)
	a := atlasAdmin(t, f)
	initial := a.call("GET", "/api/v1/admin/credit-batches", "", 200)["data"].(map[string]any)
	if len(initial["items"].([]any)) != 0 {
		t.Fatal("unexpected initial batch history")
	}
	f.h.sql(`CREATE FUNCTION reject_batch_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='admin_credit_batch_created' THEN RAISE EXCEPTION 'sensitive creation failure'; END IF; RETURN NEW; END $$;
		CREATE TRIGGER reject_batch_audit BEFORE INSERT ON admin_audit FOR EACH ROW EXECUTE FUNCTION reject_batch_audit()`)
	input := map[string]any{"audience": "all_verified", "amount": 1, "reason": "Empty audience"}
	batchCall(t, a, "", "empty-batch", input, 503)
	after := a.call("GET", "/api/v1/admin/credit-batches", "", 200)["data"].(map[string]any)
	if len(after["items"].([]any)) != 0 {
		t.Fatalf("failed creation left durable partial action: %v", after)
	}
	f.h.sql(`DROP TRIGGER reject_batch_audit ON admin_audit;DROP FUNCTION reject_batch_audit()`)
	b := batchCall(t, a, "", "empty-batch", input, 201)["data"].(map[string]any)
	batchID := b["id"].(string)
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	done := waitBatch(t, a, batchID, func(b map[string]any) bool { return b["status"] == "completed" })
	if done["total"] != float64(0) || done["succeeded"] != float64(0) || done["remaining"] != float64(0) {
		t.Fatalf("empty audience progress: %v", done)
	}
	results := a.call("GET", "/api/v1/admin/credit-batches/"+batchID+"/recipients", "", 200)["data"].(map[string]any)
	if len(results["items"].([]any)) != 0 || results["next_cursor"] != "" {
		t.Fatalf("empty audience has results: %v", results)
	}
	f.h.stop("worker")
	c := verifiedOwner(t, f, "history-batches@example.test")
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	want := map[string]bool{batchID: true}
	for i := range 53 {
		created := batchCall(t, a, "", fmt.Sprintf("history-%d", i), map[string]any{"audience": "selected", "user_ids": []string{id}, "amount": 1, "reason": "History page"}, 201)["data"].(map[string]any)
		want[created["id"].(string)] = true
	}
	seen := map[string]bool{}
	cursor := ""
	pages := 0
	for {
		page := a.call("GET", "/api/v1/admin/credit-batches?cursor="+url.QueryEscape(cursor), "", 200)["data"].(map[string]any)
		items := page["items"].([]any)
		if len(items) > 50 {
			t.Fatal("batch history page is unbounded")
		}
		for _, raw := range items {
			b := raw.(map[string]any)
			id := b["id"].(string)
			if seen[id] || !want[id] {
				t.Fatalf("duplicate or unknown history item: %v", b)
			}
			seen[id] = true
		}
		pages++
		cursor = page["next_cursor"].(string)
		if cursor == "" {
			break
		}
	}
	if len(seen) != 54 || pages != 2 {
		t.Fatalf("history pagination lost equal-timestamp actions: %d actions, %d pages", len(seen), pages)
	}
	a.call("GET", "/api/v1/admin/credit-batches?cursor=missing", "", 400)
	c.call("GET", "/api/v1/admin/credit-batches", "", 401)
}
