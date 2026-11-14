package tests

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/httpapi"
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5/pgxpool"
)

const adminTestKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
const adminTestToken = "fixture-admin-environment-token"

func TestAdminRequiresBothFactorsAndIssuesSeparateOneHourSession(t *testing.T) {
	f := newAdminFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
	c.call("POST", "/api/v1/admin/auth/login", `{"token":"`+adminTestToken+`","code":"123456"}`, 401)
	secret := f.configure("admin-totp-init")
	c.call("POST", "/api/v1/admin/auth/login", `{"token":"wrong","code":"`+f.code(secret)+`"}`, 401)
	c.call("POST", "/api/v1/admin/auth/login", `{"token":"`+adminTestToken+`","code":"invalid"}`, 401)
	f.login(c, secret)
	u, _ := url.Parse(c.base)
	cookies := c.http.Jar.Cookies(u)
	if len(cookies) != 1 || cookies[0].Name != "atlas_admin_session" || len(cookies[0].Value) < 32 {
		t.Fatalf("want opaque Admin-only cookie, got %v", cookies)
	}
	data := c.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)
	expiry, _ := time.Parse(time.RFC3339, data["expires_at"].(string))
	if data["authenticated"] != true || data["totp_initialized"] != true || !expiry.Equal(time.Date(2030, 1, 1, 1, 0, 0, 0, time.UTC)) {
		t.Fatalf("missing authentication state: %v", data)
	}
	encoded, _ := json.Marshal(data)
	for _, forbidden := range []string{secret, adminTestToken, cookies[0].Value, "otpauth://", "encrypted"} {
		if strings.Contains(string(encoded), forbidden) {
			t.Fatalf("dashboard leaked credential: %s", encoded)
		}
	}
	audit := data["audit"].([]any)
	if len(audit) != 1 {
		t.Fatalf("missing initialization audit: %v", audit)
	}
	event := audit[0].(map[string]any)
	at, _ := time.Parse(time.RFC3339, event["occurred_at"].(string))
	if event["actor"] != "server_operator" || event["action"] != "admin_totp_initialized" || event["target"] != "admin" || event["result"] != "success" || event["reason"] == "" || !at.Equal(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("incomplete audit: %v", event)
	}
}

func TestAdminResetRevokesAllSessionsAcrossServersAndRestart(t *testing.T) {
	f := newAdminFixture(t)
	secret := f.configure("admin-totp-init")
	one := newIdentityClient(t, f.server.URL)
	f.login(one, secret)
	otherServer := f.start(adminTestToken, adminTestKey, "http://atlas.example.test")
	two := newIdentityClient(t, otherServer.URL)
	f.clock.Add(30)
	f.login(two, secret)
	fresh := f.configure("admin-totp-reset")
	if fresh == secret {
		t.Fatal("reset reused old TOTP configuration")
	}
	for _, c := range []*identityClient{one, two} {
		c.call("GET", "/api/v1/admin/dashboard", "", 401)
	}
	newServer := f.start(adminTestToken, adminTestKey, "http://atlas.example.test")
	one.base = newServer.URL
	one.call("GET", "/api/v1/admin/dashboard", "", 401)
	one.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, f.code(secret)), 401)
	f.login(one, fresh)
	data := one.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)
	audit := data["audit"].([]any)
	if data["generation"] != float64(2) || len(audit) != 2 || audit[0].(map[string]any)["action"] != "admin_totp_reset" {
		t.Fatalf("reset lacks generation/audit: %v", data)
	}
	one.base = f.start(adminTestToken, adminTestKey, "http://atlas.example.test").URL
	one.call("GET", "/api/v1/admin/dashboard", "", 200)
}

func TestAdminSessionExpiresAtOneHourAndLogoutRevokesServerSide(t *testing.T) {
	f := newAdminFixture(t)
	secret := f.configure("admin-totp-init")
	c := newIdentityClient(t, f.server.URL)
	f.login(c, secret)
	f.clock.Add(3599)
	c.call("GET", "/api/v1/admin/dashboard", "", 200)
	f.clock.Add(1)
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
	f.login(c, secret)
	u, _ := url.Parse(c.base)
	stolen := c.http.Jar.Cookies(u)
	c.call("POST", "/api/v1/admin/auth/logout", `{}`, 200)
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
	c.http.Jar.SetCookies(u, stolen)
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
	// Logout remains idempotent without a valid session.
	c.call("POST", "/api/v1/admin/auth/logout", `{}`, 200)
}

