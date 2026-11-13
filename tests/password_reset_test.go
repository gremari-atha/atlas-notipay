package tests

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPasswordResetRevokesAllOldSessionsAndAllowsNewLogin(t *testing.T) {
	f := newIdentityFixture(t)
	owner := newIdentityClient(t, f.server.URL)
	owner.call("POST", "/api/v1/auth/register", `{"email":"reset@example.test","password":"correct horse battery staple"}`, 201)
	verification := f.token()
	owner.call("POST", "/api/v1/auth/verify", `{"token":"`+verification+`"}`, 200)
	second := newIdentityClient(t, f.server.URL)
	second.call("POST", "/api/v1/auth/login", `{"email":"reset@example.test","password":"correct horse battery staple"}`, 200)
	visitor := newIdentityClient(t, f.server.URL)
	visitor.call("POST", "/api/v1/auth/forgot-password", `{"email":" RESET@EXAMPLE.TEST "}`, 200)
	token := f.resetToken()
	visitor.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"a completely new password"}`, 200)
	for _, client := range []*identityClient{owner, second, visitor} {
		client.call("GET", "/api/v1/auth/me", "", 401)
	}
	visitor.call("POST", "/api/v1/auth/login", `{"email":"reset@example.test","password":"correct horse battery staple"}`, 401)
	visitor.call("POST", "/api/v1/auth/login", `{"email":"reset@example.test","password":"a completely new password"}`, 200)
	assertRegistrationBonus(t, visitor)
	f.restart()
	for _, client := range []*identityClient{owner, second, visitor} {
		client.base = f.server.URL
	}
	owner.call("GET", "/api/v1/auth/me", "", 401)
	second.call("GET", "/api/v1/auth/me", "", 401)
	visitor.call("GET", "/api/v1/auth/me", "", 200)
	visitor.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"yet another new password"}`, 400)
}

func TestPasswordResetTokensExpireAtOneHourAndCannotAuthenticate(t *testing.T) {
	f := newIdentityFixture(t)
	owner := newIdentityClient(t, f.server.URL)
	owner.call("POST", "/api/v1/auth/register", `{"email":"expiry-reset@example.test","password":"correct horse battery staple"}`, 201)
	verification := f.token()
	visitor := newIdentityClient(t, f.server.URL)
	visitor.call("POST", "/api/v1/auth/forgot-password", `{"email":"expiry-reset@example.test"}`, 200)
	token := f.resetToken()
	u, _ := url.Parse(f.server.URL)
	visitor.http.Jar.SetCookies(u, []*http.Cookie{{Name: "atlas_session", Value: token, Path: "/"}})
	visitor.call("GET", "/api/v1/auth/me?token="+token, "", 401)
	visitor.call("GET", "/api/v1/dashboard?token="+token, "", 401)
	visitor.call("GET", "/api/v1/auth/reset-password?token="+token, "", 405)
	f.clock.Add(int64(time.Hour))
	for _, value := range []string{token, "invalid", "", strings.Repeat("x", 257), verification} {
		input, _ := json.Marshal(map[string]string{"token": value, "password": "a completely new password"})
		result := visitor.call("POST", "/api/v1/auth/reset-password", string(input), 400)["error"].(map[string]any)
		if result["code"] != "reset_invalid" {
			t.Fatalf("inconsistent token outcome: %v", result)
		}
	}
	owner.call("GET", "/api/v1/auth/me", "", 200)
	visitor.call("POST", "/api/v1/auth/login", `{"email":"expiry-reset@example.test","password":"correct horse battery staple"}`, 200)
	visitor.call("POST", "/api/v1/auth/forgot-password", `{"email":"expiry-reset@example.test"}`, 200)
	fresh := f.resetToken()
	f.clock.Add(int64(time.Hour - time.Second))
	visitor.call("POST", "/api/v1/auth/reset-password", `{"token":"`+fresh+`","password":"short"}`, 400)
	visitor.call("POST", "/api/v1/auth/reset-password", `{"token":"`+fresh+`","password":"a completely new password"}`, 200)
	visitor.call("POST", "/api/v1/auth/reset-password", `{"token":"`+fresh+`","password":"yet another new password"}`, 400)
}

