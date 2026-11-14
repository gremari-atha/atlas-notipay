package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAdminCreditGrantSearchAndInspectUserWithoutExposingCredentials(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "grant.one@example.test")
	verifiedOwner(t, f, "unrelated@example.test")
	a := atlasAdmin(t, f)
	one.call("GET", "/api/v1/admin/users?q=grant", "", 401)
	a.call("GET", "/api/v1/admin/users?q=", "", 400)
	page := a.call("GET", "/api/v1/admin/users?q="+url.QueryEscape(" GRANT.ONE@EXAMPLE.TEST "), "", 200)["data"].(map[string]any)
	items := page["items"].([]any)
	if len(items) != 1 || page["next_cursor"] != "" {
		t.Fatalf("search must find only the requested user: %v", page)
	}
	user := items[0].(map[string]any)
	if user["email"] != "grant.one@example.test" || user["balance"] != float64(1000) || user["email_verified"] != true || user["onboarding_complete"] != false {
		t.Fatalf("search must show actual identity and signed balance: %v", user)
	}
	id := user["id"].(string)
	detail := a.call("GET", "/api/v1/admin/users/"+id, "", 200)["data"].(map[string]any)
	credits := detail["credits"].(map[string]any)
	if credits["balance"] != float64(1000) || len(credits["entries"].([]any)) != 1 {
		t.Fatalf("Admin must inspect the existing credit history: %v", detail)
	}
	byID := a.call("GET", "/api/v1/admin/users?q="+id, "", 200)["data"].(map[string]any)
	if len(byID["items"].([]any)) != 1 {
		t.Fatalf("exact user ID must be searchable: %v", byID)
	}
	a.call("GET", "/api/v1/admin/users/missing", "", 404)
	one.call("GET", "/api/v1/admin/users/"+id, "", 401)
	body, _ := json.Marshal(detail)
	for _, forbidden := range []string{"password", "token", "secret", "google_subject"} {
		// Login method is an intentional public identity field.
		if strings.Contains(strings.ReplaceAll(string(body), `"login_method":"password"`, ""), forbidden) {
			t.Fatalf("credential field %q escaped Admin projection", forbidden)
		}
	}
}

func grantCall(t *testing.T, c *identityClient, key string, input map[string]any, status int) map[string]any {
	t.Helper()
	req, _ := http.NewRequest("POST", c.base+"/api/v1/admin/credit-grants", strings.NewReader(jsonInput(input)))
	req.Header.Set("Origin", "http://atlas.example.test")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	response, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if status != 0 && response.StatusCode != status || status == 0 && response.StatusCode != 200 && response.StatusCode != 201 {
		t.Fatalf("grant: want %d got %d: %v", status, response.StatusCode, body)
	}
	return body
}

func TestAdminCreditGrantWithoutMessageUpdatesSignedBalanceHistoryResultAndAudit(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "grant@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	// A signed balance is existing state; granting does not clear the old ledger.
	f.h.sql(`UPDATE credit_accounts SET balance=-500`)
	input := map[string]any{"user_id": id, "amount": 300, "reason": "  Promosi individual  "}
	grantCall(t, c, "user-forbidden", input, 401)
	result := grantCall(t, a, "first-grant", input, 201)["data"].(map[string]any)
	if result["status"] != "success" || result["amount"] != float64(300) || result["balance_after"] != float64(-200) || result["user_id"] != id || result["email"] != "grant@example.test" || result["reason"] != "Promosi individual" {
		t.Fatalf("Admin must receive a durable action result: %v", result)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(-200) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("grant must add to debt without deleting history: %v", credits)
	}
	var entry map[string]any
	for _, raw := range credits["entries"].([]any) {
		if e := raw.(map[string]any); e["kind"] == "admin_grant" {
			entry = e
		}
	}
	if entry == nil || entry["delta"] != float64(300) || entry["balance_after"] != float64(-200) || entry["source_id"] != "admin_grant/"+result["id"].(string) {
		t.Fatalf("grant must be distinct from a purchase: %v", credits)
	}
	notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
	if len(notices["items"].([]any)) != 0 {
		t.Fatalf("no message means no grant notification: %v", notices)
	}
	read := a.call("GET", "/api/v1/admin/credit-grants/"+result["id"].(string), "", 200)["data"].(map[string]any)
	if read["id"] != result["id"] || read["balance_after"] != float64(-200) {
		t.Fatalf("Admin action result must be readable: %v", read)
	}
	audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)[0].(map[string]any)
	if audit["action"] != "admin_credit_granted" || audit["actor"] != "admin" || audit["target"] != id || audit["result"] != "success" || audit["reason"] != "Promosi individual" {
		t.Fatalf("grant audit must retain actor, recipient and internal reason: %v", audit)
	}
}

