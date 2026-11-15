package tests

import (
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider/shopeepay"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const shopeeTerminal = `{"code":0,"data":{"last_position":"same","total":"1","totalNetSales":"1","totalCompletedCount":"1"}}`

func shopeeWorker(t *testing.T, f *identityFixture, endpoint string) *payment.Worker {
	t.Helper()
	credentials, err := merchant.New(f.pool, fixtureEncryptionKey)
	if err != nil {
		t.Fatal(err)
	}
	return payment.NewWorker(payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }), credentials, shopeepay.HTTP{Endpoint: endpoint}, payment.WorkerConfig{Concurrency: 1})
}

func shopeeRecord(p map[string]any, id, outlet string) map[string]any {
	at, _ := time.Parse(time.RFC3339Nano, p["created_at"].(string))
	total := int64(p["total"].(float64))
	// Fixed test totals are five digits; this is a fixture formatter, not a parser.
	amount := fmt.Sprintf("%d.%03d", total/1000, total%1000)
	return map[string]any{"transactionId": id, "merchantId": 19749191, "storeId": 22926336, "storeName": outlet, "amount": amount, "status": 3, "createTime": at.Unix() + 1, "paymentMethod": 80058001, "transactionType": 1, "service": 1}
}

func writeShopeeList(w http.ResponseWriter, records ...map[string]any) {
	_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"list": records, "next_position": "same", "totalNetSales": "1"}})
}

