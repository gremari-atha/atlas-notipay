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

func atlasInput() map[string]any {
	input := merchantInput()
	input["name"], input["code"], input["whatsapp"] = "Merchant Atlas", "atlas", "+6289876543210"
	input["unique_code_min"], input["unique_code_max"] = 7, 9
	input["reason"] = "Konfigurasi pembelian Kredit"
	return input
}

func TestCreditPurchaseSettlementIsAtomicExactlyOnceAndCreditsEachBuyerNotThePlatform(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "buyer-one@example.test")
	one.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	two := verifiedOwner(t, f, "buyer-two@example.test")
	two.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	connection := atlas["connection"].(map[string]any)["id"].(string)
	f.h.sql(`UPDATE credit_accounts SET balance=-500 WHERE user_id=(SELECT id FROM users WHERE email='buyer-one@example.test')`)
	p1 := purchaseCall(t, one, "buy-one", 50000, 201)["data"].(map[string]any)
	p2 := purchaseCall(t, two, "buy-two", 50000, 201)["data"].(map[string]any)
	if p1["total"] != float64(50007) || p2["total"] != float64(50008) {
		t.Fatalf("platform connection must allocate across buyers: %v %v", p1, p2)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.ConnectionID != connection || req.Credential != "private-provider-token" {
			t.Errorf("wrong platform source/credential: %s", req.ConnectionID)
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p1, connection, "atlas-01"), evidenceRecord(p2, connection, "atlas-02")}})
	}))
	defer server.Close()
	f.h.sql(`CREATE FUNCTION reject_purchase_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.kind='credit_purchase' THEN RAISE EXCEPTION 'fixture notification outage'; END IF; RETURN NEW; END $$; CREATE TRIGGER reject_purchase_fixture BEFORE INSERT ON user_notifications FOR EACH ROW EXECUTE FUNCTION reject_purchase_fixture()`)
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err == nil {
		t.Fatal("notification failure must roll back success, evidence and credit")
	}
	for _, buyer := range []struct {
		c       *identityClient
		p       map[string]any
		balance float64
	}{{one, p1, -500}, {two, p2, 1000}} {
		p := buyer.c.call("GET", "/api/v1/dashboard/transactions/"+buyer.p["id"].(string), "", 200)["data"].(map[string]any)
		credits := buyer.c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
		if p["status"] != "pending" || credits["balance"] != buyer.balance || len(credits["entries"].([]any)) != 1 {
			t.Fatalf("partial settlement escaped: %v %v", p, credits)
		}
	}
	f.h.sql(`DROP TRIGGER reject_purchase_fixture ON user_notifications; DROP FUNCTION reject_purchase_fixture()`)
	f.restart()
	one.base, two.base = f.server.URL, f.server.URL
	// Freeze stops access/new purchases, not settlement of accepted purchases.
	f.h.sql(`UPDATE users SET access_frozen=true`)
	f.clock.Add(int64(31 * time.Second))
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	f.h.sql(`UPDATE users SET access_frozen=false`)
	for _, buyer := range []struct {
		c       *identityClient
		p       map[string]any
		key     string
		balance float64
	}{{one, p1, "buy-one", 49500}, {two, p2, "buy-two", 51000}} {
		p := purchaseCall(t, buyer.c, buyer.key, 50000, 200)["data"].(map[string]any)
		if p["id"] != buyer.p["id"] || p["status"] != "success" || p["fee"] != float64(0) || p["provider_evidence"].(map[string]any)["connection_id"] != connection {
			t.Fatalf("retry lost authoritative purchase result: %v", p)
		}
		if p["connection"] != nil {
			t.Fatalf("buyer must not see shared platform connection diagnostics: %v", p["connection"])
		}
		credits := buyer.c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
		entries := credits["entries"].([]any)
		if credits["balance"] != buyer.balance || len(entries) != 2 {
			t.Fatalf("credit must post once to buyer, arithmetic covers negative balance: %v", credits)
		}
		entry := entries[0].(map[string]any)
		if entry["kind"] != "credit_purchase" || entry["delta"] != float64(50000) || entry["source_id"] != "credit_purchase/"+p["id"].(string) {
			t.Fatalf("only principal may be credited: %v", entry)
		}
		notices := buyer.c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
		items := notices["items"].([]any)
		if len(items) != 1 || notices["unread_count"] != float64(1) || items[0].(map[string]any)["kind"] != "credit_purchase" || items[0].(map[string]any)["link"] != "/transaksi/"+p["id"].(string) {
			t.Fatalf("success must notify once: %v", notices)
		}
		other := one
		if buyer.c == one {
			other = two
		}
		other.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 404)
	}
}

