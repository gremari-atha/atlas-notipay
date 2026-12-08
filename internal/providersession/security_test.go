package providersession

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthRedirectsRejectOtherHostsAndNonSSOPaths(t *testing.T) {
	for _, target := range []string{"http://partner.shopee.co.id/account/login/auth", "https://attacker.test/account/login/auth", "https://api.gobiz.co.id/account/login/auth", "https://partner.shopee.co.id/steal", "https://partner.shopee.co.id:443/account/login/auth", "https://user:password@partner.shopee.co.id/account/login/auth"} {
		t.Run(target, func(t *testing.T) {
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Location", target)
				w.WriteHeader(302)
			}))
			defer s.Close()
			_, err := (HTTP{TestBaseURL: s.URL}).browser(Session{}).request(context.Background(), "GET", partner+"/account/login/auth", nil, nil)
			if Code(err) != "unsafe_redirect" || calls != 1 {
				t.Fatalf("unsafe hop: %d %v", calls, err)
			}
		})
	}
}

func TestAuthCookiesAndHeadersAreScopedAfterPersistence(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch calls {
		case 1:
			http.SetCookie(w, &http.Cookie{Name: "host-only", Value: "account-secret", Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "invalid-domain", Value: "secret", Domain: "co.id", Path: "/"})
			fmt.Fprint(w, "ok")
		case 2:
			if c, err := r.Cookie("host-only"); err != nil || c.Value != "account-secret" {
				t.Error("host cookie not restored")
			}
			if _, err := r.Cookie("invalid-domain"); err == nil {
				t.Error("public suffix cookie accepted")
			}
			w.Header().Set("Location", partner+"/account/login/auth")
			w.WriteHeader(302)
		case 3:
			if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("X-CSRFToken") != "" {
				t.Error("cross-origin credentials leaked")
			}
			fmt.Fprint(w, "ok")
		default:
			t.Error("unexpected call")
		}
	}))
	defer s.Close()
	h := HTTP{TestBaseURL: s.URL}
	b := h.browser(Session{})
	if _, err := b.request(context.Background(), "GET", account+"/login", nil, nil); err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(Session{Cookies: b.saved})
	var persisted Session
	_ = json.Unmarshal(encoded, &persisted)
	b = h.browser(persisted)
	if _, err := b.request(context.Background(), "GET", account+"/authenticate/login/token/", nil, map[string]string{"Authorization": "Bearer secret", "X-CSRFToken": "csrf-secret"}); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatal(calls)
	}
}

func TestShopeeAuthClassifiesRevocationAndMissingDeviceContext(t *testing.T) {
	for _, fixture := range []struct{ name, response, want string }{
		{"revoked", `{"error":200020,"data":{}}`, "reauth_required"},
		{"wrong-account", `{"error":0,"data":{"userid":12}}`, "scope_invalid"},
		{"captcha", `{"error":0,"data":{"captcha_required":true}}`, "captcha_required"},
		{"unknown-response", `{"message":"secret provider response"}`, "invalid_response"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, fixture.response) }))
			defer s.Close()
			_, err := (HTTP{TestBaseURL: s.URL}).Refresh(context.Background(), Session{Provider: "shopeepay", AccountID: "11", Nonce: "n", ClientID: "c"})
			if Code(err) != fixture.want {
				t.Fatalf("want %s got %v", fixture.want, err)
			}
		})
	}
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == "/login" {
			fmt.Fprint(w, "ok")
			return
		}
		fmt.Fprint(w, `{"code":0,"data":{}}`)
	}))
	defer s.Close()
	_, err := (HTTP{TestBaseURL: s.URL}).Start(context.Background(), Input{Provider: "shopeepay", Phone: "081234567890"})
	if Code(err) != "device_context_required" || calls != 2 {
		t.Fatalf("must stop before OTP: calls=%d err=%v", calls, err)
	}
}

func TestGoPayRefreshRotatesBothSecretsAndDoesNotLeakErrors(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/goid/token" || r.Header.Get("Authentication-Type") != "go-id" {
			t.Error("wrong refresh request")
		}
		var body struct {
			Data struct {
				Refresh string `json:"refresh_token"`
			}
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Data.Refresh != "original-refresh" {
			t.Error("missing refresh token")
		}
		fmt.Fprint(w, `{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`)
	}))
	defer s.Close()
	out, err := (HTTP{TestBaseURL: s.URL}).Refresh(context.Background(), Session{Provider: "gopay", MerchantID: "m", AccessToken: "old", RefreshToken: "original-refresh"})
	if err != nil || out.AccessToken != "new-access" || out.RefreshToken != "new-refresh" || out.ExpiresAt == nil || out.MerchantID != "m" {
		t.Fatalf("refresh failed: %v", err)
	}
}

func TestShopeeDegradedRiskTokenStopsBeforeSendingOTP(t *testing.T) {
	for _, separator := range []string{".", "|"} {
		t.Run(separator, func(t *testing.T) {
			calls, sends := 0, 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				switch r.URL.Path {
				case "/login":
					fmt.Fprint(w, "ok")
				case "/v2/shpsec/web/report":
					token := strings.Join([]string{strings.Repeat("a", 24), strings.Repeat("b", 76), strings.Repeat("c", 16), "dd", "e"}, separator)
					_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]string{"riskToken": token}})
				case "/api/v4/account/business/get_otp_settings":
					fmt.Fprint(w, `{"error":0,"data":{"default_channel":3,"available_channel_list":[3]}}`)
				case "/api/v4/account/business/send_otp":
					sends++
					fmt.Fprint(w, `{"error":0,"data":{}}`)
				default:
					fmt.Fprint(w, `{"error":0,"data":{}}`)
				}
			}))
			defer s.Close()
			session, err := (HTTP{TestBaseURL: s.URL}).Start(context.Background(), Input{Provider: "shopeepay", Phone: "081234567890", Password: "fixture-password"})
			if Code(err) != "device_context_required" || calls != 2 || sends != 0 {
				t.Fatalf("degraded token incorrectly awaits OTP: stage=%s calls=%d sends=%d err=%v", session.Stage, calls, sends, err)
			}
		})
	}
}
