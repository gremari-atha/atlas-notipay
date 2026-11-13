package tests

import (
	"atlas-notipay/internal/httpapi"
	"atlas-notipay/internal/identity"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGoogleVerifiedIdentityCreatesAccountAndOneBonus(t *testing.T) {
	h := newHarness(t)
	google := newGoogleIssuer(t)
	api := h.start("api", google.env()...)
	c := newIdentityClient(t, api)
	flow := google.start(t, c)
	google.complete(t, c, flow, nil, "/onboarding")
	me := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if me["email"] != "google.name+shop@example.test" || me["login_method"] != "google" || me["email_verified"] != true || me["onboarding_complete"] != false || me["next_path"] != "/onboarding" {
		t.Fatalf("unexpected Google identity: %v", me)
	}
	assertRegistrationBonus(t, c)
	c.call("GET", "/api/v1/dashboard", "", 403)
	c.call("GET", "/api/v1/onboarding", "", 200)
}

func TestGoogleRejectsUntrustedClaimsBeforeGrantingAnyAccess(t *testing.T) {
	h := newHarness(t)
	google := newGoogleIssuer(t)
	api := h.start("api", google.env()...)
	for _, scenario := range []struct {
		name   string
		claims map[string]any
		code   string
	}{
		{"unverified", map[string]any{"email_verified": false}, "google_email_unverified"},
		{"missing verification", map[string]any{"email_verified": nil}, "google_email_unverified"},
		{"invalid verification", map[string]any{"email_verified": "yes"}, "google_callback_invalid"},
		{"issuer", map[string]any{"iss": "https://attacker.example"}, "google_callback_invalid"},
		{"audience", map[string]any{"aud": "another-client"}, "google_callback_invalid"},
		{"expired", map[string]any{"exp": time.Now().Add(-time.Minute).Unix()}, "google_callback_invalid"},
		{"future issued", map[string]any{"iat": time.Now().Add(time.Hour).Unix()}, "google_callback_invalid"},
		{"nonce", map[string]any{"nonce": "attacker-nonce"}, "google_callback_invalid"},
		{"subject", map[string]any{"sub": ""}, "google_callback_invalid"},
		{"email", map[string]any{"email": "invalid"}, "google_callback_invalid"},
		{"authorized party", map[string]any{"azp": "another-client"}, "google_callback_invalid"},
		{"multiple audiences without party", map[string]any{"aud": []string{"fixture-client", "other"}}, "google_callback_invalid"},
		{"signature", map[string]any{"invalid_signature": true}, "google_callback_invalid"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			c := newIdentityClient(t, api)
			google.complete(t, c, google.start(t, c), scenario.claims, "/masuk?google_error="+scenario.code)
			c.call("GET", "/api/v1/auth/me", "", 401)
			c.call("GET", "/api/v1/credits", "", 401)
		})
	}
	// Rejected identities left no reserved account, login method or bonus behind.
	c := newIdentityClient(t, api)
	google.complete(t, c, google.start(t, c), nil, "/onboarding")
	assertRegistrationBonus(t, c)
}

func TestGoogleAcceptsDocumentedVerifiedEmailClaimFormats(t *testing.T) {
	h := newHarness(t)
	g := newGoogleIssuer(t)
	api := h.start("api", g.env()...)
	for _, verified := range []any{true, "true"} {
		c := newIdentityClient(t, api)
		g.complete(t, c, g.start(t, c), map[string]any{"email_verified": verified}, "/onboarding")
		assertRegistrationBonus(t, c)
	}
	for _, verified := range []any{false, "false"} {
		c := newIdentityClient(t, api)
		g.complete(t, c, g.start(t, c), map[string]any{"email_verified": verified}, "/masuk?google_error=google_email_unverified")
		c.call("GET", "/api/v1/auth/me", "", 401)
	}
}

