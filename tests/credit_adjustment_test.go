package tests

import (
	"atlas-notipay/internal/provider"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func adjustmentCall(t *testing.T, c *identityClient, key string, input map[string]any, status int) map[string]any {
	t.Helper()
	r, _ := http.NewRequest("POST", c.base+"/api/v1/admin/credit-adjustments", strings.NewReader(jsonInput(input)))
	r.Header.Set("Origin", "http://atlas.example.test")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", key)
	res, err := c.http.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	if err = json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if status > 0 && res.StatusCode != status || status == 0 && res.StatusCode != 200 && res.StatusCode != 201 {
		t.Fatalf("adjustment: want %d got %d: %v", status, res.StatusCode, body)
	}
	return body
}

func TestCreditAdjustmentSharesEvidenceConsumptionWithAutomaticSettlementAndRaces(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "evidence-correction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	config := atlasInput()
	config["unique_code_max"] = 7
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(config), 200)["data"].(map[string]any)
	connection := atlas["connection"].(map[string]any)["id"].(string)
	one := expiredPurchase(t, f, c, "expired-one")
	two := expiredPurchase(t, f, c, "expired-two")
	input := func(p map[string]any, evidence string) map[string]any {
		return map[string]any{"user_id": uid, "delta": 10000, "reason": "Pemeriksaan pembayaran", "source_reference": "laporan 22", "payment_id": p["id"], "provider_id": evidence, "payment_reviewed": true}
	}
	adjustmentCall(t, a, "resolve-one", input(one, "manual-used"), 201)
	if e := adjustmentCall(t, a, "resolve-one-again", input(one, "another-id"), 409)["error"].(map[string]any); e["code"] != "purchase_already_resolved" {
		t.Fatalf("double correction: %v", e)
	}
	if e := adjustmentCall(t, a, "resolve-two", input(two, "manual-used"), 409)["error"].(map[string]any); e["code"] != "provider_evidence_consumed" {
		t.Fatalf("reused manual evidence: %v", e)
	}
	active := purchaseCall(t, c, "automatic", 10000, 201)["data"].(map[string]any)
	var mu sync.Mutex
	record := evidenceRecord(active, connection, "manual-used")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{record}})
	}))
	defer server.Close()
	poll := func() {
		if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
			t.Error(err)
		}
	}
	f.clock.Add(int64(10 * time.Second))
	poll()
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+active["id"].(string), "", 200)["data"].(map[string]any); got["status"] != "pending" {
		t.Fatalf("automatic reused manual evidence: %v", got)
	}
	mu.Lock()
	record = evidenceRecord(active, connection, "automatic-used")
	mu.Unlock()
	f.clock.Add(int64(10 * time.Second))
	poll()
	if e := adjustmentCall(t, a, "resolve-two", input(two, "automatic-used"), 409)["error"].(map[string]any); e["code"] != "provider_evidence_consumed" {
		t.Fatalf("manual reused automatic evidence: %v", e)
	}
	active = purchaseCall(t, c, "racing", 10000, 201)["data"].(map[string]any)
	mu.Lock()
	record = evidenceRecord(active, connection, "racing-id")
	mu.Unlock()
	f.clock.Add(int64(10 * time.Second))
	var result map[string]any
	var wg sync.WaitGroup
	wg.Go(poll)
	wg.Go(func() { result = adjustmentCall(t, a, "resolve-race", input(two, "racing-id"), -1) })
	wg.Wait()
	got := c.call("GET", "/api/v1/dashboard/transactions/"+active["id"].(string), "", 200)["data"].(map[string]any)
	manualWon := result["data"] != nil
	if manualWon && got["status"] != "pending" || !manualWon && (got["status"] != "success" || result["error"].(map[string]any)["code"] != "provider_evidence_consumed") {
		t.Fatalf("exactly one path must consume racing evidence: %v %v", result, got)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "31000" || len(credits["entries"].([]any)) != 4 {
		t.Fatalf("evidence must credit at most once across paths: %v", credits)
	}
}

