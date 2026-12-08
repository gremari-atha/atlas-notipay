package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"atlas-notipay/internal/payment"
)

func integrationPaymentCall(t *testing.T, base, token, key, input string, status int) map[string]any {
	t.Helper()
	input = fixtureOrderInput(t, input, key)
	r, _ := http.NewRequest("POST", base+"/api/v1/transactions", strings.NewReader(input))
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", key)
	res, err := (&http.Client{Timeout: 10 * time.Second}).Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if (status == 0 && res.StatusCode != 200 && res.StatusCode != 201) || (status != 0 && res.StatusCode != status) {
		t.Fatalf("integration payment: want %d got %d: %v", status, res.StatusCode, body)
	}
	if res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("X-Request-ID") == "" {
		t.Fatal("payment API must use common no-store/request identifier contract")
	}
	body = fixtureIntegrationProjection(t, body)
	if res.StatusCode >= 400 {
		failure := body["error"].(map[string]any)
		if failure["code"] == "" || failure["message"] == "" || failure["request_id"] != res.Header.Get("X-Request-ID") {
			t.Fatal("payment API error does not follow shared contract")
		}
		if res.StatusCode == 401 && res.Header.Get("WWW-Authenticate") != "Bearer" {
			t.Fatal("integration authentication error missing challenge")
		}
	}
	return body
}

func TestIntegrationPaymentConcurrentRetriesShareAccountScopeAndCanonicalIntent(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retry-integration-payment@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	one := c.call("POST", apiKeysPath, `{"name":"One"}`, 201)["data"].(map[string]any)
	two := c.call("POST", apiKeysPath, `{"name":"Two"}`, 201)["data"].(map[string]any)
	input := `{"order_id":"test-account-operation","merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload","reference_id":"same-order","metadata":{"a":9007199254740993,"b":{"x":1,"y":2}}}`
	reordered := `{"order_id":"test-account-operation","metadata":{"b":{"y":2,"x":1},"a":9007199254740993},"reference_id":"same-order","mode":"qris_payload","amount":25100,"merchant_code":"toko-01_A"}`
	var wg sync.WaitGroup
	results := make(chan map[string]any, 12)
	for i := range 12 {
		wg.Go(func() {
			secret, body := one["secret"].(string), input
			if i%2 == 1 {
				secret, body = two["secret"].(string), reordered
			}
			// Race losers return 200; the one creator returns 201.
			results <- integrationPaymentCall(t, c.base, secret, "account-operation", body, 0)["data"].(map[string]any)
		})
	}
	wg.Wait()
	close(results)
	var original map[string]any
	for p := range results {
		if original == nil {
			original = p
		}
		if p["id"] != original["id"] || p["qris_payload"] != original["qris_payload"] || p["expires_at"] != original["expires_at"] {
			t.Fatal("concurrent retry created another payment")
		}
	}
	id := original["id"].(string)
	// The same canonical intent is shared with the dashboard, not scoped per key.
	var dashboardInput map[string]any
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	_ = decoder.Decode(&dashboardInput)
	if p := paymentCall(t, c, "account-operation", dashboardInput, 200)["data"].(map[string]any); p["id"] != id {
		t.Fatal("dashboard/API scope diverged")
	}
	events := c.call("GET", "/api/v1/dashboard/transactions/"+id+"/events", "", 200)["data"].([]any)
	if len(events) != 1 || !strings.Contains(events[0].(map[string]any)["body"].(string), "9007199254740993") {
		t.Fatal("retry duplicated event or metadata lost integer precision")
	}
}