func TestAdminCreditGrantValidatesBeforeEffectsAndOnlyDeliversExplicitPlainTextMessage(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "grant-message@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	for i, change := range []map[string]any{
		{"title": "Judul saja"}, {"body": "Isi saja"}, {"title": "   ", "body": "Isi"}, {"title": "Judul", "body": " \n\t"},
		{"reason": ""}, {"reason": " \t "}, {"reason": "internal\nforged log"}, {"reason": strings.Repeat("x", 1001)},
		{"amount": 0}, {"amount": -1}, {"amount": 1.5}, {"amount": "100"}, {"amount": true}, {"amount": 9007199254740992},
		{"title": strings.Repeat("a", 201), "body": "isi"}, {"title": "Judul", "body": strings.Repeat("a", 4001)},
		{"title": "a\x00b", "body": "isi"}, {"title": "a\nb", "body": "isi"}, {"title": "Judul", "body": "a\x00b"},
		{"token": "must-not-be-recorded"},
	} {
		input := map[string]any{"user_id": id, "amount": 200, "reason": "Internal only"}
		for key, value := range change {
			input[key] = value
		}
		grantCall(t, a, fmt.Sprintf("invalid-%d", i), input, 400)
	}
	assertRegistrationBonus(t, c)
	before := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
	if len(before) != 1 {
		t.Fatalf("validation must not append success audit: %v", before)
	}
	title, text := `<img src=x onerror=alert(1)>`, "Terima <script>alert(1)</script>\nBaris kedua & teks biasa."
	result := grantCall(t, a, "with-message", map[string]any{"user_id": id, "amount": 200, "reason": "Internal only", "title": title, "body": text}, 201)["data"].(map[string]any)
	if result["title"] != title || result["body"] != text {
		t.Fatalf("Admin result must preserve the explicit plain text: %v", result)
	}
	notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
	items := notices["items"].([]any)
	if len(items) != 1 || notices["unread_count"] != float64(1) {
		t.Fatalf("one successful posting with message must notify once: %v", notices)
	}
	notice := items[0].(map[string]any)
	if notice["kind"] != "admin_grant" || notice["title"] != title || notice["body"] != text || notice["link"] != "/dashboard#kredit" {
		t.Fatalf("recipient must receive only explicit title/body, not internal reason: %v", notice)
	}
	audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)[0].(map[string]any)
	encoded, _ := json.Marshal(audit)
	for _, forbidden := range []string{"<img", "<script", "token", "secret", "password", "must-not-be-recorded"} {
		if strings.Contains(string(encoded), forbidden) {
			t.Fatalf("audit must use only domain fields, not credentials or request/message dump: %s", encoded)
		}
	}
}

