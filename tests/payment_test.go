package tests

import (
	"atlas-notipay/internal/payment"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

func paymentCall(t *testing.T, c *identityClient, key string, input map[string]any, status int) map[string]any {
	t.Helper()
	r, _ := http.NewRequest("POST", c.base+"/api/v1/dashboard/transactions", strings.NewReader(jsonInput(input)))
	r.Header.Set("Origin", "http://atlas.example.test")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", key)
	res, err := c.http.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != status {
		t.Fatalf("payment: want %d got %d: %v", status, res.StatusCode, body)
	}
	return body
}

func TestPaymentConcurrentAllocationAcrossMerchantsAndChannelBounds(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "allocation@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"] = 0, 7
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	// Merchant management is a later ticket: arrange a second Merchant sharing
	// the existing logical provider account, with a different principal/range.
	f.h.sql(`INSERT INTO merchants(id,user_id,name,code,qris_payload,connection_id,unique_code_min,unique_code_max,whatsapp,webhook_secret_encrypted) SELECT 'second-merchant',user_id,'Second','second',qris_payload,connection_id,1,8,whatsapp,webhook_secret_encrypted FROM merchants`)
	var wg sync.WaitGroup
	totals := make(chan float64, 8)
	for i := range 8 {
		wg.Go(func() {
			code, amount := "toko-01_A", 100
			if i%2 == 1 {
				code, amount = "second", 99
			}
			p := paymentCall(t, c, fmt.Sprintf("concurrent-%d", i), map[string]any{"merchant_code": code, "amount": amount}, 201)["data"].(map[string]any)
			totals <- p["total"].(float64)
		})
	}
	wg.Wait()
	close(totals)
	seen := map[float64]bool{}
	for total := range totals {
		if seen[total] || total < 100 || total > 107 {
			t.Fatalf("overlapping allocation: %v", total)
		}
		seen[total] = true
	}
	paymentCall(t, c, "exhausted", map[string]any{"merchant_code": "second", "amount": 99}, 409)
	f.h.sql(`UPDATE global_settings SET rate_percent=0; UPDATE merchants SET unique_code_min=0,unique_code_max=9223372036854775807`)
	p := paymentCall(t, c, "cap", map[string]any{"merchant_code": "second", "amount": 10000000}, 201)["data"].(map[string]any)
	if p["total"] != float64(10000000) || p["fee"] != float64(0) {
		t.Fatalf("invalid channel cap/zero fee: %v", p)
	}
	paymentCall(t, c, "cap-full", map[string]any{"merchant_code": "toko-01_A", "amount": 10000000}, 409)
	f.h.sql(`UPDATE merchants SET unique_code_min=9223372036854775807,unique_code_max=9223372036854775807`)
	paymentCall(t, c, "overflow", map[string]any{"merchant_code": "second", "amount": 1}, 409)
	assertRegistrationBonus(t, c)
}