func TestShopeeHTTPSettlesOnceAndUpdatesPayerAfterRestart(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "shopee@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"], config["outlet_filter"] = 7, 7, "Toko Atlas"
	m := c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "shopee", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	var current atomic.Value
	current.Store(p)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Data struct {
				Cursor string `json:"next_position"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		if request.Data.Cursor != "" {
			_, _ = io.WriteString(w, shopeeTerminal)
			return
		}
		writeShopeeList(w, shopeeRecord(current.Load().(map[string]any), "000900719925474099312345", "Toko Atlas"))
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := shopeeWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	id := p["id"].(string)
	got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)
	if got["status"] != "success" {
		t.Fatalf("real HTTP adapter failed to settle fixture: %v", got)
	}
	evidence := got["provider_evidence"].(map[string]any)
	if evidence["id"] != "000900719925474099312345" || evidence["connection_id"] != connection || evidence["raw_status"] != "3" || evidence["time_precision"] != "1s" || evidence["provenance"].(map[string]any)["kind"] != "provider_http" {
		t.Fatalf("lost minimum evidence: %v", evidence)
	}
	path := strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
	public := c.call("GET", "/api/v1/public/payments/"+path, "", 200)["data"].(map[string]any)
	if public["status"] != "success" || public["qris_payload"] != "" || public["provider_evidence"] != nil {
		t.Fatalf("payer did not receive private-safe success: %v", public)
	}
	f.restart()
	c.base = f.server.URL
	if err := shopeeWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(874) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("fee must be 126 exactly once: %v", credits)
	}
	// Same account token rotation preserves the connection's consumed-ID namespace.
	user := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	sealFixtureConnection(t, f, user, connection, "rotated-same-account")
	f.h.sql(`UPDATE provider_connections SET credential_version=credential_version+1,status='untested'`)
	p2 := paymentCall(t, c, "reuse", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	current.Store(p2) // Even an otherwise eligible replay must not consume the ID again.
	f.clock.Add(int64(10 * time.Second))
	if err := shopeeWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.call("GET", "/api/v1/dashboard/transactions/"+p2["id"].(string), "", 200)["data"].(map[string]any)["status"] != "pending" {
		t.Fatal("token rotation released a consumed provider ID")
	}
	f.clock.Add(int64(7 * 24 * time.Hour))
	if err := shopeeWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	retentionPoll(t, f)
	c.call("POST", "/api/v1/auth/login", `{"email":"shopee@example.test","password":"correct horse battery staple"}`, 200)
	got = c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)
	if got["provider_evidence"].(map[string]any)["id"] != "000900719925474099312345" || got["connection"].(map[string]any)["diagnostic"] != nil {
		t.Fatal("retention must clear diagnostics without deleting minimum payment evidence")
	}
}

func TestShopeeUnknownEvidenceIsDiagnosedWithoutLeakingResponseSecrets(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "shopee-unknown@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "unknown", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Data struct {
				Cursor string `json:"next_position"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Data.Cursor != "" {
			_, _ = io.WriteString(w, shopeeTerminal)
			return
		}
		record := shopeeRecord(p, "private-record-id", "private-name")
		record["status"] = 4
		record["amount"] = "15000.00"
		record["phone"] = "+6281234567890"
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "msg": "private-provider-token", "token": "private-provider-token", "data": map[string]any{"list": []any{record}, "next_position": "same"}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := shopeeWorker(t, f, server.URL)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if got["status"] != "pending" {
		t.Fatal("unknown evidence settled")
	}
	if got["connection"] == nil || got["connection"].(map[string]any)["diagnostic"] == nil {
		t.Fatal("transaction detail must expose the safe connection condition")
	}
	assertRegistrationBonus(t, c)
	read := func() map[string]any {
		return c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
	}
	conn := read()
	if conn["diagnostic_state"] != "available" || conn["diagnostic"] == nil {
		t.Fatalf("missing safe diagnostic: %v", conn)
	}
	diagnostic := conn["diagnostic"].(map[string]any)
	a := atlasAdmin(t, f)
	ops := a.call("GET", "/api/v1/admin/operations/connections?q="+connection, "", 200)["data"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if jsonInput(ops["diagnostic"].(map[string]any)) != jsonInput(diagnostic) || ops["diagnostic"].(map[string]any)["source"] != "shopeepay_http" || ops["last_checked_at"] != conn["last_checked_at"] || ops["last_success_at"] == nil {
		t.Fatalf("Admin must inspect the same worker diagnostic, not invented live results: %v", ops)
	}
	encoded, _ := json.Marshal(diagnostic)
	for _, secret := range []string{"private-provider-token", "private-record-id", "private-name", "+6281234567890", "msg"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatal("diagnostic reflected a secret or unnecessary identifier")
		}
	}
	if len(encoded) > 8192 || !strings.Contains(string(encoded), "amount_invalid") || !strings.Contains(string(encoded), "status_unknown") {
		t.Fatalf("diagnostic must be bounded and actionable: %s", encoded)
	}
	captured := conn["diagnostic_recorded_at"]
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if read()["diagnostic_recorded_at"] != captured {
		t.Fatal("identical snapshots must not accumulate or reset retention")
	}
	// The independent cleanup job also runs with no active connection.
	f.clock.Add(int64(7 * 24 * time.Hour))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	c.call("POST", "/api/v1/auth/login", `{"email":"shopee-unknown@example.test","password":"correct horse battery staple"}`, 200)
	retentionPoll(t, f)
	conn = read()
	if conn["diagnostic_state"] != "expired" || conn["diagnostic"] != nil {
		t.Fatalf("raw diagnostics outlived retention: %v", conn)
	}
	other := verifiedOwner(t, f, "shopee-other@example.test")
	other.call("GET", "/api/v1/provider-connections/"+connection, "", 404)
}