func TestGoogleConcurrentLoginsGrantOneIdentityAndBonus(t *testing.T) {
	h := newHarness(t)
	google := newGoogleIssuer(t)
	api := h.start("api", google.env()...)
	clients := make([]*identityClient, 8)
	flows := make([]url.Values, len(clients))
	for i := range clients {
		clients[i] = newIdentityClient(t, api)
		flows[i] = google.start(t, clients[i])
	}
	var wg sync.WaitGroup
	for i := range clients {
		wg.Go(func() { google.complete(t, clients[i], flows[i], nil, "/onboarding") })
	}
	wg.Wait()
	id := clients[0].call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"]
	for _, c := range clients {
		assertRegistrationBonus(t, c)
		if c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"] != id {
			t.Fatal("concurrent callbacks created duplicate accounts")
		}
	}
	callback(t, clients[0], url.Values{"state": {flows[0].Get("state")}, "code": {"already-consumed"}}, "/masuk?google_error=google_callback_invalid")
	assertRegistrationBonus(t, clients[0])
	// A login whose redirect is lost is recovered with a fresh Google flow.
	google.complete(t, clients[0], google.start(t, clients[0]), nil, "/onboarding")
	assertRegistrationBonus(t, clients[0])
}

func TestGoogleSessionOwnershipAndLogoutAreIsolated(t *testing.T) {
	h := newHarness(t)
	google := newGoogleIssuer(t)
	api := h.start("api", google.env()...)
	clients := []*identityClient{newIdentityClient(t, api), newIdentityClient(t, api)}
	for _, client := range clients {
		google.complete(t, client, google.start(t, client), nil, "/onboarding")
	}
	id := clients[0].call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"]
	clients[0].call("POST", "/api/v1/auth/logout", `{}`, 200)
	clients[0].call("GET", "/api/v1/auth/me", "", 401)
	assertRegistrationBonus(t, clients[1])
	other := newIdentityClient(t, api)
	google.complete(t, other, google.start(t, other), map[string]any{"sub": "another-google-subject", "email": "another@example.test"}, "/onboarding")
	otherID := other.call("GET", "/api/v1/auth/me?user_id="+id.(string), "", 200)["data"].(map[string]any)["id"]
	if otherID == id {
		t.Fatal("caller selected another session owner")
	}
	entries := other.call("GET", "/api/v1/credits?user_id="+id.(string), "", 200)["data"].(map[string]any)["entries"].([]any)
	ownerEntries := clients[1].call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)["entries"].([]any)
	if entries[0].(map[string]any)["source_id"] == ownerEntries[0].(map[string]any)["source_id"] {
		t.Fatal("ledger owner leaked")
	}
}

func TestGoogleLoginFollowsPersistentOnboardingAndFreezeState(t *testing.T) {
	h := newHarness(t)
	google := newGoogleIssuer(t)
	api := h.start("api", google.env()...)
	c := newIdentityClient(t, api)
	google.complete(t, c, google.start(t, c), nil, "/onboarding")
	// Fixture-only account state represents completed onboarding and later freeze.
	h.sql("UPDATE users SET onboarding_completed_at=now() WHERE email='google.name+shop@example.test'")
	pending := google.start(t, c)
	h.stop("api")
	api = h.start("api", google.env()...)
	c.base = api
	assertRegistrationBonus(t, c)
	google.complete(t, c, pending, nil, "/dashboard")
	c.call("GET", "/api/v1/auth/me", "", 200)
	h.sql("UPDATE users SET access_frozen=true WHERE email='google.name+shop@example.test'")
	c.call("GET", "/api/v1/auth/me", "", 403)
	google.complete(t, c, google.start(t, c), nil, "/masuk?google_error=account_frozen")
}

