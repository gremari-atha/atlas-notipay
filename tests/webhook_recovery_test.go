package tests

import (
	"atlas-notipay/internal/provider"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWebhookReplayAuthorizesEventOwnerAndRejectsConflictingOrInvalidKeys(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "replay-owner@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	p := paymentCall(t, c, "first", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	q := paymentCall(t, c, "second", map[string]any{"merchant_code": "toko-01_A", "amount": 101}, 201)["data"].(map[string]any)
	id, secondID := p["id"].(string), q["id"].(string)
	eventID := webhookEvents(c, id)[0].(map[string]any)["id"].(string)
	secondEvent := webhookEvents(c, secondID)[0].(map[string]any)["id"].(string)
	other := verifiedOwner(t, f, "replay-other@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	replayWebhook(t, other, id, eventID, "foreign", 404)
	replayWebhook(t, c, secondID, eventID, "mismatched-payment", 404)
	replayWebhook(t, c, id, "missing", "missing-event", 404)
	for _, key := range []string{"", "   ", strings.Repeat("k", 129)} {
		replayWebhook(t, c, id, eventID, key, 400)
	}
	path := "/api/v1/dashboard/transactions/" + id + "/events/" + eventID + "/replay"
	c.call("GET", path, "", 405)
	r, _ := http.NewRequest("POST", c.base+path, nil)
	r.Header.Set("Idempotency-Key", "csrf")
	response, err := c.http.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 403 {
		t.Fatal("replay accepted missing Origin")
	}
	// Blokir transaksi and Merchant archival must not prevent recovery.
	f.h.sql(`UPDATE users SET payments_blocked=true WHERE email='replay-owner@example.test'`)
	c.call("POST", "/api/v1/dashboard/merchants/"+m["id"].(string)+"/archive", `{}`, 200)
	replayWebhook(t, c, id, eventID, "bound", 201)
	replayWebhook(t, c, secondID, secondEvent, "bound", 409)
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='replay-owner@example.test'`)
	replayWebhook(t, c, id, eventID, "bound", 403)
	assertRegistrationBonus(t, other)
}

func TestWebhookReplayAndRotationDoNotRepeatSettlementFeesOrConsumeProviderEvidenceAgain(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "replay-financial@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	p := paymentCall(t, c, "paid", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	connection := m["connection"].(map[string]any)["id"].(string)
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "replay-paid-01")}})
	}))
	defer providerServer.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, providerServer.URL)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	before := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)
	credits := c.call("GET", "/api/v1/credits", "", 200)
	if before["status"] != "success" || credits["data"].(map[string]any)["balance"] != float64(874) {
		t.Fatal("fixture not settled with one fee")
	}
	var mu sync.Mutex
	received := []receivedWebhook{}
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		received = append(received, receivedWebhook{string(body), r.Header.Get("X-Atlas-Event-Id"), r.Header.Get("X-Atlas-Timestamp"), r.Header.Get("X-Atlas-Signature")})
		mu.Unlock()
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	path := "/api/v1/dashboard/merchants/" + m["id"].(string)
	c.call("PATCH", path, jsonInput(map[string]any{"webhook_url": receiver.URL}), 200)
	secret := c.call("POST", path+"/webhook-secret", `{}`, 200)["data"].(map[string]any)["secret"].(string)
	events := webhookEvents(c, id)
	for i, raw := range events {
		event := raw.(map[string]any)
		replayWebhook(t, c, id, event["id"].(string), fmt.Sprintf("event-%d", i), 201)
		if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	for i, request := range received {
		if !validWebhook(secret, request, time.Unix(0, f.clock.Load())) || request.body != events[i].(map[string]any)["body"] {
			t.Fatal("replay did not retain status snapshot")
		}
	}
	if len(received) != 2 {
		t.Fatal("pending and success events not delivered")
	}
	mu.Unlock()
	if after := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any); jsonInput(after) != jsonInput(before) {
		t.Fatal("recovery changed payment/fee/provider evidence")
	}
	if jsonInput(c.call("GET", "/api/v1/credits", "", 200)) != jsonInput(credits) {
		t.Fatal("recovery posted additional Kredit")
	}
	// A new payment with the same total must not reuse consumed provider evidence.
	q := paymentCall(t, c, "another", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.call("GET", "/api/v1/dashboard/transactions/"+q["id"].(string), "", 200)["data"].(map[string]any)["status"] != "pending" {
		t.Fatal("recovery released consumed provider evidence")
	}
}

func TestWebhookRepairPreservesInFlightSignatureAndUsesOnlyLatestConfigurationForRetry(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "replay-inflight@example.test")
	entered, release := make(chan receivedWebhook, 1), make(chan struct{})
	var releaseOnce sync.Once
	oldReceiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		entered <- receivedWebhook{string(body), r.Header.Get("X-Atlas-Event-Id"), r.Header.Get("X-Atlas-Timestamp"), r.Header.Get("X-Atlas-Signature")}
		<-release
		w.WriteHeader(503)
	}))
	defer oldReceiver.Close()
	defer releaseOnce.Do(func() { close(release) })
	input := merchantInput()
	input["webhook_url"] = oldReceiver.URL
	m := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	path := "/api/v1/dashboard/merchants/" + m["id"].(string)
	oldSecret := c.call("POST", path+"/webhook-secret", `{}`, 200)["data"].(map[string]any)["secret"].(string)
	p := paymentCall(t, c, "inflight", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	event := webhookEvents(c, id)[0].(map[string]any)
	originalRun := event["runs"].([]any)[0].(map[string]any)
	finished := make(chan error, 1)
	go func() { finished <- webhookWorker(t, f).Poll(context.Background()) }()
	var sent receivedWebhook
	select {
	case sent = <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("request never reached old receiver")
	}
	c.call("PATCH", path, `{"webhook_url":""}`, 200)
	newSecret := c.call("POST", path+"/webhook-secret", `{}`, 200)["data"].(map[string]any)["secret"].(string)
	if !validWebhook(oldSecret, sent, time.Unix(0, f.clock.Load())) || validWebhook(newSecret, sent, time.Unix(0, f.clock.Load())) {
		t.Fatal("rotation rewrote an already sent request")
	}
	replay := replayWebhook(t, c, id, event["id"].(string), "inflight-replay", 200)["data"].(map[string]any)
	if replay["run_id"] != originalRun["id"] || replay["webhook_configured"] != false {
		t.Fatal("in-flight delivery duplicated or removed URL still ready")
	}
	releaseOnce.Do(func() { close(release) })
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	f.clock.Add(int64(10 * time.Second))
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(entered) != 0 {
		t.Fatal("deleted URL received another request")
	}
	newRequests := make(chan receivedWebhook, 2)
	newReceiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		newRequests <- receivedWebhook{string(body), r.Header.Get("X-Atlas-Event-Id"), r.Header.Get("X-Atlas-Timestamp"), r.Header.Get("X-Atlas-Signature")}
		w.WriteHeader(204)
	}))
	defer newReceiver.Close()
	c.call("PATCH", path, jsonInput(map[string]any{"webhook_url": newReceiver.URL}), 200)
	f.clock.Add(int64(10 * time.Second))
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	request := <-newRequests
	if !validWebhook(newSecret, request, time.Unix(0, f.clock.Load())) || validWebhook(oldSecret, request, time.Unix(0, f.clock.Load())) || request.id != sent.id || request.body != sent.body {
		t.Fatal("retry did not use latest configuration with original event")
	}
	run := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)[0].(map[string]any)
	history := run["history"].([]any)
	if run["deadline"] != originalRun["deadline"] || run["status"] != "delivered" || len(history) != 2 || history[0].(map[string]any)["destination"] != oldReceiver.URL || history[1].(map[string]any)["destination"] != newReceiver.URL || history[0].(map[string]any)["configuration_version"] == history[1].(map[string]any)["configuration_version"] {
		t.Fatalf("repair history lost configuration/deadline: %v", run)
	}
}

func replayWebhook(t *testing.T, c *identityClient, paymentID, eventID, key string, status int) map[string]any {
	t.Helper()
	r, err := http.NewRequest("POST", c.base+"/api/v1/dashboard/transactions/"+paymentID+"/events/"+eventID+"/replay", nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Origin", "http://atlas.example.test")
	r.Header.Set("Idempotency-Key", key)
	response, err := c.http.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if status != 0 && response.StatusCode != status {
		t.Fatalf("replay: want %d got %d: %s", status, response.StatusCode, body)
	}
	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestWebhookReplayCoalescesConcurrentRequestsAndActiveAutomaticRunWithoutExtendingWindows(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "replay-race@example.test")
	input := merchantInput()
	input["webhook_url"] = "https://receiver.example.test"
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	p := paymentCall(t, c, "automatic", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	event := webhookEvents(c, id)[0].(map[string]any)
	automatic := event["runs"].([]any)[0].(map[string]any)
	if event["webhook_configured"] != true || automatic["active"] != true {
		t.Fatal("dashboard cannot identify usable configuration/active run")
	}
	first := replayWebhook(t, c, id, event["id"].(string), "active-auto", 200)["data"].(map[string]any)
	if first["run_id"] != automatic["id"] {
		t.Fatal("active automatic delivery was duplicated")
	}
	f.clock.Add(int64(time.Hour + time.Second))
	var wg sync.WaitGroup
	results := make(chan map[string]any, 12)
	for i := range 12 {
		wg.Go(func() {
			key := "same-key"
			if i%2 == 0 {
				key = fmt.Sprintf("different-key-%d", i)
			}
			results <- replayWebhook(t, c, id, event["id"].(string), key, 0)["data"].(map[string]any)
		})
	}
	wg.Wait()
	close(results)
	runs := webhookEvents(c, id)[0].(map[string]any)["runs"].([]any)
	if len(runs) != 2 {
		t.Fatalf("concurrent replay stacked runs: %v", runs)
	}
	if runs[0].(map[string]any)["active"] != false || runs[1].(map[string]any)["active"] != true {
		t.Fatal("expired pending run still reported active")
	}
	manual := runs[1].(map[string]any)
	if manual["kind"] != "manual" || runs[0].(map[string]any)["kind"] != "automatic" {
		t.Fatal("run origins indistinguishable")
	}
	for result := range results {
		deadline, _ := time.Parse(time.RFC3339Nano, result["deadline"].(string))
		if result["run_id"] != manual["id"] || !deadline.Equal(time.Unix(0, f.clock.Load()).Add(time.Hour)) {
			t.Fatal("race produced another run/window")
		}
	}
	f.clock.Add(int64(30 * time.Minute))
	joined := replayWebhook(t, c, id, event["id"].(string), "later-click", 200)["data"].(map[string]any)
	deadline, _ := time.Parse(time.RFC3339Nano, joined["deadline"].(string))
	if joined["run_id"] != manual["id"] || !deadline.Equal(time.Unix(0, f.clock.Load()).Add(30*time.Minute)) {
		t.Fatal("active replay extended the deadline")
	}
	f.clock.Add(int64(31 * time.Minute))
	// A key bound to an old run cannot revive it; a fresh intent can start again.
	old := replayWebhook(t, c, id, event["id"].(string), "later-click", 200)["data"].(map[string]any)
	if old["run_id"] != manual["id"] {
		t.Fatal("expired intent was rebound")
	}
	fresh := replayWebhook(t, c, id, event["id"].(string), "new-window", 201)["data"].(map[string]any)
	if fresh["run_id"] == manual["id"] {
		t.Fatal("new intent could not recover after deadline")
	}
	assertRegistrationBonus(t, c)
}

func TestWebhookManualReplayDeliversOldEventWithoutURLAndRetainsIdempotencyAfterDelivery(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "replay-old@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	p := paymentCall(t, c, "old-event", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	event := webhookEvents(c, id)[0].(map[string]any)
	f.clock.Add(int64(24 * time.Hour))
	// An old event can be explicitly queued while configuration is incomplete.
	replay := replayWebhook(t, c, id, event["id"].(string), "repair-1", 201)["data"].(map[string]any)
	if replay["webhook_configured"] != false {
		t.Fatal("missing URL was reported ready")
	}
	deadline, _ := time.Parse(time.RFC3339Nano, replay["deadline"].(string))
	if !deadline.Equal(time.Unix(0, f.clock.Load()).Add(time.Hour)) {
		t.Fatal("manual window is not one hour from replay")
	}
	var received receivedWebhook
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received = receivedWebhook{string(body), r.Header.Get("X-Atlas-Event-Id"), r.Header.Get("X-Atlas-Timestamp"), r.Header.Get("X-Atlas-Signature")}
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	path := "/api/v1/dashboard/merchants/" + m["id"].(string)
	c.call("PATCH", path, jsonInput(map[string]any{"webhook_url": receiver.URL}), 200)
	secret := c.call("POST", path+"/webhook-secret", `{}`, 200)["data"].(map[string]any)["secret"].(string)
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if received.id != event["id"] || received.body != event["body"] || !validWebhook(secret, received, time.Unix(0, f.clock.Load())) {
		t.Fatal("old event was changed or signed with a stale timestamp/secret")
	}
	f.restart()
	c.base = f.server.URL
	duplicate := replayWebhook(t, c, id, event["id"].(string), "repair-1", 200)["data"].(map[string]any)
	if duplicate["run_id"] != replay["run_id"] || duplicate["deadline"] != replay["deadline"] {
		t.Fatal("lost-response retry created another run")
	}
	events := webhookEvents(c, id)
	runs := events[0].(map[string]any)["runs"].([]any)
	if len(events) != 1 || len(runs) != 1 || runs[0].(map[string]any)["kind"] != "manual" || runs[0].(map[string]any)["status"] != "delivered" {
		t.Fatalf("manual history: %v", events)
	}
	assertRegistrationBonus(t, c)
	if current := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any); current["status"] != "pending" || current["status_version"] != float64(1) {
		t.Fatal("replay mutated payment status")
	}
}
