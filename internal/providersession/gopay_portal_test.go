package providersession_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"atlas-notipay/internal/providersession"
)

// Public portal build/payload observed 2026-12-08; Origin/Referer context is
// sourced from pinned YURIPAY, not an authenticated capture. This detects
// request drift, not delivery of an SMS by the real provider.
func TestGoPayOTPRequestPortalContext(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "POST" || r.URL.Path != "/goid/login/request" {
			t.Error("unexpected OTP endpoint")
		}
		for name, want := range map[string]string{
			"Origin":              "https://portal.gofoodmerchant.co.id",
			"Referer":             "https://portal.gofoodmerchant.co.id/",
			"Accept-Language":     "id",
			"X-AppVersion":        "platform-v3.131.0-93e290ae",
			"Authorization":       "Bearer",
			"Authentication-Type": "go-id",
			"X-AppId":             "go-biz-web-dashboard",
		} {
			if r.Header.Get(name) != want {
				t.Errorf("request context mismatch: %s", name)
			}
		}
		if r.Header.Get("Cookie") != "" {
			t.Error("OTP start must not import browser credentials")
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if len(body) != 3 || body["phone_number"] != "81234567890" || body["country_code"] != "62" || body["client_id"] != "go-biz-web-new" {
			t.Error("phone login payload differs from inspected portal")
		}
		fmt.Fprint(w, `{"success":true,"data":{"otp_token":"fixture-challenge","next_state":{"timer_in_seconds":30}}}`)
	}))
	defer server.Close()
	s, err := (providersession.HTTP{TestBaseURL: server.URL}).Start(context.Background(), providersession.Input{Provider: "gopay", Phone: "081234567890"})
	if err != nil || s.Stage != "awaiting_challenge" || calls != 1 {
		t.Fatalf("OTP start changed: stage=%s calls=%d err=%v", s.Stage, calls, err)
	}
}
