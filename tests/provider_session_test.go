package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/providersession"
	"github.com/jackc/pgx/v5"
)

func providerAuthCall(t *testing.T, c *identityClient, path, key, input string, status int) map[string]any {
	t.Helper()
	r, _ := http.NewRequest("POST", c.base+path, strings.NewReader(input))
	r.Header.Set("Origin", "http://atlas.example.test")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", key)
	res, err := c.http.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	if json.NewDecoder(res.Body).Decode(&body) != nil {
		t.Fatal("invalid JSON")
	}
	if res.StatusCode != status {
		t.Fatalf("auth: want %d got %d %v", status, res.StatusCode, body)
	}
	return body
}

func TestProviderSessionRefreshIsSingleFlightPersistsRotationAndFencesReconnect(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "refresh-persistent@example.test")
	a := providerAuthCall(t, c, "/api/v1/provider-auth", "connect", `{"provider":"gopay","access_token":"old-access","refresh_token":"old-refresh","merchant_id":"m"}`, 200)["data"].(map[string]any)
	id := a["connection_id"].(string)
	var owner string
	var version int
	if err := f.pool.QueryRow(context.Background(), `SELECT user_id,credential_version FROM provider_connections WHERE id=$1`, id).Scan(&owner, &version); err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}, 1), make(chan struct{})
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		started <- struct{}{}
		<-release
		fmt.Fprint(w, `{"access_token":"new-access","refresh_token":"new-refresh"}`)
	}))
	defer server.Close()
	f.merchants.SetProviderHTTP(providersession.HTTP{TestBaseURL: server.URL})
	done := make(chan error, 1)
	go func() { done <- f.merchants.RefreshProvider(context.Background(), owner, id, version) }()
	<-started
	if err := f.merchants.RefreshProvider(context.Background(), owner, id, version); err == nil {
		t.Fatal("concurrent refresh claimed same lease")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	var encrypted []byte
	var state, status string
	if err := f.pool.QueryRow(context.Background(), `SELECT token_encrypted,auth_state,status,credential_version FROM provider_connections WHERE id=$1`, id).Scan(&encrypted, &state, &status, &version); err != nil {
		t.Fatal(err)
	}
	plain, err := f.merchants.OpenProviderToken(owner, id, encrypted)
	if err != nil {
		t.Fatal(err)
	}
	session, err := providersession.Decode(plain, "gopay")
	if err != nil || session.AccessToken != "new-access" || session.RefreshToken != "new-refresh" || state != "ready" || status != "untested" || version != 2 {
		t.Fatal("rotated session was not saved atomically")
	}
	if err = f.merchants.RefreshProvider(context.Background(), owner, id, version); err == nil {
		t.Fatal("rejected fresh token must not enter a refresh loop")
	}
	if calls.Load() != 1 {
		t.Fatalf("unbounded refresh: %d", calls.Load())
	}
	// A later version fences an in-flight refresh without accepting its secrets.
	_, err = f.pool.Exec(context.Background(), `UPDATE provider_connections SET refresh_pending_validation=false,refresh_lease_until=NULL WHERE id=$1`, id)
	if err != nil {
		t.Fatal(err)
	}
	release2 := make(chan struct{})
	server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release2
		fmt.Fprint(w, `{"access_token":"stale-access","refresh_token":"stale-refresh"}`)
	}))
	defer server2.Close()
	f.merchants.SetProviderHTTP(providersession.HTTP{TestBaseURL: server2.URL})
	go func() { done <- f.merchants.RefreshProvider(context.Background(), owner, id, version) }()
	<-started
	_, err = f.pool.Exec(context.Background(), `UPDATE provider_connections SET credential_version=credential_version+1,refresh_lease_until=NULL WHERE id=$1`, id)
	if err != nil {
		t.Fatal(err)
	}
	close(release2)
	if err = <-done; err == nil {
		t.Fatal("stale refresh committed")
	}
	if err = f.pool.QueryRow(context.Background(), `SELECT token_encrypted FROM provider_connections WHERE id=$1`, id).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	plain, err = f.merchants.OpenProviderToken(owner, id, encrypted)
	if err != nil || strings.Contains(plain, "stale-") {
		t.Fatal("newer session overwritten")
	}
}