func TestGoogleFlowAndSessionExpireOnServerClock(t *testing.T) {
	f := newIdentityFixture(t)
	g := newGoogleIssuer(t)
	g.now = func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }
	adapter, err := identity.NewGoogle(context.Background(), "fixture-client", "fixture-secret", g.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := identity.New(f.pool, identity.Config{Origin: "http://atlas.example.test", Google: adapter, Now: g.now})
	if err != nil {
		t.Fatal(err)
	}
	f.server.Close()
	f.server = httptest.NewServer(httpapi.Handler(f.pool, "api", "", accounts, nil, nil))
	c := newIdentityClient(t, f.server.URL)
	flow := g.start(t, c)
	f.clock.Add(int64(identity.GoogleFlowLifetime))
	g.complete(t, c, flow, nil, "/masuk?google_error=google_callback_invalid")
	c.call("GET", "/api/v1/auth/me", "", 401)
	g.complete(t, c, g.start(t, c), nil, "/onboarding")
	f.clock.Add(int64(identity.SessionLifetime - time.Second))
	c.call("GET", "/api/v1/auth/me", "", 200)
	f.clock.Add(int64(time.Second))
	c.call("GET", "/api/v1/auth/me", "", 401)
	g.complete(t, c, g.start(t, c), nil, "/onboarding")
	assertRegistrationBonus(t, c)
}

func TestGoogleNeverLinksOrChangesAnExistingLoginMethod(t *testing.T) {
	h := newHarness(t)
	g := newGoogleIssuer(t)
	api := h.start("api", g.env()...)
	password := newIdentityClient(t, api)
	password.call("POST", "/api/v1/auth/register", `{"email":"password@example.test","password":"correct horse battery staple"}`, 503)
	passwordID := password.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"]
	g.complete(t, password, g.start(t, password), map[string]any{"email": "PASSWORD@example.test"}, "/masuk?google_error=login_method_mismatch")
	me := password.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if me["id"] != passwordID || me["login_method"] != "password" || me["credit_balance"] != float64(0) || me["email_verified"] != false {
		t.Fatalf("Google altered password account: %v", me)
	}
	password.call("POST", "/api/v1/auth/login", `{"email":"password@example.test","password":"correct horse battery staple"}`, 200)
	c := newIdentityClient(t, api)
	g.complete(t, c, g.start(t, c), nil, "/onboarding")
	for _, op := range []string{"login", "register"} {
		result := password.call("POST", "/api/v1/auth/"+op, `{"email":"GOOGLE.NAME+SHOP@example.test","password":"correct horse battery staple"}`, 409)
		if result["error"].(map[string]any)["code"] != "login_method_mismatch" {
			t.Fatalf("wrong method error: %v", result)
		}
	}
	for _, claims := range []map[string]any{{"sub": "other-subject"}, {"email": "changed@example.test"}} {
		g.complete(t, c, g.start(t, c), claims, "/masuk?google_error=google_identity_conflict")
		assertRegistrationBonus(t, c)
	}
}

func TestGoogleCallbackBindsBrowserRejectsReplayAndMalformedResponses(t *testing.T) {
	h := newHarness(t)
	g := newGoogleIssuer(t)
	api := h.start("api", g.env()...)
	c := newIdentityClient(t, api)
	flow := g.start(t, c)
	other := newIdentityClient(t, api)
	g.complete(t, other, flow, nil, "/masuk?google_error=google_callback_invalid")
	other.call("GET", "/api/v1/auth/me", "", 401)
	// The wrong browser did not consume the legitimate browser's flow.
	g.complete(t, c, flow, nil, "/onboarding")
	callback(t, c, url.Values{"state": {flow.Get("state")}, "code": {"replay"}}, "/masuk?google_error=google_callback_invalid")
	assertRegistrationBonus(t, c)
	c.call("POST", "/api/v1/auth/logout", `{}`, 200)
	for _, scenario := range []struct {
		query url.Values
		code  string
	}{
		{url.Values{"error": {"access_denied"}}, "google_cancelled"},
		{url.Values{"code": {"fake-code"}}, "google_login_failed"},
		{url.Values{"code": {"fake"}, "error": {"access_denied"}}, "google_callback_invalid"},
		{url.Values{"code": {"one", "two"}}, "google_callback_invalid"},
		{url.Values{}, "google_callback_invalid"},
	} {
		flow = g.start(t, c)
		scenario.query["state"] = []string{flow.Get("state")}
		callback(t, c, scenario.query, "/masuk?google_error="+scenario.code)
		c.call("GET", "/api/v1/auth/me", "", 401)
	}
}