func TestCreditAdjustmentRollbackAllWritesAndRetryLeavesNoConsumedEvidence(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "rollback-correction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	enrollment, _ := url.Parse(f.h.adminCLI("admin-totp-init", fixtureEncryptionKey, true))
	a := newIdentityClient(t, f.server.URL)
	a.fixture = f
	login := func() {
		a.call("POST", "/api/v1/admin/auth/login", jsonInput(map[string]any{"token": adminTestToken, "code": authenticatorCode(t, enrollment.Query().Get("secret"), time.Unix(0, f.clock.Load()))}), 200)
	}
	login()
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	for i, table := range []string{"provider_consumptions", "credit_ledger", "credit_adjustments", "admin_audit"} {
		key := fmt.Sprintf("rollback-%d", i)
		p := expiredPurchase(t, f, c, key)
		if i == 3 {
			login()
		}
		input := map[string]any{"user_id": uid, "delta": 10000, "reason": "Pemeriksaan", "source_reference": "bukti diperiksa", "payment_id": p["id"], "provider_id": key, "payment_reviewed": true}
		f.h.sql(`CREATE FUNCTION reject_adjustment_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'private-database-failure'; END $$; CREATE TRIGGER reject_adjustment_fixture BEFORE INSERT ON ` + table + ` FOR EACH ROW EXECUTE FUNCTION reject_adjustment_fixture()`)
		failure := adjustmentCall(t, a, key, input, 503)
		encoded, _ := json.Marshal(failure)
		if strings.Contains(string(encoded), "private-database-failure") {
			t.Fatal("raw database failure escaped")
		}
		credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
		got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
		audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
		if credits["balance"] != float64(1000+i*10000) || len(credits["entries"].([]any)) != i+1 || got["credit_adjustment"] != nil || got["status"] != "expired" || len(audit) != i+2 {
			t.Fatalf("%s rollback left partial effects: %v %v %v", table, credits, got, audit)
		}
		f.h.sql(`DROP TRIGGER reject_adjustment_fixture ON ` + table + `; DROP FUNCTION reject_adjustment_fixture()`)
		adjustmentCall(t, a, key, input, 201)
	}
}

func TestCreditAdjustmentValidationAuthorizationOverflowAndRecipientIsolation(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "validation-correction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	other := verifiedOwner(t, f, "other-correction@example.test")
	a := atlasAdmin(t, f)
	base := map[string]any{"user_id": uid, "delta": 100, "reason": "Koreksi", "source_reference": "incident-22"}
	for i, change := range []map[string]any{{"user_id": "a\x00b"}, {"payment_id": "a\x00b"}, {"delta": 0}, {"delta": 1.5}, {"delta": "100"}, {"delta": int64(-9223372036854775808)}, {"delta": 9007199254740992}, {"reason": " "}, {"reason": "a\nb"}, {"source_reference": " "}, {"source_reference": "a\x00b"}, {"source_reference": strings.Repeat("x", 501)}, {"provider_id": "evidence"}, {"payment_reviewed": true}, {"unknown": "value"}} {
		input := map[string]any{}
		for k, v := range base {
			input[k] = v
		}
		for k, v := range change {
			input[k] = v
		}
		adjustmentCall(t, a, fmt.Sprintf("invalid-%d", i), input, 400)
	}
	for _, key := range []string{"", " ", strings.Repeat("a", 129)} {
		adjustmentCall(t, a, key, base, 400)
	}
	for _, scenario := range []struct {
		method, origin, site string
		status               int
	}{{"POST", "", "", 403}, {"POST", "https://evil.example", "", 403}, {"POST", "http://atlas.example.test", "cross-site", 403}, {"PUT", "http://atlas.example.test", "", 405}} {
		r, _ := http.NewRequest(scenario.method, a.base+"/api/v1/admin/credit-adjustments", strings.NewReader(jsonInput(base)))
		r.Header.Set("Origin", scenario.origin)
		r.Header.Set("Sec-Fetch-Site", scenario.site)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", "valid")
		res, err := a.http.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != scenario.status || res.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("Admin guard: %d", res.StatusCode)
		}
	}
	assertRegistrationBonus(t, c)
	// Exact signed arithmetic rejects both upper and lower overflow, without binding the key.
	for i, boundary := range []struct {
		balance string
		delta   int
	}{{"9223372036854775800", 100}, {"-9223372036854775800", -100}} {
		f.h.sql(`UPDATE credit_accounts SET balance=` + boundary.balance + ` WHERE user_id='` + uid + `'`)
		input := map[string]any{"user_id": uid, "delta": boundary.delta, "reason": "Overflow", "source_reference": "incident"}
		if e := adjustmentCall(t, a, fmt.Sprintf("overflow-%d", i), input, 409)["error"].(map[string]any); e["code"] != "credit_balance_overflow" {
			t.Fatalf("overflow must conflict: %v", e)
		}
	}
	f.h.sql(`UPDATE credit_accounts SET balance=1000 WHERE user_id='` + uid + `'`)
	result := adjustmentCall(t, a, "valid", base, 201)["data"].(map[string]any)
	other.call("GET", "/api/v1/admin/credit-adjustments/"+result["id"].(string), "", 401)
	assertRegistrationBonus(t, other)
	f.clock.Add(int64(time.Hour))
	adjustmentCall(t, a, "valid", base, 401)
	if credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any); credits["balance_exact"] != "1100" || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("rejected requests changed balance: %v", credits)
	}
}