func TestPaymentPublicProjectionAndIndependentQRISValidation(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "qris-payment@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"] = 7, 7
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	p := paymentCall(t, c, "qris", map[string]any{"merchant_code": "toko-01_A", "amount": 25100, "description": "Pesanan publik"}, 201)["data"].(map[string]any)
	// Independent validator: Python's standard-library CRC implementation and
	// a separate TLV reader. No production parser/converter or computed fixture.
	cmd := exec.Command("python3", "-c", `import binascii,sys
def parse(s):
 out={}
 while s:
  tag,n=s[:2],int(s[2:4]); assert tag not in out and len(s)>=4+n
  out[tag]=s[4:4+n]; s=s[4+n:]
 return out
original,converted=sys.argv[1:]
a,b=parse(original),parse(converted)
assert b['01']=='12' and b['54']=='25107'
assert int(b['63'],16)==binascii.crc_hqx(converted[:-4].encode(),0xffff)
assert {k:v for k,v in a.items() if k not in ('01','54','63')}=={k:v for k,v in b.items() if k not in ('01','54','63')}
`, staticQRIS, p["qris_payload"].(string))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("independent QRIS validator: %v %s", err, out)
	}
	path := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
	anonymous := newIdentityClient(t, f.server.URL)
	public := anonymous.call("GET", path, "", 200)["data"].(map[string]any)
	if public["total"] != float64(25107) || public["merchant_name"] != "Toko Atlas" || public["description"] != "Pesanan publik" {
		t.Fatalf("incomplete public projection: %v", public)
	}
	for _, field := range []string{"fee", "rate_percent", "metadata", "outlet_filter", "merchant_code", "payment_url", "id", "user_id", "credit_balance", "provider_token", "webhook_secret"} {
		if _, found := public[field]; found {
			t.Errorf("public projection exposes %s", field)
		}
	}
	res, err := http.Get(f.server.URL + path + "/qris.png")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	image, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/png" || len(image) < 8 || string(image[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("missing QR image: %d %s", res.StatusCode, image)
	}
	other := verifiedOwner(t, f, "other-payment@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	other.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 404)
	other.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string)+"/events", "", 404)
	anonymous.call("GET", path+"missing", "", 404)
	// Every status read is local. Trap outbound application transports while
	// keeping the HTTP test callers on an independent transport.
	transport := http.DefaultTransport
	independent := transport.(*http.Transport).Clone()
	defer independent.CloseIdleConnections()
	c.http.Transport, anonymous.http.Transport = independent, independent
	http.DefaultTransport = outboundFixture(func(*http.Request) (*http.Response, error) {
		t.Error("status read attempted outbound HTTP")
		return nil, fmt.Errorf("forbidden")
	})
	defer func() { http.DefaultTransport = transport }()
	anonymous.call("GET", path, "", 200)
	c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)
}

func TestPaymentLostResponseRecoversAndInsufficientCreditDoesNotBindKey(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "lost-payment@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	input := map[string]any{"merchant_code": "toko-01_A", "amount": 200101}
	if e := paymentCall(t, c, "lost", input, 409)["error"].(map[string]any); e["code"] != "insufficient_credit" {
		t.Fatalf("wrong error: %v", e)
	}
	input["amount"] = 200000
	dropped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.server.Config.Handler.ServeHTTP(httptest.NewRecorder(), r)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_ = conn.Close()
	}))
	defer dropped.Close()
	r, _ := http.NewRequest("POST", dropped.URL+"/api/v1/dashboard/transactions", strings.NewReader(jsonInput(input)))
	r.Header.Set("Origin", "http://atlas.example.test")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", "lost")
	if res, err := c.http.Do(r); err == nil {
		res.Body.Close()
		t.Fatal("fixture failed to drop response")
	}
	p := paymentCall(t, c, "lost", input, 200)["data"].(map[string]any)
	if p["fee"] != float64(1000) {
		t.Fatalf("wrong full-balance fee: %v", p)
	}
	// A second accepted payment can use the same balance: there is no hold.
	paymentCall(t, c, "no-hold", input, 201)
	assertRegistrationBonus(t, c)
}