func TestProviderSessionAuthOriginExpiryAndReconnectScope(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "auth-guards@example.test")
	input := `{"provider":"gopay","access_token":"fixture","merchant_id":"m"}`
	r, _ := http.NewRequest("POST", c.base+"/api/v1/provider-auth", strings.NewReader(input))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", "no-origin")
	res, err := c.http.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatal("Origin not enforced")
	}
	a := providerAuthCall(t, c, "/api/v1/provider-auth", "connect", input, 200)["data"].(map[string]any)
	// A new reconnect can never silently replace a different merchant namespace.
	f.h.sql(`UPDATE provider_auth_attempts SET created_at=now()-interval '2 minutes'`)
	bad := fmt.Sprintf(`{"provider":"gopay","connection_id":%q,"same_account_confirmed":true,"access_token":"other","merchant_id":"other"}`, a["connection_id"])
	providerAuthCall(t, c, "/api/v1/provider-auth", "wrong-account", bad, 400)
	var expiryID, actor string
	err = f.pool.QueryRow(context.Background(), `SELECT id,actor FROM provider_auth_attempts WHERE start_key='wrong-account'`).Scan(&expiryID, &actor)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.pool.Exec(context.Background(), `UPDATE provider_auth_attempts SET expires_at=$2,lease_until=NULL WHERE id=$1`, expiryID, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err = f.merchants.PurgeExpiredProviderAuth(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := f.merchants.ReadProviderAuth(context.Background(), strings.TrimPrefix(actor, "user:"), expiryID)
	if err != nil || view.State != "expired" {
		t.Fatalf("expired challenge not readable: %v %v", view, err)
	}
	var bytes int
	if err = f.pool.QueryRow(context.Background(), `SELECT octet_length(encrypted) FROM provider_auth_attempts WHERE id=$1`, expiryID).Scan(&bytes); err != nil || bytes != 0 {
		t.Fatal("expired secrets retained")
	}
}

func TestProviderSessionGoPayBeforeOnboardingIsPersistentAndIsolated(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "gopay-session@example.test")
	input := `{"provider":"gopay","access_token":"fixture-access-secret","refresh_token":"fixture-refresh-secret","merchant_id":"outlet-1"}`
	a := providerAuthCall(t, c, "/api/v1/provider-auth", "connect", input, 200)["data"].(map[string]any)
	if a["state"] != "complete" || a["connection_id"] == "" {
		t.Fatalf("session not connected: %v", a)
	}
	encoded, _ := json.Marshal(a)
	if strings.Contains(string(encoded), "secret") {
		t.Fatal("credential leaked")
	}
	retry := providerAuthCall(t, c, "/api/v1/provider-auth", "connect", input, 200)["data"].(map[string]any)
	if retry["connection_id"] != a["connection_id"] {
		t.Fatal("retry duplicated connection")
	}
	other := verifiedOwner(t, f, "other-gopay-session@example.test")
	other.call("GET", "/api/v1/provider-auth/"+a["id"].(string), "", 404)
	config := merchantInput()
	config["provider"] = "gopay"
	config["connection_id"] = a["connection_id"]
	delete(config, "provider_token")
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	connections := c.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any)
	if len(connections) != 1 || connections[0].(map[string]any)["auth_state"] != "ready" {
		t.Fatalf("wrong connection: %v", connections)
	}
	f.restart()
	c.base = f.server.URL
	c.call("GET", "/api/v1/provider-auth/"+a["id"].(string), "", 200)
}

func TestProviderSessionRefreshCASRejectsStaleVersionWithoutNetwork(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "refresh-cas@example.test")
	a := providerAuthCall(t, c, "/api/v1/provider-auth", "connect", `{"provider":"gopay","access_token":"fixture","refresh_token":"refresh","merchant_id":"m"}`, 200)["data"].(map[string]any)
	s, err := merchant.New(f.pool, fixtureEncryptionKey)
	if err != nil {
		t.Fatal(err)
	}
	s.SetProviderHTTP(providersession.HTTP{TestBaseURL: "http://127.0.0.1:1"})
	if err = s.RefreshProvider(context.Background(), "unused", a["connection_id"].(string), 999); err == nil {
		t.Fatal("stale version renewed")
	}
}

