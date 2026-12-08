package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"atlas-notipay/internal/providersession"
)

// All provider traffic goes to this fixture; no real browser report is used.
func TestShopeeOwnerDeviceContextHTTPBoundsIdempotencyAndRecovery(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "device-context@example.test")
	report := strings.Repeat("synthetic-owner-report", 3000) // Exceeds old global JSON bound.
	ua := "Mozilla/5.0 owner-device-fixture"
	var reports, sends atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != ua {
			t.Error("owner device agent lost")
		}
		switch r.URL.Path {
		case "/login":
			fmt.Fprint(w, "ok")
		case "/v2/shpsec/web/report":
			reports.Add(1)
			data, _ := io.ReadAll(r.Body)
			if string(data) != report {
				t.Error("report mutated or truncated")
			}
			fmt.Fprint(w, `{"code":0,"data":{"riskToken":"synthetic-device-token"}}`)
		case "/api/v4/account/business/get_otp_settings":
			fmt.Fprint(w, `{"error":0,"data":{"default_channel":3}}`)
		case "/api/v4/account/business/send_otp":
			sends.Add(1)
			fmt.Fprint(w, `{"error":0,"data":{}}`)
		default:
			fmt.Fprint(w, `{"error":0,"data":{}}`)
		}
	}))
	defer server.Close()
	f.merchants.SetProviderHTTP(providersession.HTTP{TestBaseURL: server.URL})
	input := map[string]any{"provider": "shopeepay", "phone": "081234567890", "device_report": report, "device_report_at": time.Now().UnixMilli(), "device_user_agent": ua}
	encoded, _ := json.Marshal(input)
	first := providerAuthCall(t, c, "/api/v1/provider-auth", "owner-device", string(encoded), 200)["data"].(map[string]any)
	if first["state"] != "awaiting_challenge" || first["failure"] != "" {
		t.Fatal("large report did not reach fixture challenge")
	}
	retry := providerAuthCall(t, c, "/api/v1/provider-auth", "owner-device", string(encoded), 200)["data"].(map[string]any)
	if first["id"] != retry["id"] || reports.Load() != 1 || sends.Load() != 1 {
		t.Fatal("idempotent retry repeated device report or OTP")
	}
	if strings.Contains(fmt.Sprint(first), report) || strings.Contains(fmt.Sprint(first), "synthetic-device-token") {
		t.Fatal("device material leaked into view")
	}
	path := "/api/v1/provider-auth/" + first["id"].(string) + "/verify"
	providerAuthCall(t, c, path, "", `{"otp":"123456","device_report":"`+strings.Repeat("x", 17000)+`"}`, 400)
	// Start's larger decoder is still bounded; neither limit is a bypass for
	// oversized report material and neither may trigger additional provider I/O.
	for _, size := range []int{256*1024 + 1, 384*1024 + 1} {
		large := map[string]any{"provider": "shopeepay", "phone": "081234567890", "device_report": strings.Repeat("x", size), "device_report_at": time.Now().UnixMilli(), "device_user_agent": ua}
		body, _ := json.Marshal(large)
		providerAuthCall(t, c, "/api/v1/provider-auth", fmt.Sprintf("oversized-%d", size), string(body), 400)
	}
	if reports.Load() != 1 || sends.Load() != 1 {
		t.Fatal("oversized input reached provider")
	}
	f.h.sql(`UPDATE provider_auth_attempts SET created_at=now()-interval '2 minutes'`)
	input["device_report_at"] = time.Now().Add(-3 * time.Minute).UnixMilli()
	encoded, _ = json.Marshal(input)
	stale := providerAuthCall(t, c, "/api/v1/provider-auth", "stale-device", string(encoded), 200)["data"].(map[string]any)
	if stale["state"] != "failed" || stale["failure"] != "device_context_required" || reports.Load() != 1 || sends.Load() != 1 {
		t.Fatal("expired context retried provider")
	}
}