func TestPaymentDeadlinesPersistEventsAndReleaseAmountsAfterRestart(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "deadline-payment@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"] = 7, 7
	config["webhook_url"] = "https://webhook.example.test/events"
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	input := map[string]any{"merchant_code": "toko-01_A", "amount": 25001, "description": "Pesanan"}
	p := paymentCall(t, c, "deadline", input, 201)["data"].(map[string]any)
	id := p["id"].(string)
	events := c.call("GET", "/api/v1/dashboard/transactions/"+id+"/events", "", 200)["data"].([]any)
	if len(events) != 1 || events[0].(map[string]any)["delivery_runs"] != float64(1) {
		t.Fatalf("creation must atomically store an event/outbox: %v", events)
	}
	initialBody := events[0].(map[string]any)["body"].(string)
	publicPath := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
	public := newIdentityClient(t, f.server.URL)
	if public.call("GET", publicPath, "", 200)["data"].(map[string]any)["qris_payload"] != p["qris_payload"] {
		t.Fatal("active public page must return QRIS")
	}
	expires, _ := time.Parse(time.RFC3339Nano, p["expires_at"].(string))
	f.clock.Store(expires.Add(-time.Microsecond).UnixNano())
	worker := payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)["status"]; got != "pending" {
		t.Fatalf("early transition: %v", got)
	}
	f.clock.Store(expires.UnixNano())
	// Even before a worker runs, server-time projection must stop inviting payment.
	if q := public.call("GET", publicPath, "", 200)["data"].(map[string]any)["qris_payload"]; q != "" {
		t.Fatal("QRIS exposed at exclusive expiry boundary")
	}
	if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	retry := paymentCall(t, c, "deadline", input, 200)["data"].(map[string]any)
	if retry["status"] != "verifying" || retry["status_version"] != float64(2) {
		t.Fatalf("retry must return latest status: %v", retry)
	}
	paymentCall(t, c, "busy", input, 409)
	f.clock.Store(expires.Add(2 * time.Minute).UnixNano())
	f.restart()
	c.base, public.base = f.server.URL, f.server.URL
	worker = payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	final := paymentCall(t, c, "deadline", input, 200)["data"].(map[string]any)
	if final["status"] != "expired" || final["status_version"] != float64(3) || final["checking_ends_at"] != p["checking_ends_at"] {
		t.Fatalf("restart extended or lost deadline: %v", final)
	}
	events = c.call("GET", "/api/v1/dashboard/transactions/"+id+"/events", "", 200)["data"].([]any)
	if len(events) != 3 || events[0].(map[string]any)["body"] != initialBody {
		t.Fatalf("immutable ordered events required: %v", events)
	}
	for i, event := range events {
		var body map[string]any
		_ = json.Unmarshal([]byte(event.(map[string]any)["body"].(string)), &body)
		if body["payment"].(map[string]any)["status_version"] != float64(i+1) {
			t.Fatalf("wrong event version: %v", body)
		}
	}
	if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	if len(c.call("GET", "/api/v1/dashboard/transactions/"+id+"/events", "", 200)["data"].([]any)) != 3 {
		t.Fatal("final status processed twice")
	}
	reused := paymentCall(t, c, "reuse", input, 201)["data"].(map[string]any)
	if reused["total"] != p["total"] || reused["id"] == id {
		t.Fatal("final amount must be reusable without deleting history")
	}
	assertRegistrationBonus(t, c)
}

