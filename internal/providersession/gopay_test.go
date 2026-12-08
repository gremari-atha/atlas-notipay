package providersession_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"atlas-notipay/internal/providersession"
)

func TestGoPayOTPLoginDiscoversExplicitOutletAndRestoresSession(t *testing.T) {
	var requests, exchanges atomic.Int32
	device := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if r.Method == "POST" {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		if r.Header.Get("X-AppVersion") == "" || r.Header.Get("X-Uniqueid") == "" {
			t.Error("missing device headers")
		}
		if device == "" {
			device = r.Header.Get("X-Uniqueid")
		} else if device != r.Header.Get("X-Uniqueid") {
			t.Error("device changed across steps")
		}
		switch r.URL.Path {
		case "/goid/login/request":
			requests.Add(1)
			if body["phone_number"] != "81234567890" || body["country_code"] != "62" || body["client_id"] != "go-biz-web-new" || r.Header.Get("Authorization") != "Bearer" {
				t.Error("wrong OTP request wire")
			}
			fmt.Fprint(w, `{"success":true,"data":{"otp_token":"fixture-challenge"}}`)
		case "/goid/token":
			exchanges.Add(1)
			nested, _ := body["data"].(map[string]any)
			if body["grant_type"] != "otp" || nested["otp"] != "123456" || nested["otp_token"] != "fixture-challenge" || body["phone_number"] != nil {
				t.Error("wrong OTP exchange wire")
			}
			w.WriteHeader(201)
			fmt.Fprint(w, `{"access_token":"fixture-access","refresh_token":"fixture-refresh","expires_in":3600}`)
		case "/v1/users/me":
			if r.Header.Get("Authorization") != "Bearer fixture-access" {
				t.Error("missing discovery auth")
			}
			fmt.Fprint(w, `{"user":{"id":9007199254740993,"merchant_id":"do-not-auto-select"}}`)
		case "/v1/merchants/search":
			if r.Header.Get("Authorization") != "Bearer fixture-access" {
				t.Error("missing merchant auth")
			}
			if body["from"] == float64(0) {
				fmt.Fprint(w, `{"total":2,"success":true,"hits":[{"id":"m1","merchant_name":"Shop","outlet_name":"First"}]}`)
			} else {
				if body["from"] != float64(1) {
					t.Error("wrong discovery cursor")
				}
				fmt.Fprint(w, `{"total":2,"hits":[{"id":"m2","merchant_name":"Shop","outlet_name":"Second","server_key":"must-not-be-kept"}]}`)
			}
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer server.Close()
	h := providersession.HTTP{TestBaseURL: server.URL}
	ctx := context.Background()
	s, err := h.Start(ctx, providersession.Input{Provider: "gopay", Phone: "+6281234567890"})
	if err != nil || s.Stage != "awaiting_challenge" || s.OTPToken == "" || s.AccessToken != "" {
		t.Fatalf("start %s %v", s.Stage, err)
	}
	restore := func() {
		t.Helper()
		var next providersession.Session
		if err := json.Unmarshal([]byte(providersession.Encode(s)), &next); err != nil {
			t.Fatal(err)
		}
		s = next
	}
	restore()
	s, err = h.Step(ctx, s, "verify", providersession.Input{OTP: "123456"})
	if err != nil || s.Stage != "selecting_merchant" || len(s.Merchants) != 2 || s.AccountID != "9007199254740993" || s.OTPToken != "" || s.ExpiresAt == nil || s.MerchantID != "" {
		t.Fatalf("verify %s %v", s.Stage, err)
	}
	if strings.Contains(providersession.Encode(s), "must-not-be-kept") || strings.Contains(providersession.Encode(s), "123456\"") {
		t.Fatal("raw profile or OTP retained")
	}
	if _, err = h.Step(ctx, s, "select_merchant", providersession.Input{MerchantID: "foreign"}); err == nil {
		t.Fatal("foreign outlet selected")
	}
	restore()
	s, err = h.Step(ctx, s, "select_merchant", providersession.Input{MerchantID: "m2"})
	if err != nil || s.Stage != "ready" || s.MerchantID != "m2" || s.StoreID != "" || s.RefreshToken != "fixture-refresh" {
		t.Fatalf("select %s %v", s.Stage, err)
	}
	if requests.Load() != 1 || exchanges.Load() != 1 {
		t.Fatal("unexpected OTP replay")
	}
}

func TestGoPayOTPFailureAndIncompleteDiscoveryFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, token, profile, search, want string
		status                             int
	}{
		{"bad-otp", `{"success":false,"errors":[{"message":"sensitive raw rejection"}]}`, "", "", "provider_rejected", 200},
		{"lost-exchange", "", "", "", "recovery_required", 503},
		{"missing-refresh", `{"access_token":"access"}`, "", "", "recovery_required", 200},
		{"missing-account", `{"access_token":"access","refresh_token":"refresh"}`, `{"user":{}}`, "", "recovery_required", 200},
		{"empty-nonterminal", `{"access_token":"access","refresh_token":"refresh"}`, `{"user":{"id":1}}`, `{"total":1,"hits":[]}`, "recovery_required", 200},
		{"duplicate-outlets", `{"access_token":"access","refresh_token":"refresh"}`, `{"user":{"id":1}}`, `{"total":2,"hits":[{"id":"m"},{"id":"m"}]}`, "recovery_required", 200},
		{"missing-total", `{"access_token":"access","refresh_token":"refresh"}`, `{"user":{"id":1}}`, `{"hits":[{"id":"m"}]}`, "recovery_required", 200},
		{"unsafe-token", `{"access_token":"access\r\nInjected: true","refresh_token":"refresh"}`, "", "", "recovery_required", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/goid/token":
					w.WriteHeader(tc.status)
					fmt.Fprint(w, tc.token)
				case "/v1/users/me":
					fmt.Fprint(w, tc.profile)
				case "/v1/merchants/search":
					fmt.Fprint(w, tc.search)
				default:
					t.Error("unexpected endpoint")
					w.WriteHeader(500)
				}
			}))
			defer srv.Close()
			s := providersession.Session{Version: 1, Provider: "gopay", Stage: "awaiting_challenge", OTPToken: "challenge", DeviceID: "device"}
			_, err := (providersession.HTTP{TestBaseURL: srv.URL}).Step(context.Background(), s, "verify", providersession.Input{OTP: "123456"})
			if providersession.Code(err) != tc.want || strings.Contains(fmt.Sprint(err), "sensitive") {
				t.Fatalf("want %s got %v", tc.want, err)
			}
		})
	}
}