func TestAdminBinaryCLIInitializesAndResetsWithoutLoggingSecrets(t *testing.T) {
	h := newHarness(t)
	api := h.start("api", "APP_ORIGIN=http://atlas.example.test", "ADMIN_TOKEN="+adminTestToken, "SECRETS_ENCRYPTION_KEY="+adminTestKey)
	link, _ := url.Parse(h.adminCLI("admin-totp-init", adminTestKey, true))
	secret := link.Query().Get("secret")
	if secret == "" {
		t.Fatal("missing enrollment secret")
	}
	h.adminCLI("admin-totp-init", adminTestKey, false)
	c := newIdentityClient(t, api)
	c.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, authenticatorCode(t, secret, time.Now())), 200)
	second := &harness{t: t, databaseURL: h.databaseURL, binary: h.binary, processes: map[string]*exec.Cmd{}}
	t.Cleanup(func() { second.stop("api") })
	other := newIdentityClient(t, second.start("api", "APP_ORIGIN=http://atlas.example.test", "ADMIN_TOKEN="+adminTestToken, "SECRETS_ENCRYPTION_KEY="+adminTestKey))
	other.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, authenticatorCode(t, secret, time.Now().Add(30*time.Second))), 200)
	link, _ = url.Parse(h.adminCLI("admin-totp-reset", adminTestKey, true))
	if link.Query().Get("secret") == secret {
		t.Fatal("CLI reset reused configuration")
	}
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
	other.call("GET", "/api/v1/admin/dashboard", "", 401)
	secret = link.Query().Get("secret")
	h.stop("api")
	c.base = h.start("api", "APP_ORIGIN=http://atlas.example.test", "ADMIN_TOKEN="+adminTestToken, "SECRETS_ENCRYPTION_KEY="+adminTestKey)
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
	c.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, authenticatorCode(t, secret, time.Now())), 200)
	c.call("GET", "/api/v1/admin/dashboard", "", 200)
	h.stop("api")
	c.base = h.start("api", "APP_ORIGIN=http://atlas.example.test", "ADMIN_TOKEN="+adminTestToken, "SECRETS_ENCRYPTION_KEY="+adminTestKey)
	c.call("GET", "/api/v1/admin/dashboard", "", 200)
	// Reloading the environment changes the login token without adding an
	// account or an alternative login path, and invalidates its old sessions.
	h.stop("api")
	c.base = h.start("api", "APP_ORIGIN=http://atlas.example.test", "ADMIN_TOKEN=rotated-fixture-token", "SECRETS_ENCRYPTION_KEY="+adminTestKey)
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
	code := authenticatorCode(t, secret, time.Now().Add(30*time.Second))
	c.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, code), 401)
	c.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":"rotated-fixture-token","code":%q}`, code), 200)
}

func TestAdminTOTPAcceptsPublishedRFC6238VectorsAndRejectsReuse(t *testing.T) {
	f := newAdminFixture(t)
	f.configure("admin-totp-init")
	// Enrollment fixture uses RFC 6238 Appendix B's SHA1 secret, not a
	// production-generated expectation. Codes below are its last six digits.
	secret := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	f.arrangeSecret(secret)
	c := newIdentityClient(t, f.server.URL)
	for _, vector := range []struct {
		unix int64
		code string
	}{
		{59, "287082"}, {1111111109, "081804"}, {1111111111, "050471"},
		{1234567890, "005924"}, {2000000000, "279037"}, {20000000000, "353130"},
	} {
		f.clock.Store(vector.unix)
		if got := f.code(secret); got != vector.code {
			t.Fatalf("authenticator fixture disagrees with RFC: %s", got)
		}
		body := fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, vector.code)
		c.call("POST", "/api/v1/admin/auth/login", body, 200)
		c.call("POST", "/api/v1/admin/auth/login", body, 401)
	}
}