func TestPaymentIntentRetriesSerializeAndOnlyBindAfterCommit(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "intent@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"] = 7, 7
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	input := map[string]any{"merchant_code": "toko-01_A", "amount": 25100, "description": "Pesanan publik"}
	paymentCall(t, c, "retry", map[string]any{"merchant_code": "toko-01_A", "amount": 0}, 400)
	// Fail at the final durable work write, after payment/allocation/intent/event.
	f.h.sql(`CREATE FUNCTION reject_payment_work_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture failure'; END $$; CREATE TRIGGER reject_payment_work_fixture BEFORE INSERT ON connection_jobs FOR EACH ROW EXECUTE FUNCTION reject_payment_work_fixture()`)
	paymentCall(t, c, "retry", input, 503)
	f.h.sql(`DROP TRIGGER reject_payment_work_fixture ON connection_jobs; DROP FUNCTION reject_payment_work_fixture()`)
	p := paymentCall(t, c, "retry", input, 201)["data"].(map[string]any)
	if p["total"] != float64(25107) {
		t.Fatalf("allocation or rollback incorrect: %v", p)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			retry := paymentCall(t, c, "retry", input, 200)["data"].(map[string]any)
			if retry["id"] != p["id"] || retry["qris_payload"] != p["qris_payload"] {
				t.Error("retry created a different payment")
			}
		})
	}
	wg.Wait()
	input["amount"] = 25101
	if e := paymentCall(t, c, "retry", input, 409)["error"].(map[string]any); e["code"] != "idempotency_conflict" {
		t.Fatalf("wrong conflict: %v", e)
	}
	input["amount"] = 25100
	if e := paymentCall(t, c, "another", input, 409)["error"].(map[string]any); e["code"] != "amount_unavailable" {
		t.Fatalf("wrong exhaustion: %v", e)
	}
	f.h.sql(`UPDATE global_settings SET rate_percent=99,payment_expiry_seconds=3; UPDATE users SET payments_blocked=true; UPDATE merchants SET name='Changed',whatsapp='+6289999999999',archived_at=now(); UPDATE provider_connections SET status='credentials_rejected'`)
	retry := paymentCall(t, c, "retry", input, 200)["data"].(map[string]any)
	if retry["fee"] != float64(126) || retry["merchant_name"] != "Toko Atlas" || retry["whatsapp"] != "+6281234567890" || retry["expires_at"] != p["expires_at"] {
		t.Fatalf("retry must retain original snapshot: %v", retry)
	}
	assertRegistrationBonus(t, c)
	other := verifiedOwner(t, f, "intent-other@example.test")
	other.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 403)
	f.h.sql(`UPDATE credit_accounts SET balance=-1 WHERE user_id=(SELECT id FROM users WHERE email='intent@example.test')`)
	paymentCall(t, c, "retry", input, 200)
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='intent@example.test'`)
	paymentCall(t, c, "retry", input, 403)
}

func TestPaymentCreationSnapshotsHalfUpFeeWithoutHoldingCredit(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "payment@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	for _, tc := range []struct{ amount, fee int }{{25001, 125}, {25100, 126}, {1, 0}} {
		p := paymentCall(t, c, jsonInput(map[string]any{"amount": tc.amount}), map[string]any{"merchant_code": "toko-01_A", "amount": tc.amount}, 201)["data"].(map[string]any)
		if p["fee"] != float64(tc.fee) || p["rate_percent"] != "0.500000" || p["amount"] != float64(tc.amount) || p["status"] != "pending" || p["status_version"] != float64(1) {
			t.Fatalf("incorrect payment snapshot: %v", p)
		}
		created, _ := time.Parse(time.RFC3339Nano, p["created_at"].(string))
		expires, _ := time.Parse(time.RFC3339Nano, p["expires_at"].(string))
		end, _ := time.Parse(time.RFC3339Nano, p["checking_ends_at"].(string))
		if expires.Sub(created) != 15*time.Minute || end.Sub(expires) != 2*time.Minute || p["qris_payload"] == staticQRIS || !strings.HasPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/") {
			t.Fatalf("incomplete snapshot: %v", p)
		}
		stored := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
		if stored["qris_payload"] != p["qris_payload"] || stored["payment_url"] != p["payment_url"] {
			t.Fatal("detail must return saved payment")
		}
	}
	assertRegistrationBonus(t, c)
}

func TestPaymentFirstIntentRaceReturnsOneSavedDashboardResult(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "first-intent@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	var wg sync.WaitGroup
	ids := make(chan string, 8)
	for range 8 {
		wg.Go(func() {
			r, _ := http.NewRequest("POST", c.base+"/api/v1/dashboard/transactions", strings.NewReader(`{"amount":25100,"merchant_code":"toko-01_A"}`))
			r.Header.Set("Origin", "http://atlas.example.test")
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Idempotency-Key", "first-race")
			res, err := c.http.Do(r)
			if err != nil {
				t.Error(err)
				return
			}
			defer res.Body.Close()
			var body map[string]any
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Error(err)
				return
			}
			if res.StatusCode != 200 && res.StatusCode != 201 {
				t.Errorf("concurrent first intent: %d %v", res.StatusCode, body)
				return
			}
			ids <- body["data"].(map[string]any)["id"].(string)
		})
	}
	wg.Wait()
	close(ids)
	id := ""
	for candidate := range ids {
		if id != "" && candidate != id {
			t.Fatal("first-intent race created a duplicate")
		}
		id = candidate
	}
	if id == "" {
		t.Fatal("no payment created")
	}
	dashboard := c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)
	items, ok := dashboard["payments"].([]any)
	if !ok || len(items) != 1 || items[0].(map[string]any)["id"] != id {
		t.Fatalf("dashboard must recover committed payment without browser state: %v", dashboard)
	}
	events := c.call("GET", "/api/v1/dashboard/transactions/"+id+"/events", "", 200)["data"].([]any)
	if len(events) != 1 || events[0].(map[string]any)["delivery_runs"] != float64(0) {
		t.Fatalf("race duplicated event or delivered without URL: %v", events)
	}
}

func TestPaymentWorkerCatchesUpBothDeadlinesAtomicallyWithoutBrowser(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "catchup-payment@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	input := map[string]any{"merchant_code": "toko-01_A", "amount": 25100}
	p := paymentCall(t, c, "catchup", input, 201)["data"].(map[string]any)
	id := p["id"].(string)
	end, _ := time.Parse(time.RFC3339Nano, p["checking_ends_at"].(string))
	f.clock.Store(end.Add(-time.Microsecond).UnixNano())
	worker := payment.New(f.pool, "", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)["status"]; got != "verifying" {
		t.Fatalf("expired before exclusive boundary: %v", got)
	}
	// A fault writing the expired event must roll back status and release too.
	f.h.sql(`CREATE FUNCTION reject_expired_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.status_version=3 THEN RAISE EXCEPTION 'fixture failure'; END IF; RETURN NEW; END $$; CREATE TRIGGER reject_expired_fixture BEFORE INSERT ON payment_events FOR EACH ROW EXECUTE FUNCTION reject_expired_fixture()`)
	f.clock.Store(end.UnixNano())
	if err := worker.AdvanceDeadlines(context.Background(), 100); err == nil {
		t.Fatal("fixture must fail final event write")
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)["status"]; got != "verifying" {
		t.Fatalf("status escaped failed event transaction: %v", got)
	}
	f.h.sql(`DROP TRIGGER reject_expired_fixture ON payment_events; DROP FUNCTION reject_expired_fixture()`)
	// Create a second payment, then leave its entire checking window behind.
	second := paymentCall(t, c, "offline", input, 201)["data"].(map[string]any)
	secondID := second["id"].(string)
	end, _ = time.Parse(time.RFC3339Nano, second["checking_ends_at"].(string))
	f.clock.Store(end.Add(time.Hour).UnixNano())
	f.restart()
	c.base = f.server.URL
	worker = payment.New(f.pool, "", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	final := c.call("GET", "/api/v1/dashboard/transactions/"+secondID, "", 200)["data"].(map[string]any)
	if final["status"] != "expired" || final["status_version"] != float64(3) {
		t.Fatalf("overdue catchup skipped a transition: %v", final)
	}
	events := c.call("GET", "/api/v1/dashboard/transactions/"+secondID+"/events", "", 200)["data"].([]any)
	if len(events) != 3 {
		t.Fatalf("parallel workers lost/duplicated events: %v", events)
	}
	assertRegistrationBonus(t, c)
}

func TestPaymentProductionWorkerRunsWithoutAnOpenBrowserAndAfterRestart(t *testing.T) {
	f := newIdentityFixture(t)
	f.clock.Store(time.Now().UTC().UnixNano())
	c := verifiedOwner(t, f, "process-payment@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	f.h.sql(`UPDATE global_settings SET payment_expiry_seconds=1`)
	p := paymentCall(t, c, "process", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	// No browser/status read is needed to schedule the persisted work. Start the
	// actual process twice; both use the same production Run/AdvanceDeadlines.
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY=")
	f.h.stop("worker")
	time.Sleep(1100 * time.Millisecond)
	f.h.start("worker", "SECRETS_ENCRYPTION_KEY=")
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
		if got["status"] == "verifying" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("production worker did not resume due payment: %v", got)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestPaymentQRISReplacesExistingAmountAndPreservesNestedLookalikesAndUnicode(t *testing.T) {
	f := newIdentityFixture(t)
	// Independently computed with Python binascii.crc_hqx. Additional data
	// contains tag-like text "5404AB" that must never be treated as an amount.
	original := "00020101021126330016ID.CO.SHOPEE.WWW010912345678952045812530336054039995802ID5910TOKO ATLAS6007JAKARTA610512345621005065404AB64120002zh0102店铺630478F2"
	var previous string
	for i := range 2 {
		c := verifiedOwner(t, f, fmt.Sprintf("qris-preserve-%d@example.test", i))
		config := merchantInput()
		config["qris_payload"] = original
		config["unique_code_min"], config["unique_code_max"] = 7, 7
		c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
		p := paymentCall(t, c, "preserve", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
		converted := p["qris_payload"].(string)
		if previous != "" && converted != previous {
			t.Fatal("identical configuration/total must generate deterministic QRIS")
		}
		previous = converted
		out, err := exec.Command("python3", "-c", `import binascii,sys