func TestCreditAdjustmentRejectsWrongPurchaseIntentAndRollsBackNegativeNotice(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "guarded-correction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	p := purchaseCall(t, c, "pending", 10000, 201)["data"].(map[string]any)
	input := map[string]any{"user_id": uid, "delta": 10000, "reason": "Pemeriksaan", "source_reference": "laporan", "payment_id": p["id"], "provider_id": "checked-id", "payment_reviewed": true}
	adjustmentCall(t, a, "pending", input, 409)
	regular := paymentCall(t, c, "ordinary", map[string]any{"merchant_code": "toko-01_A", "amount": 10000}, 201)["data"].(map[string]any)
	input["payment_id"] = regular["id"]
	adjustmentCall(t, a, "ordinary", input, 409)
	expired := expiredPurchase(t, f, c, "expired")
	input["payment_id"] = expired["id"]
	input["delta"] = 10007
	adjustmentCall(t, a, "total-not-principal", input, 409)
	input["delta"] = -10000
	adjustmentCall(t, a, "negative-resolution", input, 409)
	input["delta"] = 10000
	other := verifiedOwner(t, f, "wrong-recipient@example.test")
	input["user_id"] = other.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"]
	adjustmentCall(t, a, "wrong-recipient", input, 409)
	assertRegistrationBonus(t, c)
	assertRegistrationBonus(t, other)
	f.h.sql(`CREATE FUNCTION reject_adjustment_notice() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture'; END $$; CREATE TRIGGER reject_adjustment_notice BEFORE INSERT ON user_notifications FOR EACH ROW EXECUTE FUNCTION reject_adjustment_notice()`)
	negative := map[string]any{"user_id": uid, "delta": -1100, "reason": "Koreksi negatif", "source_reference": "incident"}
	adjustmentCall(t, a, "negative", negative, 503)
	assertRegistrationBonus(t, c)
	if notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any); len(notices) != 0 {
		t.Fatalf("rollback notice: %v", notices)
	}
	f.h.sql(`DROP TRIGGER reject_adjustment_notice ON user_notifications; DROP FUNCTION reject_adjustment_notice()`)
	adjustmentCall(t, a, "negative", negative, 201)
	adjustmentCall(t, a, "negative", negative, 200)
	if credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any); credits["balance_exact"] != "-100" || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("signed notice retry: %v", credits)
	}
}

