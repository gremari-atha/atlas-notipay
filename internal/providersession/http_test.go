package providersession_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"atlas-notipay/internal/providersession"
)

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

func TestUnsupportedProviderCannotAuthenticateRefreshOrDecode(t *testing.T) {
	for _, name := range []string{"shopeepay", "unknown", ""} {
		h := providersession.HTTP{TestBaseURL: "http://127.0.0.1:1"}
		if _, err := h.Start(context.Background(), providersession.Input{Provider: name, Phone: "081234567890"}); providersession.Code(err) != "invalid_request" {
			t.Fatal("unsupported start")
		}
		s := providersession.Session{Version: 1, Provider: name, AccessToken: "a", RefreshToken: "r"}
		if _, err := h.Step(context.Background(), s, "verify", providersession.Input{OTP: "123456"}); providersession.Code(err) != "invalid_request" {
			t.Fatal("unsupported step")
		}
		if _, err := h.Refresh(context.Background(), s); providersession.Code(err) != "reauth_required" {
			t.Fatal("unsupported refresh")
		}
		if _, err := providersession.Decode(providersession.Encode(s), name); err == nil {
			t.Fatal("unsupported session decoded")
		}
	}
	if _, err := providersession.Decode("raw-legacy-token", "gopay"); err == nil {
		t.Fatal("raw token accepted")
	}
}

func TestGoPayRefreshOutageDoesNotMeanLogout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer server.Close()
	_, err := (providersession.HTTP{TestBaseURL: server.URL}).Refresh(context.Background(), providersession.Session{Provider: "gopay", RefreshToken: "r"})
	if providersession.Code(err) != "temporary_failure" {
		t.Fatal("outage became logout")
	}
}
