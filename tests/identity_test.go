package tests

import (
	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/httpapi"
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/operations"
	"atlas-notipay/internal/payment"
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRegistrationCreatesPersistentIdentityAndSendsVerification(t *testing.T) {
	h := newHarness(t)
	mail := make(chan map[string]any, 4)
	resend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/emails" || r.Header.Get("Authorization") != "Bearer fixture-key" {
			t.Error("incorrect Resend request")
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mail <- body
		_, _ = io.WriteString(w, `{"id":"fixture-only"}`)
	}))
	defer resend.Close()
	env := []string{"APP_ORIGIN=http://atlas.example.test", "RESEND_API_KEY=fixture-key", "RESEND_FROM=Atlas <atlas@example.test>", "RESEND_API_URL=" + resend.URL + "/emails"}
	api := h.start("api", env...)
	c := newIdentityClient(t, api)
	registered := c.call("POST", "/api/v1/auth/register", `{"email":"  Owner.Name+shop@Example.COM  ","password":"correct horse battery staple"}`, 201)
	if registered["data"].(map[string]any)["next_path"] != "/verifikasi-email" {
		t.Fatalf("registration must require verification: %v", registered)
	}
	select {
	case sent := <-mail:
		if sent["to"].([]any)[0] != "owner.name+shop@example.com" || !strings.Contains(sent["text"].(string), "http://atlas.example.test/verifikasi?token=") {
			t.Fatalf("email must preserve dots/plus and contain the deployment link: %v", sent)
		}
	case <-time.After(time.Second):
		t.Fatal("no verification email")
	}
	h.stop("api")
	c.base = h.start("api", env...)
	c.call("GET", "/api/v1/auth/me", "", 200)
	c.call("POST", "/api/v1/auth/login", `{"email":"OWNER.NAME+SHOP@example.com","password":"correct horse battery staple"}`, 200)
	me := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if me["email"] != "owner.name+shop@example.com" || me["credit_balance"] != float64(0) || me["email_verified"] != false {
		t.Fatalf("unexpected persisted account: %v", me)
	}
	c.call("POST", "/api/v1/auth/register", `{"email":"owner.name+shop@example.com","password":"a different long password"}`, 409)
}

func TestVerificationPostsOneRegistrationBonusAcrossRacesAndRestart(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/register", `{"email":"bonus@example.test","password":"correct horse battery staple"}`, 201)
	token := f.token()
	f.clock.Add(int64(time.Minute))
	c.call("POST", "/api/v1/auth/resend-verification", `{}`, 200)
	secondToken := f.token()
	c.call("GET", "/api/v1/dashboard", "", 403)
	c.call("POST", "/api/v1/dashboard/transactions", `{}`, 403)
	var wg sync.WaitGroup
	for i := range 12 {
		value := token
		if i%2 == 0 {
			value = secondToken
		}
		wg.Go(func() { c.call("POST", "/api/v1/auth/verify", `{"token":"`+value+`"}`, 200) })
	}
	wg.Wait()
	// Deliberately ignore the first successful response: retry is authoritative.
	c.call("POST", "/api/v1/auth/verify", `{"token":"`+token+`"}`, 200)
	assertRegistrationBonus(t, c)
	f.restart()
	c.base = f.server.URL
	c.call("POST", "/api/v1/auth/verify", `{"token":"`+token+`"}`, 200)
	assertRegistrationBonus(t, c)
	me := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if me["next_path"] != "/onboarding" || me["onboarding_complete"] != false || me["credit_balance"] != float64(1000) {
		t.Fatalf("verification must not bypass onboarding: %v", me)
	}
	c.call("GET", "/api/v1/dashboard", "", 403)
	c.call("POST", "/api/v1/dashboard/transactions", `{}`, 403)
	c.call("GET", "/api/v1/onboarding", "", 200)
}

