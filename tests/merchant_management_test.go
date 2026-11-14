package tests

import (
	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func sharedMerchantInput(code, connection string) map[string]any {
	input := merchantInput()
	input["code"] = code
	input["connection_id"] = connection
	delete(input, "provider_token")
	return input
}

func TestMerchantManagementCreatesSharedAndSeparateConnections(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "multiple@example.test")
	first := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := first["connection"].(map[string]any)["id"].(string)
	second := c.call("POST", "/api/v1/dashboard/merchants", jsonInput(sharedMerchantInput("second", connection)), 201)["data"].(map[string]any)
	if second["connection"].(map[string]any)["id"] != connection || second["webhook_secret"] != "********" {
		t.Fatalf("shared connection or secret masking lost: %v", second)
	}
	input := merchantInput()
	input["code"] = "separate"
	third := c.call("POST", "/api/v1/dashboard/merchants", jsonInput(input), 201)["data"].(map[string]any)
	if third["connection"].(map[string]any)["id"] == connection {
		t.Fatal("new connection was not created")
	}
	if got := len(c.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any)); got != 2 {
		t.Fatalf("want two logical provider accounts, got %d", got)
	}
	f.restart()
	c.base = f.server.URL
	if got := len(c.call("GET", "/api/v1/dashboard/merchants", "", 200)["data"].([]any)); got != 3 {
		t.Fatalf("merchants did not survive restart: %d", got)
	}
}

func TestMerchantManagementIsolatesConnectionsAndMutations(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "owner-management@example.test")
	other := verifiedOwner(t, f, "other-management@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	// Even valid IDs belonging to another account or Atlas look missing.
	f.h.sql(`INSERT INTO provider_connections(id,owner_kind,provider,token_encrypted) SELECT 'atlas-fixture','atlas',provider,token_encrypted FROM provider_connections LIMIT 1`)
	for _, id := range []string{connection, "atlas-fixture", "missing"} {
		other.call("POST", "/api/v1/dashboard/merchants", jsonInput(sharedMerchantInput("foreign", id)), 404)
	}
	if got := len(other.call("GET", "/api/v1/dashboard/merchants", "", 200)["data"].([]any)); got != 1 {
		t.Fatal("foreign selection left partial merchant")
	}
	input := sharedMerchantInput("ambiguous", connection)
	input["provider_token"] = "new-token"
	c.call("POST", "/api/v1/dashboard/merchants", jsonInput(input), 400)
	other.call("PATCH", "/api/v1/dashboard/merchants/"+m["id"].(string), `{"name":"foreign"}`, 404)
	other.call("POST", "/api/v1/dashboard/merchants/"+m["id"].(string)+"/archive", `{}`, 404)
}

