package tests

import (
	"atlas-notipay/internal/provider"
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
)

func restrictionCall(t *testing.T, c *identityClient, userID, key, action, reason string, status int) map[string]any {
	t.Helper()
	req, _ := http.NewRequest("POST", c.base+"/api/v1/admin/users/"+userID+"/restrictions", strings.NewReader(jsonInput(map[string]any{"action": action, "reason": reason})))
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
	if (status != 0 && res.StatusCode != status) || (status == 0 && res.StatusCode != 200 && res.StatusCode != 201) {
		t.Fatalf("restriction %s: want %d got %d: %v", action, status, res.StatusCode, body)
	}
	return body
}

func TestAccountRestrictionDashboardKeyPurchaseAndRetryMatrix(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "matrix-restriction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	keys := []map[string]any{}
	for _, name := range []string{"Production", "Staging", "Revoked"} {
		keys = append(keys, c.call("POST", apiKeysPath, jsonInput(map[string]any{"name": name}), 201)["data"].(map[string]any))
	}
	c.call("POST", apiKeysPath+"/"+keys[2]["id"].(string)+"/revoke", `{}`, 200)
	a := atlasAdmin(t, f)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	input := map[string]any{"order_id": "restriction-accepted", "merchant_code": "toko-01_A", "amount": 10000, "mode": "qris_payload"}
	original := paymentCall(t, c, "accepted", input, 201)["data"].(map[string]any)
	newInput := map[string]any{"order_id": "restriction-new", "merchant_code": "toko-01_A", "amount": 10000, "mode": "qris_payload"}
	purchase := purchaseCall(t, c, "accepted-purchase", 10000, 201)["data"].(map[string]any)
	secondSession := newIdentityClient(t, c.base)
	login := `{"email":"matrix-restriction@example.test","password":"correct horse battery staple"}`
	secondSession.call("POST", "/api/v1/auth/login", login, 200)
	restrictionCall(t, a, id, "block", "block", "Internal", 201)
	for _, session := range []*identityClient{c, secondSession} {
		session.call("GET", "/api/v1/dashboard", "", 200)
		session.call("GET", "/api/v1/dashboard/transactions/"+original["id"].(string), "", 200)
		if e := paymentCall(t, session, "new", newInput, 403)["error"].(map[string]any); e["code"] != "payments_blocked" {
			t.Fatal(e)
		}
		if retry := paymentCall(t, session, "accepted", input, 200)["data"].(map[string]any); retry["id"] != original["id"] || retry["expires_at"] != original["expires_at"] {
			t.Fatal("block must preserve accepted retries")
		}
	}
	c.call("POST", "/api/v1/auth/login", login, 200)
	purchaseCall(t, c, "while-blocked", 11000, 201)
	for _, key := range keys[:2] {
		secret := key["secret"].(string)
		bearerCall(t, c.base, secret, "/api/v1/merchants", 200)
		bearerCall(t, c.base, secret, "/api/v1/credit-balance", 200)
		integrationPaymentCall(t, c.base, secret, "new", jsonInput(newInput), 403)
		integrationPaymentCall(t, c.base, secret, "accepted", jsonInput(input), 200)
	}
	restrictionCall(t, a, id, "freeze", "freeze", "Internal", 201)
	for _, session := range []*identityClient{c, secondSession} {
		for _, path := range []string{"/api/v1/auth/me", "/api/v1/dashboard", "/api/v1/credits", apiKeysPath, "/api/v1/dashboard/notifications", "/api/v1/dashboard/credit-purchases"} {
			session.call("GET", path, "", 401)
		}
		paymentCall(t, session, "accepted", input, 401)
		purchaseCall(t, session, "accepted-purchase", 10000, 401)
		if e := session.call("POST", "/api/v1/auth/login", login, 403)["error"].(map[string]any); e["code"] != "account_frozen" {
			t.Fatal(e)
		}
	}
	for _, key := range keys[:2] {
		secret := key["secret"].(string)
		for _, path := range []string{"/api/v1/merchants", "/api/v1/credit-balance", "/api/v1/transactions", "/api/v1/transactions/" + original["id"].(string)} {
			bearerCall(t, c.base, secret, path, 403)
		}
		integrationPaymentCall(t, c.base, secret, "accepted", jsonInput(input), 403)
		integrationPaymentCall(t, c.base, secret, "new", jsonInput(newInput), 403)
	}
	public := newIdentityClient(t, c.base)
	for _, p := range []map[string]any{original, purchase} {
		path := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
		if got := public.call("GET", path, "", 200)["data"].(map[string]any); got["qris_payload"] != p["qris_payload"] || got["status"] != "pending" {
			t.Fatal("freeze closed public checkout")
		}
	}
	restrictionCall(t, a, id, "unfreeze", "unfreeze", "Internal", 201)
	c.call("GET", "/api/v1/auth/me", "", 401)
	secondSession.call("GET", "/api/v1/auth/me", "", 401)
	c.call("POST", "/api/v1/auth/login", login, 200)
	for _, key := range keys[:2] {
		bearerCall(t, c.base, key["secret"].(string), "/api/v1/credit-balance", 200)
	}
	bearerCall(t, c.base, keys[2]["secret"].(string), "/api/v1/credit-balance", 401)
	paymentCall(t, c, "new", newInput, 403) // Unfreeze does not unblock.
	restrictionCall(t, a, id, "unblock", "unblock", "Internal", 201)
	paymentCall(t, c, "new", newInput, 201)
	if retry := paymentCall(t, c, "accepted", input, 200)["data"].(map[string]any); retry["qris_payload"] != original["qris_payload"] || retry["expires_at"] != original["expires_at"] || retry["fee"] != original["fee"] {
		t.Fatal("restriction rewrote snapshot")
	}
}