func TestPasswordResetConcurrentRequestsApplyExactlyOnePasswordAndInvalidateOtherLinks(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/register", `{"email":"race-reset@example.test","password":"correct horse battery staple"}`, 201)
	_ = f.token()
	c.call("POST", "/api/v1/auth/forgot-password", `{"email":"race-reset@example.test"}`, 200)
	older := f.resetToken()
	f.clock.Add(int64(time.Minute))
	c.call("POST", "/api/v1/auth/forgot-password", `{"email":"race-reset@example.test"}`, 200)
	token := f.resetToken()
	var successes atomic.Int64
	var winner atomic.Int64
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			input := fmt.Sprintf(`{"token":%q,"password":%q}`, token, fmt.Sprintf("new password candidate %d", i))
			req, _ := http.NewRequest("POST", f.server.URL+"/api/v1/auth/reset-password", strings.NewReader(input))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", "http://atlas.example.test")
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
			if res.StatusCode == 200 {
				successes.Add(1)
				winner.Store(int64(i))
			} else if res.StatusCode != 400 || body["error"].(map[string]any)["code"] != "reset_invalid" {
				t.Errorf("unexpected losing reset outcome: %d %v", res.StatusCode, body)
			}
		})
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatalf("want one password change, got %d", successes.Load())
	}
	c.call("POST", "/api/v1/auth/reset-password", `{"token":"`+older+`","password":"an older link new password"}`, 400)
	c.call("POST", "/api/v1/auth/login", fmt.Sprintf(`{"email":"race-reset@example.test","password":"new password candidate %d"}`, winner.Load()), 200)
	c.call("POST", "/api/v1/auth/login", fmt.Sprintf(`{"email":"race-reset@example.test","password":"new password candidate %d"}`, (winner.Load()+1)%8), 401)
}

func TestPasswordResetRollsBackPasswordTokenAndSessionRevocationTogether(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/register", `{"email":"rollback-reset@example.test","password":"correct horse battery staple"}`, 201)
	_ = f.token()
	c.call("POST", "/api/v1/auth/forgot-password", `{"email":"rollback-reset@example.test"}`, 200)
	token := f.resetToken()
	f.h.sql(`CREATE FUNCTION reject_reset_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture failure'; END $$; CREATE TRIGGER reject_reset_fixture BEFORE UPDATE ON password_resets FOR EACH ROW EXECUTE FUNCTION reject_reset_fixture()`)
	c.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"a completely new password"}`, 503)
	c.call("GET", "/api/v1/auth/me", "", 200)
	c.call("POST", "/api/v1/auth/login", `{"email":"rollback-reset@example.test","password":"correct horse battery staple"}`, 200)
	c.call("POST", "/api/v1/auth/login", `{"email":"rollback-reset@example.test","password":"a completely new password"}`, 401)
	f.h.sql(`DROP TRIGGER reject_reset_fixture ON password_resets; DROP FUNCTION reject_reset_fixture()`)
	c.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"a completely new password"}`, 200)
	c.call("GET", "/api/v1/auth/me", "", 401)
}

func TestPasswordResetNeverAddsPasswordToGoogle(t *testing.T) {
	f := newIdentityFixture(t)
	f.h.sql(`INSERT INTO users(id,email,login_method,google_subject,email_verified_at,created_at) VALUES('google-reset-fixture','google-reset@example.test','google','verified-subject',now(),now()); INSERT INTO credit_accounts(user_id) VALUES('google-reset-fixture')`)
	// Even a token associated with a non-password identity must be rejected.
	sum := sha256.Sum256([]byte("fixture-google-reset"))
	f.h.sql(fmt.Sprintf(`INSERT INTO password_resets(token_hash,user_id,created_at,expires_at) VALUES(decode('%x','hex'),'google-reset-fixture','2030-01-01','2030-01-01 01:00:00Z')`, sum))
	c := newIdentityClient(t, f.server.URL)
	result := c.call("POST", "/api/v1/auth/forgot-password", `{"email":" GOOGLE-RESET@example.test "}`, 409)["error"].(map[string]any)
	if result["code"] != "login_method_mismatch" {
		t.Fatalf("Google method mismatch hidden: %v", result)
	}
	c.call("POST", "/api/v1/auth/reset-password", `{"token":"fixture-google-reset","password":"a completely new password"}`, 400)
	for _, operation := range []string{"login", "register"} {
		c.call("POST", "/api/v1/auth/"+operation, `{"email":"google-reset@example.test","password":"a completely new password"}`, 409)
	}
	select {
	case <-f.mail:
		t.Fatal("Google identity sent recovery mail")
	default:
	}
	meClient := newIdentityClient(t, f.server.URL)
	meClient.call("GET", "/api/v1/auth/me", "", 401)
}