func TestIntegrationPaymentConflictsIncludeEveryTransactionInput(t *testing.T) {
	_, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"payment_page","callback_url":"https://example.test/return","reference_id":"same-order","description":"Public","metadata":{"a":9007199254740993}}`
	integrationPaymentCall(t, c.base, secret, "intent-conflict", input, 201)
	for _, replacement := range [][2]string{
		{"toko-01_A", "other-shop"}, {"25100", "25101"}, {"9007199254740993", "9007199254740992"},
		{"same-order", "another-order"}, {"payment_page", "qris_payload"}, {"/return", "/changed"}, {"Public", "Changed"},
	} {
		changed := strings.Replace(input, replacement[0], replacement[1], 1)
		if failure := integrationPaymentCall(t, c.base, secret, "intent-conflict", changed, 409)["error"].(map[string]any); failure["code"] != "idempotency_conflict" {
			t.Fatal("changed intent was not rejected")
		}
	}
}

func TestIntegrationPaymentRetryRetainsSnapshotsDespiteNewCreationRestrictions(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload"}`
	original := integrationPaymentCall(t, c.base, secret, "original-snapshot", input, 201)["data"].(map[string]any)
	f.h.sql(`UPDATE global_settings SET rate_percent=1,payment_expiry_seconds=1200; UPDATE credit_accounts SET balance=-1; UPDATE merchants SET archived_at=now(); UPDATE provider_connections SET status='credentials_rejected'; UPDATE users SET payments_blocked=true`)
	end, _ := time.Parse(time.RFC3339Nano, original["checking_ends_at"].(string))
	f.clock.Store(end.UnixNano())
	worker := payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	latest := integrationPaymentCall(t, c.base, secret, "original-snapshot", input, 200)["data"].(map[string]any)
	for _, field := range []string{"id", "total", "fee", "rate_percent", "qris_payload", "expires_at", "checking_ends_at"} {
		if latest[field] != original[field] {
			t.Fatalf("retry changed %s", field)
		}
	}
	if latest["status"] != "expired" || latest["status_version"] != float64(3) {
		t.Fatal("retry returned stale status")
	}
	if read := bearerCall(t, c.base, secret, "/api/v1/transactions/"+original["id"].(string), 200)["data"].(map[string]any); read["status"] != "expired" {
		t.Fatal("detail returned stale status")
	}
}

func TestIntegrationPaymentRetryStillChecksRevocationAndFreeze(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	one := c.call("GET", apiKeysPath, "", 200)["data"].([]any)[0].(map[string]any)
	two := c.call("POST", apiKeysPath, `{"name":"Two"}`, 201)["data"].(map[string]any)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload"}`
	integrationPaymentCall(t, c.base, secret, "guarded-retry", input, 201)
	c.call("POST", apiKeysPath+"/"+one["id"].(string)+"/revoke", `{}`, 200)
	integrationPaymentCall(t, c.base, secret, "guarded-retry", input, 401)
	integrationPaymentCall(t, c.base, two["secret"].(string), "guarded-retry", input, 200)
	f.h.sql(`UPDATE users SET access_frozen=true`)
	integrationPaymentCall(t, c.base, two["secret"].(string), "guarded-retry", input, 403)
}

func TestIntegrationPaymentPublicCallbackOnlyAppearsAfterFinalResult(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "callback-integration-payment@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	secret := c.call("POST", apiKeysPath, `{"name":"App"}`, 201)["data"].(map[string]any)["secret"].(string)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"payment_page","callback_url":"https://merchant.example.test/return?order=a%26b%3D%2B%20%E7%95%8C&tag=one&tag=two&transaction_id=spoof&status=success","metadata":{"private":"never-public"},"reference_id":"private-reference"}`
	p := integrationPaymentCall(t, c.base, secret, "callback", input, 201)["data"].(map[string]any)
	path := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
	anonymous := newIdentityClient(t, c.base)
	public := anonymous.call("GET", path, "", 200)["data"].(map[string]any)
	if public["return_url"] != nil && public["return_url"] != "" {
		t.Fatal("pending exposed return navigation")
	}
	worker := payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	for _, field := range []string{"expires_at", "checking_ends_at"} {
		at, _ := time.Parse(time.RFC3339Nano, p[field].(string))
		f.clock.Store(at.UnixNano())
		if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
			t.Fatal(err)
		}
		public = anonymous.call("GET", path, "", 200)["data"].(map[string]any)
		encoded, _ := json.Marshal(public)
		for _, private := range []string{"metadata", "never-public", "private-reference", "callback_url"} {
			if strings.Contains(string(encoded), private) {
				t.Fatalf("public leaked %s", private)
			}
		}
		if field == "expires_at" && public["return_url"] != nil && public["return_url"] != "" {
			t.Fatal("verifying exposed return navigation")
		}
	}
	returnURL, ok := public["return_url"].(string)
	if !ok || returnURL == "" {
		t.Fatal("final result missing callback")
	}
	u, err := url.Parse(returnURL)
	if err != nil || u.Scheme != "https" || u.Host != "merchant.example.test" || u.Path != "/return" || u.Query().Get("order") != "a&b=+ 界" || len(u.Query()["tag"]) != 2 || len(u.Query()["status"]) != 1 || u.Query().Get("status") != "expired" || len(u.Query()["transaction_id"]) != 1 || u.Query().Get("transaction_id") != p["id"] {
		t.Fatalf("callback encoding/authoritative hint replacement failed: %s", returnURL)
	}
}