func TestAdminCreditGrantRetryConcurrencyConflictAndRestartDoNotDuplicateEffects(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "retry-grant@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	input := map[string]any{"user_id": id, "amount": 500, "reason": "Promosi", "title": "Hadiah", "body": "Kredit untuk Anda"}
	for _, key := range []string{"", " ", strings.Repeat("a", 129)} {
		grantCall(t, a, key, input, 400)
	}
	// Identical simultaneous requests include retries after an unobserved commit.
	ids := make(chan string, 12)
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			result := grantCall(t, a, "stable-operation", input, 0)["data"].(map[string]any)
			ids <- result["id"].(string)
		})
	}
	wg.Wait()
	close(ids)
	var grantID string
	for candidate := range ids {
		if grantID != "" && grantID != candidate {
			t.Fatal("concurrent retries created multiple actions")
		}
		grantID = candidate
	}
	if grantID == "" {
		t.Fatal("no grant result")
	}
	for _, change := range []map[string]any{{"amount": 501}, {"reason": "Other reason"}, {"title": "Other title"}, {"body": "Other body"}, {"user_id": "another-user"}, {"title": "", "body": ""}} {
		changed := map[string]any{}
		for k, v := range input {
			changed[k] = v
		}
		for k, v := range change {
			changed[k] = v
		}
		conflict := grantCall(t, a, "stable-operation", changed, 409)["error"].(map[string]any)
		if conflict["code"] != "idempotency_conflict" {
			t.Fatalf("changed intent must conflict: %v", conflict)
		}
	}
	f.restart()
	a.base, c.base = f.server.URL, f.server.URL
	result := grantCall(t, a, "stable-operation", input, 200)["data"].(map[string]any)
	if result["id"] != grantID || result["balance_after"] != float64(1500) {
		t.Fatalf("retry after restart must recover the original result: %v", result)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
	audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
	if credits["balance"] != float64(1500) || len(credits["entries"].([]any)) != 2 || len(notices["items"].([]any)) != 1 || len(audit) != 2 {
		t.Fatalf("retry must not duplicate ledger, notification or audit: %v %v %v", credits, notices, audit)
	}
	c.call("GET", "/api/v1/admin/credit-grants/"+grantID, "", 401)
	a.call("GET", "/api/v1/admin/credit-grants/missing", "", 404)
}

func TestAdminCreditGrantRollbackAtEveryWriteBoundaryAndOverflowLeaveNoPartialSuccess(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "rollback-grant@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	for i, boundary := range []struct {
		table   string
		balance float64
	}{{"credit_ledger", 1000}, {"admin_credit_grants", 1200}, {"admin_audit", 1400}, {"user_notifications", 1600}} {
		f.h.sql(`CREATE FUNCTION reject_grant_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture-secret-database-failure'; END $$; CREATE TRIGGER reject_grant_fixture BEFORE INSERT ON ` + boundary.table + ` FOR EACH ROW EXECUTE FUNCTION reject_grant_fixture()`)
		input := map[string]any{"user_id": id, "amount": 200, "reason": "Internal rollback check", "title": "Pesan", "body": "Berhasil hanya setelah commit"}
		key := fmt.Sprintf("rollback-%d", i)
		err := grantCall(t, a, key, input, 503)["error"].(map[string]any)
		encoded, _ := json.Marshal(err)
		if strings.Contains(string(encoded), "fixture-secret") {
			t.Fatal("raw database error escaped")
		}
		credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
		notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
		audit := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
		if credits["balance"] != boundary.balance || len(credits["entries"].([]any)) != 1+i || len(notices["items"].([]any)) != i || len(audit) != 1+i {
			t.Fatalf("%s failure left partial effects: %v %v %v", boundary.table, credits, notices, audit)
		}
		f.h.sql(`DROP TRIGGER reject_grant_fixture ON ` + boundary.table + `; DROP FUNCTION reject_grant_fixture()`)
		// A rollback did not bind the operation to the abandoned message.
		input["body"] = "Pesan setelah retry"
		grantCall(t, a, key, input, 201)
	}
	f.h.sql(`UPDATE credit_accounts SET balance=9223372036854775800`)
	input := map[string]any{"user_id": id, "amount": 100, "reason": "Overflow check"}
	failure := grantCall(t, a, "overflow", input, 409)["error"].(map[string]any)
	if failure["code"] != "credit_balance_overflow" {
		t.Fatalf("overflow must be an explicit conflict, never wrap signed balance: %v", failure)
	}
	f.h.sql(`UPDATE credit_accounts SET balance=-500`)
	grantCall(t, a, "overflow", input, 201)
}