func TestGoogleAtomicBonusRollbackAndConcurrentIdentityConflicts(t *testing.T) {
	h := newHarness(t)
	g := newGoogleIssuer(t)
	api := h.start("api", g.env()...)
	h.sql(`CREATE FUNCTION reject_google_bonus() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture failure'; END $$; CREATE TRIGGER reject_google_bonus BEFORE INSERT ON credit_ledger FOR EACH ROW EXECUTE FUNCTION reject_google_bonus()`)
	c := newIdentityClient(t, api)
	g.complete(t, c, g.start(t, c), nil, "/masuk?google_error=google_login_failed")
	c.call("GET", "/api/v1/auth/me", "", 401)
	h.sql(`DROP TRIGGER reject_google_bonus ON credit_ledger; DROP FUNCTION reject_google_bonus()`)
	// Failure did not reserve the subject/email or partially grant the bonus.
	g.complete(t, c, g.start(t, c), nil, "/onboarding")
	assertRegistrationBonus(t, c)
	// A single subject concurrently claiming two emails may own only one account.
	one := newIdentityClient(t, api)
	two := newIdentityClient(t, api)
	first, second := g.start(t, one), g.start(t, two)
	var wg sync.WaitGroup
	for i, client := range []*identityClient{one, two} {
		flow := []url.Values{first, second}[i]
		wg.Go(func() {
			claims := map[string]any{"sub": "shared-subject", "email": fmt.Sprintf("competing-%d@example.test", i)}
			q := g.issue(flow, claims)
			clientCopy := *client.http
			clientCopy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
			response, err := clientCopy.Get(client.base + identity.GoogleCallbackPath + "?" + q.Encode())
			if err != nil {
				t.Error(err)
				return
			}
			defer response.Body.Close()
			if response.StatusCode != 303 {
				t.Errorf("bad concurrent response: %d", response.StatusCode)
			}
		})
	}
	wg.Wait()
	var successes int
	for _, client := range []*identityClient{one, two} {
		response, err := client.http.Get(api + "/api/v1/auth/me")
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode == 200 {
			successes++
			assertRegistrationBonus(t, client)
		} else if response.StatusCode != 401 {
			t.Fatalf("unexpected conflict result: %d", response.StatusCode)
		}
	}
	if successes != 1 {
		t.Fatalf("provider subject granted %d accounts", successes)
	}
}

func TestGoogleSameCallbackIsConsumedOnceAndLostResponseCanRecover(t *testing.T) {
	h := newHarness(t)
	g := newGoogleIssuer(t)
	api := h.start("api", g.env()...)
	c := newIdentityClient(t, api)
	flow := g.start(t, c)
	q := g.issue(flow, nil)
	callbackURL, _ := url.Parse(api + identity.GoogleCallbackPath)
	cookies := c.http.Jar.Cookies(callbackURL)
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for range 8 {
		wg.Go(func() {
			client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			r, _ := http.NewRequest("GET", callbackURL.String()+"?"+q.Encode(), nil)
			for _, cookie := range cookies {
				r.AddCookie(cookie)
			}
			response, err := client.Do(r)
			if err != nil {
				t.Error(err)
				return
			}
			defer response.Body.Close()
			mu.Lock()
			defer mu.Unlock()
			switch response.Header.Get("Location") {
			case "http://atlas.example.test/onboarding":
				successes++
				c.http.Jar.SetCookies(callbackURL, response.Cookies())
			case "http://atlas.example.test/masuk?google_error=google_callback_invalid":
			default:
				t.Error("unexpected replay outcome")
			}
		})
	}
	wg.Wait()
	if successes != 1 {
		t.Fatalf("same callback issued %d sessions", successes)
	}
	assertRegistrationBonus(t, c)
	c.call("POST", "/api/v1/auth/logout", `{}`, 200)
	flow = g.start(t, c)
	q = g.issue(flow, nil)
	// Forward a real callback to production, then lose its entire committed
	// response (including cookies), rather than merely ignoring a redirect.
	dropped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstream, _ := http.NewRequest("GET", api+r.URL.RequestURI(), nil)
		upstream.Header = r.Header.Clone()
		client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		response, err := client.Do(upstream)
		if err != nil {
			t.Error(err)
			return
		}
		_ = response.Body.Close()
		if response.StatusCode != 303 || !strings.HasSuffix(response.Header.Get("Location"), "/onboarding") {
			t.Error("callback did not commit before dropped response")
		}
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_ = conn.Close()
	}))
	defer dropped.Close()
	if response, err := c.http.Get(dropped.URL + identity.GoogleCallbackPath + "?" + q.Encode()); err == nil {
		_ = response.Body.Close()
		t.Fatal("response was not dropped")
	}
	c.call("GET", "/api/v1/auth/me", "", 401)
	g.complete(t, c, g.start(t, c), nil, "/onboarding")
	assertRegistrationBonus(t, c)
}