func TestIntegrationPaymentCreatesBothModesThroughSharedDomain(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "integration-payment@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	key := c.call("POST", apiKeysPath, `{"name":"App"}`, 201)["data"].(map[string]any)["secret"].(string)
	for _, mode := range []string{"payment_page", "qris_payload"} {
		input := map[string]any{"merchant_code": "toko-01_A", "amount": 25100, "mode": mode, "reference_id": "order-1", "description": "Publik", "metadata": map[string]any{"private": "owner-only", "number": json.Number("9007199254740993")}}
		input["order_id"] = "test-" + mode
		if mode == "payment_page" {
			input["callback_url"] = "https://merchant.example.test/return?order=a%26b"
		}
		p := integrationPaymentCall(t, c.base, key, mode, jsonInput(input), 201)["data"].(map[string]any)
		if p["mode"] != mode || p["fee"] != float64(126) || p["rate_percent"] != "0.500000" || p["amount"] != float64(25100) || p["reference_id"] != "order-1" || p["metadata"].(map[string]any)["private"] != "owner-only" {
			t.Fatalf("missing shared snapshot: %v", p)
		}
		if mode == "payment_page" && !strings.Contains(p["payment_url"].(string), "/pay/") || mode == "qris_payload" && !strings.Contains(p["qris_payload"].(string), "000201010212") {
			t.Fatal("mode output missing")
		}
		for _, field := range []string{"created_at", "expires_at", "checking_ends_at"} {
			if _, err := time.Parse(time.RFC3339Nano, p[field].(string)); err != nil || !strings.HasSuffix(p[field].(string), "Z") {
				t.Fatalf("timestamp must be UTC: %v", p[field])
			}
		}
		read := bearerCall(t, c.base, key, "/api/v1/transactions/"+p["id"].(string), 200)["data"].(map[string]any)
		if read["id"] != p["id"] || read["total"] != p["total"] {
			t.Fatal("detail did not return stored payment")
		}
		if mode == "payment_page" {
			delete(input, "mode")
			if retry := paymentCall(t, c, mode, input, 200)["data"].(map[string]any); retry["id"] != p["id"] {
				t.Fatal("omitted dashboard mode did not canonicalize to payment_page")
			}
		}
	}
	assertRegistrationBonus(t, c)
}