func TestAdminCreditGrantDistinctOperationsSerializeAndAdminDoesNotChangeRecipientRestrictions(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "parallel-grant@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	f.h.sql(`UPDATE users SET payments_blocked=true,access_frozen=true; UPDATE credit_accounts SET balance=-500`)
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			grantCall(t, a, fmt.Sprintf("different-%d", i), map[string]any{"user_id": id, "amount": 100, "reason": "Parallel"}, 201)
		})
	}
	wg.Wait()
	detail := a.call("GET", "/api/v1/admin/users/"+id, "", 200)["data"].(map[string]any)
	u, credits := detail["user"].(map[string]any), detail["credits"].(map[string]any)
	if u["access_frozen"] != true || u["payments_blocked"] != true || credits["balance"] != float64(500) || len(credits["entries"].([]any)) != 11 {
		t.Fatalf("parallel grants must preserve account restrictions and all postings: %v", detail)
	}
	balances := map[float64]bool{}
	for _, raw := range credits["entries"].([]any) {
		e := raw.(map[string]any)
		if e["kind"] == "admin_grant" {
			balances[e["balance_after"].(float64)] = true
		}
	}
	for _, expected := range []float64{-400, -300, -200, -100, 0, 100, 200, 300, 400, 500} {
		if !balances[expected] {
			t.Fatalf("each posting must observe the preceding committed balance: %v", balances)
		}
	}
	c.call("GET", "/api/v1/credits", "", 403)
	grantCall(t, a, "not-found", map[string]any{"user_id": "missing", "amount": 1, "reason": "Unknown"}, 404)
	// Verification/onboarding are user access rules, not a grant's side effects.
	unverified := newIdentityClient(t, f.server.URL)
	u = unverified.call("POST", "/api/v1/auth/register", `{"email":"not-yet-verified@example.test","password":"correct horse battery staple"}`, 201)["data"].(map[string]any)
	grantCall(t, a, "unverified", map[string]any{"user_id": u["id"], "amount": 50, "reason": "Individual support"}, 201)
	u = unverified.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if u["email_verified"] != false || u["onboarding_complete"] != false || u["credit_balance"] != float64(50) {
		t.Fatalf("grant must not verify or onboard the recipient: %v", u)
	}
}

func TestAdminCreditGrantUserSearchPaginationAndLiteralFilters(t *testing.T) {
	f := newIdentityFixture(t)
	a := atlasAdmin(t, f)
	f.h.sql(`INSERT INTO users(id,email,login_method,google_subject,created_at) SELECT 'search-'||n,'page-'||lpad(n::text,3,'0')||'@example.test','google','subject-'||n,now() FROM generate_series(1,53) n; INSERT INTO credit_accounts(user_id) SELECT id FROM users`)
	page := a.call("GET", "/api/v1/admin/users?q=page-", "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 50 || page["next_cursor"] != "page-050@example.test" {
		t.Fatalf("search must be bounded with a stable continuation: %v", page)
	}
	page = a.call("GET", "/api/v1/admin/users?q=page-&cursor="+url.QueryEscape(page["next_cursor"].(string)), "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 3 || page["next_cursor"] != "" || page["items"].([]any)[0].(map[string]any)["email"] != "page-051@example.test" {
		t.Fatalf("pagination must not repeat or skip matches: %v", page)
	}
	for _, q := range []string{"%", "_", "' OR true --"} {
		page = a.call("GET", "/api/v1/admin/users?q="+url.QueryEscape(q), "", 200)["data"].(map[string]any)
		if len(page["items"].([]any)) != 0 {
			t.Fatalf("search input is literal, not SQL or wildcard syntax: %v", page)
		}
	}
}

