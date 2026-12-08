package tests

import (
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/webhook"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWebhookSecretCanBeRotatedOnceWithoutReadbackOrCrossOwnerAccess(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-secret@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	path := "/api/v1/dashboard/merchants/" + m["id"].(string) + "/webhook-secret"
	first := c.call("POST", path, `{}`, 200)["data"].(map[string]any)["secret"].(string)
	second := c.call("POST", path, `{}`, 200)["data"].(map[string]any)["secret"].(string)
	if len(first) < 32 || len(second) < 32 || first == second {
		t.Fatal("rotation must return a fresh usable secret")
	}
	read := jsonInput(c.call("GET", "/api/v1/dashboard/merchants", "", 200))
	if strings.Contains(read, first) || strings.Contains(read, second) {
		t.Fatal("configuration reads exposed a secret")
	}
	other := verifiedOwner(t, f, "other-webhook@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	other.call("POST", path, `{}`, 404)
}

type receivedWebhook struct{ body, id, timestamp, signature string }

func webhookWorker(t *testing.T, f *identityFixture, timeout ...time.Duration) *webhook.Worker {
	t.Helper()
	credentials, err := merchant.New(f.pool, fixtureEncryptionKey)
	if err != nil {
		t.Fatal(err)
	}
	config := webhook.Config{Concurrency: 1, Transport: http.DefaultTransport}
	if len(timeout) > 0 {
		config.Timeout = timeout[0]
	}
	return webhook.NewWorker(f.pool, credentials, func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }, config)
}

func webhookEvents(c *identityClient, id string) []any {
	return c.call("GET", "/api/v1/dashboard/transactions/"+id+"/events", "", 200)["data"].([]any)
}

// A controlled receiver follows the published wire contract, not the sender's helpers.
func validWebhook(secret string, request receivedWebhook, now time.Time) bool {
	timestamp, err := strconv.ParseInt(request.timestamp, 10, 64)
	if err != nil || now.Unix()-timestamp > 300 || timestamp-now.Unix() > 300 {
		return false
	}
	if !strings.HasPrefix(request.signature, "v1=") {
		return false
	}
	digest, err := hex.DecodeString(strings.TrimPrefix(request.signature, "v1="))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = io.WriteString(mac, request.timestamp+"."+request.body)
	var event struct {
		ID string `json:"id"`
	}
	return json.Unmarshal([]byte(request.body), &event) == nil && event.ID == request.id && hmac.Equal(mac.Sum(nil), digest)
}

func TestWebhookSignsImmutableBodyRetriesAndPersistsHistoryAcrossRestart(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "delivery@example.test")
	var mu sync.Mutex
	requests := []receivedWebhook{}
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		requests = append(requests, receivedWebhook{string(body), r.Header.Get("X-Atlas-Event-Id"), r.Header.Get("X-Atlas-Timestamp"), r.Header.Get("X-Atlas-Signature")})
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("incorrect webhook request")
		}
		if len(requests) == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(204)
		}
	}))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL + "/receive?credential=private-url-token"
	m := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	secret := c.call("POST", "/api/v1/dashboard/merchants/"+m["id"].(string)+"/webhook-secret", `{}`, 200)["data"].(map[string]any)["secret"].(string)
	p := paymentCall(t, c, "webhook", map[string]any{"merchant_code": "toko-01_A", "amount": 25100, "reference_id": "order-界", "metadata": map[string]any{"order": 7}}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	event := webhookEvents(c, id)[0].(map[string]any)
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	run := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	if run["status"] != "pending" || run["attempts"] != float64(1) {
		t.Fatalf("failed delivery not scheduled: %v", run)
	}
	f.clock.Add(int64(9 * time.Second))
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.restart()
	c.base = f.server.URL
	f.clock.Add(int64(time.Second))
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("retry schedule/restart: %d requests", len(requests))
	}
	for _, request := range requests {
		if request.body != event["body"] || request.id != event["id"] || !validWebhook(secret, request, time.Unix(0, f.clock.Load())) {
			t.Fatal("invalid signature or changed event bytes")
		}
		if validWebhook("wrong-secret", request, time.Unix(0, f.clock.Load())) || validWebhook(secret, receivedWebhook{request.body + " ", request.id, request.timestamp, request.signature}, time.Unix(0, f.clock.Load())) || validWebhook(secret, request, time.Unix(0, f.clock.Load()).Add(6*time.Minute)) {
			t.Fatal("receiver accepted invalid/tampered/stale webhook")
		}
	}
	if requests[0].timestamp == requests[1].timestamp || requests[0].signature == requests[1].signature {
		t.Fatal("retry reused signing timestamp")
	}
	events := webhookEvents(c, id)
	run = events[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	attempts := run["history"].([]any)
	if run["status"] != "delivered" || len(attempts) != 2 || attempts[0].(map[string]any)["http_status"] != float64(503) || attempts[1].(map[string]any)["http_status"] != float64(204) {
		t.Fatalf("delivery history: %v", run)
	}
	encoded, _ := json.Marshal(events)
	if strings.Contains(string(encoded), "private-url-token") || strings.Contains(string(encoded), secret) {
		t.Fatal("delivery logs leaked credentials")
	}
	assertRegistrationBonus(t, c)
}

