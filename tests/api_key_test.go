package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/httpapi"
	"atlas-notipay/internal/identity"
)

const apiKeysPath = "/api/v1/dashboard/api-keys"

func TestAPIKeysAreNamedShownOnceAndRevokedWithoutLosingIdentity(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "keys@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	one := c.call("POST", apiKeysPath, `{"name":"Production"}`, 201)["data"].(map[string]any)
	two := c.call("POST", apiKeysPath, `{"name":"Staging"}`, 201)["data"].(map[string]any)
	secret, ok := one["secret"].(string)
	if !ok || len(secret) < 40 || secret == two["secret"] || one["id"] == two["id"] || one["name"] != "Production" || one["created_at"] == nil || one["revoked_at"] != nil {
		t.Fatal("creation must issue distinct named keys and return each secret once")
	}
	if prefix, ok := one["prefix"].(string); !ok || prefix == secret || !strings.HasPrefix(secret, strings.TrimSuffix(prefix, "…")) {
		t.Fatal("key needs a recognizable masked prefix")
	}
	id := one["id"].(string)
	assertNoAPISecret(t, c.call("GET", apiKeysPath, "", 200), secret, two["secret"].(string))
	assertNoAPISecret(t, c.call("GET", apiKeysPath+"/"+id, "", 200), secret)
	revoked := c.call("POST", apiKeysPath+"/"+id+"/revoke", `{}`, 200)["data"].(map[string]any)
	if revoked["id"] != id || revoked["revoked_at"] == nil {
		t.Fatal("revocation must retain the key identity and record its time")
	}
	again := c.call("POST", apiKeysPath+"/"+id+"/revoke", `{}`, 200)["data"].(map[string]any)
	if again["revoked_at"] != revoked["revoked_at"] {
		t.Fatal("repeated revocation must preserve its original time")
	}
	f.restart()
	c.base = f.server.URL
	items := c.call("GET", apiKeysPath, "", 200)["data"].([]any)
	if len(items) != 2 {
		t.Fatal("both active and revoked identities must survive restart")
	}
	detail := c.call("GET", apiKeysPath+"/"+id, "", 200)
	if detail["data"].(map[string]any)["revoked_at"] != revoked["revoked_at"] {
		t.Fatal("revocation must survive restart")
	}
	assertNoAPISecret(t, detail, secret)
}

func TestAPIKeysReadOnlyTheirOwnersMerchantsAndSignedCreditBalance(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "integration@example.test")
	owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	other := verifiedOwner(t, f, "other-integration@example.test")
	otherShop := merchantInput()
	otherShop["code"] = "other-shop"
	other.call("POST", "/api/v1/onboarding", jsonInput(otherShop), 201)
	one := owner.call("POST", apiKeysPath, `{"name":"Production"}`, 201)["data"].(map[string]any)
	two := owner.call("POST", apiKeysPath, `{"name":"Staging"}`, 201)["data"].(map[string]any)
	foreign := other.call("POST", apiKeysPath, `{"name":"Other"}`, 201)["data"].(map[string]any)
	for _, key := range []map[string]any{one, two} {
		result := bearerCall(t, f.server.URL, key["secret"].(string), "/api/v1/merchants?user_id=foreign", 200)
		items := result["data"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["code"] != "toko-01_A" || items[0].(map[string]any)["configuration_ready"] != true {
			t.Fatal("both keys must see only their owner's Merchant codes and readiness")
		}
		encoded, _ := json.Marshal(result)
		for _, forbidden := range []string{"private-provider-token", "qris_payload", "webhook", "connection", "other-shop"} {
			if strings.Contains(string(encoded), forbidden) {
				t.Fatal("integration Merchant response must be a secret-free minimal projection")
			}
		}
		balance := bearerCall(t, f.server.URL, key["secret"].(string), "/api/v1/credit-balance", 200)["data"].(map[string]any)
		if balance["balance"] != float64(1000) || len(balance) != 1 {
			t.Fatal("integration must expose current balance, not private account or ledger data")
		}
	}
	foreignItems := bearerCall(t, f.server.URL, foreign["secret"].(string), "/api/v1/merchants", 200)["data"].([]any)
	if len(foreignItems) != 1 || foreignItems[0].(map[string]any)["code"] != "other-shop" {
		t.Fatal("foreign key must read its own account only")
	}
	// Arrange a legitimate negative-balance/account restriction state. Reads stay
	// available during a payment block and never trigger provider access.
	f.h.sql(`UPDATE credit_accounts SET balance=-125 WHERE user_id=(SELECT id FROM users WHERE email='integration@example.test'); UPDATE users SET payments_blocked=true WHERE email='integration@example.test'; UPDATE provider_connections SET status='credentials_rejected' WHERE user_id=(SELECT id FROM users WHERE email='integration@example.test')`)
	if balance := bearerCall(t, f.server.URL, one["secret"].(string), "/api/v1/credit-balance", 200)["data"].(map[string]any)["balance"]; balance != float64(-125) {
		t.Fatal("negative balance must not be clamped or block reads")
	}
	unready := bearerCall(t, f.server.URL, two["secret"].(string), "/api/v1/merchants", 200)["data"].([]any)[0].(map[string]any)
	if unready["configuration_ready"] != false || unready["unready_reason"] != "credentials_rejected" {
		t.Fatal("integration must report authoritative Merchant readiness")
	}
	owner.call("POST", apiKeysPath+"/"+one["id"].(string)+"/revoke", `{}`, 200)
	bearerCall(t, f.server.URL, one["secret"].(string), "/api/v1/credit-balance", 401)
	bearerCall(t, f.server.URL, two["secret"].(string), "/api/v1/credit-balance", 200)
	f.restart()
	bearerCall(t, f.server.URL, one["secret"].(string), "/api/v1/merchants", 401)
	bearerCall(t, f.server.URL, two["secret"].(string), "/api/v1/merchants", 200)
}