func atlasAdmin(t *testing.T, f *identityFixture) *identityClient {
	t.Helper()
	enrollment, _ := url.Parse(f.h.adminCLI("admin-totp-init", fixtureEncryptionKey, true))
	c := newIdentityClient(t, f.server.URL)
	c.fixture = f
	c.call("POST", "/api/v1/admin/auth/login", jsonInput(map[string]any{"token": adminTestToken, "code": authenticatorCode(t, enrollment.Query().Get("secret"), time.Unix(0, f.clock.Load()))}), 200)
	return c
}

func purchaseCall(t *testing.T, c *identityClient, key string, amount any, status int) map[string]any {
	t.Helper()
	r, _ := http.NewRequest("POST", c.base+"/api/v1/dashboard/credit-purchases", strings.NewReader(jsonInput(map[string]any{"amount": amount})))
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
	if (status != 0 && res.StatusCode != status) || (status == 0 && res.StatusCode != 200 && res.StatusCode != 201) {
		t.Fatalf("purchase: want %d got %d: %v", status, res.StatusCode, body)
	}
	return body
}

func TestCreditPurchaseCreationUsesAtlasAndValidatesPrincipalWithoutFeeOrBalanceGate(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "purchase@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	if e := purchaseCall(t, c, "unconfigured", 10000, 409)["error"].(map[string]any); e["code"] != "credit_purchase_unavailable" {
		t.Fatalf("must not fall back to user's Merchant: %v", e)
	}
	a := atlasAdmin(t, f)
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	for i, amount := range []any{0, -10000, 9999, 10001, 4999999, 5000001, 10000.5, "10000"} {
		purchaseCall(t, c, fmt.Sprintf("invalid-%d", i), amount, 400)
	}
	// Account restriction controls have no Admin HTTP yet (ticket 23).
	f.h.sql(`UPDATE users SET payments_blocked=true; UPDATE credit_accounts SET balance=-500`)
	for i, amount := range []int{10000, 5000000} {
		p := purchaseCall(t, c, fmt.Sprintf("valid-%d", i), amount, 201)["data"].(map[string]any)
		if p["kind"] != "credit_purchase" || p["amount"] != float64(amount) || p["fee"] != float64(0) || p["rate_percent"] != "0.000000" || p["merchant_code"] != "atlas" || p["whatsapp"] != "+6289876543210" {
			t.Fatalf("wrong purchase snapshot: %v", p)
		}
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(-500) || len(credits["entries"].([]any)) != 1 {
		t.Fatalf("creation must not post or reserve: %v", credits)
	}
	list := c.call("GET", "/api/v1/dashboard/merchants", "", 200)["data"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["code"] == "atlas" {
		t.Fatalf("platform Merchant exposed as user Merchant: %v", list)
	}
	config := merchantInput()
	config["connection_id"] = atlas["connection"].(map[string]any)["id"]
	config["code"] = "cannot-use-atlas"
	c.call("POST", "/api/v1/dashboard/merchants", jsonInput(config), 404)
	c.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 401)
	f.h.sql(`UPDATE users SET access_frozen=true`)
	if e := purchaseCall(t, c, "frozen", 10000, 403)["error"].(map[string]any); e["code"] != "account_frozen" {
		t.Fatalf("freeze bypassed: %v", e)
	}
}

func TestAtlasMerchantPreservesActiveSourceAndSnapshotsAndCanReconnectSameAccount(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "snapshot-buyer@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	a := atlasAdmin(t, f)
	input := atlasInput()
	input["connection_id"] = m["connection"].(map[string]any)["id"]
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(input), 404)
	input = atlasInput()
	input["qris_payload"] = "invalid"
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(input), 400)
	if a.call("GET", "/api/v1/admin/atlas-merchant", "", 200)["data"] != nil {
		t.Fatal("invalid configuration must not leave partial Merchant")
	}
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	p := purchaseCall(t, c, "snapshot", 50000, 201)["data"].(map[string]any)
	input = atlasInput()
	input["outlet_filter"] = "different-outlet"
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(input), 409)
	input = atlasInput()
	input["connection_id"] = "different-connection"
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(input), 409)
	input = atlasInput()
	input["name"], input["whatsapp"] = "Atlas Baru", "+6281112223334"
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(input), 200)
	publicPath := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
	public := newIdentityClient(t, f.server.URL).call("GET", publicPath, "", 200)["data"].(map[string]any)
	if public["kind"] != "credit_purchase" || public["merchant_name"] != "Merchant Atlas" || public["whatsapp"] != "+6289876543210" {
		t.Fatalf("active purchase must keep snapshot and Atlas support: %v", public)
	}
	reconnectFixture(a, atlas["connection"].(map[string]any)["id"].(string), "rotated-atlas-token")
	rotated := a.call("GET", "/api/v1/admin/atlas-merchant", "", 200)["data"].(map[string]any)
	if rotated["connection"].(map[string]any)["id"] != atlas["connection"].(map[string]any)["id"] {
		t.Fatal("rotation must not move namespace")
	}
	f.h.sql(`UPDATE provider_connections SET status='credentials_rejected' WHERE owner_kind='atlas'`)
	purchaseCall(t, c, "unready", 10000, 409)
	// Lost-response retries recover an existing purchase even after readiness changes.
	if retry := purchaseCall(t, c, "snapshot", 50000, 200)["data"].(map[string]any); retry["id"] != p["id"] {
		t.Fatalf("readiness replaced idempotent result: %v", retry)
	}
	purchaseCall(t, c, "snapshot", 51000, 409)
	audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
	// Reconnect is a session operation, no longer a third Merchant save.
	if len(audit) != 3 {
		t.Fatalf("failed saves must not append success audit: %v", audit)
	}
}

