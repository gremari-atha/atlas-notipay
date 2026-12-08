package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"atlas-notipay/internal/httpapi"
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"net/http/httptest"
)

// Synthetic, non-payable QRIS. CRC literals were calculated independently with
// Python binascii.crc_hqx(payload through 6304, 0xffff), not the production parser.
// The issuer GUI exercises cross-issuer QRIS parsing, not a supported adapter.
const staticQRIS = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"

func merchantInput() map[string]any {
	return map[string]any{"name": "Toko Atlas", "code": "toko-01_A", "qris_payload": staticQRIS, "provider": "gopay", "connection_id": fixtureConnection, "whatsapp": "+6281234567890"}
}

func TestOnboardingRollsBackThenSerializesConcurrentSavesAndReservesCodes(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "atomic@example.test")
	// Fail after both records have been inserted, at the permanent marker write.
	f.h.sql(`CREATE FUNCTION reject_onboarding_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.onboarding_completed_at IS NOT NULL THEN RAISE EXCEPTION 'fixture commit failure'; END IF; RETURN NEW; END $$; CREATE TRIGGER reject_onboarding_fixture BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION reject_onboarding_fixture()`)
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 503)
	me := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if me["onboarding_complete"] != false {
		t.Fatalf("partial marker survived rollback: %v", me)
	}
	for _, path := range []string{"/api/v1/dashboard/merchants"} {
		if items := c.call("GET", path, "", 200)["data"].([]any); len(items) != 0 {
			t.Fatalf("partial configuration survived rollback: %v", items)
		}
	}
	f.h.sql(`DROP TRIGGER reject_onboarding_fixture ON users; DROP FUNCTION reject_onboarding_fixture()`)
	configuration := c.arrangeMerchant(jsonInput(merchantInput()))
	var wg sync.WaitGroup
	results := make(chan int, 8)
	failures := make(chan error, 8)
	for range 8 {
		wg.Go(func() {
			r, _ := http.NewRequest("POST", c.base+"/api/v1/onboarding", strings.NewReader(configuration))
			r.Header.Set("Origin", "http://atlas.example.test")
			r.Header.Set("Content-Type", "application/json")
			res, err := c.http.Do(r)
			if err != nil {
				failures <- err
				return
			}
			defer res.Body.Close()
			results <- res.StatusCode
		})
	}
	wg.Wait()
	close(results)
	close(failures)
	for err := range failures {
		t.Error(err)
	}
	created, conflicts := 0, 0
	for status := range results {
		switch status {
		case 201:
			created++
		case 409:
			conflicts++
		default:
			t.Errorf("unexpected concurrent save status %d", status)
		}
	}
	if created != 1 || conflicts != 7 {
		t.Fatalf("first Merchant not serialized: created=%d conflicts=%d", created, conflicts)
	}
	// Lost-response recovery is GET state, never replaying a second creation.
	f.restart()
	c.base = f.server.URL
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 409)
	for _, path := range []string{"/api/v1/dashboard/merchants", "/api/v1/provider-connections"} {
		if items := c.call("GET", path, "", 200)["data"].([]any); len(items) != 1 {
			t.Fatalf("retry duplicated configuration: %v", items)
		}
	}
	// Arrange a legacy/incomplete account with an archived, reserved code. The
	// normal API never clears the marker; this fixture exercises DB uniqueness.
	f.h.sql(`UPDATE users SET onboarding_completed_at=NULL WHERE email='atomic@example.test'; UPDATE merchants SET archived_at=now()`)
	failure := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 409)["error"].(map[string]any)
	if failure["code"] != "merchant_code_taken" || failure["fields"].(map[string]any)["code"] == nil {
		t.Fatalf("reserved code needs a form error: %v", failure)
	}
	if connections := c.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any); len(connections) != 1 {
		t.Fatalf("code collision left an orphan connection: %v", connections)
	}
}

type outboundFixture func(*http.Request) (*http.Response, error)