func bearerCall(t *testing.T, base, token, path string, status int) map[string]any {
	t.Helper()
	r, err := http.NewRequest("GET", base+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := (&http.Client{Timeout: 10 * time.Second}).Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var result map[string]any
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != status {
		t.Fatalf("GET %s: want %d got %d", r.URL.Path, status, res.StatusCode)
	}
	if strings.HasPrefix(path, "/api/v1/transactions") {
		result = fixtureIntegrationProjection(t, result)
	}
	if status >= 400 {
		failure := result["error"].(map[string]any)
		if failure["code"] == "" || failure["message"] == "" || failure["request_id"] != res.Header.Get("X-Request-ID") {
			t.Fatal("integration errors must use the shared JSON error contract")
		}
	}
	return result
}

func TestAPIKeysCannotBypassAccountGuardsOrCredentialBoundaries(t *testing.T) {
	f := newIdentityFixture(t)
	owner := newIdentityClient(t, f.server.URL)
	owner.fixture = f
	owner.call("POST", "/api/v1/auth/register", `{"email":"guard-keys@example.test","password":"correct horse battery staple"}`, 201)
	owner.call("POST", apiKeysPath, `{"name":"Early"}`, 403)
	owner.call("POST", "/api/v1/auth/verify", jsonInput(map[string]any{"token": f.token()}), 200)
	owner.call("POST", apiKeysPath, `{"name":"Early"}`, 403)
	owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	key := owner.call("POST", apiKeysPath, `{"name":"Guarded"}`, 201)["data"].(map[string]any)
	secret := key["secret"].(string)
	parsed, _ := url.Parse(owner.base)
	session := owner.http.Jar.Cookies(parsed)[0].Value
	for _, path := range []string{"/api/v1/merchants", "/api/v1/credit-balance"} {
		owner.call("GET", path, "", 401) // Cookie cannot authenticate integration.
		bearerCall(t, owner.base, session, path, 401)
		bearerCall(t, owner.base, "", path+"?api_key="+url.QueryEscape(secret), 401)
		bearerCall(t, owner.base, "atlas_"+strings.Repeat("x", 43), path, 401)
	}
	for _, path := range []string{apiKeysPath, "/api/v1/dashboard", "/api/v1/auth/me", "/api/v1/provider-connections", "/api/v1/dashboard/merchants"} {
		bearerCall(t, owner.base, secret, path, 401)
	}
	cookieKey := newIdentityClient(t, owner.base)
	cookieKey.http.Jar.SetCookies(parsed, []*http.Cookie{{Name: "atlas_session", Value: secret}})
	cookieKey.call("GET", "/api/v1/dashboard", "", 401)
	// Exercise the production Admin HTTP handler against the same database.
	accounts, err := identity.New(f.pool, identity.Config{Origin: "http://atlas.example.test"})
	if err != nil {
		t.Fatal(err)
	}
	administrator, err := admin.New(f.pool, admin.Config{Origin: "http://atlas.example.test", Token: adminTestToken, EncryptionKey: adminTestKey})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.Handler(f.pool, "api", "", accounts, nil, administrator))
	defer server.Close()
	bearerCall(t, server.URL, secret, "/api/v1/admin/dashboard", 401)
	for _, state := range []struct{ sql, code string }{
		{`UPDATE users SET email_verified_at=NULL WHERE email='guard-keys@example.test'`, "email_unverified"},
		{`UPDATE users SET email_verified_at=now(),onboarding_completed_at=NULL WHERE email='guard-keys@example.test'`, "onboarding_incomplete"},
		{`UPDATE users SET onboarding_completed_at=now(),access_frozen=true WHERE email='guard-keys@example.test'`, "account_frozen"},
	} {
		f.h.sql(state.sql)
		for _, path := range []string{"/api/v1/merchants", "/api/v1/credit-balance"} {
			failure := bearerCall(t, owner.base, secret, path, 403)["error"].(map[string]any)
			if failure["code"] != state.code {
				t.Fatalf("key bypassed account guard %s", state.code)
			}
		}
		failure := owner.call("GET", apiKeysPath, "", 403)["error"].(map[string]any)
		if failure["code"] != state.code {
			t.Fatal("dashboard and integration guards disagree")
		}
	}
	f.h.sql(`UPDATE users SET access_frozen=false WHERE email='guard-keys@example.test'`)
	bearerCall(t, owner.base, secret, "/api/v1/credit-balance", 200)
}