func (f *adminFixture) arrangeSecret(secret string) {
	f.t.Helper()
	key, _ := hex.DecodeString(adminTestKey)
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCMWithRandomNonce(block)
	encrypted := append([]byte{1}, aead.Seal(nil, nil, []byte(secret), []byte("admin_totp/v1"))...)
	f.h.sql(fmt.Sprintf(`UPDATE admin_auth SET totp_encrypted=decode('%x','hex'),last_counter=-1,failed_attempts=0,blocked_until=NULL WHERE singleton`, encrypted))
}

func TestAdminLoginThrottlePersistsAcrossServersAndRecoversWithTime(t *testing.T) {
	f := newAdminFixture(t)
	secret := f.configure("admin-totp-init")
	c := newIdentityClient(t, f.server.URL)
	// A caller without the first factor cannot exhaust the sole Admin's TOTP
	// budget. Wrong-token abuse needs independent edge/per-source controls.
	for range 6 {
		c.call("POST", "/api/v1/admin/auth/login", `{"token":"wrong","code":"invalid"}`, 401)
	}
	for range 5 {
		c.call("POST", "/api/v1/admin/auth/login", `{"token":"`+adminTestToken+`","code":"invalid"}`, 401)
	}
	valid := fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, f.code(secret))
	limited := c.call("POST", "/api/v1/admin/auth/login", valid, 429)["error"].(map[string]any)
	if limited["code"] != "admin_rate_limited" {
		t.Fatalf("incorrect throttle outcome: %v", limited)
	}
	c.base = f.start(adminTestToken, adminTestKey, "http://atlas.example.test").URL
	c.call("POST", "/api/v1/admin/auth/login", valid, 429)
	f.clock.Add(60)
	f.login(c, secret)
	c.call("GET", "/api/v1/admin/dashboard", "", 200)
}

func TestAdminResetRollsBackConfigurationRevocationAndAuditTogether(t *testing.T) {
	f := newAdminFixture(t)
	secret := f.configure("admin-totp-init")
	c := newIdentityClient(t, f.server.URL)
	f.login(c, secret)
	f.h.sql(`CREATE FUNCTION reject_admin_audit_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture failure'; END $$; CREATE TRIGGER reject_admin_audit_fixture BEFORE INSERT ON admin_audit FOR EACH ROW EXECUTE FUNCTION reject_admin_audit_fixture()`)
	f.h.adminCLI("admin-totp-reset", adminTestKey, false)
	data := c.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)
	if data["generation"] != float64(1) || len(data["audit"].([]any)) != 1 {
		t.Fatalf("partial reset committed: %v", data)
	}
	f.clock.Add(30)
	f.login(c, secret)
	f.h.sql(`DROP TRIGGER reject_admin_audit_fixture ON admin_audit; DROP FUNCTION reject_admin_audit_fixture()`)
	f.configure("admin-totp-reset")
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
}