func (f outboundFixture) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOnboardingDoesNotMakeAnyOutboundHTTP(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "offline@example.test")
	// Keep the test caller's transport independent; trap every attempted outbound
	// request by the application (not just one assumed provider endpoint).
	transport := http.DefaultTransport
	clientTransport := transport.(*http.Transport).Clone()
	defer clientTransport.CloseIdleConnections()
	c.http.Transport = clientTransport
	var mu sync.Mutex
	calls := []string{}
	http.DefaultTransport = outboundFixture(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		calls = append(calls, r.URL.Host)
		mu.Unlock()
		return nil, fmt.Errorf("outbound HTTP forbidden during onboarding")
	})
	defer func() { http.DefaultTransport = transport }()
	input := merchantInput()
	input["webhook_url"] = "https://webhook.example.test/events"
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)
	c.call("GET", "/api/v1/dashboard", "", 200)
	c.call("GET", "/api/v1/dashboard/merchants", "", 200)
	c.call("GET", "/api/v1/provider-connections", "", 200)
	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 0 {
		t.Fatalf("saving/reading configuration attempted external HTTP: %v", calls)
	}
}

func TestOnboardingRejectsBrokenDynamicAndNonIndonesianQRIS(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "qris@example.test")
	for name, payload := range map[string]string{
		"empty":            "",
		"bad_crc":          staticQRIS[:len(staticQRIS)-4] + "0000",
		"truncated":        staticQRIS[:len(staticQRIS)-1],
		"bad_length":       strings.Replace(staticQRIS, "5910", "5999", 1),
		"dynamic":          "00020101021226330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163041AB9",
		"currency":         "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253038405802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163049D29",
		"country":          "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802US5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045CD3",
		"duplicate_amount": "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0154041000540420006304EBB2",
		"broken_nested":    "00020101021126290015ID.CO.SHOPEE.WWW0109short5204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-016304423F",
		"missing_name":     "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID6007JAKARTA61051234562130709OUTLET-0163040E60",
		"duplicate_nested": "00020101021126460016ID.CO.SHOPEE.WWW01091234567890109duplicate5204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-016304882D",
		"language_missing": "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0164050101X63047AA1",
		"language_invalid": "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0164120002!!0102店铺63040DB2",
		"gui_invalid":      "00020101021126330016NOT A VALID GUI!01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-01630458F5",
	} {
		t.Run(name, func(t *testing.T) {
			client := *c
			client.t = t
			input := merchantInput()
			input["qris_payload"] = payload
			failure := client.call("POST", "/api/v1/onboarding", jsonInput(input), 400)["error"].(map[string]any)
			fields, ok := failure["fields"].(map[string]any)
			if failure["code"] != "validation_error" || !ok || fields["qris_payload"] == "" || failure["request_id"] == "" {
				t.Fatalf("QRIS error must identify how to fix the field: %v", failure)
			}
		})
	}
	me := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if me["onboarding_complete"] != false {
		t.Fatalf("invalid QRIS unlocked dashboard: %v", me)
	}
}

func TestMerchantReadsPreserveFullIntegerRangeAndOptionalLanguageTemplate(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "exact-range@example.test")
	input := merchantInput()
	input["unique_code_min"] = json.Number("9007199254740993")
	input["unique_code_max"] = json.Number("9223372036854775807")
	input["qris_payload"] = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0164120002zh0102店铺6304F8E8"
	saved := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	for _, result := range []map[string]any{saved, c.call("GET", "/api/v1/dashboard/merchants/"+saved["id"].(string), "", 200)["data"].(map[string]any), c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)["merchants"].([]any)[0].(map[string]any)} {
		if result["unique_code_min"] != "9007199254740993" || result["unique_code_max"] != "9223372036854775807" || result["qris_payload"] != input["qris_payload"] {
			t.Fatalf("read must retain exact integer bounds and original nested QRIS: %v", result)
		}
	}
}

func jsonInput(input map[string]any) string { b, _ := json.Marshal(input); return string(b) }