func expiredPurchase(t *testing.T, f *identityFixture, c *identityClient, key string) map[string]any {
	t.Helper()
	p := purchaseCall(t, c, key, 10000, 201)["data"].(map[string]any)
	end, _ := time.Parse(time.RFC3339Nano, p["checking_ends_at"].(string))
	f.clock.Store(end.UnixNano())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true})
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { settlementWorker(t, f, server.URL).Run(ctx); close(stopped) }()
	defer func() { cancel(); <-stopped }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
		if got["status"] == "expired" {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatal("worker did not expire purchase")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestCreditAdjustmentResolvesExpiredPurchaseWithoutRewritingFinalStatus(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "expired-correction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	p := expiredPurchase(t, f, c, "expired")
	id := p["id"].(string)
	page := a.call("GET", "/api/v1/admin/credit-purchases?q=expired-correction&status=expired", "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 1 {
		t.Fatalf("Admin must find expired purchases: %v", page)
	}
	detail := a.call("GET", "/api/v1/admin/credit-purchases/"+id, "", 200)["data"].(map[string]any)
	if detail["payment"].(map[string]any)["total"] != float64(10007) || detail["connection_id"] == "" {
		t.Fatalf("Admin must see original snapshot and namespace: %v", detail)
	}
	input := map[string]any{"user_id": uid, "delta": 10000, "reason": "Pembayaran terlambat telah diperiksa", "source_reference": "laporan pembayaran 22", "payment_id": id, "provider_id": "000012345678901234567890", "payment_reviewed": true}
	unchecked := map[string]any{}
	for k, v := range input {
		unchecked[k] = v
	}
	unchecked["payment_reviewed"] = false
	adjustmentCall(t, a, "resolve", unchecked, 400)
	result := adjustmentCall(t, a, "resolve", input, 201)["data"].(map[string]any)
	if result["balance_after_exact"] != "11000" || result["payment_id"] != id || result["provider_id"] != "000012345678901234567890" || result["payment_reviewed"] != true {
		t.Fatalf("resolution must retain Admin review: %v", result)
	}
	got := purchaseCall(t, c, "expired", 10000, 200)["data"].(map[string]any)
	resolution := got["credit_adjustment"].(map[string]any)
	if got["status"] != "expired" || got["status_version"] != p["status_version"] || got["provider_evidence"] != nil || resolution["id"] != result["id"] {
		t.Fatalf("resolution must not pretend automatic success: %v", got)
	}
	history := c.call("GET", "/api/v1/dashboard/credit-purchases", "", 200)["data"].(map[string]any)["history"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if history["credit_adjustment"].(map[string]any)["id"] != result["id"] {
		t.Fatalf("history must show resolution: %v", history)
	}
	ledger := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)["entries"].([]any)[0].(map[string]any)
	if ledger["payment_id"] != id || ledger["delta"] != float64(10000) {
		t.Fatalf("ledger must link original expired purchase, principal only: %v", ledger)
	}
	publicPath := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
	public := newIdentityClient(t, f.server.URL).call("GET", publicPath, "", 200)["data"].(map[string]any)
	if public["status"] != "expired" || public["whatsapp"] != "+6289876543210" || public["credit_adjustment"] != nil {
		t.Fatalf("public contact/finality/privacy: %v", public)
	}
	c.call("GET", "/api/v1/admin/credit-purchases/"+id, "", 401)
}

func TestCreditAdjustmentSignedCorrectionKeepsHistoryAndAudit(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "correction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	input := map[string]any{"user_id": id, "delta": -1500, "reason": "Koreksi pencatatan", "source_reference": "incident-22/bonus"}
	adjustmentCall(t, c, "correction", input, 401)
	result := adjustmentCall(t, a, "correction", input, 201)["data"].(map[string]any)
	if result["balance_after_exact"] != "-500" || result["delta"] != float64(-1500) || result["actor"] != "admin" {
		t.Fatalf("signed correction result: %v", result)
	}
	retry := adjustmentCall(t, a, "correction", input, 200)["data"].(map[string]any)
	if retry["id"] != result["id"] {
		t.Fatal("retry duplicated adjustment")
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "-500" || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("correction must append, not replace: %v", credits)
	}
	var entry map[string]any
	for _, raw := range credits["entries"].([]any) {
		e := raw.(map[string]any)
		if e["kind"] == "credit_adjustment" {
			entry = e
		}
	}
	if entry["kind"] != "credit_adjustment" || entry["source_reference"] != "incident-22/bonus" || entry["adjustment_id"] != result["id"] {
		t.Fatalf("correction needs visible source: %v", entry)
	}
	read := a.call("GET", "/api/v1/admin/credit-adjustments/"+result["id"].(string), "", 200)["data"].(map[string]any)
	if read["reason"] != "Koreksi pencatatan" {
		t.Fatalf("durable result: %v", read)
	}
	audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)[0].(map[string]any)
	if audit["action"] != "admin_credit_adjusted" || audit["target"] != result["id"] || audit["reason"] != "Koreksi pencatatan" {
		t.Fatalf("linked audit: %v", audit)
	}
	notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any)
	if len(notices) != 1 || notices[0].(map[string]any)["kind"] != "negative_balance" {
		t.Fatalf("crossing negative needs one atomic notice: %v", notices)
	}
}