func TestGoogleStartRequiresPublicOriginAndSecureBrowserCookie(t *testing.T) {
	f := newIdentityFixture(t)
	g := newGoogleIssuer(t)
	google, err := identity.NewGoogle(context.Background(), "fixture-client", "fixture-secret", g.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := identity.New(f.pool, identity.Config{Origin: "https://atlas.example.test", Google: google})
	if err != nil {
		t.Fatal(err)
	}
	handler := httpapi.Handler(f.pool, "api", "", accounts, nil, nil)
	for _, origin := range []string{"", "null", "http://atlas.example.test", "https://evil.example", "https://atlas.example.test"} {
		r := httptest.NewRequest("POST", "https://atlas.example.test/api/v1/auth/google/start", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Forwarded-Host", "evil.example")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if origin != "https://atlas.example.test" {
			if w.Code != 403 || len(w.Result().Cookies()) != 0 {
				t.Fatalf("untrusted origin accepted: %s", origin)
			}
			continue
		}
		if w.Code != 200 {
			t.Fatalf("start rejected: %s", w.Body.String())
		}
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("missing browser cookie: %v", cookies)
		}
		cookie := cookies[0]
		if cookie.Name != "atlas_google_flow" || cookie.Path != identity.GoogleCallbackPath || cookie.Domain != "" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 600 {
			t.Fatalf("unsafe flow cookie: %v", cookie)
		}
		var body struct {
			Data struct {
				URL string `json:"authorization_url"`
			}
		}
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		u, _ := url.Parse(body.Data.URL)
		if u.Query().Get("redirect_uri") != "https://atlas.example.test/api/v1/auth/google/callback" || strings.Contains(body.Data.URL, "fixture-secret") || strings.Contains(body.Data.URL, cookie.Value) {
			t.Fatal("authorization URL leaked verifier/secret or used proxy origin")
		}
	}
	// Optional integration is never silently substituted with a successful fixture.
	c := newIdentityClient(t, f.server.URL)
	result := c.call("POST", "/api/v1/auth/google/start", `{}`, 503)
	if result["error"].(map[string]any)["code"] != "google_unconfigured" {
		t.Fatalf("unexpected unconfigured result: %v", result)
	}
}

// This controlled OpenID issuer signs real RS256 ID tokens. Tests drive only
// production HTTP interfaces; discovery, code exchange and JWKS are boundaries.
type googleIssuer struct {
	server *httptest.Server
	key    *rsa.PrivateKey
	mu     sync.Mutex
	codes  map[string]map[string]any
	now    func() time.Time
}