func TestPasswordResetUnknownAddressDoesNotSendMailOrReserveIdentity(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/forgot-password", `{"email":"unknown-reset@example.test"}`, 200)
	select {
	case <-f.mail:
		t.Fatal("unknown identity sent recovery mail")
	default:
	}
	c.call("GET", "/api/v1/auth/me", "", 401)
	c.call("POST", "/api/v1/auth/register", `{"email":"unknown-reset@example.test","password":"correct horse battery staple"}`, 201)
	_ = f.token()
}

func TestPasswordResetAccountReadOnlyReturnsSessionOwner(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("GET", "/api/v1/auth/me", "", 401)
	owner := c.call("POST", "/api/v1/auth/register", `{"email":"unknown-reset@example.test","password":"correct horse battery staple"}`, 201)["data"].(map[string]any)
	_ = f.token()
	other := newIdentityClient(t, f.server.URL)
	otherAccount := other.call("POST", "/api/v1/auth/register", `{"email":"other-reset@example.test","password":"another correct horse battery"}`, 201)["data"].(map[string]any)
	_ = f.token()
	me := c.call("GET", "/api/v1/auth/me?user_id="+otherAccount["id"].(string), "", 200)["data"].(map[string]any)
	if me["id"] != owner["id"] || me["email"] != "unknown-reset@example.test" || me["login_method"] != "password" {
		t.Fatalf("wrong account identity: %v", me)
	}
}

func TestPasswordResetOnlyChangesTokenOwnerAndPreservesOtherAccountSessions(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/register", `{"email":"unknown-reset@example.test","password":"correct horse battery staple"}`, 201)
	_ = f.token()
	other := newIdentityClient(t, f.server.URL)
	otherAccount := other.call("POST", "/api/v1/auth/register", `{"email":"other-reset@example.test","password":"another correct horse battery"}`, 201)["data"].(map[string]any)
	_ = f.token()
	c.call("POST", "/api/v1/auth/forgot-password", `{"email":"unknown-reset@example.test"}`, 200)
	token := f.resetToken()
	// A caller cannot redirect the token's owner via input fields.
	other.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"a completely new password","user_id":"`+otherAccount["id"].(string)+`"}`, 400)
	other.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"a completely new password"}`, 200)
	other.call("GET", "/api/v1/auth/me", "", 200)
	c.call("GET", "/api/v1/auth/me", "", 401)
	c.call("POST", "/api/v1/auth/login", `{"email":"unknown-reset@example.test","password":"a completely new password"}`, 200)
	other.call("POST", "/api/v1/auth/login", `{"email":"other-reset@example.test","password":"another correct horse battery"}`, 200)
}