func TestProviderSessionConsumedOTPDiscoveryFailureCannotResubmitChallenge(t *testing.T) {
	for _, redirectFailure := range []bool{false, true} {
		name := "discovery"
		if redirectFailure {
			name = "redirect"
		}
		t.Run(name, func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "otp-recovery@example.test")
			var verifies atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/login":
					fmt.Fprint(w, "ok")
				case "/account/login/auth":
					if redirectFailure {
						w.Header().Set("Location", "https://partner.shopee.co.id/login?nonce=fixture-secret-query")
						w.WriteHeader(302)
						return
					}
					fmt.Fprint(w, "ok")
				case "/v2/shpsec/web/report":
					fmt.Fprint(w, `{"code":0,"data":{"riskToken":"fixture-device"}}`)
				case "/api/v4/account/business/get_otp_settings":
					fmt.Fprint(w, `{"error":0,"data":{"default_channel":3}}`)
				case "/api/v4/account/business/verify_otp":
					verifies.Add(1)
					fmt.Fprint(w, `{"error":0,"data":{"otp_token":"consumed-fixture"}}`)
				case "/api/v4/account/business/authenticate_toc_by_otp":
					http.SetCookie(w, &http.Cookie{Name: "SPC_CLIENTID", Value: "client", Path: "/"})
					fmt.Fprint(w, `{"error":0,"data":{"toc_nonce":"nonce","toc_account":{"userid":11}}}`)
				case "/nb/mss/mer-detect-api/PartnerMerchantDetectServer/MerchantDetect":
					w.WriteHeader(503)
				default:
					fmt.Fprint(w, `{"error":0,"data":{}}`)
				}
			}))
			defer server.Close()
			f.merchants.SetProviderHTTP(providersession.HTTP{TestBaseURL: server.URL})
			a := providerAuthCall(t, c, "/api/v1/provider-auth", "otp-recovery", `{"provider":"shopeepay","phone":"081234567890"}`, 200)["data"].(map[string]any)
			path := "/api/v1/provider-auth/" + a["id"].(string) + "/verify"
			got := providerAuthCall(t, c, path, "", `{"otp":"123456"}`, 200)["data"].(map[string]any)
			if got["state"] != "failed" || got["failure"] != "recovery_required" {
				t.Fatalf("consumed OTP remains retryable: %v", got)
			}
			detail, ok := got["failure_detail"].(map[string]any)
			stage, cause, status := "merchant_discovery", "temporary_failure", float64(503)
			if redirectFailure {
				stage, cause, status = "account_sso", "unsafe_redirect", 302
			}
			if !ok || detail["stage"] != stage || detail["cause"] != cause || detail["http_status"] != status {
				t.Fatalf("safe discovery diagnostic missing: %v", got)
			}
			read := c.call("GET", "/api/v1/provider-auth/"+a["id"].(string), "", 200)["data"].(map[string]any)
			readDetail := read["failure_detail"].(map[string]any)
			if readDetail["stage"] != stage {
				t.Fatal("diagnostic lost across read")
			}
			if redirectFailure {
				r, ok := readDetail["redirect"].(map[string]any)
				if !ok || r["reason"] != "disallowed_route" || r["host"] != "partner" || r["route"] != "login" || r["hop"] != float64(1) {
					t.Fatal("safe redirect diagnostic lost across encrypted persistence")
				}
				encoded, _ := json.Marshal(read)
				if strings.Contains(string(encoded), "fixture-secret-query") {
					t.Fatal("redirect query leaked")
				}
			}
			providerAuthCall(t, c, path, "", `{"otp":"123456"}`, 429)
			if verifies.Load() != 1 {
				t.Fatal("consumed OTP resubmitted")
			}
			// Simulate a crash after the consuming request but before its result could
			// be persisted. Expiry of the lease is not permission to consume OTP again.
			if _, err := f.pool.Exec(context.Background(), `UPDATE provider_auth_attempts SET state='verifying_challenge',failure='',lease_until=now()-interval '1 second' WHERE id=$1`, a["id"]); err != nil {
				t.Fatal(err)
			}
			recovered := c.call("GET", "/api/v1/provider-auth/"+a["id"].(string), "", 200)["data"].(map[string]any)
			if recovered["state"] != "failed" || recovered["failure"] != "recovery_required" {
				t.Fatalf("ambiguous crash not actionable: %v", recovered)
			}
			if recovered["failure_detail"] != nil {
				t.Fatal("old failure diagnostic misrepresented ambiguous crash")
			}
			providerAuthCall(t, c, path, "", `{"otp":"123456"}`, 429)
			if verifies.Load() != 1 {
				t.Fatal("crashed verification replayed")
			}
		})
	}
}

func TestProviderSessionCompletionRevalidatesRevokedUserAndAdminSessions(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "auth-completion-guard@example.test")
	uURL, _ := url.Parse(c.base)
	var token string
	for _, cookie := range c.http.Jar.Cookies(uURL) {
		if cookie.Name == "atlas_session" {
			token = cookie.Value
		}
	}
	u, err := f.accounts.Authenticate(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	c.call("POST", "/api/v1/auth/logout", `{}`, 200)
	guard := func(ctx context.Context, tx pgx.Tx) error {
		return identity.RevalidateCredential(ctx, tx, u, time.Now().UTC())
	}
	_, err = f.merchants.StartProviderAuth(context.Background(), u.ID, "revoked-user", providersession.Input{Provider: "gopay", AccessToken: "fixture", MerchantID: "m"}, guard)
	if err == nil {
		t.Fatal("revoked user persisted provider session")
	}
	admin := atlasAdmin(t, f)
	for _, cookie := range admin.http.Jar.Cookies(uURL) {
		if cookie.Name == "atlas_admin_session" {
			token = cookie.Value
		}
	}
	admin.call("POST", "/api/v1/admin/auth/logout", `{}`, 200)
	_, err = f.merchants.StartProviderAuth(context.Background(), "", "revoked-admin", providersession.Input{Provider: "gopay", AccessToken: "fixture", MerchantID: "m"}, f.admin.ProviderSessionGuard(token))
	if err == nil {
		t.Fatal("revoked Admin persisted platform session")
	}
	var connections int
	if err = f.pool.QueryRow(context.Background(), `SELECT count(*) FROM provider_connections`).Scan(&connections); err != nil {
		t.Fatal(err)
	}
	if connections != 0 {
		t.Fatal("completion guard did not fence credentials")
	}
}