func TestCreditPurchaseNeverReusesEvidenceOrReopensExpiryAndKeepsHistoryAfterAtlasSourceChanges(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "evidence-buyer@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	config := atlasInput()
	config["unique_code_max"] = 7
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(config), 200)["data"].(map[string]any)
	connection := atlas["connection"].(map[string]any)["id"].(string)
	p := purchaseCall(t, c, "first", 10000, 201)["data"].(map[string]any)
	purchaseCall(t, c, "exhausted", 10000, 409)
	var mu sync.Mutex
	record := evidenceRecord(p, connection, "consumed-atlas-id")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{record}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	second := purchaseCall(t, c, "second", 10000, 201)["data"].(map[string]any)
	if second["total"] != float64(10007) {
		t.Fatalf("final allocation not released: %v", second)
	}
	mu.Lock()
	record = evidenceRecord(second, connection, "consumed-atlas-id")
	mu.Unlock()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+second["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "pending" {
		t.Fatal("provider identity reused")
	}
	end, _ := time.Parse(time.RFC3339Nano, second["checking_ends_at"].(string))
	f.clock.Store(end.UnixNano())
	// Run the production worker's deadline loop, not a direct domain transition.
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	worker := settlementWorker(t, f, server.URL)
	go func() { worker.Run(ctx); close(stopped) }()
	defer func() { cancel(); <-stopped }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := c.call("GET", "/api/v1/dashboard/transactions/"+second["id"].(string), "", 200)["data"].(map[string]any)
		if got["status"] == "expired" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("production worker did not advance overdue purchase: %v", got)
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-stopped
	mu.Lock()
	record = evidenceRecord(second, connection, "late-atlas-id")
	mu.Unlock()
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := purchaseCall(t, c, "second", 10000, 200)["data"].(map[string]any)["status"]; got != "expired" {
		t.Fatal("late evidence reopened final purchase")
	}
	newAccount := providerAuthCall(t, a, "/api/v1/admin/provider-auth", "another-platform-account", `{"provider":"gopay","access_token":"another-platform-account","merchant_id":"another-platform-account"}`, 200)["data"].(map[string]any)
	config["connection_id"] = newAccount["connection_id"]
	config["name"] = "Atlas berikutnya"
	updated := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(config), 200)["data"].(map[string]any)
	if updated["connection"].(map[string]any)["id"] == connection {
		t.Fatal("different provider account must have a new persistent namespace")
	}
	third := purchaseCall(t, c, "third", 10000, 201)["data"].(map[string]any)
	if third["merchant_name"] != "Atlas berikutnya" {
		t.Fatalf("new purchase did not use latest configuration: %v", third)
	}
	first := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if first["merchant_name"] != "Merchant Atlas" || first["provider_evidence"].(map[string]any)["connection_id"] != connection {
		t.Fatalf("history source was moved: %v", first)
	}
	history := c.call("GET", "/api/v1/dashboard/credit-purchases?limit=2", "", 200)["data"].(map[string]any)["history"].(map[string]any)
	if len(history["items"].([]any)) != 2 || history["next_cursor"] == "" {
		t.Fatalf("purchase history must paginate: %v", history)
	}
	next := c.call("GET", "/api/v1/dashboard/credit-purchases?limit=2&cursor="+url.QueryEscape(history["next_cursor"].(string)), "", 200)["data"].(map[string]any)["history"].(map[string]any)
	if len(next["items"].([]any)) != 1 || next["next_cursor"] != "" {
		t.Fatalf("purchase history continuation incorrect: %v", next)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(11000) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("expired/pending purchase incorrectly credited: %v", credits)
	}
}