func verifiedOwner(t *testing.T, f *identityFixture, email string) *identityClient {
	t.Helper()
	c := newIdentityClient(t, f.server.URL)
	c.fixture = f
	c.call("POST", "/api/v1/auth/register", jsonInput(map[string]any{"email": email, "password": "correct horse battery staple"}), 201)
	c.call("POST", "/api/v1/auth/verify", jsonInput(map[string]any{"token": f.token()}), 200)
	return c
}

func TestFirstMerchantUnlocksDashboardWithPersistedBonus(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "merchant@example.test")
	c.call("GET", "/api/v1/dashboard", "", 403)
	saved := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	if saved["code"] != "toko-01_A" || saved["unique_code_min"] != "0" || saved["unique_code_max"] != "999" {
		t.Fatalf("first Merchant/defaults not saved: %v", saved)
	}
	connection := saved["connection"].(map[string]any)
	if connection["status"] != "untested" || connection["provider"] != "gopay" || connection["id"] == saved["id"] || connection["token"] != "********" || saved["webhook_secret"] != "********" {
		t.Fatalf("separate untested connection and masked credentials required: %v", saved)
	}
	me := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)
	if me["next_path"] != "/dashboard" || me["onboarding_complete"] != true {
		t.Fatalf("first Merchant must permanently unlock dashboard: %v", me)
	}
	c.call("GET", "/api/v1/dashboard", "", 200)
	assertRegistrationBonus(t, c)
}

func TestOnboardingValidatesEveryLocalConfigurationField(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "fields@example.test")
	for _, tc := range []struct {
		field string
		value any
	}{
		{"name", "  "}, {"name", strings.Repeat("a", 101)}, {"code", "toko space"}, {"code", "toko/01"}, {"code", ""}, {"code", strings.Repeat("a", 65)},
		{"provider", "other"}, {"connection_id", ""}, {"unique_code_min", -1}, {"unique_code_max", -1}, {"unique_code_min", 1000},
		{"whatsapp", "abc"}, {"whatsapp", "123"}, {"whatsapp", "+00012345678"}, {"webhook_url", "javascript:alert(1)"}, {"webhook_url", "https://user:secret@example.test"}, {"webhook_url", "https://example.test/#secret"}, {"outlet_filter", strings.Repeat("x", 256)},
	} {
		t.Run(tc.field+"/"+jsonInput(map[string]any{"v": tc.value}), func(t *testing.T) {
			client := *c
			client.t = t
			input := merchantInput()
			input[tc.field] = tc.value
			failure := client.call("POST", "/api/v1/onboarding", jsonInput(input), 400)["error"].(map[string]any)
			if failure["code"] != "validation_error" || failure["fields"].(map[string]any)[tc.field] == nil {
				t.Fatalf("missing field error: %v", failure)
			}
		})
	}
	for _, raw := range []string{`{"unique_code_min":1.5}`, `{"unique_code_max":"999"}`, `{"unique_code_min":9223372036854775808}`, `{"user_id":"foreign"}`} {
		c.call("POST", "/api/v1/onboarding", raw, 400)
	}
	input := merchantInput()
	input["unique_code_min"] = 7
	input["unique_code_max"] = 7
	input["whatsapp"] = "0812-3456-7890"
	input["outlet_filter"] = "Cabang Utama"
	input["webhook_url"] = "https://example.test/hook?source=atlas"
	saved := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	if saved["unique_code_min"] != "7" || saved["unique_code_max"] != "7" || saved["whatsapp"] != "+6281234567890" || saved["outlet_filter"] != "Cabang Utama" || saved["webhook_url"] != input["webhook_url"] {
		t.Fatalf("inclusive bounds/contact/options not saved: %v", saved)
	}
}

