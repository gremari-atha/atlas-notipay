package tests

import (
	"atlas-notipay/internal/provider"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMidtransContractV1CreateOrderLookupAndErrors(t *testing.T) {
	_, c, secret := integrationPaymentOwner(t)
	call := func(method, path, key, input string, want int) map[string]any {
		t.Helper()
		r, _ := http.NewRequest(method, c.base+path, strings.NewReader(input))
		r.Header.Set("Authorization", "Bearer "+secret)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		res, err := c.http.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var body map[string]any
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Fatalf("%s %s: want %d got %d: %v", method, path, want, res.StatusCode, body)
		}
		if body["data"] != nil || body["error"] != nil {
			t.Fatalf("old integration envelope: %v", body)
		}
		return body
	}
	input := `{"order_id":"ORDER-1","merchant_code":"toko-01_A","amount":25000,"mode":"qris_payload"}`
	p := call("POST", "/api/v1/transactions", "intent-1", input, 201)
	if p["status_code"] != "201" || p["gross_amount"] != "25000.00" || p["payment_type"] != "qris" || p["transaction_id"] == "" || p["merchant_id"] == "" {
		t.Fatalf("wrong create response: %v", p)
	}
	retry := call("POST", "/api/v1/transactions", "intent-1", input, 200)
	if retry["transaction_id"] != p["transaction_id"] {
		t.Fatal("retry made another payment")
	}
	read := call("GET", "/api/v1/orders/ORDER-1/status", "", "", 200)
	if read["transaction_id"] != p["transaction_id"] {
		t.Fatal("order lookup mismatch")
	}
	conflict := call("POST", "/api/v1/transactions", "intent-2", input, 409)
	if conflict["status_code"] != "409" || conflict["atlas"].(map[string]any)["error_code"] != "order_id_conflict" {
		t.Fatalf("wrong conflict: %v", conflict)
	}
	missing := call("GET", "/api/v1/orders/missing/status", "", "", 404)
	if missing["request_id"] == "" {
		t.Fatal("missing request identifier")
	}
	call("POST", "/api/v1/transactions", "missing-order", `{"merchant_code":"toko-01_A","amount":25000,"mode":"qris_payload"}`, 400)
	legacy := `{"merchant_code":"toko-01_A","amount":24000,"mode":"qris_payload"}`
	c.call("POST", "/api/v1/dashboard/transactions", legacy, 400) // A key is still mandatory.
	internal := paymentCall(t, c, "pre-change", map[string]any{"merchant_code": "toko-01_A", "amount": 24000, "mode": "qris_payload"}, 201)["data"].(map[string]any)
	old := call("POST", "/api/v1/transactions", "pre-change", legacy, 200)
	if old["transaction_id"] != internal["id"] || old["order_id"] != nil {
		t.Fatal("historical retry fabricated an order or payment")
	}
	call("POST", "/api/v1/transactions", "pre-change", `{"merchant_code":"toko-01_A","amount":24001,"mode":"qris_payload"}`, 409)
}

func TestMidtransContractSettlementTimeMatchesListRetryAndImmutableWebhook(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	input := `{"order_id":"ORDER-SETTLED","merchant_code":"toko-01_A","amount":25000,"mode":"qris_payload"}`
	wire := func(method, path, key, body string) map[string]any {
		t.Helper()
		r, _ := http.NewRequest(method, c.base+path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+secret)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		res, err := c.http.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var result map[string]any
		if json.NewDecoder(res.Body).Decode(&result) != nil || res.StatusCode >= 400 {
			t.Fatalf("wire: %d %v", res.StatusCode, result)
		}
		return result
	}
	created := wire("POST", "/api/v1/transactions", "settled", input)
	id := created["transaction_id"].(string)
	internal := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)
	connection := internal["connection"].(map[string]any)["id"].(string)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(internal, connection, "wire-payment-id")}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	detail := wire("GET", "/api/v1/transactions/"+id, "", "")
	if detail["transaction_status"] != "settlement" || detail["settlement_time"] == nil {
		t.Fatalf("missing confirmation: %v", detail)
	}
	for _, got := range []map[string]any{wire("GET", "/api/v1/orders/ORDER-SETTLED/status", "", ""), wire("POST", "/api/v1/transactions", "settled", input), wire("GET", "/api/v1/transactions?status=success", "", "")["items"].([]any)[0].(map[string]any)} {
		if got["settlement_time"] != detail["settlement_time"] || got["transaction_id"] != id || got["gross_amount"] != detail["gross_amount"] {
			t.Fatal("inconsistent settlement projection")
		}
	}
	var event []byte
	if err := f.pool.QueryRow(context.Background(), `SELECT body FROM payment_events WHERE payment_id=$1 AND status_version=2`, id).Scan(&event); err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	_ = json.Unmarshal(event, &body)
	if body["contract_version"] != float64(2) || body["transaction_id"] != id || body["transaction_status"] != "settlement" || body["settlement_time"] != detail["settlement_time"] || body["payment"] != nil {
		t.Fatalf("wrong webhook: %s", event)
	}
}