func TestMerchantManagementLocksSourceChangesAndPreservesSnapshotsAndArchive(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "edits@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	id := m["id"].(string)
	connection := m["connection"].(map[string]any)["id"].(string)
	input := merchantInput()
	input["code"] = "other-connection"
	other := c.call("POST", "/api/v1/dashboard/merchants", jsonInput(input), 201)["data"].(map[string]any)
	p := paymentCall(t, c, "before-edit", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	state := c.call("GET", "/api/v1/dashboard/merchants/"+id, "", 200)["data"].(map[string]any)
	if state["has_active_payments"] != true || state["configuration_ready"] != true {
		t.Fatalf("missing readiness/active configuration projection: %v", state)
	}
	for _, patch := range []string{`{"outlet_filter":"Cabang"}`, jsonInput(map[string]any{"connection_id": other["connection"].(map[string]any)["id"]}), `{"qris_payload":"00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0164120002zh0102店铺6304F8E8"}`} {
		failure := c.call("PATCH", "/api/v1/dashboard/merchants/"+id, patch, 409)["error"].(map[string]any)
		if failure["code"] != "merchant_has_active_payments" {
			t.Fatalf("wrong active edit error: %v", failure)
		}
	}
	c.call("PATCH", "/api/v1/dashboard/merchants/"+id, `{"code":"replacement"}`, 409)
	c.call("PATCH", "/api/v1/dashboard/merchants/"+id, `{"name":"New name","whatsapp":"081399999999","unique_code_min":7,"unique_code_max":7}`, 200)
	after := paymentCall(t, c, "after-edit", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	if after["merchant_name"] != "New name" || after["whatsapp"] != "+6281399999999" || after["total"] != float64(1007) {
		t.Fatalf("new snapshot not updated: %v", after)
	}
	old := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if old["merchant_name"] != "Toko Atlas" || old["whatsapp"] != "+6281234567890" {
		t.Fatalf("history rewritten: %v", old)
	}
	c.call("POST", "/api/v1/dashboard/merchants/"+id+"/archive", `{}`, 200)
	c.call("POST", "/api/v1/dashboard/merchants/"+other["id"].(string)+"/archive", `{}`, 200)
	c.call("GET", "/api/v1/dashboard", "", 200)
	paymentCall(t, c, "archived", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 409)
	c.call("POST", "/api/v1/dashboard/merchants", jsonInput(merchantInput()), 409)
	// Archive must not remove active work. Both snapshots still settle together.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "old"), evidenceRecord(after, connection, "new")}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, payment := range []map[string]any{p, after} {
		if got := c.call("GET", "/api/v1/dashboard/transactions/"+payment["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "success" {
			t.Fatalf("archived active payment not settled: %v", got)
		}
	}
	c.call("PATCH", "/api/v1/dashboard/merchants/"+id, `{"outlet_filter":"Cabang"}`, 200)
	moved := c.call("PATCH", "/api/v1/dashboard/merchants/"+id, jsonInput(map[string]any{"connection_id": other["connection"].(map[string]any)["id"], "qris_payload": "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0164120002zh0102店铺6304F8E8"}), 200)["data"].(map[string]any)
	if moved["connection"].(map[string]any)["id"] == connection {
		t.Fatal("final payments kept source locked")
	}
	history := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if history["connection"].(map[string]any)["id"] != connection || history["qris_payload"] != p["qris_payload"] {
		t.Fatal("source change rewrote historical payment")
	}
}

func TestMerchantManagementSharesPollingAmountsAndExactOutletFilters(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "sharing@example.test")
	input := merchantInput()
	input["unique_code_min"] = 0
	input["unique_code_max"] = 0
	m := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	input = sharedMerchantInput("filtered", connection)
	input["outlet_filter"] = "Cabang"
	input["unique_code_min"] = 1
	input["unique_code_max"] = 1
	c.call("POST", "/api/v1/dashboard/merchants", jsonInput(input), 201)
	p1 := paymentCall(t, c, "shared-first", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	// Distinct principals/codes still collide on Total pembayaran, not on code.
	failure := paymentCall(t, c, "shared-collision", map[string]any{"merchant_code": "filtered", "amount": 999}, 409)["error"].(map[string]any)
	if failure["code"] != "amount_unavailable" {
		t.Fatalf("cross-Merchant collision accepted: %v", failure)
	}
	p2 := paymentCall(t, c, "shared-second", map[string]any{"merchant_code": "filtered", "amount": 1000}, 201)["data"].(map[string]any)
	var calls atomic.Int64
	var exact atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var request provider.Request
		_ = json.NewDecoder(r.Body).Decode(&request)
		if request.ConnectionID != connection {
			t.Error("polling used another connection")
		}
		all := evidenceRecord(p1, connection, "no-outlet")
		all.OutletName = ""
		wrong := evidenceRecord(p2, connection, "substring")
		wrong.OutletName = "Cabang Tambahan"
		missing := evidenceRecord(p2, connection, "missing")
		missing.OutletName = ""
		records := []provider.Record{all, wrong, missing}
		if exact.Load() {
			match := evidenceRecord(p2, connection, "exact")
			match.OutletName = "Cabang"
			records = append(records, match)
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: records})
	}))
	defer server.Close()
	worker := settlementWorker(t, f, server.URL)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("want one shared fetch, got %d", calls.Load())
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+p1["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "success" {
		t.Fatal("empty filter did not accept missing outlet")
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+p2["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "pending" {
		t.Fatal("filter accepted substring/missing outlet")
	}
	exact.Store(true)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+p2["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "success" {
		t.Fatal("exact outlet not accepted")
	}
	// Readiness and connection membership come from Go, not UI inference.
	conn := c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
	if codes, ok := conn["merchant_codes"].([]any); !ok || len(codes) != 2 {
		t.Fatalf("shared connection membership missing: %v", conn)
	}
}