func TestMerchantConfigurationReadsAreOwnerScopedAndDashboardStaysUnlocked(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "owner-merchant@example.test")
	other := verifiedOwner(t, f, "other-merchant@example.test")
	saved := owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	id := saved["id"].(string)
	connectionID := saved["connection"].(map[string]any)["id"].(string)
	owner.call("GET", "/api/v1/dashboard/merchants/"+id, "", 200)
	owner.call("GET", "/api/v1/provider-connections/"+connectionID, "", 200)
	for _, path := range []string{"/api/v1/dashboard/merchants/" + id, "/api/v1/provider-connections/" + connectionID, "/api/v1/dashboard/merchants/missing", "/api/v1/provider-connections/missing"} {
		failure := other.call("GET", path, "", 404)["error"].(map[string]any)
		if failure["code"] != "not_found" {
			t.Fatalf("ownership must not disclose resource: %v", failure)
		}
	}
	for _, path := range []string{"/api/v1/dashboard/merchants", "/api/v1/provider-connections"} {
		if items := other.call("GET", path+"?user_id=foreign", "", 200)["data"].([]any); len(items) != 0 {
			t.Fatalf("another owner's configuration leaked: %v", items)
		}
		if items := owner.call("GET", path, "", 200)["data"].([]any); len(items) != 1 {
			t.Fatalf("expected one owned record: %v", items)
		}
	}
	// Codes are scoped to an owner, not globally unique.
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	// Future credential repair/archive paths must never clear permanent onboarding.
	f.h.sql("UPDATE provider_connections SET status='credentials_rejected' WHERE id='" + connectionID + "'; UPDATE merchants SET archived_at=now() WHERE id='" + id + "'")
	f.restart()
	owner.base = f.server.URL
	dashboard := owner.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)
	if dashboard["user"].(map[string]any)["onboarding_complete"] != true {
		t.Fatalf("readiness locked dashboard again: %v", dashboard)
	}
	items := dashboard["merchants"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != id || items[0].(map[string]any)["archived"] != true {
		t.Fatalf("Merchant not persistent: %v", items)
	}
	credits := dashboard["credits"].(map[string]any)
	if credits["balance"] != float64(1000) || len(credits["entries"].([]any)) != 1 {
		t.Fatalf("dashboard must read actual bonus history: %v", credits)
	}
	encoded, _ := json.Marshal(dashboard)
	for _, forbidden := range []string{"private-provider-token", "token_encrypted", "webhook_secret_encrypted"} {
		if strings.Contains(string(encoded), forbidden) {
			t.Fatalf("configuration leaked a reusable credential: %s", encoded)
		}
	}
	owner.call("POST", "/api/v1/dashboard/transactions", `{}`, 400)
}

func TestMerchantSetupRequiresVerifiedUnfrozenSessionAndEncryptionConfiguration(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 401)
	c.call("GET", "/api/v1/dashboard/merchants", "", 401)
	c.call("GET", "/api/v1/provider-connections", "", 401)
	c.call("POST", "/api/v1/auth/register", `{"email":"guard-merchant@example.test","password":"correct horse battery staple"}`, 201)
	for _, path := range []string{"/api/v1/onboarding", "/api/v1/dashboard/merchants", "/api/v1/provider-connections"} {
		c.call("GET", path, "", 403)
	}
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 403)
	c.call("POST", "/api/v1/auth/verify", jsonInput(map[string]any{"token": f.token()}), 200)
	accounts, err := identity.New(f.pool, identity.Config{Origin: "http://atlas.example.test"})
	if err != nil {
		t.Fatal(err)
	}
	merchants, err := merchant.New(f.pool, "")
	if err != nil {
		t.Fatal(err)
	}
	unconfigured := httptest.NewServer(httpapi.Handler(f.pool, "api", "", accounts, merchants, nil))
	defer unconfigured.Close()
	original := c.base
	c.base = unconfigured.URL
	failure := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 503)["error"].(map[string]any)
	if failure["code"] != "secrets_unconfigured" {
		t.Fatalf("missing key must never save plaintext: %v", failure)
	}
	c.base = original
	for _, path := range []string{"/api/v1/dashboard/merchants", "/api/v1/provider-connections"} {
		if len(c.call("GET", path, "", 200)["data"].([]any)) != 0 {
			t.Fatal("unconfigured key left partial records")
		}
	}
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='guard-merchant@example.test'`)
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 403)
	for _, path := range []string{"/api/v1/dashboard/merchants", "/api/v1/provider-connections"} {
		c.call("GET", path, "", 403)
	}
}