func TestAccountIsolationRestrictionsAndSingleLoginMethod(t *testing.T) {
	f := newIdentityFixture(t)
	owner := newIdentityClient(t, f.server.URL)
	one := owner.call("POST", "/api/v1/auth/register", `{"email":"owner.name+shop@example.test","password":"correct horse battery staple"}`, 201)["data"].(map[string]any)
	token := f.token()
	other := newIdentityClient(t, f.server.URL)
	two := other.call("POST", "/api/v1/auth/register", `{"email":"ownername@example.test","password":"another correct horse battery"}`, 201)["data"].(map[string]any)
	_ = f.token()
	if one["id"] == two["id"] {
		t.Fatal("provider-specific dot/plus normalization merged identities")
	}
	owner.call("POST", "/api/v1/auth/verify", `{"token":"`+token+`"}`, 200)
	me := other.call("GET", "/api/v1/auth/me?user_id="+one["id"].(string), "", 200)["data"].(map[string]any)
	if me["id"] != two["id"] || me["credit_balance"] != float64(0) {
		t.Fatalf("caller-controlled ID exposed another account: %v", me)
	}
	credits := other.call("GET", "/api/v1/credits?user_id="+one["id"].(string), "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(0) || len(credits["entries"].([]any)) != 0 {
		t.Fatalf("another account's ledger leaked: %v", credits)
	}
	other.call("GET", "/api/v1/users/"+one["id"].(string), "", 404)
	// Arrange future Merchant/Admin states without adding privileged test APIs.
	f.h.sql("UPDATE users SET onboarding_completed_at=now(),payments_blocked=true WHERE email='owner.name+shop@example.test'")
	owner.call("GET", "/api/v1/dashboard", "", 200)
	blocked := owner.call("POST", "/api/v1/dashboard/transactions", `{}`, 403)["error"].(map[string]any)
	if blocked["code"] != "payments_blocked" {
		t.Fatalf("wrong restriction: %v", blocked)
	}
	f.h.sql("UPDATE users SET access_frozen=true WHERE email='owner.name+shop@example.test'")
	for _, path := range []string{"/api/v1/auth/me", "/api/v1/credits", "/api/v1/dashboard", "/api/v1/onboarding"} {
		result := owner.call("GET", path, "", 403)["error"].(map[string]any)
		if result["code"] != "account_frozen" {
			t.Fatalf("freeze not checked on existing session: %v", result)
		}
	}
	owner.call("POST", "/api/v1/auth/login", `{"email":"owner.name+shop@example.test","password":"correct horse battery staple"}`, 403)
	other.call("GET", "/api/v1/auth/me", "", 200)
	f.h.sql("INSERT INTO users(id,email,login_method,google_subject,created_at) VALUES('google-fixture','google@example.test','google','verified-google-subject',now()); INSERT INTO credit_accounts(user_id) VALUES('google-fixture')")
	for _, operation := range []string{"login", "register"} {
		result := other.call("POST", "/api/v1/auth/"+operation, `{"email":" GOOGLE@example.test ","password":"correct horse battery staple"}`, 409)["error"].(map[string]any)
		if result["code"] != "login_method_mismatch" {
			t.Fatalf("identity method changed: %v", result)
		}
	}
}