// A gated body pauses creation after HTTP authentication but before the
// domain transaction. A freeze/unfreeze must not revive that revoked session.
func TestAccountRestrictionRevokedInFlightSessionCannotCreateOrRetryAfterUnfreeze(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "inflight-restriction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	input := map[string]any{"merchant_code": "toko-01_A", "amount": 10000}
	paymentCall(t, c, "retry", input, 201)
	for _, key := range []string{"new", "retry"} {
		if key == "retry" {
			c.call("POST", "/api/v1/auth/login", `{"email":"inflight-restriction@example.test","password":"correct horse battery staple"}`, 200)
		}
		started, release := make(chan struct{}), make(chan struct{})
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = &restrictionBody{ReadCloser: r.Body, started: started, release: release}
			f.server.Config.Handler.ServeHTTP(w, r)
		}))
		defer server.Close()
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/dashboard/transactions", strings.NewReader(jsonInput(input)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://atlas.example.test")
		req.Header.Set("Idempotency-Key", key)
		done := make(chan *http.Response, 1)
		go func() {
			res, err := c.http.Do(req)
			if err != nil {
				t.Error(err)
			}
			done <- res
		}()
		// The decoder only consumes the body after authenticating the session.
		<-started
		restrictionCall(t, a, id, "freeze-"+key, "freeze", "Internal", 201)
		restrictionCall(t, a, id, "unfreeze-"+key, "unfreeze", "Internal", 201)
		close(release)
		res := <-done
		if res == nil {
			t.Fatal("missing response")
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 401 {
			t.Fatalf("revoked in-flight %s used after unfreeze: %d %s", key, res.StatusCode, body)
		}
	}
}

type restrictionBody struct {
	io.ReadCloser
	started, release chan struct{}
	once             sync.Once
}

func (b *restrictionBody) Read(p []byte) (int, error) {
	b.once.Do(func() { close(b.started); <-b.release })
	return b.ReadCloser.Read(p)
}