func TestAdminOriginCookiePolicyAndCredentialIsolation(t *testing.T) {
	f := newAdminFixture(t)
	secret := f.configure("admin-totp-init")
	s, err := admin.New(f.pool, admin.Config{Token: adminTestToken, EncryptionKey: adminTestKey, Origin: "https://atlas.example.test", Now: f.now})
	if err != nil {
		t.Fatal(err)
	}
	handler := httpapi.Handler(f.pool, "api", "", nil, nil, s)
	for _, path := range []string{"/api/v1/admin/auth/login", "/api/v1/admin/auth/logout"} {
		for _, origin := range []string{"", "null", "https://evil.example", "http://atlas.example.test"} {
			r := httptest.NewRequest("POST", path, strings.NewReader(`{}`))
			r.Header.Set("Origin", origin)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != 403 {
				t.Fatalf("untrusted origin accepted: %q %d", origin, w.Code)
			}
		}
		r := httptest.NewRequest("POST", path, strings.NewReader(`{}`))
		r.Header.Set("Origin", "https://atlas.example.test")
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal("cross-site fetch accepted")
		}
	}
	r := httptest.NewRequest("POST", "/api/v1/admin/auth/login", strings.NewReader(fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, f.code(secret))))
	r.Header.Set("Origin", "https://atlas.example.test")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("same origin login rejected: %s", w.Body)
	}
	cookie := w.Result().Cookies()[0]
	if cookie.Name != "atlas_admin_session" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Domain != "" || cookie.MaxAge != 3600 {
		t.Fatalf("unsafe Admin cookie: %v", cookie)
	}
	owner := newIdentityClient(t, f.server.URL)
	owner.call("POST", "/api/v1/auth/register", `{"email":"admin-isolation@example.test","password":"correct horse battery staple"}`, 503)
	owner.call("GET", "/api/v1/auth/me", "", 200)
	u, _ := url.Parse(owner.base)
	userCookie := owner.http.Jar.Cookies(u)[0]
	owner.call("GET", "/api/v1/admin/dashboard", "", 401)
	owner.http.Jar.SetCookies(u, []*http.Cookie{{Name: "atlas_admin_session", Value: userCookie.Value, Path: "/"}})
	owner.call("GET", "/api/v1/admin/dashboard", "", 401)
	visitor := newIdentityClient(t, f.server.URL)
	visitor.http.Jar.SetCookies(u, []*http.Cookie{{Name: "atlas_session", Value: cookie.Value, Path: "/"}})
	visitor.call("GET", "/api/v1/auth/me", "", 401)
	visitor.call("GET", "/api/v1/admin/dashboard?token="+adminTestToken, "", 401)
	for _, path := range []string{"/api/v1/admin/auth/login", "/api/v1/admin/auth/logout"} {
		visitor.call("GET", path, "", 405)
	}
}

func TestAdminFailsClosedForMissingOrWrongKeysAndAcceptsOnlyBoundedTOTPSkew(t *testing.T) {
	f := newAdminFixture(t)
	f.h.adminCLI("admin-totp-reset", adminTestKey, false)
	for _, key := range []string{"", "invalid"} {
		f.h.adminCLI("admin-totp-init", key, false)
	}
	secret := f.configure("admin-totp-init")
	for _, config := range []struct {
		token, key string
		status     int
	}{{"", adminTestKey, 401}, {adminTestToken, "", 401}, {adminTestToken, strings.Repeat("a", 64), 503}} {
		c := newIdentityClient(t, f.start(config.token, config.key, "http://atlas.example.test").URL)
		body := c.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, f.code(secret)), config.status)
		encoded, _ := json.Marshal(body)
		if strings.Contains(string(encoded), secret) || strings.Contains(string(encoded), config.key) && config.key != "" {
			t.Fatal("configuration error exposed a credential")
		}
	}
	c := newIdentityClient(t, f.server.URL)
	for _, offset := range []int{-60, 60} {
		c.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, authenticatorCode(t, secret, f.now().Add(time.Duration(offset)*time.Second))), 401)
	}
	for _, offset := range []int{-30, 30} {
		c.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, authenticatorCode(t, secret, f.now().Add(time.Duration(offset)*time.Second))), 200)
	}
}

func TestAdminResetCannotBeUndoneByConcurrentOldFactorLogin(t *testing.T) {
	f := newAdminFixture(t)
	secret := f.configure("admin-totp-init")
	// Only scheduling is arranged through SQL. The final authority is HTTP,
	// including a second independent API instance with its own session checks.
	f.h.sql(`CREATE FUNCTION delay_admin_session_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_sleep(0.5); RETURN NEW; END $$; CREATE TRIGGER delay_admin_session_fixture BEFORE INSERT ON admin_sessions FOR EACH ROW EXECUTE FUNCTION delay_admin_session_fixture()`)
	clients := []*identityClient{newIdentityClient(t, f.server.URL), newIdentityClient(t, f.start(adminTestToken, adminTestKey, "http://atlas.example.test").URL)}
	var wg sync.WaitGroup
	for _, c := range clients {
		wg.Go(func() {
			r, _ := http.NewRequest("POST", c.base+"/api/v1/admin/auth/login", strings.NewReader(fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, f.code(secret))))
			r.Header.Set("Origin", "http://atlas.example.test")
			r.Header.Set("Content-Type", "application/json")
			res, err := c.http.Do(r)
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
			if res.StatusCode != 200 && res.StatusCode != 401 {
				t.Errorf("unexpected concurrent login outcome: %d", res.StatusCode)
			}
		})
	}
	fresh := f.configure("admin-totp-reset")
	wg.Wait()
	for _, c := range clients {
		c.call("GET", "/api/v1/admin/dashboard", "", 401)
	}
	f.login(clients[0], fresh)
}

