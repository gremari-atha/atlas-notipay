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

// These fixtures reproduce the reported stage/classification, not the unknown
// live Location. Keep every rejected redirect blocked while identifying why.
func TestShopeeSSORedirectDiagnostic(t *testing.T) {
	for _, tc := range []struct{ name, location, reason, host, route string }{
		{"login-page", partner + "/login?token=secret-query", "disallowed_route", "partner", "login"},
		{"fragment", "/?nonce=secret-query#secret-fragment", "fragment", "partner", "root"},
		{"unknown-route", "/secret-path?token=secret-query", "disallowed_route", "partner", "other"},
		{"unknown-origin", "https://secret-host.test/secret-path?token=secret-query", "disallowed_origin", "other", "other"},
		{"insecure", "http://partner.shopee.co.id/login/auth?token=secret-query", "disallowed_origin", "partner", "partner_auth"},
		{"userinfo", "https://secret-user:secret-pass@partner.shopee.co.id/login/auth", "disallowed_origin", "partner", "partner_auth"},
		{"invalid-300", "https://%secret-invalid", "invalid_location", "unknown", "unknown"},
		{"missing", "", "missing_location", "unknown", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status := 302
			// net/http parses a 302 Location before CheckRedirect; 300 reaches
			// our parser directly, exercising its invalid-location branch.
			if tc.name == "invalid-300" {
				status = 300
			}
			verifies, redirects, unexpected := 0, 0, 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case business + "verify_otp":
					verifies++
					fmt.Fprint(w, `{"error":0,"data":{"otp_token":"secret-otp"}}`)
				case business + "authenticate_toc_by_otp":
					http.SetCookie(w, &http.Cookie{Name: "SPC_CLIENTID", Value: "secret-client", Path: "/"})
					fmt.Fprint(w, `{"error":0,"data":{"toc_nonce":"secret-nonce","toc_account":{"userid":11}}}`)
				case "/account/login/auth":
					redirects++
					w.Header().Set("Location", tc.location)
					w.WriteHeader(status)
				default:
					unexpected++
					fmt.Fprint(w, "must not follow rejected redirect")
				}
			}))
			defer s.Close()
			out, err := (HTTP{TestBaseURL: s.URL}).Step(context.Background(), Session{Provider: "shopeepay", Stage: "awaiting_challenge", Phone: "6281234567890"}, "verify", Input{OTP: "123456"})
			if Code(err) != "recovery_required" || out.Stage != "failed" || verifies != 1 || redirects != 1 || unexpected != 0 {
				t.Fatalf("OTP/redirect guard changed: code=%s stage=%s calls=%d/%d/%d", Code(err), out.Stage, verifies, redirects, unexpected)
			}
			encoded, _ := json.Marshal(FailureDetailOf(err))
			var detail struct {
				Stage, Cause string
				HTTPStatus   int `json:"http_status"`
				Redirect     struct {
					Reason, Host, Route string
					Hop                 int
				} `json:"redirect"`
			}
			_ = json.Unmarshal(encoded, &detail)
			if detail.Stage != "account_sso" || detail.Cause != "unsafe_redirect" || detail.HTTPStatus != status || detail.Redirect.Reason != tc.reason || detail.Redirect.Host != tc.host || detail.Redirect.Route != tc.route || detail.Redirect.Hop != 1 {
				t.Fatalf("missing bounded redirect diagnostic: %s", encoded)
			}
			if strings.Contains(string(encoded), "secret") {
				t.Fatal("redirect secret escaped")
			}
		})
	}
}

func TestRedirectDiagnosticCannotPersistArbitraryStrings(t *testing.T) {
	for _, input := range []string{
		`{"reason":"secret-reason","host":"partner","route":"root","hop":1}`,
		`{"reason":"fragment","host":"secret-host","route":"root","hop":1}`,
		`{"reason":"fragment","host":"partner","route":"secret-route","hop":1}`,
		`{"reason":"fragment","host":"partner","route":"root","hop":999}`,
		`{"reason":"fragment","host":"partner","route":"root","hop":0}`,
	} {
		var detail FailureDetail
		_ = json.Unmarshal([]byte(`{"stage":"account_sso","cause":"unsafe_redirect","http_status":302,"redirect":`+input+`}`), &detail)
		encoded, _ := json.Marshal(SafeFailureDetail(&detail))
		if strings.Contains(string(encoded), "secret") {
			t.Fatal("arbitrary redirect data escaped")
		}
		var safe map[string]any
		_ = json.Unmarshal(encoded, &safe)
		if safe["redirect"] != nil {
			t.Fatal("invalid redirect diagnostic should be omitted")
		}
	}
}

func TestShopeeSSORedirectDiagnosticsKeepAllowedChainAndBoundLoop(t *testing.T) {
	for _, loop := range []bool{false, true} {
		calls := 0
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			if !loop && calls == 2 {
				fmt.Fprint(w, "ok")
				return
			}
			w.Header().Set("Location", partner+"/login/auth?nonce=secret-query")
			w.WriteHeader(302)
		}))
		b := (HTTP{TestBaseURL: s.URL}).browser(Session{})
		_, err := b.request(context.Background(), "GET", partner+"/account/login/auth", nil, nil)
		s.Close()
		if !loop {
			if err != nil || calls != 2 {
				t.Fatalf("allowed callback changed: calls=%d err=%v", calls, err)
			}
			continue
		}
		detail := FailureDetailOf(failureAtStage("account_sso", err, true))
		if calls != 8 || detail == nil || detail.Redirect == nil || detail.Redirect.Reason != "hop_limit" || detail.Redirect.Hop != 8 {
			t.Fatal("redirect loop not bounded/diagnosed")
		}
	}
}
