package tests

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWebhookFailureSummaryGroupsFinalRunsByMerchantHourExactlyOnce(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "webhook-summary@example.test")
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL + "?secret=receiver-secret"
	m := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	second := merchantInput()
	delete(second, "provider_token")
	second["connection_id"], second["code"], second["webhook_url"] = connection, "second", receiver.URL
	m2 := c.call("POST", "/api/v1/dashboard/merchants", jsonInput(second), 201)["data"].(map[string]any)
	for i, code := range []string{"toko-01_A", "toko-01_A", "second"} {
		paymentCall(t, c, code+string(rune('a'+i)), map[string]any{"merchant_code": code, "amount": 100 + i}, 201)
	}
	worker := webhookWorker(t, f)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	const inbox = "/api/v1/dashboard/notifications"
	if items := c.call("GET", inbox, "", 200)["data"].(map[string]any)["items"].([]any); len(items) != 0 {
		t.Fatalf("temporary delivery errors must not notify: %v", items)
	}
	f.clock.Add(int64(time.Hour))
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	page := c.call("GET", inbox, "", 200)["data"].(map[string]any)
	items := page["items"].([]any)
	if len(items) != 2 || page["unread_count"] != float64(2) {
		t.Fatalf("want one summary per Merchant, got %v", page)
	}
	for _, raw := range items {
		n := raw.(map[string]any)
		body := n["body"].(string)
		link := n["link"].(string)
		if n["kind"] != "webhook_failed" || !strings.HasPrefix(link, "/webhook-gagal?") || strings.Contains(body, "receiver-secret") {
			t.Fatalf("unsafe or unlinked summary: %v", n)
		}
		want := "2 run"
		if strings.Contains(link, m2["id"].(string)) {
			want = "1 run"
		}
		if !strings.Contains(body, want) {
			t.Fatalf("wrong failure count: %v", n)
		}
		failures := c.call("GET", "/api/v1/dashboard/webhook-failures"+strings.TrimPrefix(link, "/webhook-gagal"), "", 200)["data"].(map[string]any)
		if len(failures["items"].([]any)) == 0 {
			t.Fatalf("summary did not lead to failures: %v", failures)
		}
	}
	c.call("POST", inbox+"/read-all", `{}`, 200)
	readItems := jsonInput(c.call("GET", inbox, "", 200))
	for range 3 {
		if err := worker.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if jsonInput(c.call("GET", inbox, "", 200)) != readItems {
		t.Fatal("retry changed notification")
	}
	if c.call("GET", inbox, "", 200)["data"].(map[string]any)["unread_count"] != float64(0) {
		t.Fatal("retry recreated notification")
	}
	other := verifiedOwner(t, f, "webhook-summary-other@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	link := items[0].(map[string]any)["link"].(string)
	other.call("GET", "/api/v1/dashboard/webhook-failures"+strings.TrimPrefix(link, "/webhook-gagal"), "", 404)
}

func TestWebhookSummaryPagesLargeFailureWindowAndPreservesAttemptsAcrossReplay(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "summary-pages@example.test")
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer receiver.Close()
	input := merchantInput()
	input["webhook_url"] = receiver.URL + "?credential=not-for-diagnostics"
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	p := paymentCall(t, c, "summary-pages", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	pid := p["id"].(string)
	event := webhookEvents(c, pid)[0].(map[string]any)["id"].(string)
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	// A burst of independently retained runs, as after downtime. The production
	// worker, not SQL, finalizes them and creates the summary.
	f.h.sql(fmt.Sprintf(`INSERT INTO webhook_runs(id,event_id,created_at,deadline,next_attempt_at,kind) SELECT 'summary-run-'||n,'%s',created_at,deadline,next_attempt_at,'manual' FROM webhook_runs CROSS JOIN generate_series(1,22) n WHERE event_id='%s' LIMIT 22`, event, event))
	f.clock.Add(int64(time.Hour))
	var wg sync.WaitGroup
	for range 24 {
		wg.Go(func() {
			if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	inbox := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
	if len(inbox["items"].([]any)) != 1 || !strings.HasPrefix(inbox["items"].([]any)[0].(map[string]any)["body"].(string), "23 run") {
		t.Fatalf("concurrent counts lost or duplicated: %v", inbox)
	}
	link := inbox["items"].([]any)[0].(map[string]any)["link"].(string)
	path := "/api/v1/dashboard/webhook-failures" + strings.TrimPrefix(link, "/webhook-gagal")
	page := c.call("GET", path, "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 20 || page["next_cursor"] == "" {
		t.Fatalf("failure list unbounded: %v", page)
	}
	next := c.call("GET", path+"&cursor="+url.QueryEscape(page["next_cursor"].(string)), "", 200)["data"].(map[string]any)
	if len(next["items"].([]any)) != 3 || next["next_cursor"] != "" {
		t.Fatalf("wrong failure tail: %v", next)
	}
	seen := map[string]bool{}
	for _, raw := range append(page["items"].([]any), next["items"].([]any)...) {
		run := raw.(map[string]any)
		if seen[run["id"].(string)] {
			t.Fatal("pagination repeated run")
		}
		seen[run["id"].(string)] = true
	}
	// Refresh Admin session after the controlled hour elapsed.
	a := atlasAdmin(t, f)
	adminPage := a.call("GET", "/api/v1/admin/webhook-runs?event_id="+event+"&status=failed", "", 200)["data"].(map[string]any)
	if len(adminPage["items"].([]any)) != 20 || strings.Contains(jsonInput(adminPage), "not-for-diagnostics") {
		t.Fatalf("unbounded or unsafe Admin webhook history: %v", adminPage)
	}
	c.call("GET", path+"&cursor=invalid", "", 400)
	c.call("GET", "/api/v1/dashboard/webhook-failures?merchant_id=missing", "", 404)
}

func TestWebhookSummaryPreservesFailedRunAfterSuccessfulManualReplayAndNextHour(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "summary-replay@example.test")
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer receiver.Close()
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	p := paymentCall(t, c, "summary-replay", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	event := webhookEvents(c, id)[0].(map[string]any)["id"].(string)
	replayWebhook(t, c, id, event, "no-url", 201)
	f.clock.Add(int64(time.Hour))
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	const inbox = "/api/v1/dashboard/notifications"
	page := c.call("GET", inbox, "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 1 {
		t.Fatalf("missing no-URL deadline summary: %v", page)
	}
	first := page["items"].([]any)[0].(map[string]any)
	c.call("PATCH", "/api/v1/dashboard/merchants/"+m["id"].(string), jsonInput(map[string]any{"webhook_url": receiver.URL}), 200)
	replayWebhook(t, c, id, event, "repair", 201)
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	failures := c.call("GET", "/api/v1/dashboard/webhook-failures"+strings.TrimPrefix(first["link"].(string), "/webhook-gagal"), "", 200)["data"].(map[string]any)
	if len(failures["items"].([]any)) != 1 || failures["items"].([]any)[0].(map[string]any)["event_id"] != event {
		t.Fatalf("replay erased failure source: %v", failures)
	}
	c.call("PATCH", "/api/v1/dashboard/merchants/"+m["id"].(string), `{"webhook_url":""}`, 200)
	replayWebhook(t, c, id, event, "next-hour", 201)
	f.clock.Add(int64(time.Hour))
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	page = c.call("GET", inbox, "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 2 {
		t.Fatalf("next deadline hour must have a separate summary: %v", page)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any); got["status"] != "pending" || got["status_version"] != float64(1) {
		t.Fatal("summary or replay changed finality")
	}
}

func TestWebhookSummaryAddsLateFailuresToReadNotificationWithoutReopeningIt(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "summary-read-window@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	p := paymentCall(t, c, "summary-read-window", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	id := p["id"].(string)
	event := webhookEvents(c, id)[0].(map[string]any)["id"].(string)
	replayWebhook(t, c, id, event, "first-window-run", 201)
	f.clock.Add(int64(10 * time.Minute))
	second := paymentCall(t, c, "summary-later-window", map[string]any{"merchant_code": "toko-01_A", "amount": 101}, 201)["data"].(map[string]any)
	secondID := second["id"].(string)
	secondEvent := webhookEvents(c, secondID)[0].(map[string]any)["id"].(string)
	replayWebhook(t, c, secondID, secondEvent, "later-same-window-run", 201)
	f.clock.Add(int64(50 * time.Minute))
	worker := webhookWorker(t, f)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	const inbox = "/api/v1/dashboard/notifications"
	page := c.call("GET", inbox, "", 200)["data"].(map[string]any)
	items := page["items"].([]any)
	if len(items) != 1 || !strings.HasPrefix(items[0].(map[string]any)["body"].(string), "1 run") {
		t.Fatalf("first deadline must summarize only the first run: %v", page)
	}
	notice := items[0].(map[string]any)
	c.call("POST", inbox+"/"+notice["id"].(string)+"/read", `{}`, 200)
	read := c.call("GET", inbox, "", 200)["data"].(map[string]any)["items"].([]any)[0].(map[string]any)["read_at"]
	f.clock.Add(int64(10 * time.Minute))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	page = c.call("GET", inbox, "", 200)["data"].(map[string]any)
	items = page["items"].([]any)
	if len(items) != 1 || page["unread_count"] != float64(0) {
		t.Fatalf("additional failure must not recreate unread notification: %v", page)
	}
	updated := items[0].(map[string]any)
	if updated["id"] != notice["id"] || updated["read_at"] != read || updated["created_at"] != notice["created_at"] || updated["link"] != notice["link"] || !strings.HasPrefix(updated["body"].(string), "2 run") {
		t.Fatalf("same-window update lost identity, read state, or count: %v", updated)
	}
}
