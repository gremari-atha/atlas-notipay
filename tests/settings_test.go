package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestAdminSettingsRejectUnrepresentableValuesWithFieldErrors(t *testing.T) {
	f := newAdminFixture(t)
	c := newIdentityClient(t, f.server.URL)
	f.login(c, f.configure("admin-totp-init"))
	for _, tc := range []struct{ field, value string }{
		{"rate_percent", `"-0.1"`}, {"rate_percent", `"1000"`},
		{"rate_percent", `"0.1234567"`}, {"rate_percent", `"0.0000001"`},
		{"rate_percent", `"NaN"`}, {"rate_percent", `"Infinity"`},
		{"rate_percent", `"1e-3"`}, {"rate_percent", `"0,5"`},
		{"rate_percent", `""`}, {"rate_percent", `null`}, {"rate_percent", `0.5`},
		{"payment_expiry_seconds", `-1`}, {"payment_expiry_seconds", `0`},
		{"payment_expiry_seconds", `1.5`}, {"payment_expiry_seconds", `2147483648`},
		{"payment_expiry_seconds", `9223372036854775808`},
		{"payment_expiry_seconds", `"900"`}, {"payment_expiry_seconds", `null`},
		{"version", `0`}, {"reason", `"   "`}, {"reason", `"` + strings.Repeat("x", 501) + `"`},
	} {
		t.Run(tc.field+"/"+tc.value, func(t *testing.T) {
			input := map[string]any{"rate_percent": "0.5", "payment_expiry_seconds": 900, "version": 1, "reason": "Perubahan"}
			input[tc.field] = json.RawMessage(tc.value)
			e := c.call("PUT", "/api/v1/admin/settings", jsonInput(input), 400)["error"].(map[string]any)
			fields, ok := e["fields"].(map[string]any)
			if e["code"] != "validation_error" || !ok || fields[tc.field] == nil {
				t.Fatalf("missing field error: %v", e)
			}
		})
	}
	if got := c.call("GET", "/api/v1/admin/settings", "", 200)["data"].(map[string]any); got["version"] != float64(1) || got["rate_percent"] != "0.500000" || got["payment_expiry_seconds"] != float64(900) {
		t.Fatalf("invalid input changed configuration: %v", got)
	}
	if got := c.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any); len(got) != 1 {
		t.Fatalf("invalid input left a success audit: %v", got)
	}
	// Extra zeroes are exact, not extra precision. The maximum supported rate
	// and duration remain safe at the maximum payment amount.
	c.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"999.9999990","payment_expiry_seconds":2147483647,"version":1,"reason":"Batas representasi"}`, 200)
}

func TestAdminSettingsPersistVersionActorAndAudit(t *testing.T) {
	f := newAdminFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("GET", "/api/v1/admin/settings", "", 401)
	c.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0.75","payment_expiry_seconds":1200,"version":1,"reason":"Tarif baru"}`, 401)
	f.login(c, f.configure("admin-totp-init"))
	initial := c.call("GET", "/api/v1/admin/settings", "", 200)["data"].(map[string]any)
	if initial["rate_percent"] != "0.500000" || initial["payment_expiry_seconds"] != float64(900) || initial["version"] != float64(1) {
		t.Fatalf("wrong defaults: %v", initial)
	}
	updated := c.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0.75","payment_expiry_seconds":1200,"version":1,"reason":"Tarif baru"}`, 200)["data"].(map[string]any)
	if updated["rate_percent"] != "0.750000" || updated["payment_expiry_seconds"] != float64(1200) || updated["version"] != float64(2) || updated["updated_by"] != "admin" || updated["updated_at"] != "2030-01-01T00:00:00Z" {
		t.Fatalf("missing precise versioned settings: %v", updated)
	}
	c.base = f.start(adminTestToken, adminTestKey, "http://atlas.example.test").URL
	for _, path := range []string{"/api/v1/admin/settings", "/api/v1/public/settings"} {
		got := c.call("GET", path, "", 200)["data"].(map[string]any)
		if got["rate_percent"] != updated["rate_percent"] || got["payment_expiry_seconds"] != updated["payment_expiry_seconds"] || got["version"] != updated["version"] {
			t.Fatalf("%s did not persist the same configuration: %v", path, got)
		}
	}
	audit := c.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any)
	event := audit[0].(map[string]any)
	at, _ := time.Parse(time.RFC3339, event["occurred_at"].(string))
	if len(audit) != 2 || event["actor"] != "admin" || event["action"] != "global_settings_updated" || event["target"] != "global_settings/2" || event["reason"] != "Tarif baru" || event["result"] != "success" || !at.Equal(f.now()) {
		t.Fatalf("incomplete settings audit: %v", audit)
	}
	// An outdated form cannot overwrite a newer version, including after a lost response.
	c.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0.9","payment_expiry_seconds":60,"version":1,"reason":"Form lama"}`, 409)
	if got := c.call("GET", "/api/v1/admin/settings", "", 200)["data"].(map[string]any); fmt.Sprint(got) != fmt.Sprint(updated) {
		t.Fatalf("stale form modified settings: %v", got)
	}
}

