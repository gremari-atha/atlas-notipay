package providersession_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"atlas-notipay/internal/providersession"
)

func TestShopeeRefreshRemintsWithoutOTPAndPreservesAccount(t *testing.T) {
	var paths []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("User-Agent") != "Mozilla/5.0 owner-refresh-fixture" {
			t.Error("refresh did not preserve owner browser agent")
		}
		switch r.URL.Path {
		case "/api/v4/account/business/login_status":
			fmt.Fprint(w, `{"error":0,"data":{"userid":11}}`)
		case "/authenticate/login/token/":
			fmt.Fprint(w, "ok")
		case "/api/v4/account/business/login_toc":
			fmt.Fprint(w, `{"error":0,"data":{"nonce":"new-code"}}`)
		case "/account/login/tob/auth":
			token := "e30." + base64.RawURLEncoding.EncodeToString([]byte(`{"token":"new-merchant-token","userid":"22"}`)) + ".signature"
			http.SetCookie(w, &http.Cookie{Name: "__shopee_partner_website_x_token_live", Value: token, Path: "/"})
			fmt.Fprint(w, "ok")
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer s.Close()
	access := providersession.Session{Version: 1, Provider: "shopeepay", AccessToken: "old", AccountID: "11", MerchantID: "33", StaffID: "22", Nonce: "nonce", ClientID: "client", RiskToken: "risk", UserAgent: "Mozilla/5.0 owner-refresh-fixture"}
	out, err := (providersession.HTTP{TestBaseURL: s.URL}).Refresh(context.Background(), access)
	if err != nil || out.AccessToken != "new-merchant-token" || out.AccountID != "11" || out.MerchantID != "33" {
		t.Fatalf("refresh: %+v %v", out, err)
	}
	if len(paths) != 4 {
		t.Fatalf("unexpected request chain: %v", paths)
	}
	for _, p := range paths {
		if strings.Contains(p, "otp") {
			t.Fatal("refresh must not request OTP")
		}
	}
}

func TestShopeeSessionNetworkFailureIsNotLogout(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer s.Close()
	_, err := (providersession.HTTP{TestBaseURL: s.URL}).Refresh(context.Background(), providersession.Session{Version: 1, Provider: "shopeepay", Nonce: "n", ClientID: "c"})
	if providersession.Code(err) != "temporary_failure" {
		t.Fatalf("network became logout: %v", err)
	}
}

func TestShopeeOTPVerificationAmbiguityStopsButExplicitRejectionCanBeCorrected(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
		status           int
	}{
		{"lost-response", "", "recovery_required", 503},
		{"malformed-response", `{"error":0,"data":{}}`, "recovery_required", 200},
		{"explicit-rejection", `{"error":10001}`, "provider_rejected", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.URL.Path, "/verify_otp") {
					t.Error("continued past failed verification")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			s := providersession.Session{Version: 1, Provider: "shopeepay", Stage: "awaiting_challenge", Phone: "6281234567890"}
			_, err := (providersession.HTTP{TestBaseURL: server.URL}).Step(context.Background(), s, "verify", providersession.Input{OTP: "123456"})
			if providersession.Code(err) != tc.want {
				t.Fatalf("want %s got %v", tc.want, err)
			}
		})
	}
}

func TestGoPayDeviceIdentifierSurvivesImportPersistenceAndRefresh(t *testing.T) {
	ctx := context.Background()
	generated, err := (providersession.HTTP{}).Start(ctx, providersession.Input{Provider: "gopay", AccessToken: "fixture", MerchantID: "m"})
	if err != nil || !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(generated.DeviceID) {
		t.Fatal("missing per-session UUID")
	}
	for _, device := range []string{generated.DeviceID, "authorized-fixture-device"} {
		s, err := (providersession.HTTP{}).Start(ctx, providersession.Input{Provider: "gopay", AccessToken: "fixture", RefreshToken: "refresh", MerchantID: "m", DeviceID: device})
		if err != nil {
			t.Fatal(err)
		}
		s, err = providersession.Decode(providersession.Encode(s), "gopay")
		if err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Uniqueid") != device || r.Header.Get("X-AppVersion") == "" {
				t.Error("refresh changed device identity")
			}
			fmt.Fprint(w, `{"access_token":"rotated","refresh_token":"rotated-refresh"}`)
		}))
		next, err := (providersession.HTTP{TestBaseURL: server.URL}).Refresh(ctx, s)
		server.Close()
		if err != nil || next.DeviceID != device {
			t.Fatal("rotation lost device identity")
		}
	}
}