func TestAccountRestrictionActivePaymentsPurchasesAndWebhookContinueWhileFrozen(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "active-restriction@example.test")
	received := make(chan map[string]any, 8)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		received <- body
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	config := merchantInput()
	config["webhook_url"] = receiver.URL
	m := c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	atlasConnection := atlas["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "active-payment", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	purchase := purchaseCall(t, c, "active-purchase", 50000, 201)["data"].(map[string]any)
	expiring := paymentCall(t, c, "expiring-payment", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	restrictionCall(t, a, id, "block", "block", "Internal", 201)
	restrictionCall(t, a, id, "freeze", "freeze", "Internal", 201)
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(received) != 2 {
		t.Fatal("login guard stopped pending event delivery")
	}
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		candidate := p
		if req.ConnectionID == atlasConnection {
			candidate = purchase
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(candidate, req.ConnectionID, "proof-"+req.ConnectionID)}})
	}))
	defer providerServer.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, providerServer.URL)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := webhookWorker(t, f).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(received) != 3 {
		t.Fatal("freeze stopped success webhook")
	}
	for range 3 {
		event := <-received
		if event["atlas"].(map[string]any)["kind"] != "payment" {
			t.Fatal("wrong payment kind delivered")
		}
	}
	public := newIdentityClient(t, c.base)
	for _, payment := range []map[string]any{p, purchase} {
		path := "/api/v1/public/payments/" + strings.TrimPrefix(payment["payment_url"].(string), "http://atlas.example.test/pay/")
		if got := public.call("GET", path, "", 200)["data"].(map[string]any); got["status"] != "success" {
			t.Fatalf("frozen checkout did not settle: %v", got)
		}
	}
	// The deadline loop also stays independent from login/account restrictions.
	end, _ := time.Parse(time.RFC3339Nano, expiring["checking_ends_at"].(string))
	f.clock.Store(end.UnixNano())
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { worker.Run(ctx); close(stopped) }()
	defer func() { cancel(); <-stopped }()
	path := "/api/v1/public/payments/" + strings.TrimPrefix(expiring["payment_url"].(string), "http://atlas.example.test/pay/")
	deadline := time.Now().Add(5 * time.Second)
	for public.call("GET", path, "", 200)["data"].(map[string]any)["status"] != "expired" {
		if time.Now().After(deadline) {
			t.Fatal("frozen payment deadline did not finalize")
		}
		time.Sleep(10 * time.Millisecond)
	}
	restrictionCall(t, a, id, "unfreeze", "unfreeze", "Internal", 201)
	c.call("POST", "/api/v1/auth/login", `{"email":"active-restriction@example.test","password":"correct horse battery staple"}`, 200)
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(50874) || len(credits["entries"].([]any)) != 3 {
		t.Fatalf("frozen settlement must post fee and purchase once: %v", credits)
	}
	got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if got["provider_evidence"].(map[string]any)["connection_id"] != connection {
		t.Fatal("settlement source changed")
	}
	events := webhookEvents(c, p["id"].(string))
	if len(events) != 2 {
		t.Fatal("active status events lost")
	}
	for _, raw := range events {
		if raw.(map[string]any)["runs"].([]any)[0].(map[string]any)["status"] != "delivered" {
			t.Fatal("delivery did not persist")
		}
	}
}

func TestAccountRestrictionRejectsInvalidAdminIntentsWithoutEffects(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "atomic-restriction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	for _, item := range []struct{ key, action, reason string }{{"", "block", "Internal"}, {" ", "block", "Internal"}, {strings.Repeat("x", 129), "block", "Internal"}, {"invalid", "both", "Internal"}, {"invalid", "freeze", ""}, {"invalid", "freeze", "reason\nforged"}, {"invalid", "freeze", strings.Repeat("x", 1001)}} {
		restrictionCall(t, a, id, item.key, item.action, item.reason, 400)
	}
	restrictionCall(t, a, "missing", "missing", "freeze", "Internal", 404)
	detail := a.call("GET", "/api/v1/admin/users/"+id, "", 200)["data"].(map[string]any)
	if len(detail["restrictions"].([]any)) != 0 || detail["user"].(map[string]any)["access_frozen"] != false {
		t.Fatal("invalid intents left restriction effects")
	}
}

func TestAccountRestrictionRollbackPreservesStateSessionsAuditAndInbox(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "rollback-restriction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	for i, table := range []string{"admin_account_restrictions", "admin_audit", "user_notifications"} {
		f.h.sql(`CREATE FUNCTION reject_restriction_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture-secret'; END $$; CREATE TRIGGER reject_restriction_fixture BEFORE INSERT ON ` + table + ` FOR EACH ROW EXECUTE FUNCTION reject_restriction_fixture()`)
		restrictionCall(t, a, id, fmt.Sprintf("rollback-%d", i), "freeze", "Internal", 503)
		c.call("GET", "/api/v1/dashboard", "", 200)
		detail := a.call("GET", "/api/v1/admin/users/"+id, "", 200)["data"].(map[string]any)
		if detail["user"].(map[string]any)["access_frozen"] != false || len(detail["restrictions"].([]any)) != 0 {
			t.Fatalf("failure left partial restriction: %v", detail)
		}
		if notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any); len(notices) != 0 {
			t.Fatal("rollback left notification")
		}
		f.h.sql(`DROP TRIGGER reject_restriction_fixture ON ` + table + `; DROP FUNCTION reject_restriction_fixture()`)
	}
	if audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any); len(audit) != 1 {
		t.Fatal("rollback left partial audit")
	}
}