func TestAPIKeyManagementValidatesNamesAndHidesForeignIdentities(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "key-management@example.test")
	owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	for _, name := range []string{"", "  ", strings.Repeat("a", 101), "line\nbreak", "control\x00"} {
		failure := owner.call("POST", apiKeysPath, jsonInput(map[string]any{"name": name}), 400)["error"].(map[string]any)
		if failure["code"] != "validation_error" || failure["fields"].(map[string]any)["name"] == nil {
			t.Fatal("invalid names need a field error")
		}
	}
	for _, input := range []string{`{"name":1}`, `{"name":"App","user_id":"foreign"}`, `{} {}`} {
		owner.call("POST", apiKeysPath, input, 400)
	}
	key := owner.call("POST", apiKeysPath, `{"name":"  Production  "}`, 201)["data"].(map[string]any)
	if key["name"] != "Production" {
		t.Fatal("display names must be trimmed")
	}
	id := key["id"].(string)
	other := verifiedOwner(t, f, "key-management-other@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	if len(other.call("GET", apiKeysPath+"?user_id=foreign", "", 200)["data"].([]any)) != 0 {
		t.Fatal("foreign key identities leaked")
	}
	for _, foreign := range []string{id, "missing"} {
		other.call("GET", apiKeysPath+"/"+foreign, "", 404)
		other.call("POST", apiKeysPath+"/"+foreign+"/revoke", `{}`, 404)
	}
	for _, body := range []string{`{"user_id":"foreign"}`, `null`, `{} {}`} {
		owner.call("POST", apiKeysPath+"/"+id+"/revoke", body, 400)
	}
	bearerCall(t, owner.base, key["secret"].(string), "/api/v1/credit-balance", 200)
	owner.call("POST", apiKeysPath+"/"+id+"/revoke", `{}`, 200)
}

func assertNoAPISecret(t *testing.T, value any, secrets ...string) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range append(secrets, `"secret"`, "token_hash", "verifier") {
		if strings.Contains(string(encoded), forbidden) {
			t.Fatal("read/revoke response disclosed secret material")
		}
	}
}