func TestIntegrationPaymentValidationDoesNotBindIntent(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "invalid-integration-payment@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	secret := c.call("POST", apiKeysPath, `{"name":"App"}`, 201)["data"].(map[string]any)["secret"].(string)
	valid := map[string]any{"merchant_code": "toko-01_A", "amount": 100, "mode": "qris_payload"}
	for _, tc := range []struct {
		field string
		value any
	}{
		{"mode", ""}, {"mode", "unknown"}, {"mode", "payment_page"},
		{"callback_url", "javascript:alert(1)"}, {"callback_url", "//evil.test/return"},
		{"callback_url", "https://user:password@example.test/return"}, {"callback_url", "https://example.test/#fragment"},
		{"callback_url", "https://example.test:invalid/return"}, {"callback_url", "https://example.test/?bad=%zz"},
		{"callback_url", "https://[not-ip]/return"}, {"callback_url", "https://example.test:99999/return"},
		{"callback_url", "https://[fe80::1%25eth0]/return"},
		{"callback_url", "https://999.999.999.999/return"}, {"callback_url", "https://example.123/return"},
		{"callback_url", "https://09/return"}, {"callback_url", "https://0xfffffffff/return"},
		{"reference_id", strings.Repeat("界", 129)}, {"description", strings.Repeat("界", 256)},
		{"reference_id", "nul\x00"}, {"metadata", nil}, {"metadata", []any{}}, {"metadata", "text"},
		{"metadata", map[string]any{"nul": "\x00"}}, {"metadata", map[string]any{"big": strings.Repeat("界", 1363)}},
	} {
		t.Run(tc.field, func(t *testing.T) {
			input := map[string]any{}
			for k, v := range valid {
				input[k] = v
			}
			input[tc.field] = tc.value
			failure := integrationPaymentCall(t, c.base, secret, "correctable", jsonInput(input), 400)["error"].(map[string]any)
			if failure["code"] != "validation_error" {
				t.Fatalf("wrong validation error: %v", failure)
			}
		})
	}
	for _, key := range []string{"", strings.Repeat("x", 129)} {
		integrationPaymentCall(t, c.base, secret, key, jsonInput(valid), 400)
	}
	for _, input := range []string{`{"merchant_code":"toko-01_A","amount":1.5,"mode":"qris_payload"}`, `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload","extra":true}`, `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload","metadata":{"number":1e200000}}`, `null`, `{} {}`} {
		integrationPaymentCall(t, c.base, secret, "correctable", input, 400)
	}
	// Exactly 4096 UTF-8 JSON bytes and Unicode character limits are accepted.
	valid["metadata"] = map[string]any{"x": strings.Repeat("界", 1362) + "ab"}
	valid["reference_id"], valid["description"] = strings.Repeat("界", 128), strings.Repeat("界", 255)
	integrationPaymentCall(t, c.base, secret, "correctable", jsonInput(valid), 201)
	// Non-UUID, case-sensitive keys; the failed requests never consumed this key.
	integrationPaymentCall(t, c.base, secret, "Correctable", jsonInput(valid), 201)
	// A textual backslash-u sequence is not a NUL character and must round-trip.
	integrationPaymentCall(t, c.base, secret, "literal-escape", `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload","metadata":{"text":"\\u0000"}}`, 201)
	for i, callback := range []string{"https://[::1]:8080/return", "https://127.0.0.1/return", "http://0x7f.1/return", "http://2130706433/return"} {
		valid["callback_url"] = callback
		integrationPaymentCall(t, c.base, secret, fmt.Sprintf("valid-callback-%d", i), jsonInput(valid), 201)
	}
}

func integrationPaymentOwner(t *testing.T) (*identityFixture, *identityClient, string) {
	t.Helper()
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "integration-owner@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	secret := c.call("POST", apiKeysPath, `{"name":"App"}`, 201)["data"].(map[string]any)["secret"].(string)
	return f, c, secret
}

func TestIntegrationPaymentLostResponseRecoversAcrossRestart(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload","reference_id":"reusable"}`
	input = fixtureOrderInput(t, input, "lost-response")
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
	r, _ := http.NewRequest("POST", dropped.URL+"/api/v1/transactions", strings.NewReader(input))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+secret)
	r.Header.Set("Idempotency-Key", "lost-response")
	if res, err := http.DefaultClient.Do(r); err == nil {
		res.Body.Close()
		t.Fatal("fixture did not drop response")
	}
	p := integrationPaymentCall(t, c.base, secret, "lost-response", input, 200)["data"].(map[string]any)
	f.restart()
	c.base = f.server.URL
	if retry := integrationPaymentCall(t, c.base, secret, "lost-response", input, 200)["data"].(map[string]any); retry["id"] != p["id"] {
		t.Fatal("lost-response binding did not survive restart")
	}
}

func TestIntegrationPaymentReferencesAllowSeveralAttempts(t *testing.T) {
	_, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload","reference_id":"reusable"}`
	p := integrationPaymentCall(t, c.base, secret, "first-attempt", input, 201)["data"].(map[string]any)
	// References are correlation data, not uniqueness or idempotency keys.
	second := integrationPaymentCall(t, c.base, secret, "another-attempt", input, 201)["data"].(map[string]any)
	if second["id"] == p["id"] {
		t.Fatal("reference incorrectly deduplicated attempts")
	}
}