func TestWebhookConfigurationRepairDoesNotBackfillOrExtendDeadline(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-config@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	path := "/api/v1/dashboard/merchants/" + m["id"].(string)
	p := paymentCall(t, c, "no-url", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	var requests []receivedWebhook
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests = append(requests, receivedWebhook{string(body), r.Header.Get("X-Atlas-Event-Id"), r.Header.Get("X-Atlas-Timestamp"), r.Header.Get("X-Atlas-Signature")})
		w.WriteHeader(500)
	}))
	defer receiver.Close()
	c.call("PATCH", path, jsonInput(map[string]any{"webhook_url": receiver.URL + "/old"}), 200)
	worker := webhookWorker(t, f)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	events := webhookEvents(c, p["id"].(string))
	if len(requests) != 0 || events[0].(map[string]any)["delivery_runs"] != float64(0) || len(events[0].(map[string]any)["runs"].([]any)) != 0 {
		t.Fatal("URL addition backfilled historical event")
	}
	p = paymentCall(t, c, "with-url", map[string]any{"merchant_code": "toko-01_A", "amount": 101}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	firstRun := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	c.call("PATCH", path, `{"webhook_url":""}`, 200)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 {
		t.Fatal("removed URL still used old destination")
	}
	c.call("PATCH", path, jsonInput(map[string]any{"webhook_url": receiver.URL + "/new"}), 200)
	secret := c.call("POST", path+"/webhook-secret", `{}`, 200)["data"].(map[string]any)["secret"].(string)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 || !validWebhook(secret, requests[1], time.Unix(0, f.clock.Load())) {
		t.Fatal("repair did not use latest secret")
	}
	// Remaining intervals are 20,40,80,160,320,640,1280 seconds. No early
	// retry, and the ninth failure schedules the deadline, not another request.
	for _, seconds := range []int{20, 40, 80, 160, 320, 640, 1280} {
		before := len(requests)
		f.clock.Add(int64(time.Duration(seconds-1) * time.Second))
		if err := worker.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
		if len(requests) != before {
			t.Fatal("retry started before exponential due time")
		}
		f.clock.Add(int64(time.Second))
		if err := worker.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
		if len(requests) != before+1 {
			t.Fatal("due retry was not sent")
		}
	}
	f.clock.Add(int64(time.Hour))
	f.restart()
	c.base = f.server.URL
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	run := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	if len(requests) != 9 || run["status"] != "failed" || run["deadline"] != firstRun["deadline"] {
		t.Fatalf("deadline restarted/extended: %v requests=%d", run, len(requests))
	}
	history := run["history"].([]any)
	if history[0].(map[string]any)["destination"] != receiver.URL+"/old" || history[1].(map[string]any)["destination"] != receiver.URL+"/new" || history[0].(map[string]any)["configuration_version"] == history[1].(map[string]any)["configuration_version"] {
		t.Fatal("configuration version/destination missing")
	}
	// Catch-up transitions retain their logical event times. After a long
	// outage, old verifying/expired events must not gain fresh retry windows.
	if err := payment.New(f.pool, "", func() time.Time { return time.Unix(0, f.clock.Load()) }).AdvanceDeadlines(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	for range 6 {
		if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if len(requests) != 9 {
		t.Fatal("overdue lifecycle events got a new delivery window")
	}
}

func TestWebhookProductionWorkerDeliversWithoutCallingPrivateDestinations(t *testing.T) {
	f := newIdentityFixture(t)
	f.clock.Store(time.Now().UTC().Add(-20 * time.Minute).UnixNano())
	c := verifiedOwner(t, f, "production-webhook@example.test")
	var calls atomic.Int64
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(204) }))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	p := paymentCall(t, c, "private-destination", map[string]any{"merchant_code": "toko-01_A", "amount": 1}, 201)["data"].(map[string]any)
	// Exercise production webhook delivery without giving the real provider
	// adapter active work. All domain transitions use the controlled local clock.
	f.clock.Store(time.Now().UTC().UnixNano())
	if err := payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }).AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY="+fixtureEncryptionKey)
	defer f.h.stop("worker")
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		run := webhookEvents(c, p["id"].(string))[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
		if len(run["history"].([]any)) > 0 {
			attempt := run["history"].([]any)[0].(map[string]any)
			if attempt["outcome"] == "sending" {
				time.Sleep(100 * time.Millisecond)
				continue
			}
			if attempt["outcome"] != "network_error" || calls.Load() != 0 {
				t.Fatalf("unsafe production delivery: %v calls=%d", attempt, calls.Load())
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("production worker did not process the persisted webhook")
}

func TestWebhookCrashAfterReceiverAcceptanceRetriesSameEventWithoutChargingAgain(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-crash@example.test")
	seen := map[string]bool{}
	var count, effects int
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		id := r.Header.Get("X-Atlas-Event-Id")
		if !seen[id] {
			effects++
			seen[id] = true
		}
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	p := paymentCall(t, c, "crash", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	// A failed result commit models process loss after the receiver committed.
	f.h.sql(`CREATE FUNCTION reject_webhook_finish() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture result lost'; END $$; CREATE TRIGGER reject_webhook_finish BEFORE UPDATE ON webhook_attempts FOR EACH ROW EXECUTE FUNCTION reject_webhook_finish()`)
	if err := webhookWorker(t, f).Poll(context.Background()); err == nil {
		t.Fatal("result persistence failure hidden")
	}
	f.h.sql(`DROP TRIGGER reject_webhook_finish ON webhook_attempts; DROP FUNCTION reject_webhook_finish()`)
	f.restart()
	c.base = f.server.URL
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("unexpired lease claimed twice")
	}
	f.clock.Add(int64(31 * time.Second))
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	run := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	if count != 2 || effects != 1 || run["status"] != "delivered" || run["history"].([]any)[0].(map[string]any)["outcome"] != "interrupted" {
		t.Fatalf("crash recovery/receiver dedup: %v count=%d effects=%d", run, count, effects)
	}
	assertRegistrationBonus(t, c)
}

func TestWebhookRecordsTimeoutLostResponseRedirectAndConcurrentLease(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-errors@example.test")
	var calls atomic.Int64
	entered, release := make(chan struct{}, 1), make(chan struct{})
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			entered <- struct{}{}
			<-release
			w.WriteHeader(204)
		case 2:
			connection, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = connection.Close()
			}
		default:
			w.Header().Set("Location", "/must-not-follow")
			w.WriteHeader(302)
		}
	}))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	p := paymentCall(t, c, "errors", map[string]any{"merchant_code": "toko-01_A", "amount": 1}, 201)["data"].(map[string]any)
	finished := make(chan error, 1)
	go func() { finished <- webhookWorker(t, f, 100*time.Millisecond).Poll(context.Background()) }()
	<-entered
	// Other workers and dashboard requests progress while receiver I/O blocks.
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	close(release)
	for _, gap := range []time.Duration{10 * time.Second, 20 * time.Second} {
		f.clock.Add(int64(gap))
		if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	run := webhookEvents(c, p["id"].(string))[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	history := run["history"].([]any)
	if calls.Load() != 3 || len(history) != 3 || history[0].(map[string]any)["outcome"] != "timeout" || history[1].(map[string]any)["outcome"] != "network_error" || history[2].(map[string]any)["http_status"] != float64(302) || run["status"] != "pending" {
		t.Fatalf("errors or redirect mishandled: %v calls=%d", run, calls.Load())
	}
	// A request begun just before the deadline cannot extend the run by its timeout.
	deadline, _ := time.Parse(time.RFC3339Nano, run["deadline"].(string))
	f.clock.Store(deadline.UnixNano())
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatal("attempt started at exclusive deadline")
	}
}