func TestMerchantManagementSourceEditAndCreationSerialize(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "edit-race@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	id := m["id"].(string)
	for i := range 6 {
		// Start both externally visible operations together. Either edit wins and
		// creation snapshots it, or creation wins and edit must conflict.
		start := make(chan struct{})
		type result struct {
			status int
			body   map[string]any
			err    error
		}
		out := make(chan result, 2)
		for _, edit := range []bool{true, false} {
			go func() {
				<-start
				method, path, body := "POST", "/api/v1/dashboard/transactions", `{"merchant_code":"toko-01_A","amount":1000}`
				if edit {
					method, path, body = "PATCH", "/api/v1/dashboard/merchants/"+id, fmt.Sprintf(`{"outlet_filter":"Outlet-%d"}`, i)
				}
				r, _ := http.NewRequest(method, c.base+path, strings.NewReader(body))
				r.Header.Set("Origin", "http://atlas.example.test")
				r.Header.Set("Content-Type", "application/json")
				r.Header.Set("Idempotency-Key", fmt.Sprintf("race-%d", i))
				response, err := c.http.Do(r)
				if err != nil {
					out <- result{err: err}
					return
				}
				defer response.Body.Close()
				var decoded map[string]any
				err = json.NewDecoder(response.Body).Decode(&decoded)
				out <- result{response.StatusCode, decoded, err}
			}()
		}
		close(start)
		var editStatus int
		var p map[string]any
		for range 2 {
			r := <-out
			if r.err != nil {
				t.Fatal(r.err)
			}
			if r.status == 201 {
				p = r.body["data"].(map[string]any)
			} else {
				editStatus = r.status
			}
		}
		if p == nil || (editStatus != 200 && editStatus != 409) {
			t.Fatalf("unexpected race outcome: payment=%v edit=%d", p, editStatus)
		}
		if editStatus == 200 && p["outlet_filter"] != fmt.Sprintf("Outlet-%d", i) {
			t.Fatalf("edit succeeded alongside stale source snapshot: %v", p)
		}
		f.clock.Add(int64(18 * time.Minute))
		if err := payment.New(f.pool, "", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }).AdvanceDeadlines(context.Background(), 100); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMerchantManagementTokenRotationRetriesWithoutClaimingRecoveryOrReusingEvidence(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "rotation-management@example.test")
	input := merchantInput()
	input["unique_code_min"] = 0
	input["unique_code_max"] = 0
	m := c.call("POST", "/api/v1/onboarding", jsonInput(input), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	path := "/api/v1/provider-connections/" + connection
	c.call("POST", "/api/v1/dashboard/merchants", jsonInput(sharedMerchantInput("shared-rotation", connection)), 201)
	p := paymentCall(t, c, "consumed-before-rotation", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	var stage atomic.Int64
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var request provider.Request
		_ = json.NewDecoder(r.Body).Decode(&request)
		if stage.Load() == 1 {
			w.WriteHeader(401)
			return
		}
		if stage.Load() > 1 && request.Credential != "rotated-same-account" {
			t.Error("worker did not use new encrypted credential")
		}
		id := "consumed-id"
		if stage.Load() == 3 {
			id = "new-id"
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, id)}})
	}))
	defer server.Close()
	worker := settlementWorker(t, f, server.URL)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	p = paymentCall(t, c, "active-during-rotation", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	stage.Store(1)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	before := c.call("GET", path, "", 200)["data"].(map[string]any)
	if before["status"] != "credentials_rejected" {
		t.Fatalf("rejection not recorded: %v", before)
	}
	for _, code := range []string{"toko-01_A", "shared-rotation"} {
		failure := paymentCall(t, c, "rejected-"+code, map[string]any{"merchant_code": code, "amount": 2000}, 409)["error"].(map[string]any)
		if failure["code"] != "merchant_not_ready" {
			t.Fatalf("credential rejection did not block every sharing Merchant: %v", failure)
		}
	}
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatal("rejected credential retried")
	}
	other := verifiedOwner(t, f, "foreign-rotation@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	other.call("POST", path+"/token", `{"provider_token":"rotated-same-account","same_account_confirmed":true}`, 404)
	for _, body := range []string{`{"provider_token":"different-account","same_account_confirmed":false}`, `{"provider_token":"rotated-same-account"}`, `{"provider_token":"bad\nheader","same_account_confirmed":true}`, `{"provider_token":" ","same_account_confirmed":true}`} {
		c.call("POST", path+"/token", body, 400)
	}
	c.call("POST", path+"/token", `{"provider_token":"rotated-same-account","same_account_confirmed":true}`, 200)
	rotated := c.call("GET", path, "", 200)["data"].(map[string]any)
	if rotated["id"] != connection || rotated["status"] != "untested" || rotated["last_checked_at"] != before["last_checked_at"] || rotated["token"] != "********" || calls.Load() != 2 {
		t.Fatalf("saving token claimed recovery/contacted provider/leaked token: %v", rotated)
	}
	paymentCall(t, c, "reopened-shared", map[string]any{"merchant_code": "shared-rotation", "amount": 2000}, 201)
	stage.Store(2)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatal("rotation did not reopen active job immediately")
	}
	got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if got["status"] != "pending" {
		t.Fatal("rotation released previously consumed provider identity")
	}
	if conn := c.call("GET", path, "", 200)["data"].(map[string]any); conn["status"] != "healthy" {
		t.Fatal("real successful access did not restore health")
	}
	stage.Store(3)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	got = c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if got["status"] != "success" {
		t.Fatal("active payment did not settle after rotation")
	}
	f.restart()
	c.base = f.server.URL
	if got := len(c.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any)); got != 1 {
		t.Fatal("rotation created a new namespace")
	}
}