func TestSessionRequestsEnforceDeploymentOriginAndSecureCookies(t *testing.T) {
	f := newIdentityFixture(t)
	accounts, err := identity.New(f.pool, identity.Config{Origin: "https://atlas.example.test", Sender: identity.Resend{APIKey: "fixture-key", From: "Atlas <atlas@example.test>", Endpoint: f.transport.URL + "/emails"}})
	if err != nil {
		t.Fatal(err)
	}
	handler := httpapi.Handler(f.pool, "api", "", accounts, nil, nil)
	for _, origin := range []string{"", "null", "https://evil.example", "http://atlas.example.test"} {
		r := httptest.NewRequest("POST", "https://atlas.example.test/api/v1/auth/register", strings.NewReader(`{"email":"csrf@example.test","password":"correct horse battery staple"}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Forwarded-Host", "atlas.example.test")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("untrusted origin %q accepted: %d %s", origin, w.Code, w.Body.String())
		}
	}
	r := httptest.NewRequest("POST", "https://atlas.example.test/api/v1/auth/register", strings.NewReader(`{"email":"csrf@example.test","password":"correct horse battery staple"}`))
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	r.Header.Set("Origin", "https://atlas.example.test")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 201 {
		t.Fatalf("valid same-origin JSON request rejected: %d %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one session cookie: %v", cookies)
	}
	cookie := cookies[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Domain != "" || cookie.MaxAge != 604800 {
		t.Fatalf("unsafe cookie: %v", cookie)
	}
	for _, forbidden := range []string{"token_hash", "password_hash", "correct horse", "Bearer fixture-key"} {
		if strings.Contains(w.Body.String(), forbidden) {
			t.Fatalf("credential in public account: %s", w.Body.String())
		}
	}
	// A cross-site fetch remains rejected even with a forged matching Origin.
	r = httptest.NewRequest("POST", "https://atlas.example.test/api/v1/auth/logout", nil)
	r.Header.Set("Origin", "https://atlas.example.test")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("cross-site request accepted: %d", w.Code)
	}
}

func assertRegistrationBonus(t *testing.T, c *identityClient) {
	t.Helper()
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	entries := credits["entries"].([]any)
	if credits["balance"] != float64(1000) || len(entries) != 1 {
		t.Fatalf("retry/race duplicated or lost bonus: %v", credits)
	}
	posting := entries[0].(map[string]any)
	if posting["kind"] != "registration_bonus" || posting["delta"] != float64(1000) || posting["balance_after"] != float64(1000) || posting["source_id"] == "" {
		t.Fatalf("ledger must explain bonus: %v", posting)
	}
}

func TestExpiredLinkCanBeResentAndSessionsExpireOrRevokeIndividually(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/register", `{"email":"expiry@example.test","password":"correct horse battery staple"}`, 201)
	original := f.token()
	c.call("POST", "/api/v1/auth/resend-verification", `{}`, 429)
	f.clock.Add(int64(24 * time.Hour))
	c.call("POST", "/api/v1/auth/verify", `{"token":"`+original+`"}`, 410)
	c.call("POST", "/api/v1/auth/verify", `{"token":"not-a-real-token"}`, 400)
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(0) || len(credits["entries"].([]any)) != 0 {
		t.Fatalf("expired link granted credits: %v", credits)
	}
	c.call("POST", "/api/v1/auth/resend-verification", `{}`, 200)
	fresh := f.token()
	if fresh == original {
		t.Fatal("resend must issue a new unpredictable link")
	}
	f.restart()
	c.base = f.server.URL
	c.call("POST", "/api/v1/auth/verify", `{"token":"`+fresh+`"}`, 200)
	assertRegistrationBonus(t, c)
	// Session TTL does not slide on activity. Exactly seven days is expired.
	f.clock.Add(int64(6 * 24 * time.Hour))
	c.call("GET", "/api/v1/auth/me", "", 401)
	c.call("POST", "/api/v1/auth/login", `{"email":"expiry@example.test","password":"wrong password"}`, 401)
	loggedIn := c.call("POST", "/api/v1/auth/login", `{"email":"expiry@example.test","password":"correct horse battery staple"}`, 200)["data"].(map[string]any)
	if loggedIn["credit_balance"] != float64(1000) {
		t.Fatalf("login must show the persisted balance: %v", loggedIn)
	}
	other := newIdentityClient(t, f.server.URL)
	other.call("POST", "/api/v1/auth/login", `{"email":"expiry@example.test","password":"correct horse battery staple"}`, 200)
	u, _ := http.NewRequest("GET", c.base, nil)
	stolen := c.http.Jar.Cookies(u.URL)
	c.call("POST", "/api/v1/auth/logout", `{}`, 200)
	c.call("GET", "/api/v1/auth/me", "", 401)
	c.http.Jar.SetCookies(u.URL, stolen)
	c.call("GET", "/api/v1/auth/me", "", 401)
	other.call("GET", "/api/v1/auth/me", "", 200)
	assertRegistrationBonus(t, other)
}

func TestEmailFailureIsRecoverableAndBonusRollsBackWithVerification(t *testing.T) {
	f := newIdentityFixture(t)
	f.deliveryFailure.Store(true)
	c := newIdentityClient(t, f.server.URL)
	failure := c.call("POST", "/api/v1/auth/register", `{"email":"recovery@example.test","password":"correct horse battery staple"}`, 503)["error"].(map[string]any)
	if failure["code"] != "email_send_failed" {
		t.Fatalf("email failure misreported: %v", failure)
	}
	c.call("GET", "/api/v1/auth/me", "", 200)
	f.restart()
	c.base = f.server.URL
	c.call("POST", "/api/v1/auth/login", `{"email":"recovery@example.test","password":"correct horse battery staple"}`, 200)
	f.clock.Add(int64(time.Minute))
	f.deliveryFailure.Store(false)
	c.call("POST", "/api/v1/auth/resend-verification", `{}`, 200)
	token := f.token()
	f.h.sql(`CREATE FUNCTION reject_bonus_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture failure'; END $$; CREATE TRIGGER reject_bonus_fixture BEFORE INSERT ON credit_ledger FOR EACH ROW EXECUTE FUNCTION reject_bonus_fixture()`)
	c.call("POST", "/api/v1/auth/verify", `{"token":"`+token+`"}`, 503)
	me := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if me["email_verified"] != false || me["credit_balance"] != float64(0) {
		t.Fatalf("partial verification survived failed ledger posting: %v", me)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if len(credits["entries"].([]any)) != 0 {
		t.Fatalf("failed bonus left ledger effects: %v", credits)
	}
	f.h.sql(`DROP TRIGGER reject_bonus_fixture ON credit_ledger; DROP FUNCTION reject_bonus_fixture()`)
	// Run the production handler to completion, then close the HTTP connection
	// without sending its response. The next request must recover the commit.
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
	req, _ := http.NewRequest("POST", dropped.URL+"/api/v1/auth/verify", strings.NewReader(`{"token":"`+token+`"}`))
	req.Header.Set("Origin", "http://atlas.example.test")
	req.Header.Set("Content-Type", "application/json")
	if response, err := c.http.Do(req); err == nil {
		_ = response.Body.Close()
		t.Fatal("fixture failed to drop response")
	}
	c.call("POST", "/api/v1/auth/verify", `{"token":"`+token+`"}`, 200)
	assertRegistrationBonus(t, c)
}

type identityFixture struct {
	merchants       *merchant.Service
	accounts        *identity.Service
	admin           *admin.Service
	t               *testing.T
	h               *harness
	clock           atomic.Int64
	deliveryFailure atomic.Bool
	mail            chan map[string]any
	transport       *httptest.Server
	server          *httptest.Server
	pool            *pgxpool.Pool
}

func newIdentityFixture(t *testing.T) *identityFixture {
	f := &identityFixture{t: t, h: newHarness(t), mail: make(chan map[string]any, 64)}
	f.clock.Store(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano())
	f.transport = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if r.Method != "POST" || r.URL.Path != "/emails" || r.Header.Get("Authorization") != "Bearer fixture-key" || r.Header.Get("Idempotency-Key") == "" {
			t.Error("incorrect Resend contract")
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if f.deliveryFailure.Load() {
			http.Error(w, "fixture email outage", 503)
			return
		}
		f.mail <- body
		_, _ = io.WriteString(w, `{"id":"fixture-only"}`)
	}))
	f.start()
	t.Cleanup(func() { f.server.Close(); f.pool.Close(); f.transport.Close() })
	return f
}

func (f *identityFixture) start() {
	var err error
	f.pool, err = pgxpool.New(context.Background(), f.h.databaseURL)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := operations.Migrate(context.Background(), f.pool); err != nil {
		f.t.Fatal(err)
	}
	accounts, err := identity.New(f.pool, identity.Config{Origin: "http://atlas.example.test", Now: func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }, Sender: identity.Resend{APIKey: "fixture-key", From: "Atlas <atlas@example.test>", Endpoint: f.transport.URL + "/emails"}})
	if err != nil {
		f.t.Fatal(err)
	}
	merchants, err := merchant.New(f.pool, "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	if err != nil {
		f.t.Fatal(err)
	}
	f.merchants = merchants
	administrator, err := admin.New(f.pool, admin.Config{Token: adminTestToken, EncryptionKey: fixtureEncryptionKey, Origin: "http://atlas.example.test", Now: func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }})
	if err != nil {
		f.t.Fatal(err)
	}
	f.server = httptest.NewServer(httpapi.Handler(f.pool, "api", "", accounts, merchants, administrator, payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })))
	f.accounts, f.admin = accounts, administrator
}