func TestAccountRestrictionConcurrentRetriesAndReversalKeepOneOperation(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retry-restriction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	ids := make(chan string, 8)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			result := restrictionCall(t, a, id, "concurrent", "block", "Internal", 0)["data"].(map[string]any)
			ids <- result["id"].(string)
		})
	}
	wg.Wait()
	close(ids)
	var first string
	for id := range ids {
		if first != "" && first != id {
			t.Fatal("concurrent retries duplicated action")
		}
		first = id
	}
	noop := restrictionCall(t, a, id, "already-blocked", "block", "Internal", 201)["data"].(map[string]any)
	if noop["changed"] != false {
		t.Fatal("already blocked state must be a no-op")
	}
	detail := a.call("GET", "/api/v1/admin/users/"+id, "", 200)["data"].(map[string]any)
	if len(detail["restrictions"].([]any)) != 2 {
		t.Fatal("concurrent action persisted more than once")
	}
	if notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any); len(notices) != 1 {
		t.Fatal("no-op/retry notified more than once")
	}
	audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
	if len(audit) != 3 || audit[0].(map[string]any)["result"] != "unchanged" {
		t.Fatalf("audit not atomic/idempotent: %v", audit)
	}
	// Retrying an old operation after reversal must not reapply its old state.
	restrictionCall(t, a, id, "reverse", "unblock", "Internal", 201)
	restrictionCall(t, a, id, "concurrent", "block", "Internal", 200)
	if u := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any); u["payments_blocked"] != false {
		t.Fatal("old retry reapplied restriction")
	}
}

func TestAccountRestrictionAdminActionsAreIndependentPersistentAndIdempotent(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "restricted@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	restrictionCall(t, c, id, "forbidden", "block", "Internal", 401)
	for _, action := range []string{"block", "freeze", "unblock", "unfreeze"} {
		result := restrictionCall(t, a, id, action, action, "  Pemeriksaan internal  ", 201)["data"].(map[string]any)
		if result["action"] != action || result["reason"] != "Pemeriksaan internal" || result["changed"] != true {
			t.Fatalf("missing durable result: %v", result)
		}
		if retry := restrictionCall(t, a, id, action, action, "Pemeriksaan internal", 200)["data"].(map[string]any); retry["id"] != result["id"] {
			t.Fatal("retry duplicated action")
		}
		detail := a.call("GET", "/api/v1/admin/users/"+id, "", 200)["data"].(map[string]any)
		u := detail["user"].(map[string]any)
		blocked := action == "block" || action == "freeze"
		frozen := action == "freeze" || action == "unblock"
		if u["payments_blocked"] != blocked || u["access_frozen"] != frozen {
			t.Fatalf("actions must be independent: %v", u)
		}
	}
	// Revoked sessions never return, even after unfreeze and process restart.
	f.restart()
	a.base, c.base = f.server.URL, f.server.URL
	c.call("GET", "/api/v1/auth/me", "", 401)
	c.call("POST", "/api/v1/auth/login", `{"email":"restricted@example.test","password":"correct horse battery staple"}`, 200)
	notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)["items"].([]any)
	if len(notices) != 4 {
		t.Fatalf("one notification per change: %v", notices)
	}
	for _, raw := range notices {
		if strings.Contains(raw.(map[string]any)["body"].(string), "Pemeriksaan internal") {
			t.Fatal("internal reason leaked")
		}
	}
	detail := a.call("GET", "/api/v1/admin/users/"+id, "", 200)["data"].(map[string]any)
	if len(detail["restrictions"].([]any)) != 4 || detail["credits"].(map[string]any)["balance"] != float64(1000) {
		t.Fatalf("history/balance not retained: %v", detail)
	}
	audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
	if len(audit) != 5 {
		t.Fatalf("retry duplicated audit: %v", audit)
	}
	if e := restrictionCall(t, a, id, "block", "freeze", "Pemeriksaan internal", 409)["error"].(map[string]any); e["code"] != "idempotency_conflict" {
		t.Fatal(e)
	}
}