func newGoogleIssuer(t *testing.T) *googleIssuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	g := &googleIssuer{key: key, codes: map[string]map[string]any{}, now: time.Now}
	g.server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{"issuer": g.server.URL, "authorization_endpoint": g.server.URL + "/authorize", "token_endpoint": g.server.URL + "/token", "jwks_uri": g.server.URL + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
		case "/keys":
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]any{"kty": "RSA", "kid": "fixture", "alg": "RS256", "use": "sig", "n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())}}})
		case "/token":
			_ = r.ParseForm()
			g.mu.Lock()
			claims, ok := g.codes[r.Form.Get("code")]
			delete(g.codes, r.Form.Get("code"))
			g.mu.Unlock()
			if !ok {
				w.WriteHeader(400)
				_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
				return
			}
			challenge := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			client, secret, _ := r.BasicAuth()
			if client == "" {
				client, secret = r.Form.Get("client_id"), r.Form.Get("client_secret")
			}
			if client != "fixture-client" || secret != "fixture-secret" || r.Form.Get("redirect_uri") != "http://atlas.example.test/api/v1/auth/google/callback" || base64.RawURLEncoding.EncodeToString(challenge[:]) != claims["challenge"] {
				t.Error("code exchange did not bind client, callback origin and PKCE")
				w.WriteHeader(400)
				return
			}
			delete(claims, "challenge")
			header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "fixture"})
			payload, _ := json.Marshal(claims)
			unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
			hash := sha256.Sum256([]byte(unsigned))
			sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hash[:])
			if err != nil {
				t.Error(err)
				return
			}
			if claims["invalid_signature"] == true {
				sig[0] ^= 1
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "fixture-unused-access-token", "token_type": "Bearer", "id_token": unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)})
		default:
			http.NotFound(w, r)
		}
	}))
	g.server.Start()
	t.Cleanup(g.server.Close)
	return g
}

func (g *googleIssuer) env() []string {
	return []string{"APP_ORIGIN=http://atlas.example.test", "GOOGLE_CLIENT_ID=fixture-client", "GOOGLE_CLIENT_SECRET=fixture-secret", "GOOGLE_ISSUER_URL=" + g.server.URL}
}

func (g *googleIssuer) start(t *testing.T, c *identityClient) url.Values {
	t.Helper()
	data := c.call("POST", "/api/v1/auth/google/start", `{}`, 200)["data"].(map[string]any)
	u, err := url.Parse(data["authorization_url"].(string))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Scheme+"://"+u.Host != g.server.URL || q.Get("redirect_uri") != "http://atlas.example.test/api/v1/auth/google/callback" || q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || q.Get("nonce") == "" || q.Get("state") == "" {
		t.Fatalf("unsafe authorization request: %v", u)
	}
	return q
}

func (g *googleIssuer) complete(t *testing.T, c *identityClient, flow url.Values, overrides map[string]any, destination string) {
	t.Helper()
	callback(t, c, g.issue(flow, overrides), destination)
}

func (g *googleIssuer) issue(flow url.Values, overrides map[string]any) url.Values {
	claims := map[string]any{"iss": g.server.URL, "aud": "fixture-client", "sub": "fixture-google-subject", "email": " Google.Name+shop@Example.TEST ", "email_verified": true, "exp": g.now().Add(time.Hour).Unix(), "iat": g.now().Unix(), "nonce": flow.Get("nonce"), "challenge": flow.Get("code_challenge")}
	for key, value := range overrides {
		claims[key] = value
	}
	code := fmt.Sprintf("code-%s", rand.Text())
	g.mu.Lock()
	g.codes[code] = claims
	g.mu.Unlock()
	return url.Values{"state": {flow.Get("state")}, "code": {code}}
}

func callback(t *testing.T, c *identityClient, query url.Values, destination string) {
	t.Helper()
	client := *c.http
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	r, _ := http.NewRequest("GET", c.base+"/api/v1/auth/google/callback?"+query.Encode(), nil)
	r.Header.Set("X-Forwarded-Host", "evil.example")
	r.Header.Set("X-Forwarded-Proto", "https")
	res, err := client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 303 || res.Header.Get("Location") != "http://atlas.example.test"+destination || res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("unexpected callback response: %d %v", res.StatusCode, res.Header)
	}
}