func TestSettingsNewPaymentsUseExactTariffAndOldSnapshotsSurviveRestartAndRetry(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "settings-payment@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"] = 7, 99
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	a := atlasAdmin(t, f)
	input := map[string]any{"merchant_code": "toko-01_A", "amount": 25100}
	old := paymentCall(t, c, "old-settings", input, 201)["data"].(map[string]any)
	assertSettingsSnapshot(t, old, "0.500000", 126, 1, 900)
	a.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0.123456","payment_expiry_seconds":60,"version":1,"reason":"Tarif tepat"}`, 200)
	precise := paymentCall(t, c, "precise", map[string]any{"merchant_code": "toko-01_A", "amount": 10000}, 201)["data"].(map[string]any)
	assertSettingsSnapshot(t, precise, "0.123456", 12, 2, 60)
	a.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0","payment_expiry_seconds":1,"version":2,"reason":"Tanpa biaya"}`, 200)
	zero := paymentCall(t, c, "zero", input, 201)["data"].(map[string]any)
	assertSettingsSnapshot(t, zero, "0.000000", 0, 3, 1)
	a.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0.5","payment_expiry_seconds":1200,"version":3,"reason":"Pembulatan half-up"}`, 200)
	for _, tc := range []struct{ amount, fee int }{{99, 0}, {100, 1}, {101, 1}, {25001, 125}, {25099, 125}, {25100, 126}} {
		p := paymentCall(t, c, fmt.Sprintf("half-up-%d", tc.amount), map[string]any{"merchant_code": "toko-01_A", "amount": tc.amount}, 201)["data"].(map[string]any)
		assertSettingsSnapshot(t, p, "0.500000", tc.fee, 4, 1200)
	}
	f.restart()
	c.base = f.server.URL
	for _, got := range []map[string]any{
		c.call("GET", "/api/v1/dashboard/transactions/"+old["id"].(string), "", 200)["data"].(map[string]any),
		paymentCall(t, c, "old-settings", input, 200)["data"].(map[string]any),
	} {
		for _, field := range []string{"id", "rate_percent", "fee", "settings_version", "payment_expiry_seconds", "qris_payload", "total", "created_at", "expires_at", "checking_ends_at"} {
			if got[field] != old[field] {
				t.Fatalf("old snapshot %s changed: %v != %v", field, got[field], old[field])
			}
		}
	}
}

func assertSettingsSnapshot(t *testing.T, p map[string]any, rate string, fee, version, expiry int) {
	t.Helper()
	created, _ := time.Parse(time.RFC3339Nano, p["created_at"].(string))
	expires, _ := time.Parse(time.RFC3339Nano, p["expires_at"].(string))
	ends, _ := time.Parse(time.RFC3339Nano, p["checking_ends_at"].(string))
	if p["rate_percent"] != rate || p["fee"] != float64(fee) || p["settings_version"] != float64(version) || p["payment_expiry_seconds"] != float64(expiry) || expires.Sub(created) != time.Duration(expiry)*time.Second || ends.Sub(expires) != 2*time.Minute {
		t.Fatalf("inconsistent settings snapshot: %v", p)
	}
}