func TestAccountRestrictionCreationRacesSerializeWithAdminChanges(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "race-restriction@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	key := c.call("POST", apiKeysPath, `{"name":"Race"}`, 201)["data"].(map[string]any)["secret"].(string)
	a := atlasAdmin(t, f)
	config := atlasInput()
	config["unique_code_max"] = 999
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(config), 200)
	allAccepted := map[string]bool{}
	for round, scenario := range []struct {
		action, restore string
		purchase        bool
	}{{"block", "unblock", false}, {"freeze", "unfreeze", false}, {"freeze", "unfreeze", true}} {
		start := make(chan struct{})
		type outcome struct {
			status int
			body   map[string]any
		}
		results := make(chan outcome, 6)
		var wg sync.WaitGroup
		for i := range 6 {
			wg.Go(func() {
				<-start
				path, input := "/api/v1/transactions", `{"merchant_code":"toko-01_A","amount":10000,"mode":"qris_payload"}`
				if scenario.purchase {
					path, input = "/api/v1/dashboard/credit-purchases", `{"amount":10000}`
				} else {
					input = fixtureOrderInput(t, input, fmt.Sprintf("race-%d-%d", round, i))
				}
				req, _ := http.NewRequest("POST", c.base+path, strings.NewReader(input))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", fmt.Sprintf("race-%d-%d", round, i))
				if scenario.purchase {
					req.Header.Set("Origin", "http://atlas.example.test")
				} else {
					req.Header.Set("Authorization", "Bearer "+key)
				}
				res, err := c.http.Do(req)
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
				if !scenario.purchase {
					body = fixtureIntegrationProjection(t, body)
				}
				results <- outcome{res.StatusCode, body}
			})
		}
		wg.Go(func() {
			<-start
			restrictionCall(t, a, id, fmt.Sprintf("restrict-%d", round), scenario.action, "Race", 201)
		})
		close(start)
		wg.Wait()
		close(results)
		accepted := []string{}
		for got := range results {
			switch got.status {
			case 201:
				p := got.body["data"].(map[string]any)
				accepted = append(accepted, p["id"].(string))
				allAccepted[p["id"].(string)] = true
				publicPath := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
				if p := newIdentityClient(t, c.base).call("GET", publicPath, "", 200)["data"].(map[string]any); p["status"] != "pending" {
					t.Fatal("creation that committed first must remain active")
				}
			case 403:
				want := "payments_blocked"
				if scenario.action == "freeze" {
					want = "account_frozen"
				}
				if got.body["error"].(map[string]any)["code"] != want {
					t.Fatal(got.body)
				}
			case 401:
				if !scenario.purchase {
					t.Fatal("valid API key was permanently revoked")
				}
			default:
				t.Fatalf("non-atomic creation/restriction race: %+v", got)
			}
		}
		if scenario.purchase {
			purchaseCall(t, c, "after-freeze", 10000, 401)
		} else {
			integrationPaymentCall(t, c.base, key, "after-restriction", `{"merchant_code":"toko-01_A","amount":10000,"mode":"qris_payload"}`, 403)
		}
		restrictionCall(t, a, id, fmt.Sprintf("restore-%d", round), scenario.restore, "Race done", 201)
		if scenario.action == "freeze" {
			c.call("POST", "/api/v1/auth/login", `{"email":"race-restriction@example.test","password":"correct horse battery staple"}`, 200)
		}
		history := c.call("GET", "/api/v1/dashboard/transactions?limit=100", "", 200)["data"].(map[string]any)
		if len(history["items"].([]any)) != len(allAccepted) {
			t.Fatal("rejected race left a partial payment")
		}
		for _, paymentID := range accepted {
			c.call("GET", "/api/v1/dashboard/transactions/"+paymentID, "", 200)
		}
	}
}

func TestAccountRestrictionAdminHTTPGuardsAndExpiredSessionApplyToRetries(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "guard-restriction@example.test")
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	path := "/api/v1/admin/users/" + id + "/restrictions"
	for _, scenario := range []struct {
		method, origin, site string
		status               int
	}{{"POST", "", "", 403}, {"POST", "https://evil.example", "", 403}, {"POST", "http://atlas.example.test", "cross-site", 403}, {"PATCH", "http://atlas.example.test", "", 405}, {"GET", "http://atlas.example.test", "", 405}} {
		req, _ := http.NewRequest(scenario.method, a.base+path, strings.NewReader(`{"action":"freeze","reason":"Internal"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", scenario.origin)
		req.Header.Set("Sec-Fetch-Site", scenario.site)
		req.Header.Set("Idempotency-Key", "guarded")
		res, err := a.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != scenario.status || res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("X-Request-ID") == "" {
			t.Fatalf("HTTP guard failed: %d", res.StatusCode)
		}
	}
	u, _ := url.Parse(c.base)
	unauthorized := newIdentityClient(t, c.base)
	unauthorized.http.Jar.SetCookies(u, []*http.Cookie{{Name: "atlas_admin_session", Value: c.http.Jar.Cookies(u)[0].Value, Path: "/"}})
	restrictionCall(t, unauthorized, id, "guarded", "freeze", "Internal", 401)
	restrictionCall(t, a, id, "guarded", "freeze", "Internal", 201)
	f.clock.Add(int64(time.Hour))
	restrictionCall(t, a, id, "guarded", "freeze", "Internal", 401)
	restrictionCall(t, a, id, "expired", "unfreeze", "Internal", 401)
}