func TestWebhookCreationOutboxIsAtomic(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-create-atomic@example.test")
	input := merchantInput()
	input["webhook_url"] = "https://receiver.example.test"
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	f.h.sql(`CREATE FUNCTION reject_webhook_run() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture outbox unavailable'; END $$; CREATE TRIGGER reject_webhook_run BEFORE INSERT ON webhook_runs FOR EACH ROW EXECUTE FUNCTION reject_webhook_run()`)
	paymentCall(t, c, "atomic-event", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 503)
	if items := c.call("GET", "/api/v1/dashboard/transactions", "", 200)["data"].(map[string]any)["items"].([]any); len(items) != 0 {
		t.Fatal("creation escaped failed outbox commit")
	}
	f.h.sql(`DROP TRIGGER reject_webhook_run ON webhook_runs; DROP FUNCTION reject_webhook_run()`)
	p := paymentCall(t, c, "atomic-event", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	events := webhookEvents(c, p["id"].(string))
	if len(events) != 1 || len(events[0].(map[string]any)["runs"].([]any)) != 1 {
		t.Fatal("retry did not restore exactly one event/run")
	}
	assertRegistrationBonus(t, c)
}

func TestWebhookReceiverIgnoresOutOfOrderEvents(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-order@example.test")
	var secret string
	var latest atomic.Int64
	entered, release := make(chan struct{}, 1), make(chan struct{})
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		req := receivedWebhook{string(body), r.Header.Get("X-Atlas-Event-Id"), r.Header.Get("X-Atlas-Timestamp"), r.Header.Get("X-Atlas-Signature")}
		if !validWebhook(secret, req, time.Unix(0, f.clock.Load())) {
			t.Error("invalid delivery signature")
			w.WriteHeader(400)
			return
		}
		var event struct {
			Payment struct {
				StatusVersion int `json:"status_version"`
			} `json:"atlas"`
		}
		_ = json.Unmarshal(body, &event)
		if event.Payment.StatusVersion == 1 {
			entered <- struct{}{}
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		if int64(event.Payment.StatusVersion) > latest.Load() {
			latest.Store(int64(event.Payment.StatusVersion))
		}
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL
	m := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	secret = c.call("POST", "/api/v1/dashboard/merchants/"+m["id"].(string)+"/webhook-secret", `{}`, 200)["data"].(map[string]any)["secret"].(string)
	p := paymentCall(t, c, "event-order", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	worker := webhookWorker(t, f)
	finished := make(chan error, 1)
	go func() { finished <- worker.Poll(context.Background()) }()
	<-entered
	connection := m["connection"].(map[string]any)["id"].(string)
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "paid-01")}})
	}))
	defer providerServer.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, providerServer.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if latest.Load() != 2 {
		t.Fatal("success event missing")
	}
	releaseOnce.Do(func() { close(release) })
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	if latest.Load() != 2 {
		t.Fatal("late pending event rewound receiver")
	}
	for i, e := range webhookEvents(c, p["id"].(string)) {
		var body map[string]any
		if err := json.Unmarshal([]byte(e.(map[string]any)["body"].(string)), &body); err != nil {
			t.Fatal(err)
		}
		if body["contract_version"] != float64(2) || body["atlas"].(map[string]any)["status_version"] != float64(i+1) || body["occurred_at"] == nil {
			t.Fatal("event contract missing")
		}
	}
}