func TestCreditAdjustmentConcurrentRetriesAndDistinctSignedPostings(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "parallel-correction@example.test")
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	input := map[string]any{"user_id": uid, "delta": 100, "reason": "Koreksi", "source_reference": "incident-22"}
	var wg sync.WaitGroup
	ids := make(chan string, 8)
	for range 8 {
		wg.Go(func() {
			ids <- adjustmentCall(t, a, "same-correction", input, 0)["data"].(map[string]any)["id"].(string)
		})
	}
	wg.Wait()
	close(ids)
	id := ""
	for got := range ids {
		if id != "" && got != id {
			t.Fatal("duplicate correction")
		}
		id = got
	}
	changed := map[string]any{"user_id": uid, "delta": 101, "reason": "Koreksi", "source_reference": "incident-22"}
	if e := adjustmentCall(t, a, "same-correction", changed, 409)["error"].(map[string]any); e["code"] != "idempotency_conflict" {
		t.Fatalf("intent conflict: %v", e)
	}
	for i := range 8 {
		wg.Go(func() {
			adjustmentCall(t, a, fmt.Sprintf("separate-%d", i), map[string]any{"user_id": uid, "delta": -100, "reason": "Koreksi paralel", "source_reference": fmt.Sprintf("incident/%d", i)}, 201)
		})
	}
	wg.Wait()
	f.restart()
	a.base, c.base = f.server.URL, f.server.URL
	if retry := adjustmentCall(t, a, "same-correction", input, 200)["data"].(map[string]any); retry["id"] != id || retry["balance_after_exact"] != "1100" {
		t.Fatalf("durable historical result: %v", retry)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "300" || len(credits["entries"].([]any)) != 10 {
		t.Fatalf("serialized signed history: %v", credits)
	}
}

func TestCreditAdjustmentConcurrentResolutionAndHistoricalNamespace(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "same-purchase@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	connection := atlas["connection"].(map[string]any)["id"].(string)
	p := expiredPurchase(t, f, c, "expired")
	config := atlasInput()
	newAccount := providerAuthCall(t, a, "/api/v1/admin/provider-auth", "another-account", `{"provider":"gopay","access_token":"another-account","merchant_id":"another-account"}`, 200)["data"].(map[string]any)
	config["connection_id"] = newAccount["connection_id"]
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(config), 200)
	input := map[string]any{"user_id": uid, "delta": 10000, "reason": "Pemeriksaan", "source_reference": "laporan", "payment_id": p["id"], "provider_id": "0001", "payment_reviewed": true}
	results := make(chan map[string]any, 8)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() { results <- adjustmentCall(t, a, fmt.Sprintf("resolution-%d", i), input, -1) })
	}
	wg.Wait()
	close(results)
	winners := 0
	for result := range results {
		if data, ok := result["data"].(map[string]any); ok {
			winners++
			if data["connection_id"] != connection {
				t.Fatalf("must use original namespace, not current Atlas source: %v", data)
			}
		} else if result["error"].(map[string]any)["code"] != "purchase_already_resolved" {
			t.Fatalf("concurrent loser must be a business conflict: %v", result)
		}
	}
	if winners != 1 {
		t.Fatalf("want one correction, got %d", winners)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance_exact"] != "11000" || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("concurrent resolution duplicated postings: %v", credits)
	}
}