type adminFixture struct {
	t      *testing.T
	h      *harness
	clock  atomic.Int64
	pool   *pgxpool.Pool
	server *httptest.Server
}

func (h *harness) adminCLI(command, key string, success bool) string {
	h.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, h.binary, command)
	cmd.Env = append(os.Environ(), "DATABASE_URL="+h.databaseURL, "SECRETS_ENCRYPTION_KEY="+key)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if (err == nil) != success {
		h.t.Fatalf("CLI %s success=%t: %v %s", command, success, err, stderr.String())
	}
	if strings.Contains(stderr.String(), "otpauth") || len(key) >= 32 && strings.Contains(stderr.String(), key) {
		h.t.Fatal("CLI logged credentials")
	}
	if !success && stdout.Len() != 0 {
		h.t.Fatal("failed command emitted enrollment material")
	}
	return strings.TrimSpace(stdout.String())
}

func newAdminFixture(t *testing.T) *adminFixture {
	f := &adminFixture{t: t, h: newHarness(t)}
	f.clock.Store(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC).Unix())
	var err error
	f.pool, err = pgxpool.New(context.Background(), f.h.databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.pool.Close)
	if err := operations.Migrate(context.Background(), f.pool); err != nil {
		t.Fatal(err)
	}
	f.server = f.start(adminTestToken, adminTestKey, "http://atlas.example.test")
	return f
}

func (f *adminFixture) now() time.Time { return time.Unix(f.clock.Load(), 0).UTC() }

func (f *adminFixture) start(token, key, origin string) *httptest.Server {
	f.t.Helper()
	s, err := admin.New(f.pool, admin.Config{Token: token, EncryptionKey: key, Origin: origin, Now: f.now})
	if err != nil {
		f.t.Fatal(err)
	}
	accounts, err := identity.New(f.pool, identity.Config{Origin: origin, Now: f.now})
	if err != nil {
		f.t.Fatal(err)
	}
	merchants, err := merchant.New(f.pool, key)
	if err != nil {
		f.t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.Handler(f.pool, "api", "", accounts, merchants, s))
	f.t.Cleanup(server.Close)
	return server
}

func (f *adminFixture) configure(command string) string {
	f.t.Helper()
	var out bytes.Buffer
	if err := admin.RunCLI(context.Background(), f.pool, adminTestKey, command, &out, f.now); err != nil {
		f.t.Fatal(err)
	}
	link, err := url.Parse(strings.TrimSpace(out.String()))
	if err != nil || link.Scheme != "otpauth" || link.Query().Get("secret") == "" || link.Query().Get("issuer") != "Atlas Notipay" {
		f.t.Fatal("CLI must output an authenticator enrollment URI")
	}
	return link.Query().Get("secret")
}

func (f *adminFixture) code(secret string) string { return authenticatorCode(f.t, secret, f.now()) }

func (f *adminFixture) login(c *identityClient, secret string) {
	f.t.Helper()
	c.call("POST", "/api/v1/admin/auth/login", fmt.Sprintf(`{"token":%q,"code":%q}`, adminTestToken, f.code(secret)), 200)
}

// Independent authenticator fixture: RFC 4226 dynamic truncation, verified
// against RFC 6238's published SHA1 vectors in the HTTP tests below.
func authenticatorCode(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha1.New, key)
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(at.Unix()/30))
	_, _ = mac.Write(counter[:])
	digest := mac.Sum(nil)
	offset := digest[len(digest)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(digest[offset:offset+4])&0x7fffffff)%1000000)
}