func TestCreditPurchaseConcurrentCreationRollsBackCleanlyAndHonorsTotalChannelCap(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "race-buyer@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	f.h.sql(`CREATE FUNCTION reject_purchase_creation_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture'; END $$; CREATE TRIGGER reject_purchase_creation_fixture BEFORE INSERT ON payment_events FOR EACH ROW EXECUTE FUNCTION reject_purchase_creation_fixture()`)
	purchaseCall(t, c, "rollback", 10000, 503)
	history := c.call("GET", "/api/v1/dashboard/credit-purchases", "", 200)["data"].(map[string]any)["history"].(map[string]any)
	if len(history["items"].([]any)) != 0 {
		t.Fatalf("creation rollback left a payment: %v", history)
	}
	f.h.sql(`DROP TRIGGER reject_purchase_creation_fixture ON payment_events; DROP FUNCTION reject_purchase_creation_fixture()`)
	var wg sync.WaitGroup
	ids := make(chan string, 8)
	for range 8 {
		wg.Go(func() {
			p := purchaseCall(t, c, "rollback", 10000, 0)["data"].(map[string]any)
			ids <- p["id"].(string)
		})
	}
	wg.Wait()
	close(ids)
	id := ""
	for got := range ids {
		if id != "" && got != id {
			t.Fatal("racing retries created multiple purchases")
		}
		id = got
	}
	history = c.call("GET", "/api/v1/dashboard/credit-purchases", "", 200)["data"].(map[string]any)["history"].(map[string]any)
	if len(history["items"].([]any)) != 1 || history["items"].([]any)[0].(map[string]any)["unique_code"] != float64(7) {
		t.Fatalf("rollback leaked allocation/intent: %v", history)
	}
	// The same key belongs to a different operation for ordinary payments.
	regular := paymentCall(t, c, "rollback", map[string]any{"merchant_code": "toko-01_A", "amount": 10000}, 201)["data"].(map[string]any)
	if regular["id"] == id || regular["kind"] != "payment" {
		t.Fatalf("operation scopes collided: %v", regular)
	}
	config := atlasInput()
	config["unique_code_min"], config["unique_code_max"] = 4999999, int64(9223372036854775807)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(config), 200)
	first := purchaseCall(t, c, "cap-one", 5000000, 201)["data"].(map[string]any)
	last := purchaseCall(t, c, "cap-two", 5000000, 201)["data"].(map[string]any)
	if first["total"] != float64(9999999) || last["total"] != float64(10000000) {
		t.Fatalf("total channel bounds incorrect: %v %v", first, last)
	}
	purchaseCall(t, c, "cap-three", 5000000, 409)
	assertRegistrationBonus(t, c)
}

func TestAtlasMerchantAdminConfigurationIsMaskedAuditedAndSingleton(t *testing.T) {
	f := newAdminFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.fixture = &identityFixture{h: f.h, pool: f.pool}
	c.call("GET", "/api/v1/admin/atlas-merchant", "", 401)
	secret := f.configure("admin-totp-init")
	f.login(c, secret)
	if got := c.call("GET", "/api/v1/admin/atlas-merchant", "", 200)["data"]; got != nil {
		t.Fatalf("unconfigured Merchant Atlas must be explicit: %v", got)
	}
	f.h.sql(`CREATE FUNCTION reject_atlas_audit_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='atlas_merchant_configured' THEN RAISE EXCEPTION 'fixture'; END IF; RETURN NEW; END $$; CREATE TRIGGER reject_atlas_audit_fixture BEFORE INSERT ON admin_audit FOR EACH ROW EXECUTE FUNCTION reject_atlas_audit_fixture()`)
	c.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 503)
	if c.call("GET", "/api/v1/admin/atlas-merchant", "", 200)["data"] != nil {
		t.Fatal("audit failure must roll back the whole configuration")
	}
	f.h.sql(`DROP TRIGGER reject_atlas_audit_fixture ON admin_audit; DROP FUNCTION reject_atlas_audit_fixture()`)
	saved := c.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	if saved["name"] != "Merchant Atlas" || saved["connection"].(map[string]any)["token"] != "********" {
		t.Fatalf("configuration missing or secret exposed: %v", saved)
	}
	input := atlasInput()
	input["name"] = "Atlas Terbaru"
	updated := c.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(input), 200)["data"].(map[string]any)
	if updated["id"] != saved["id"] || updated["connection"].(map[string]any)["id"] != saved["connection"].(map[string]any)["id"] {
		t.Fatalf("update replaced platform identity: %v", updated)
	}
	got := c.call("GET", "/api/v1/admin/atlas-merchant", "", 200)["data"].(map[string]any)
	if got["name"] != "Atlas Terbaru" {
		t.Fatalf("configuration not persisted: %v", got)
	}
	audit := c.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
	if len(audit) != 3 || audit[0].(map[string]any)["action"] != "atlas_merchant_configured" || audit[0].(map[string]any)["reason"] != "Konfigurasi pembelian Kredit" {
		t.Fatalf("configuration must be audited: %v", audit)
	}
}