func TestIntegrationPaymentIsolatesOwnerAndIdempotencyScope(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload"}`
	p := integrationPaymentCall(t, c.base, secret, "owner-scope", input, 201)["data"].(map[string]any)
	other := verifiedOwner(t, f, "isolated-integration-payment@example.test")
	config := merchantInput()
	config["code"] = "other-shop"
	other.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	foreign := other.call("POST", apiKeysPath, `{"name":"Other"}`, 201)["data"].(map[string]any)["secret"].(string)
	path := "/api/v1/transactions/" + p["id"].(string)
	bearerCall(t, c.base, foreign, path, 404)
	bearerCall(t, c.base, foreign, "/api/v1/transactions/missing", 404)
	integrationPaymentCall(t, c.base, foreign, "owner-scope", input, 404)
	foreignInput := strings.Replace(input, "toko-01_A", "other-shop", 1)
	integrationPaymentCall(t, c.base, foreign, "owner-scope", foreignInput, 201)
}

func TestIntegrationPaymentRejectsBrowserSessionCredentials(t *testing.T) {
	_, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload"}`
	p := integrationPaymentCall(t, c.base, secret, "credentials", input, 201)["data"].(map[string]any)
	path := "/api/v1/transactions/" + p["id"].(string)
	// Cookies cannot authenticate integration creation/detail, nor can a session
	// token in the Bearer header; API keys cannot create through dashboard routes.
	c.call("GET", path, "", 401)
	c.call("POST", "/api/v1/transactions", input, 401)
	u, _ := url.Parse(c.base)
	session := c.http.Jar.Cookies(u)[0].Value
	integrationPaymentCall(t, c.base, session, "no-session", input, 401)
	bearerCall(t, c.base, session, path, 401)
}

func TestIntegrationPaymentReadsAndRetriesNeverContactProvider(t *testing.T) {
	_, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload"}`
	input = fixtureOrderInput(t, input, "local-only")
	p := integrationPaymentCall(t, c.base, secret, "local-only", input, 201)["data"].(map[string]any)
	path := "/api/v1/transactions/" + p["id"].(string)
	// No creation/status call is permitted to trigger provider HTTP. Test clients
	// use a separate transport; the trap is at the actual outbound adapter seam.
	transport := http.DefaultTransport
	independent := transport.(*http.Transport).Clone()
	defer independent.CloseIdleConnections()
	http.DefaultTransport = outboundFixture(func(*http.Request) (*http.Response, error) {
		t.Error("payment API contacted provider")
		return nil, fmt.Errorf("forbidden")
	})
	defer func() { http.DefaultTransport = transport }()
	client := &http.Client{Transport: independent}
	for _, method := range []string{"GET", "POST"} {
		target := path
		if method == "POST" {
			target = "/api/v1/transactions"
		}
		r, _ := http.NewRequest(method, c.base+target, strings.NewReader(input))
		r.Header.Set("Authorization", "Bearer "+secret)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", "local-only")
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("local read/retry failed: %d %s", res.StatusCode, body)
		}
	}
}

func TestIntegrationPaymentRollbackLeavesNoAllocationEventOrIntent(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "rollback-integration-payment@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"] = 7, 7
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	secret := c.call("POST", apiKeysPath, `{"name":"App"}`, 201)["data"].(map[string]any)["secret"].(string)
	// Fault at the final durable-work insert, after payment/allocation/event/intent.
	f.h.sql(`CREATE FUNCTION fixture_fail_work() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture rollback'; END $$; CREATE TRIGGER fixture_fail_work BEFORE INSERT ON connection_jobs FOR EACH ROW EXECUTE FUNCTION fixture_fail_work()`)
	input := `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload"}`
	integrationPaymentCall(t, c.base, secret, "rollback", input, 503)
	f.h.sql(`DROP TRIGGER fixture_fail_work ON connection_jobs; DROP FUNCTION fixture_fail_work()`)
	// Correcting input with the same key must succeed and reuse the sole total.
	input = `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload","description":"corrected"}`
	p := integrationPaymentCall(t, c.base, secret, "rollback", input, 201)["data"].(map[string]any)
	if p["total"] != float64(107) {
		t.Fatal("rollback leaked active amount")
	}
	dashboard := c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)
	if len(dashboard["payments"].([]any)) != 1 {
		t.Fatal("rollback leaked payment")
	}
	events := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string)+"/events", "", 200)["data"].([]any)
	if len(events) != 1 {
		t.Fatal("rollback leaked events")
	}
	assertRegistrationBonus(t, c)
}
