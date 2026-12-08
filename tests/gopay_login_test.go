package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/providersession"
)

func TestProviderSessionGoPayOTPEncryptedRestartReconnectAndAdmin(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "gopay-otp@example.test")
	var starts, exchanges atomic.Int32
	var account atomic.Int32
	account.Store(11)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/goid/login/request":
			starts.Add(1)
			fmt.Fprint(w, `{"success":true,"data":{"otp_token":"secret-challenge"}}`)
		case "/goid/token":
			exchanges.Add(1)
			fmt.Fprint(w, `{"access_token":"secret-access","refresh_token":"secret-refresh"}`)
		case "/v1/users/me":
			fmt.Fprintf(w, `{"user":{"id":%d}}`, account.Load())
		case "/v1/merchants/search":
			fmt.Fprint(w, `{"success":true,"total":2,"hits":[{"id":"m1","merchant_name":"Fixture first"},{"id":"m2","outlet_name":"Fixture second"}]}`)
		default:
			t.Error("unexpected provider path")
			w.WriteHeader(500)
		}
	}))
	defer server.Close()
	in := `{"provider":"gopay","phone":"081234567890"}`
	bind := func() { f.merchants.SetProviderHTTP(providersession.HTTP{TestBaseURL: server.URL}) }
	bind()
	a := providerAuthCall(t, c, "/api/v1/provider-auth", "start-otp", in, 200)["data"].(map[string]any)
	providerAuthCall(t, c, "/api/v1/provider-auth", "start-otp", in, 200)
	if starts.Load() != 1 || a["state"] != "awaiting_challenge" {
		t.Fatal("start sent OTP twice")
	}
	providerAuthCall(t, c, "/api/v1/provider-auth", "new-start", in, 429)
	var encrypted []byte
	var actor string
	if err := f.pool.QueryRow(context.Background(), `SELECT encrypted,actor FROM provider_auth_attempts WHERE id=$1`, a["id"]).Scan(&encrypted, &actor); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encrypted), "secret-challenge") {
		t.Fatal("plaintext challenge persisted")
	}
	other := verifiedOwner(t, f, "gopay-otp-other@example.test")
	providerAuthCall(t, other, "/api/v1/provider-auth/"+a["id"].(string)+"/verify", "", `{"otp":"123456"}`, 404)
	f.restart()
	c.base = f.server.URL
	bind()
	path := "/api/v1/provider-auth/" + a["id"].(string)
	verified := providerAuthCall(t, c, path+"/verify", "", `{"otp":"123456"}`, 200)["data"].(map[string]any)
	if verified["state"] != "selecting_merchant" || verified["connection_id"] != nil {
		t.Fatal("auto-selected outlet")
	}
	if strings.Contains(fmt.Sprint(verified), "secret-") {
		t.Fatal("provider secret leaked")
	}
	replayed := providerAuthCall(t, c, path+"/verify", "", `{"otp":"123456"}`, 200)["data"].(map[string]any)
	if replayed["failure"] != "invalid_request" || replayed["state"] != "selecting_merchant" {
		t.Fatal("out-of-stage verify changed challenge state")
	}
	if exchanges.Load() != 1 {
		t.Fatal("OTP replayed")
	}
	providerAuthCall(t, c, path+"/select_merchant", "", `{"merchant_id":"foreign"}`, 200)
	f.restart()
	c.base = f.server.URL
	bind()
	complete := providerAuthCall(t, c, path+"/select_merchant", "", `{"merchant_id":"m2"}`, 200)["data"].(map[string]any)
	if complete["state"] != "complete" {
		t.Fatal("OTP login did not complete")
	}
	connection := complete["connection_id"].(string)
	var owner, sourceAccount, sourceMerchant string
	if err := f.pool.QueryRow(context.Background(), `SELECT user_id,provider_account_id,provider_merchant_id,token_encrypted FROM provider_connections WHERE id=$1`, connection).Scan(&owner, &sourceAccount, &sourceMerchant, &encrypted); err != nil {
		t.Fatal(err)
	}
	plain, err := f.merchants.OpenProviderToken(owner, connection, encrypted)
	if err != nil {
		t.Fatal(err)
	}
	session, err := providersession.Decode(plain, "gopay")
	if err != nil || sourceAccount != "11" || sourceMerchant != "m2" || session.RefreshToken != "secret-refresh" || strings.Contains(plain, "secret-challenge") || strings.Contains(plain, `"otp":`) {
		t.Fatal("bad durable session scope or secret lifecycle")
	}
	if err := f.pool.QueryRow(context.Background(), `SELECT encrypted FROM provider_auth_attempts WHERE id=$1`, a["id"]).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encrypted), "secret-") {
		t.Fatal("plaintext attempt")
	}
	config := merchantInput()
	delete(config, "provider_token")
	config["provider"] = "gopay"
	config["connection_id"] = connection
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	// The token obtained by OTP feeds the existing settlement path, not a new
	// matcher or a privileged success override.
	payment := paymentCall(t, c, "gopay-otp-payment", map[string]any{"merchant_code": "toko-01_A", "amount": 25000}, 201)["data"].(map[string]any)
	proof := evidenceRecord(payment, connection, "otp-provider-id")
	proof.Provider = "gopay"
	proof.SourceMerchantID = "m2"
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Provider != "gopay" || req.Credential != "secret-access" || req.SourceMerchantID != "m2" || req.DeviceID == "" {
			t.Error("OTP session not used for scoped feed")
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{proof}})
	}))
	defer feed.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, feed.URL, 1).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+payment["id"].(string), "", 200)["data"].(map[string]any); got["status"] != "success" {
		t.Fatal("OTP session could not settle")
	}
	// Same account and scope preserve the consumption namespace. Another account
	// cannot replace it even when the owner confirms account sameness.
	for i := range 2 {
		f.h.sql(`UPDATE provider_auth_attempts SET created_at=now()-interval '2 minutes'`)
		if i == 1 {
			account.Store(12)
		}
		input := fmt.Sprintf(`{"provider":"gopay","phone":"081234567890","connection_id":%q,"same_account_confirmed":true}`, connection)
		a := providerAuthCall(t, c, "/api/v1/provider-auth", fmt.Sprintf("reconnect-%d", i), input, 200)["data"].(map[string]any)
		p := "/api/v1/provider-auth/" + a["id"].(string)
		providerAuthCall(t, c, p+"/verify", "", `{"otp":"123456"}`, 200)
		status := 200
		if i == 1 {
			status = 400
		}
		r := providerAuthCall(t, c, p+"/select_merchant", "", `{"merchant_id":"m2"}`, status)
		if i == 0 && r["data"].(map[string]any)["connection_id"] != connection {
			t.Fatal("reconnect changed namespace")
		}
	}
	admin := atlasAdmin(t, f)
	account.Store(22)
	platform := providerAuthCall(t, admin, "/api/v1/admin/provider-auth", "admin-otp", in, 200)["data"].(map[string]any)
	p := "/api/v1/admin/provider-auth/" + platform["id"].(string)
	providerAuthCall(t, c, p+"/verify", "", `{"otp":"123456"}`, 401)
	providerAuthCall(t, admin, p+"/verify", "", `{"otp":"123456"}`, 200)
	platform = providerAuthCall(t, admin, p+"/select_merchant", "", `{"merchant_id":"m1"}`, 200)["data"].(map[string]any)
	var kind string
	if err := f.pool.QueryRow(context.Background(), `SELECT owner_kind FROM provider_connections WHERE id=$1 AND user_id IS NULL`, platform["connection_id"]).Scan(&kind); err != nil || kind != "atlas" {
		t.Fatal("Admin scope not platform-owned")
	}
}