func TestWebhookSettlementOutboxRollsBackFeesAndEvidence(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-settle-atomic@example.test")
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL
	m := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	p := paymentCall(t, c, "atomic-settlement", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	connection := m["connection"].(map[string]any)["id"].(string)
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "paid-01")}})
	}))
	defer providerServer.Close()
	f.h.sql(`CREATE FUNCTION reject_webhook_run() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture outbox unavailable'; END $$; CREATE TRIGGER reject_webhook_run BEFORE INSERT ON webhook_runs FOR EACH ROW EXECUTE FUNCTION reject_webhook_run()`)
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, providerServer.URL).Poll(context.Background()); err == nil {
		t.Fatal("failed settlement outbox must roll back")
	}
	assertRegistrationBonus(t, c)
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)["status"]; got != "pending" {
		t.Fatal("status escaped rollback")
	}
	if len(webhookEvents(c, id)) != 1 {
		t.Fatal("success event escaped rollback")
	}
	f.h.sql(`DROP TRIGGER reject_webhook_run ON webhook_runs; DROP FUNCTION reject_webhook_run()`)
	f.clock.Add(int64(31 * time.Second))
	if err := settlementWorker(t, f, providerServer.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if len(webhookEvents(c, id)) != 2 {
		t.Fatal("rollback/retry duplicated domain event")
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(874) || len(credits["entries"].([]any)) != 2 {
		t.Fatal("delivery affected settlement accounting")
	}
}

func TestWebhookTimeoutIsBoundedByRemainingWindow(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-last-attempt@example.test")
	var deadline time.Time
	var calls atomic.Int64
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		calls.Add(1)
		f.clock.Store(deadline.UnixNano())
		<-r.Context().Done()
	}))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	p := paymentCall(t, c, "last-attempt", map[string]any{"merchant_code": "toko-01_A", "amount": 1}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	run := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	deadline, _ = time.Parse(time.RFC3339Nano, run["deadline"].(string))
	f.clock.Store(deadline.Add(-200 * time.Millisecond).UnixNano())
	started := time.Now()
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if time.Since(started) > 2*time.Second {
		t.Fatal("default 10s timeout extended the remaining 200ms window")
	}
	run = webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	if run["status"] != "failed" || run["history"].([]any)[0].(map[string]any)["outcome"] != "timeout" {
		t.Fatalf("last attempt did not end at original deadline: %v", run)
	}
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatal("retried after the deadline")
	}
}