func TestPasswordResetOperationsRequireSameOrigin(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	for _, operation := range []string{"forgot-password", "reset-password"} {
		req, _ := http.NewRequest("POST", f.server.URL+"/api/v1/auth/"+operation, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		res, err := c.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 403 {
			t.Fatalf("reset operation accepted missing origin: %d", res.StatusCode)
		}
	}
}

func TestPasswordResetRequestsAreRateLimitedAndDeliveryFailureCanBeRetried(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/register", `{"email":"delivery@example.test","password":"correct horse battery staple"}`, 201)
	_ = f.token()
	f.deliveryFailure.Store(true)
	failed := c.call("POST", "/api/v1/auth/forgot-password", `{"email":"delivery@example.test"}`, 503)["error"].(map[string]any)
	if failed["code"] != "email_send_failed" {
		t.Fatalf("delivery failure hidden: %v", failed)
	}
	c.call("POST", "/api/v1/auth/login", `{"email":"delivery@example.test","password":"correct horse battery staple"}`, 200)
	limited := c.call("POST", "/api/v1/auth/forgot-password", `{"email":"delivery@example.test"}`, 429)["error"].(map[string]any)
	if limited["code"] != "reset_rate_limited" {
		t.Fatalf("wrong rate limit: %v", limited)
	}
	f.restart()
	c.base = f.server.URL
	c.call("POST", "/api/v1/auth/forgot-password", `{"email":"delivery@example.test"}`, 429)
	f.clock.Add(int64(time.Minute))
	f.deliveryFailure.Store(false)
	c.call("POST", "/api/v1/auth/forgot-password", `{"email":"delivery@example.test"}`, 200)
	token := f.resetToken()
	c.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"a completely new password"}`, 200)
}

func TestPasswordResetCannotBypassAccountFreeze(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/register", `{"email":"frozen-reset@example.test","password":"correct horse battery staple"}`, 201)
	_ = f.token()
	c.call("POST", "/api/v1/auth/forgot-password", `{"email":"frozen-reset@example.test"}`, 200)
	token := f.resetToken()
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='frozen-reset@example.test'`)
	for _, operation := range []struct{ path, body string }{
		{"/api/v1/auth/me", ""},
		{"/api/v1/auth/forgot-password", `{"email":"frozen-reset@example.test"}`},
		{"/api/v1/auth/reset-password", `{"token":"` + token + `","password":"a completely new password"}`},
	} {
		method := "POST"
		if operation.body == "" {
			method = "GET"
		}
		result := c.call(method, operation.path, operation.body, 403)["error"].(map[string]any)
		if result["code"] != "account_frozen" {
			t.Fatalf("freeze bypass: %v", result)
		}
	}
	f.h.sql(`UPDATE users SET access_frozen=false WHERE email='frozen-reset@example.test'`)
	c.call("GET", "/api/v1/auth/me", "", 200)
	c.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"a completely new password"}`, 200)
}

func TestPasswordResetDoesNotLetConcurrentOldPasswordLoginRestoreAccess(t *testing.T) {
	f := newIdentityFixture(t)
	owner := newIdentityClient(t, f.server.URL)
	owner.call("POST", "/api/v1/auth/register", `{"email":"login-race@example.test","password":"correct horse battery staple"}`, 201)
	_ = f.token()
	owner.call("POST", "/api/v1/auth/forgot-password", `{"email":"login-race@example.test"}`, 200)
	token := f.resetToken()
	// Delay session insertion before its FK check to expose a login that has
	// checked the old password but not yet persisted its session. SQL arranges
	// scheduling only; all outcome assertions remain at HTTP.
	f.h.sql(`CREATE FUNCTION delay_session_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_sleep(1); RETURN NEW; END $$; CREATE TRIGGER delay_session_fixture BEFORE INSERT ON user_sessions FOR EACH ROW EXECUTE FUNCTION delay_session_fixture()`)
	var wg sync.WaitGroup
	clients := make([]*identityClient, 6)
	for i := range clients {
		clients[i] = newIdentityClient(t, f.server.URL)
		client := clients[i]
		wg.Go(func() {
			req, _ := http.NewRequest("POST", client.base+"/api/v1/auth/login", strings.NewReader(`{"email":"login-race@example.test","password":"correct horse battery staple"}`))
			req.Header.Set("Origin", "http://atlas.example.test")
			req.Header.Set("Content-Type", "application/json")
			res, err := client.http.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			defer res.Body.Close()
			if res.StatusCode != 200 && res.StatusCode != 401 {
				t.Errorf("unexpected concurrent login status: %d", res.StatusCode)
			}
		})
	}
	owner.call("POST", "/api/v1/auth/reset-password", `{"token":"`+token+`","password":"a completely new password"}`, 200)
	wg.Wait()
	for _, client := range clients {
		client.call("GET", "/api/v1/auth/me", "", 401)
	}
}

func (f *identityFixture) resetToken() string {
	f.t.Helper()
	select {
	case mail := <-f.mail:
		if mail["subject"] != "Reset password Atlas Notipay" || !strings.Contains(mail["text"].(string), "1 jam") {
			f.t.Fatalf("reset email lacks purpose or expiry: %v", mail)
		}
		for _, line := range strings.Split(mail["text"].(string), "\n") {
			if strings.HasPrefix(line, "http://atlas.example.test/reset-password?token=") {
				link, err := url.Parse(line)
				if err == nil && link.Query().Get("token") != "" {
					return link.Query().Get("token")
				}
			}
		}
		f.t.Fatal("no reset link in email")
	case <-time.After(time.Second):
		f.t.Fatal("no reset email")
	}
	return ""
}