func TestSettingsConcurrentCreationCapturesOneCommittedVersion(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "settings-race@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	// Pause a creation after its configuration read but before commit. Locks are
	// only scheduling fixtures; the assertions all use the real HTTP interfaces.
	conn, err := pgx.Connect(context.Background(), f.h.databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	if _, err = conn.Exec(context.Background(), `SELECT pg_advisory_lock(242400)`); err != nil {
		t.Fatal(err)
	}
	f.h.sql(`CREATE FUNCTION settings_creation_pause() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock(242400); RETURN NEW; END $$;
		CREATE TRIGGER settings_creation_pause BEFORE INSERT ON payments FOR EACH ROW EXECUTE FUNCTION settings_creation_pause()`)
	result := make(chan map[string]any, 1)
	go func() {
		result <- paymentCall(t, c, "in-flight-settings", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var waiting bool
		if err = f.pool.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND wait_event='advisory' AND datname=current_database())`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("creation did not reach injected boundary")
		}
		time.Sleep(10 * time.Millisecond)
	}
	a.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0.75","payment_expiry_seconds":60,"version":1,"reason":"Concurrent update"}`, 200)
	if _, err = conn.Exec(context.Background(), `SELECT pg_advisory_unlock(242400)`); err != nil {
		t.Fatal(err)
	}
	select {
	case old := <-result:
		assertSettingsSnapshot(t, old, "0.500000", 126, 1, 900)
	case <-time.After(10 * time.Second):
		t.Fatal("in-flight creation did not finish")
	}
	newPayment := paymentCall(t, c, "after-settings", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	assertSettingsSnapshot(t, newPayment, "0.750000", 188, 2, 60)
	// Purchases share the version/expiry but are always exempt from service fees.
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	p := purchaseCall(t, c, "purchase-settings", 10000, 201)["data"].(map[string]any)
	assertSettingsSnapshot(t, p, "0.000000", 0, 2, 60)
}

func TestAdminSettingsConcurrentFormsAndFailedAuditNeverPartiallyCommit(t *testing.T) {
	f := newAdminFixture(t)
	c := newIdentityClient(t, f.server.URL)
	f.login(c, f.configure("admin-totp-init"))
	for _, table := range []string{"global_settings_versions", "admin_audit"} {
		f.h.sql(fmt.Sprintf(`CREATE FUNCTION reject_settings() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'settings fixture failure'; END $$;
			CREATE TRIGGER reject_settings BEFORE INSERT ON %s FOR EACH ROW EXECUTE FUNCTION reject_settings()`, table))
		c.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0.75","payment_expiry_seconds":60,"version":1,"reason":"Failed write"}`, 503)
		if got := c.call("GET", "/api/v1/admin/settings", "", 200)["data"].(map[string]any); got["version"] != float64(1) || got["rate_percent"] != "0.500000" || got["payment_expiry_seconds"] != float64(900) {
			t.Fatalf("failed %s partially committed configuration: %v", table, got)
		}
		if audit := c.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any); len(audit) != 1 {
			t.Fatalf("failed update appended a success audit: %v", audit)
		}
		f.h.sql(fmt.Sprintf(`DROP TRIGGER reject_settings ON %s; DROP FUNCTION reject_settings()`, table))
	}
	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for _, rate := range []string{"0.75", "0.9"} {
		wg.Go(func() {
			r, _ := http.NewRequest("PUT", c.base+"/api/v1/admin/settings", strings.NewReader(fmt.Sprintf(`{"rate_percent":%q,"payment_expiry_seconds":60,"version":1,"reason":"Concurrent form"}`, rate)))
			r.Header.Set("Origin", "http://atlas.example.test")
			r.Header.Set("Content-Type", "application/json")
			res, err := c.http.Do(r)
			if err != nil {
				t.Error(err)
				return
			}
			defer res.Body.Close()
			statuses <- res.StatusCode
		})
	}
	wg.Wait()
	close(statuses)
	counts := map[int]int{}
	for status := range statuses {
		counts[status]++
	}
	if counts[200] != 1 || counts[409] != 1 {
		t.Fatalf("concurrent forms overwrote each other: %v", counts)
	}
	if audit := c.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)["audit"].([]any); len(audit) != 2 {
		t.Fatalf("more than one change committed: %v", audit)
	}
}

func TestAdminSettingsRequireAdminSessionOriginAndCannotBeOverriddenByUsers(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "settings-auth@example.test")
	input := `{"rate_percent":"0","payment_expiry_seconds":1,"version":1,"reason":"Override"}`
	owner.call("GET", "/api/v1/admin/settings", "", 401)
	owner.call("PUT", "/api/v1/admin/settings", input, 401)
	owner.call("PUT", "/api/v1/public/settings", input, 405)
	a := atlasAdmin(t, f)
	for _, method := range []string{"POST", "PATCH", "DELETE"} {
		a.call(method, "/api/v1/admin/settings", input, 405)
	}
	for _, origin := range []string{"", "https://attacker.example.test"} {
		r, _ := http.NewRequest("PUT", a.base+"/api/v1/admin/settings", strings.NewReader(input))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		res, err := a.http.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 403 {
			t.Fatalf("unsafe origin accepted: %d", res.StatusCode)
		}
	}
	onboarding := merchantInput()
	onboarding["rate_percent"] = "0"
	owner.call("POST", "/api/v1/onboarding", jsonInput(onboarding), 400)
	delete(onboarding, "rate_percent")
	owner.call("POST", "/api/v1/onboarding", jsonInput(onboarding), 201)
	for _, field := range []string{"rate_percent", "payment_expiry_seconds", "settings_version"} {
		paymentCall(t, owner, "override-"+field, map[string]any{"merchant_code": "toko-01_A", "amount": 100, field: 0}, 400)
	}
	f.clock.Add(int64(time.Hour))
	a.call("GET", "/api/v1/admin/settings", "", 401)
	a.call("PUT", "/api/v1/admin/settings", input, 401)
}