func (f *identityFixture) restart() {
	f.server.Close()
	f.pool.Close()
	f.h.docker("restart", f.h.container)
	dsn, err := url.Parse(f.h.databaseURL)
	if err != nil {
		f.t.Fatal(err)
	}
	dsn.Host = strings.TrimSpace(f.h.docker("port", f.h.container, "5432/tcp"))
	f.h.databaseURL = dsn.String()
	f.h.waitDatabase()
	f.start()
}

func (f *identityFixture) token() string {
	f.t.Helper()
	select {
	case mail := <-f.mail:
		for _, line := range strings.Split(mail["text"].(string), "\n") {
			if strings.HasPrefix(line, "http://atlas.example.test/verifikasi?token=") {
				return strings.TrimPrefix(line, "http://atlas.example.test/verifikasi?token=")
			}
		}
		f.t.Fatal("no verification link in email")
	case <-time.After(time.Second):
		f.t.Fatal("no verification email")
	}
	return ""
}

type identityClient struct {
	t       *testing.T
	base    string
	http    *http.Client
	fixture *identityFixture
}

func newIdentityClient(t *testing.T, base string) *identityClient {
	jar, _ := cookiejar.New(nil)
	return &identityClient{t: t, base: base, http: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
}

func (c *identityClient) call(method, path, body string, status int) map[string]any {
	c.t.Helper()
	if (path == "/api/v1/onboarding" || path == "/api/v1/dashboard/merchants" || path == "/api/v1/admin/atlas-merchant") && (status == 201 || status == 200 || status == 409 || status == 503) {
		body = c.arrangeMerchant(body)
	}
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Origin", "http://atlas.example.test")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	var result map[string]any
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		c.t.Fatal(err)
	}
	if res.StatusCode != status {
		c.t.Fatalf("%s %s: want %d got %d: %v", method, path, status, res.StatusCode, result)
	}
	if strings.HasPrefix(path, "/api/v1/transactions") {
		result = fixtureIntegrationProjection(c.t, result)
	}
	return result
}