func TestMerchantManagementRotationFencesInFlightAndVerifyingStillLocksSource(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "rotation-fence@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "inflight", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "inflight")}})
	}))
	defer server.Close()
	worker := settlementWorker(t, f, server.URL, 1)
	f.clock.Add(int64(10 * time.Second))
	done := make(chan error, 1)
	go func() { done <- worker.Poll(context.Background()) }()
	<-entered
	c.call("POST", "/api/v1/provider-connections/"+connection+"/token", `{"provider_token":"new-token","same_account_confirmed":true}`, 200)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "pending" {
		t.Fatal("old worker committed after rotation")
	}
	// The payment deadline is not the end of the active checking window.
	f.clock.Add(int64(15 * time.Minute))
	lifecycle := payment.New(f.pool, "", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := lifecycle.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	c.call("PATCH", "/api/v1/dashboard/merchants/"+m["id"].(string), `{"outlet_filter":"changed"}`, 409)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "success" {
		t.Fatal("fresh credential could not settle verifying payment")
	}
}

func TestMerchantManagementRequiresEligibleSessionAndOriginButNotPaymentCredit(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "management-guards@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	id := m["id"].(string)
	connection := m["connection"].(map[string]any)["id"].(string)
	ops := []struct{ method, path, body string }{
		{"POST", "/api/v1/dashboard/merchants", jsonInput(sharedMerchantInput("guarded", connection))},
		{"PATCH", "/api/v1/dashboard/merchants/" + id, `{"name":"Updated"}`},
		{"POST", "/api/v1/dashboard/merchants/" + id + "/archive", `{}`},
		{"POST", "/api/v1/provider-connections/" + connection + "/token", `{"provider_token":"new-token","same_account_confirmed":true}`},
	}
	anon := newIdentityClient(t, f.server.URL)
	for _, op := range ops {
		anon.call(op.method, op.path, op.body, 401)
		r, _ := http.NewRequest(op.method, c.base+op.path, strings.NewReader(op.body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://foreign.example.test")
		response, err := c.http.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != 403 {
			t.Fatal("cross-origin mutation accepted")
		}
	}
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='management-guards@example.test'`)
	for _, op := range ops {
		c.call(op.method, op.path, op.body, 403)
	}
	f.h.sql(`UPDATE users SET access_frozen=false,email_verified_at=NULL WHERE email='management-guards@example.test'`)
	for _, op := range ops {
		c.call(op.method, op.path, op.body, 403)
	}
	f.h.sql(`UPDATE users SET email_verified_at=now(),onboarding_completed_at=NULL WHERE email='management-guards@example.test'`)
	for _, op := range ops {
		c.call(op.method, op.path, op.body, 403)
	}
	f.h.sql(`UPDATE users SET onboarding_completed_at=now(),payments_blocked=true WHERE email='management-guards@example.test'; UPDATE credit_accounts SET balance=-100`)
	// Repairing configuration and stopping new payments do not require credit or
	// lifting an account payment block. They must remain available for recovery.
	for _, op := range ops {
		status := 200
		if op.path == "/api/v1/dashboard/merchants" {
			status = 201
		}
		c.call(op.method, op.path, op.body, status)
	}
}

func TestMerchantManagementPaginatesPastArchivedHistoryAndConnections(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "management-pages@example.test")
	first := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	// Arrange 100 older archived configurations. They are fixture state only;
	// all pagination and subsequent edits are observed through the HTTP API.
	f.h.sql(`INSERT INTO provider_connections(id,user_id,provider,token_encrypted,created_at) SELECT 'history-connection-'||i,c.user_id,c.provider,c.token_encrypted,now()-interval '1 day' FROM provider_connections c CROSS JOIN generate_series(1,100) i;
	INSERT INTO merchants(id,user_id,name,code,qris_payload,connection_id,whatsapp,webhook_secret_encrypted,archived_at,created_at) SELECT 'history-merchant-'||i,m.user_id,'History','history-'||i,m.qris_payload,'history-connection-'||i,m.whatsapp,m.webhook_secret_encrypted,now(),now()-interval '1 day' FROM merchants m CROSS JOIN generate_series(1,100) i;`)
	for _, resource := range []string{"dashboard/merchants", "provider-connections"} {
		page := c.call("GET", "/api/v1/"+resource, "", 200)["data"].([]any)
		if len(page) != 100 {
			t.Fatalf("first page should be bounded to 100: %d", len(page))
		}
		last := page[len(page)-1].(map[string]any)["id"].(string)
		next := c.call("GET", "/api/v1/"+resource+"?after="+last, "", 200)["data"].([]any)
		if len(next) != 1 {
			t.Fatalf("older archives hid current %s: got next page %d", resource, len(next))
		}
		want := first["id"]
		if resource == "provider-connections" {
			want = first["connection"].(map[string]any)["id"]
		}
		if next[0].(map[string]any)["id"] != want {
			t.Fatalf("wrong continuation: %v", next)
		}
		if items := c.call("GET", "/api/v1/"+resource+"?after=missing", "", 200)["data"].([]any); len(items) != 0 {
			t.Fatal("unknown cursor replayed the first page")
		}
	}
}