func TestGoPayPhoneValidationRejectsAmbiguousOrSecretImportsBeforeHTTP(t *testing.T) {
	for _, in := range []providersession.Input{
		{Provider: "gopay", Phone: "invalid"}, {Provider: "gopay", Phone: "081234567890", RefreshToken: "import"}, {Provider: "gopay", Phone: "081234567890", AccessToken: "import", MerchantID: "m"},
	} {
		if _, err := (providersession.HTTP{TestBaseURL: "http://127.0.0.1:1"}).Start(context.Background(), in); providersession.Code(err) != "invalid_request" {
			t.Fatal("invalid input reached HTTP")
		}
	}
}

func TestGoPayDiscoveryLaterPageFailureDiscardsEveryChoice(t *testing.T) {
	for _, later := range []string{"unavailable", "changed-total"} {
		t.Run(later, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/goid/token":
					fmt.Fprint(w, `{"access_token":"a","refresh_token":"r"}`)
				case "/v1/users/me":
					fmt.Fprint(w, `{"user":{"id":1}}`)
				case "/v1/merchants/search":
					calls++
					if calls == 1 {
						fmt.Fprint(w, `{"total":2,"hits":[{"id":"m1"}]}`)
						return
					}
					if later == "unavailable" {
						w.WriteHeader(503)
					} else {
						fmt.Fprint(w, `{"total":1,"hits":[]}`)
					}
				default:
					t.Error("unexpected path")
					w.WriteHeader(500)
				}
			}))
			defer server.Close()
			s := providersession.Session{Version: 1, Provider: "gopay", Stage: "awaiting_challenge", OTPToken: "challenge", DeviceID: "device"}
			next, err := (providersession.HTTP{TestBaseURL: server.URL}).Step(context.Background(), s, "verify", providersession.Input{OTP: "123456"})
			if providersession.Code(err) != "recovery_required" || len(next.Merchants) != 0 || next.Stage != "failed" || calls != 2 {
				t.Fatal("partial discovery became selectable")
			}
		})
	}
}

func TestGoPayProfileCannotRedirectIntoShopeeSSO(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == "/goid/token" {
			fmt.Fprint(w, `{"access_token":"a","refresh_token":"r"}`)
			return
		}
		w.Header().Set("Location", "https://partner.shopee.co.id/account/login/auth")
		w.WriteHeader(302)
	}))
	defer server.Close()
	s := providersession.Session{Version: 1, Provider: "gopay", Stage: "awaiting_challenge", OTPToken: "challenge", DeviceID: "device"}
	_, err := (providersession.HTTP{TestBaseURL: server.URL}).Step(context.Background(), s, "verify", providersession.Input{OTP: "123456"})
	if calls != 2 || providersession.Code(err) != "recovery_required" {
		t.Fatal("GoPay followed an SSO redirect")
	}
}

func TestGoPayOTPStartNormalizesPhoneAndClassifiesChallengeFailures(t *testing.T) {
	for _, phone := range []string{"081234567890", "6281234567890", "+6281234567890", "81234567890"} {
		t.Run(phone, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				_ = json.NewDecoder(r.Body).Decode(&body)
				if body["phone_number"] != "81234567890" || body["country_code"] != "62" {
					t.Error("phone normalization mismatch")
				}
				fmt.Fprint(w, `{"success":true,"data":{"token":"challenge-alias"}}`)
			}))
			defer server.Close()
			s, err := (providersession.HTTP{TestBaseURL: server.URL}).Start(context.Background(), providersession.Input{Provider: "gopay", Phone: phone})
			if err != nil || s.Phone != "6281234567890" || s.OTPToken != "challenge-alias" {
				t.Fatal("login start failed")
			}
		})
	}
	for _, tc := range []struct {
		name, body, want string
		status           int
	}{
		{"rate-limit", "", "temporary_failure", 429},
		{"rejected", `{"success":false,"errors":[{"message":"private provider payload"}]}`, "provider_rejected", 200},
		{"captcha", `{"success":true,"data":{"captcha_required":true}}`, "captcha_required", 200},
		{"missing-challenge", `{"success":true,"data":{}}`, "invalid_response", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); fmt.Fprint(w, tc.body) }))
			defer server.Close()
			_, err := (providersession.HTTP{TestBaseURL: server.URL}).Start(context.Background(), providersession.Input{Provider: "gopay", Phone: "081234567890"})
			if providersession.Code(err) != tc.want || strings.Contains(fmt.Sprint(err), "private provider") {
				t.Fatalf("want %s got %v", tc.want, err)
			}
		})
	}
}