func TestProviderSessionGoPayLostExchangeFailsAndCannotResend(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "gopay-lost@example.test")
	var exchanges atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/goid/login/request" {
			fmt.Fprint(w, `{"success":true,"data":{"token":"challenge"}}`)
			return
		}
		exchanges.Add(1)
		close(entered)
		<-release
		w.WriteHeader(503)
	}))
	defer srv.Close()
	f.merchants.SetProviderHTTP(providersession.HTTP{TestBaseURL: srv.URL})
	a := providerAuthCall(t, c, "/api/v1/provider-auth", "lost", `{"provider":"gopay","phone":"081234567890"}`, 200)["data"].(map[string]any)
	path := "/api/v1/provider-auth/" + a["id"].(string) + "/verify"
	done := make(chan map[string]any, 1)
	go func() { done <- providerAuthCall(t, c, path, "", `{"otp":"123456"}`, 200) }()
	<-entered
	providerAuthCall(t, c, path, "", `{"otp":"123456"}`, 429)
	close(release)
	r := (<-done)["data"].(map[string]any)
	if r["state"] != "failed" || r["failure"] != "recovery_required" {
		t.Fatal("ambiguous exchange retryable")
	}
	providerAuthCall(t, c, path, "", `{"otp":"123456"}`, 429)
	if exchanges.Load() != 1 {
		t.Fatal("lost exchange repeated")
	}
}
