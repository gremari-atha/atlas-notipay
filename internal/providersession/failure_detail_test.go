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

func TestShopeeRecoveryRequiredPreservesSafeFailureStage(t *testing.T) {
	for _, tc := range []struct {
		name, stage, cause, providerCode string
		status                           int
	}{
		{"verification-response-lost", "verify_otp", "temporary_failure", "", 503},
		{"verification-incomplete", "verify_otp", "invalid_response", "", 0},
		{"account-rejected", "authenticate_otp", "provider_rejected", "10002", 0},
		{"account-incomplete", "account_identity", "invalid_response", "", 0},
		{"sso-redirect", "account_sso", "unsafe_redirect", "", 302},
		{"discovery-unavailable", "merchant_discovery", "temporary_failure", "", 503},
		{"discovery-incomplete", "merchant_discovery", "invalid_response", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			verifies := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case business + "verify_otp":
					verifies++
					if tc.name == "verification-response-lost" {
						w.WriteHeader(503)
						return
					}
					if tc.name == "verification-incomplete" {
						fmt.Fprint(w, `{"error":0,"data":{}}`)
						return
					}
					fmt.Fprint(w, `{"error":0,"data":{"otp_token":"secret-otp-token"}}`)
				case business + "authenticate_toc_by_otp":
					if tc.name == "account-rejected" {
						fmt.Fprint(w, `{"error":10002,"message":"secret-provider-message"}`)
						return
					}
					if tc.name == "account-incomplete" {
						fmt.Fprint(w, `{"error":0,"data":{}}`)
						return
					}
					http.SetCookie(w, &http.Cookie{Name: "SPC_CLIENTID", Value: "secret-client", Path: "/"})
					fmt.Fprint(w, `{"error":0,"data":{"toc_nonce":"secret-nonce","toc_account":{"userid":11}}}`)
				case "/account/login/auth":
					if tc.name == "sso-redirect" {
						w.Header().Set("Location", "https://attacker.test/?token=secret")
						w.WriteHeader(302)
						return
					}
					fmt.Fprint(w, "ok")
				default:
					if tc.name == "discovery-unavailable" {
						w.WriteHeader(503)
						return
					}
					fmt.Fprint(w, `{"errorCode":0,"data":{}}`)
				}
			}))
			defer server.Close()
			out, err := (HTTP{TestBaseURL: server.URL}).Step(context.Background(), Session{Provider: "shopeepay", Stage: "awaiting_challenge", Phone: "6281234567890"}, "verify", Input{OTP: "123456"})
			if Code(err) != "recovery_required" || out.Stage != "failed" || verifies != 1 {
				t.Fatalf("recovery guard changed: code=%s stage=%s verifies=%d", Code(err), out.Stage, verifies)
			}
			encoded, _ := json.Marshal(err)
			var safe struct {
				Detail struct {
					Stage, Cause string
					ProviderCode string `json:"provider_code"`
					HTTPStatus   int    `json:"http_status"`
				} `json:"detail"`
			}
			_ = json.Unmarshal(encoded, &safe)
			if safe.Detail.Stage != tc.stage || safe.Detail.Cause != tc.cause || safe.Detail.ProviderCode != tc.providerCode || safe.Detail.HTTPStatus != tc.status {
				t.Fatalf("safe diagnostic missing: got=%s want stage=%s cause=%s provider_code=%s http=%d", encoded, tc.stage, tc.cause, tc.providerCode, tc.status)
			}
			if strings.Contains(string(encoded), "secret") {
				t.Fatal("provider secret leaked")
			}
		})
	}
}

func TestFailureDetailNeverExposesArbitraryProviderValues(t *testing.T) {
	if SafeFailureDetail(&FailureDetail{Stage: "https://secret.test/?token=secret", Cause: "invalid_response"}) != nil {
		t.Fatal("untrusted stage escaped")
	}
	if SafeFailureDetail(&FailureDetail{Stage: "verify_otp", Cause: "secret provider message"}) != nil {
		t.Fatal("untrusted cause escaped")
	}
	detail := SafeFailureDetail(&FailureDetail{Stage: "verify_otp", Cause: "provider_rejected", ProviderCode: "6281234567890", HTTPStatus: 999})
	if detail == nil || detail.ProviderCode != "" || detail.HTTPStatus != 0 {
		t.Fatal("untrusted provider fields escaped")
	}
	err := failureAtStage("verify_otp", failedProvider("provider_rejected", "secret-token"), false)
	encoded, _ := json.Marshal(err)
	if strings.Contains(string(encoded), "secret") || Code(err) != "provider_rejected" {
		t.Fatal("failure detail leaked provider data or changed retry classification")
	}
}