def fields(s):
 out=[]
 while s:
  tag,n=s[:2],int(s[2:4]);out.append((tag,s[4:4+n]));s=s[4+n:]
 return out
a,b=map(fields,sys.argv[1:])
assert dict(b)['54']=='25107' and dict(b)['01']=='12'
assert len([v for k,v in b if k=='54'])==1
assert [(k,v) for k,v in a if k not in ('01','54','63')]==[(k,v) for k,v in b if k not in ('01','54','63')]
assert int(dict(b)['63'],16)==binascii.crc_hqx(sys.argv[2][:-4].encode(),65535)
`, original, converted).CombinedOutput()
		if err != nil {
			t.Fatalf("independent nested QRIS validator: %v %s", err, out)
		}
	}
}

func TestPaymentGuardsOwnerScopeKeyValidationAndPublicAccessDuringFreeze(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "guards-payment@example.test")
	anonymous := newIdentityClient(t, f.server.URL)
	input := map[string]any{"merchant_code": "toko-01_A", "amount": 1000}
	paymentCall(t, anonymous, "intent", input, 401)
	paymentCall(t, owner, "intent", input, 403)
	owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	for _, key := range []string{"", "   ", strings.Repeat("x", 129)} {
		paymentCall(t, owner, key, input, 400)
	}
	for _, amount := range []int64{-1, 0, 10000001, 9223372036854775807} {
		paymentCall(t, owner, "intent", map[string]any{"merchant_code": "toko-01_A", "amount": amount}, 400)
	}
	paymentCall(t, owner, "intent", map[string]any{"merchant_code": "toko-01_A", "amount": 1000, "description": "bad\x00text"}, 400)
	for _, origin := range []string{"", "null", "https://evil.example.test"} {
		r, _ := http.NewRequest("POST", owner.base+"/api/v1/dashboard/transactions", strings.NewReader(jsonInput(input)))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", "intent")
		res, err := owner.http.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 403 {
			t.Fatalf("payment accepted origin %q: %d", origin, res.StatusCode)
		}
	}
	p := paymentCall(t, owner, "intent", input, 201)["data"].(map[string]any)
	other := verifiedOwner(t, f, "guards-other-payment@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	different := paymentCall(t, other, "intent", input, 201)["data"].(map[string]any)
	if p["id"] == different["id"] {
		t.Fatal("intent keys must be scoped to account")
	}
	if got := other.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)["payments"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != different["id"] {
		t.Fatalf("dashboard leaked another owner's payments: %v", got)
	}
	f.h.sql(`UPDATE users SET access_frozen=true,payments_blocked=true WHERE email='guards-payment@example.test'`)
	path := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
	public := anonymous.call("GET", path, "", 200)["data"].(map[string]any)
	if public["total"] != p["total"] || public["qris_payload"] == "" {
		t.Fatal("account freeze must not close shared active payment")
	}
}