func TestAdminCreditGrantEnforcesAdminCredentialOriginMethodsAndExpiryOnRetries(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "grant-auth@example.test")
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	input := map[string]any{"user_id": id, "amount": 10, "reason": "Authorization check"}
	for _, scenario := range []struct {
		method, origin, site string
		status               int
	}{{"POST", "", "", 403}, {"POST", "https://evil.example", "", 403}, {"POST", "http://atlas.example.test", "cross-site", 403}, {"PUT", "http://atlas.example.test", "", 405}} {
		req, _ := http.NewRequest(scenario.method, a.base+"/api/v1/admin/credit-grants", strings.NewReader(jsonInput(input)))
		req.Header.Set("Origin", scenario.origin)
		req.Header.Set("Sec-Fetch-Site", scenario.site)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "guarded")
		response, err := a.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != scenario.status || response.Header.Get("Cache-Control") != "no-store" || response.Header.Get("X-Request-ID") == "" {
			t.Fatalf("Admin HTTP guard failed: status=%d", response.StatusCode)
		}
	}
	// A user token stays invalid even when its cookie is renamed or sent as Bearer.
	u, _ := url.Parse(c.base)
	credential := c.http.Jar.Cookies(u)[0].Value
	unauthorized := newIdentityClient(t, f.server.URL)
	unauthorized.http.Jar.SetCookies(u, []*http.Cookie{{Name: "atlas_admin_session", Value: credential, Path: "/"}})
	grantCall(t, unauthorized, "guarded", input, 401)
	grantCall(t, a, "guarded", input, 201)
	f.clock.Add(int64(time.Hour))
	grantCall(t, a, "guarded", input, 401)
	a.call("GET", "/api/v1/admin/users?q=grant", "", 401)
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(1010) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("rejected requests must not change credits: %v", credits)
	}
}

func TestAdminCreditGrantUnicodeOperationIdentityAndExactLargeBalanceAcrossViews(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "exact-grant@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	id := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	input := map[string]any{"user_id": id, "amount": int64(9007199254740991), "reason": "Exact large grant"}
	key := strings.Repeat("界", 128)
	grantCall(t, a, key+"界", input, 400)
	result := grantCall(t, a, key, input, 201)["data"].(map[string]any)
	if result["balance_after_exact"] != "9007199254741991" {
		t.Fatalf("large result must retain exact signed integer text for browsers: %v", result)
	}
	retry := grantCall(t, a, key, input, 200)["data"].(map[string]any)
	if retry["id"] != result["id"] || retry["balance_after_exact"] != "9007199254741991" {
		t.Fatalf("Unicode key must recover the same exact result: %v", retry)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	detail := a.call("GET", "/api/v1/admin/users/"+id, "", 200)["data"].(map[string]any)
	dashboard := c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)
	for _, history := range []map[string]any{credits, detail["credits"].(map[string]any), dashboard["credits"].(map[string]any)} {
		if history["balance_exact"] != "9007199254741991" {
			t.Fatalf("all history/balance views must preserve the exact value: %v", history)
		}
		found := false
		for _, item := range history["entries"].([]any) {
			e := item.(map[string]any)
			if e["kind"] == "admin_grant" {
				found = e["balance_after_exact"] == "9007199254741991"
			}
		}
		if !found {
			t.Fatalf("ledger must preserve exact balance_after: %v", history)
		}
	}
	page := a.call("GET", "/api/v1/admin/users?q=exact-grant", "", 200)["data"].(map[string]any)
	if page["items"].([]any)[0].(map[string]any)["balance_exact"] != "9007199254741991" {
		t.Fatalf("Admin search balance must also be exact: %v", page)
	}
}