func TestAPIKeyListsContinuePastRevokedKeysAndArchivedMerchants(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "key-pages@example.test")
	first := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	// Older archived records exercise the same public cursor as dashboard reads.
	f.h.sql(`INSERT INTO merchants(id,user_id,name,code,qris_payload,connection_id,whatsapp,webhook_secret_encrypted,archived_at,created_at) SELECT 'key-history-'||i,m.user_id,'History','history-'||i,m.qris_payload,m.connection_id,m.whatsapp,m.webhook_secret_encrypted,now(),now()-interval '1 day' FROM merchants m CROSS JOIN generate_series(1,100) i;`)
	var key map[string]any
	for i := range 101 {
		key = c.call("POST", apiKeysPath, fmt.Sprintf(`{"name":"App %d"}`, i), 201)["data"].(map[string]any)
		if i < 100 {
			c.call("POST", apiKeysPath+"/"+key["id"].(string)+"/revoke", `{}`, 200)
		}
	}
	seen, active := map[string]bool{}, 0
	after := ""
	for {
		page := c.call("GET", apiKeysPath+"?after="+after, "", 200)["data"].([]any)
		if len(page) > 100 {
			t.Fatal("API-key page must be bounded")
		}
		for _, raw := range page {
			item := raw.(map[string]any)
			id := item["id"].(string)
			if seen[id] {
				t.Fatal("key pagination repeated an identity")
			}
			seen[id] = true
			if item["revoked_at"] == nil {
				active++
			}
			after = id
		}
		if len(page) < 100 {
			break
		}
	}
	if len(seen) != 101 || active != 1 {
		t.Fatal("revoked history must not hide active keys")
	}
	secret := key["secret"].(string)
	page := bearerCall(t, c.base, secret, "/api/v1/merchants", 200)["data"].([]any)
	if len(page) != 100 {
		t.Fatal("Merchant page must be bounded")
	}
	if item := page[0].(map[string]any); item["configuration_ready"] != false || item["unready_reason"] != "archived" {
		t.Fatal("archived Merchant readiness must remain visible")
	}
	last := page[len(page)-1].(map[string]any)["id"].(string)
	next := bearerCall(t, c.base, secret, "/api/v1/merchants?after="+last, 200)["data"].([]any)
	if len(next) != 1 || next[0].(map[string]any)["id"] != first["id"] {
		t.Fatal("archived history hid a usable Merchant")
	}
	for _, path := range []string{apiKeysPath, "/api/v1/merchants"} {
		var result map[string]any
		if path == apiKeysPath {
			result = c.call("GET", path+"?after=missing", "", 200)
		} else {
			result = bearerCall(t, c.base, secret, path+"?after=missing", 200)
		}
		if len(result["data"].([]any)) != 0 {
			t.Fatal("missing cursor must not replay the first page")
		}
	}
}

func TestAPIKeyManagementEnforcesOriginMethodsAndCredentialTypes(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "key-origin@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	key := c.call("POST", apiKeysPath, `{"name":"App"}`, 201)["data"].(map[string]any)
	revoke := apiKeysPath + "/" + key["id"].(string) + "/revoke"
	for _, tc := range []struct {
		method, path, origin, site, bearer, allow string
		status                                    int
	}{
		{"POST", apiKeysPath, "", "", "", "", 403},
		{"POST", revoke, "https://evil.example", "", "", "", 403},
		{"POST", revoke, "http://atlas.example.test", "cross-site", "", "", 403},
		{"DELETE", apiKeysPath, "", "", "", "GET, POST", 405},
		{"GET", revoke, "", "", "", "POST", 405},
		{"POST", apiKeysPath + "/" + key["id"].(string), "", "", "", "GET", 405},
		{"POST", "/api/v1/merchants", "", "", "", "GET", 405},
		{"POST", "/api/v1/credit-balance", "", "", "", "GET", 405},
		{"POST", apiKeysPath, "http://atlas.example.test", "", key["secret"].(string), "", 401},
		{"POST", revoke, "http://atlas.example.test", "", key["secret"].(string), "", 401},
	} {
		r, _ := http.NewRequest(tc.method, c.base+tc.path, strings.NewReader(`{}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Sec-Fetch-Site", tc.site)
		client := c.http
		if tc.bearer != "" {
			r.Header.Set("Authorization", "Bearer "+tc.bearer)
			client = &http.Client{Timeout: 10 * time.Second}
		}
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		err = json.NewDecoder(res.Body).Decode(&result)
		res.Body.Close()
		if err != nil || res.StatusCode != tc.status || res.Header.Get("Allow") != tc.allow {
			t.Fatalf("unexpected method/origin/credential response for %s %s: %d", tc.method, tc.path, res.StatusCode)
		}
		assertNoAPISecret(t, result, key["secret"].(string))
	}
	bearerCall(t, c.base, key["secret"].(string), "/api/v1/credit-balance", 200)
}