func TestShopeeHTTPRequiresExactOutletAmountChannelAndCompleteSearch(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "shopee-filter@example.test")
	config := merchantInput()
	config["outlet_filter"] = "Toko Atlas"
	c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)
	p := paymentCall(t, c, "filter", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	const stuckPagination = "stuck_pagination"
	var scenario atomic.Value
	scenario.Store("outlet_prefix")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Data struct {
				Cursor string `json:"next_position"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Data.Cursor != "" && scenario.Load() != stuckPagination {
			_, _ = io.WriteString(w, shopeeTerminal)
			return
		}
		record := shopeeRecord(p, "same-record", "Toko Atlas")
		switch scenario.Load().(string) {
		case "outlet_prefix":
			record["storeName"] = "Toko Atlas extra"
		case "missing_outlet":
			delete(record, "storeName")
		case "wrong_amount":
			record["amount"] = "1.000"
		case "wrong_channel":
			record["paymentMethod"] = 1
		case "processing":
			record["status"] = 1
		case "failed":
			record["status"] = 5
			// Stuck pagination has a valid candidate but repeats the same ID/cursor.
		}
		writeShopeeList(w, record)
	}))
	defer server.Close()
	worker := shopeeWorker(t, f, server.URL)
	for _, name := range []string{"outlet_prefix", "missing_outlet", "wrong_amount", "wrong_channel", "processing", "failed", stuckPagination} {
		scenario.Store(name)
		f.clock.Add(int64(10 * time.Second))
		if err := worker.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
		got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
		if got["status"] != "pending" {
			t.Fatalf("invalid/partial evidence settled in scenario %s", name)
		}
	}
	assertRegistrationBonus(t, c)
	scenario.Store("valid_complete")
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)["status"] != "success" {
		t.Fatal("valid exact evidence failed after incomplete search recovered")
	}
}

func TestShopeeHTTPLateVisibilityPreservesExclusiveFinality(t *testing.T) {
	for _, scenario := range []string{"visible_in_checking_window", "visible_at_checking_end", "paid_at_expiry"} {
		t.Run(scenario, func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "shopee-time@example.test")
			c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
			p := paymentCall(t, c, "time", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
			var visible atomic.Bool
			var responded atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Data struct {
						Cursor string `json:"next_position"`
					} `json:"data"`
				}
				_ = json.NewDecoder(r.Body).Decode(&req)
				if !visible.Load() || req.Data.Cursor != "" {
					_, _ = io.WriteString(w, shopeeTerminal)
					return
				}
				record := shopeeRecord(p, "late-visible", "Toko Atlas")
				if scenario == "paid_at_expiry" {
					at, _ := time.Parse(time.RFC3339Nano, p["expires_at"].(string))
					record["createTime"] = at.Unix()
				}
				writeShopeeList(w, record)
				if scenario == "visible_at_checking_end" && !responded.Swap(true) {
					at, _ := time.Parse(time.RFC3339Nano, p["checking_ends_at"].(string))
					f.clock.Store(at.UnixNano())
				}
			}))
			defer server.Close()
			worker := shopeeWorker(t, f, server.URL)
			f.clock.Add(int64(10 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			expiry, _ := time.Parse(time.RFC3339Nano, p["expires_at"].(string))
			f.clock.Store(expiry.Add(time.Second).UnixNano())
			if err := payment.New(f.pool, "", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }).AdvanceDeadlines(context.Background(), 10); err != nil {
				t.Fatal(err)
			}
			visible.Store(true)
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			status := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)["status"]
			if scenario == "visible_in_checking_window" {
				if status != "success" {
					t.Fatal("timely payment appearing in checking window was lost")
				}
			} else {
				if status == "success" {
					t.Fatal("exclusive time boundary reopened settlement")
				}
				at, _ := time.Parse(time.RFC3339Nano, p["checking_ends_at"].(string))
				f.clock.Store(at.UnixNano())
				if err := payment.New(f.pool, "", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }).AdvanceDeadlines(context.Background(), 10); err != nil {
					t.Fatal(err)
				}
				if err := worker.Poll(context.Background()); err != nil {
					t.Fatal(err)
				}
				if c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)["status"] != "expired" {
					t.Fatal("final expiry changed")
				}
				assertRegistrationBonus(t, c)
			}
		})
	}
}

func TestShopeeHTTPFailureReadinessAndBackoffUseObservedApplicationCode(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		status                          int
		body, connectionStatus, failure string
	}{
		{"observed_rejection", 200, `{"code":200020,"msg":"private-provider-token"}`, "credentials_rejected", "credential_rejected"},
		{"unknown_http", 401, `{"code":200020}`, "temporary_failure", "unclassified"},
		{"outage", 503, `{"msg":"private-provider-token"}`, "temporary_failure", "temporary"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "shopee-health@example.test")
			m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
			connection := m["connection"].(map[string]any)["id"].(string)
			paymentCall(t, c, "health", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)
			var calls atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			worker := shopeeWorker(t, f, server.URL)
			f.clock.Add(int64(10 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			conn := c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
			if conn["status"] != tc.connectionStatus || conn["last_failure"] != tc.failure {
				t.Fatalf("wrong readiness: %v", conn)
			}
			newStatus := 201
			if tc.failure == "credential_rejected" {
				newStatus = 409
			}
			paymentCall(t, c, "new", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, newStatus)
			f.clock.Add(int64(9 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			if calls.Load() != 1 {
				t.Fatal("backoff ignored")
			}
			f.clock.Add(int64(time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			want := int64(2)
			if tc.failure == "credential_rejected" {
				want = 1
			}
			if calls.Load() != want {
				t.Fatal("credential rejection retried or transient failure not retried")
			}
		})
	}
}
