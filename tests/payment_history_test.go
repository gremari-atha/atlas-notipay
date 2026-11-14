package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider"
)

func TestPaymentHistoryCombinesFiltersAndKeepsDuplicateReferences(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload","reference_id":"order & 界"}`
	one := integrationPaymentCall(t, c.base, secret, "attempt-one", input, 201)["data"].(map[string]any)
	two := integrationPaymentCall(t, c.base, secret, "attempt-two", input, 201)["data"].(map[string]any)
	integrationPaymentCall(t, c.base, secret, "unrelated", `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload","reference_id":"different"}`, 201)
	// A current Merchant rename must not change the historical projection/filter.
	f.h.sql(`UPDATE merchants SET name='Renamed'`)
	query := url.Values{"merchant_code": {"toko-01_A"}, "status": {"pending"}, "reference_id": {"order & 界"}, "created_from": {one["created_at"].(string)}, "created_before": {one["expires_at"].(string)}}
	for _, base := range []string{"/api/v1/transactions", "/api/v1/dashboard/transactions"} {
		read := func(q url.Values) map[string]any {
			if base == "/api/v1/transactions" {
				return bearerCall(t, c.base, secret, base+"?"+q.Encode(), 200)["data"].(map[string]any)
			}
			return c.call("GET", base+"?"+q.Encode(), "", 200)["data"].(map[string]any)
		}
		page := read(query)
		items := page["items"].([]any)
		if len(items) != 2 || page["next_cursor"] != "" {
			t.Fatalf("duplicate references should return both attempts: %v", page)
		}
		for _, item := range items {
			p := item.(map[string]any)
			if (p["id"] != one["id"] && p["id"] != two["id"]) || p["merchant_name"] != "Toko Atlas" {
				t.Fatalf("filter/snapshot mismatch: %v", p)
			}
		}
		query.Set("id", two["id"].(string))
		if got := read(query)["items"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != two["id"] {
			t.Fatalf("ID must combine with filters: %v", got)
		}
		query.Set("status", "expired")
		if got := read(query)["items"].([]any); len(got) != 0 {
			t.Fatalf("status filter ignored: %v", got)
		}
		query.Del("id")
		query.Set("status", "pending")
	}
}

func TestPaymentHistoryAssociatedEvidenceIsPrivateAndPreservesProviderID(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	m := c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)["merchants"].([]any)[0].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := integrationPaymentCall(t, c.base, secret, "evidence", `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload","reference_id":"private-reference","metadata":{"secret":"owner-only"}}`, 201)["data"].(map[string]any)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "0009007199254740993")}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	read := bearerCall(t, c.base, secret, "/api/v1/transactions/"+p["id"].(string), 200)["data"].(map[string]any)
	proof := read["provider_evidence"].(map[string]any)
	if read["status"] != "success" || proof["id"] != "0009007199254740993" || proof["connection_id"] != connection {
		t.Fatalf("missing authorized proof: %v", proof)
	}
	encoded, _ := json.Marshal(proof)
	for _, forbidden := range []string{"credential", "token", "raw_response", "authorization"} {
		if strings.Contains(strings.ToLower(string(encoded)), forbidden) {
			t.Fatalf("proof leaked %s", forbidden)
		}
	}
	publicPath := "/api/v1/public/payments/" + strings.TrimPrefix(p["payment_url"].(string), "http://atlas.example.test/pay/")
	public := newIdentityClient(t, c.base).call("GET", publicPath, "", 200)["data"].(map[string]any)
	for _, private := range []string{"provider_evidence", "reference_id", "metadata", "fee", "rate_percent", "connection"} {
		if _, ok := public[private]; ok {
			t.Fatalf("private field %s became public", private)
		}
	}
	page := bearerCall(t, c.base, secret, "/api/v1/transactions?status=success", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 1 {
		t.Fatal("success history must remain searchable")
	}
}

func TestPaymentHistoryTimeRangeUsesCreationAndHistoricalMerchant(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	one := integrationPaymentCall(t, c.base, secret, "early", `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload"}`, 201)["data"].(map[string]any)
	f.clock.Add(int64(time.Minute))
	config := merchantInput()
	config["code"] = "other-shop"
	c.call("POST", "/api/v1/dashboard/merchants", jsonInput(config), 201)
	two := integrationPaymentCall(t, c.base, secret, "later", `{"merchant_code":"other-shop","amount":100,"mode":"qris_payload"}`, 201)["data"].(map[string]any)
	for _, tc := range []struct {
		query url.Values
		id    any
	}{
		{url.Values{"created_before": {two["created_at"].(string)}}, one["id"]},
		{url.Values{"created_from": {two["created_at"].(string)}}, two["id"]},
		{url.Values{"merchant_code": {"other-shop"}}, two["id"]},
	} {
		page := bearerCall(t, c.base, secret, "/api/v1/transactions?"+tc.query.Encode(), 200)["data"].(map[string]any)
		items := page["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["id"] != tc.id {
			t.Fatalf("time/Merchant boundary ignored: %v", page)
		}
	}
	f.h.sql(`UPDATE users SET payments_blocked=true; UPDATE merchants SET archived_at=now()`)
	end, _ := time.Parse(time.RFC3339Nano, one["checking_ends_at"].(string))
	f.clock.Store(end.UnixNano())
	worker := payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	for status, want := range map[string]any{"expired": one["id"], "verifying": two["id"]} {
		page := bearerCall(t, c.base, secret, "/api/v1/transactions?status="+status, 200)["data"].(map[string]any)
		items := page["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["id"] != want {
			t.Fatalf("final/checking history mismatch: %v", page)
		}
	}
}

func TestPaymentHistoryBoundsPagesAndDocumentsAllowedMethods(t *testing.T) {
	_, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload"}`
	for i := range 101 {
		integrationPaymentCall(t, c.base, secret, fmt.Sprintf("bounded-%d", i), input, 201)
	}
	for _, limit := range []int{0, 100} {
		query := ""
		want := 50
		if limit != 0 {
			query = fmt.Sprintf("?limit=%d", limit)
			want = limit
		}
		page := bearerCall(t, c.base, secret, "/api/v1/transactions"+query, 200)["data"].(map[string]any)
		if len(page["items"].([]any)) != want || page["next_cursor"] == "" {
			t.Fatal("page size must be bounded with continuation")
		}
	}
	for _, path := range []string{"/api/v1/transactions", "/api/v1/dashboard/transactions"} {
		r, _ := http.NewRequest("DELETE", c.base+path, nil)
		response, err := c.http.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != 405 || response.Header.Get("Allow") != "GET, POST" {
			t.Fatalf("collection must advertise both reads and creates: %d %s", response.StatusCode, response.Header.Get("Allow"))
		}
	}
}

func TestPaymentHistoryRejectsInvalidFiltersAndForeignCursors(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload"}`
	var own map[string]any
	for i := range 3 {
		own = integrationPaymentCall(t, c.base, secret, fmt.Sprintf("own-%d", i), input, 201)["data"].(map[string]any)
	}
	other := verifiedOwner(t, f, "history-other@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	foreign := other.call("POST", apiKeysPath, `{"name":"Other"}`, 201)["data"].(map[string]any)["secret"].(string)
	for i := range 2 {
		integrationPaymentCall(t, c.base, foreign, fmt.Sprintf("foreign-%d", i), input, 201)
	}
	foreignPage := bearerCall(t, c.base, foreign, "/api/v1/transactions?limit=1", 200)["data"].(map[string]any)
	foreignCursor := foreignPage["next_cursor"].(string)
	for _, query := range []string{
		"limit=0", "limit=101", "limit=1.5", "limit=", "limit=1&limit=2", "unknown=1", "status=refunded", "created_from=yesterday",
		"created_from=2026-01-02T00:00:00Z&created_before=2026-01-01T00:00:00Z", "reference_id=%00", "cursor=garbage",
		"cursor=" + url.QueryEscape(foreignCursor), "cursor=" + url.QueryEscape(foreignCursor) + "&status=pending",
	} {
		for _, base := range []string{"/api/v1/transactions", "/api/v1/dashboard/transactions"} {
			var body map[string]any
			if base == "/api/v1/transactions" {
				body = bearerCall(t, c.base, secret, base+"?"+query, 400)
			} else {
				body = c.call("GET", base+"?"+query, "", 400)
			}
			if body["error"].(map[string]any)["code"] != "validation_error" {
				t.Fatalf("unexpected filter error: %v", body)
			}
		}
	}
	if got := bearerCall(t, c.base, foreign, "/api/v1/transactions?id="+own["id"].(string), 200)["data"].(map[string]any)["items"].([]any); len(got) != 0 {
		t.Fatal("ID search leaked another owner")
	}
	bearerCall(t, c.base, foreign, "/api/v1/transactions/"+own["id"].(string), 404)
	c.call("GET", "/api/v1/transactions", "", 401)
	bearerCall(t, c.base, secret, "/api/v1/dashboard/transactions", 401)
	f.h.sql(`UPDATE users SET payments_blocked=true; UPDATE credit_accounts SET balance=-1; UPDATE merchants SET archived_at=now()`)
	page := bearerCall(t, c.base, secret, "/api/v1/transactions?limit=100", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 3 {
		t.Fatal("new-payment restrictions hid history")
	}
	f.h.sql(`UPDATE users SET access_frozen=true`)
	bearerCall(t, c.base, secret, "/api/v1/transactions", 403)
	c.call("GET", "/api/v1/dashboard/transactions", "", 403)
}

func TestPaymentHistoryDetailRetainsOriginalExpiredSnapshotAndDistinguishesReadFailure(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	input := `{"merchant_code":"toko-01_A","amount":25100,"mode":"qris_payload","reference_id":"original-order","metadata":{"private":"not-public"}}`
	original := integrationPaymentCall(t, c.base, secret, "snapshot", input, 201)["data"].(map[string]any)
	f.h.sql(`UPDATE merchants SET name='New name',whatsapp='+6289999999999'; UPDATE global_settings SET rate_percent=1,payment_expiry_seconds=1200`)
	end, _ := time.Parse(time.RFC3339Nano, original["checking_ends_at"].(string))
	f.clock.Store(end.UnixNano())
	worker := payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := worker.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	for _, base := range []string{"/api/v1/transactions/", "/api/v1/dashboard/transactions/"} {
		var body map[string]any
		if base == "/api/v1/transactions/" {
			body = bearerCall(t, c.base, secret, base+original["id"].(string), 200)
		} else {
			body = c.call("GET", base+original["id"].(string), "", 200)
		}
		p := body["data"].(map[string]any)
		for _, field := range []string{"id", "merchant_name", "merchant_code", "whatsapp", "amount", "unique_code", "total", "rate_percent", "fee", "mode", "reference_id", "qris_payload", "payment_url", "expires_at", "checking_ends_at"} {
			if p[field] != original[field] {
				t.Fatalf("historical %s changed", field)
			}
		}
		if p["status"] != "expired" || p["provider_evidence"] != nil {
			t.Fatal("no evidence must remain absent, not fabricated")
		}
	}
	// A failed evidence/detail read must be an error, never an empty proof result.
	f.h.sql(`DROP VIEW payment_details`)
	bearerCall(t, c.base, secret, "/api/v1/transactions/"+original["id"].(string), 503)
	c.call("GET", "/api/v1/dashboard/transactions/"+original["id"].(string), "", 503)
}

func TestPaymentHistoryCursorIsStableAcrossInsertsAndTiedTimestamps(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	var expected []string
	input := `{"merchant_code":"toko-01_A","amount":100,"mode":"qris_payload","reference_id":"shared"}`
	for i := range 5 {
		p := integrationPaymentCall(t, c.base, secret, fmt.Sprintf("original-%d", i), input, 201)["data"].(map[string]any)
		expected = append(expected, p["id"].(string))
	}
	// All five have exactly the same timestamp; ID breaks the tie deterministically.
	sort.Sort(sort.Reverse(sort.StringSlice(expected)))
	query := url.Values{"limit": {"2"}, "reference_id": {"shared"}}
	read := func() map[string]any {
		return bearerCall(t, c.base, secret, "/api/v1/transactions?"+query.Encode(), 200)["data"].(map[string]any)
	}
	page := read()
	var got []string
	for _, item := range page["items"].([]any) {
		got = append(got, item.(map[string]any)["id"].(string))
	}
	cursor := page["next_cursor"].(string)
	if cursor == "" || len(got) != 2 {
		t.Fatalf("missing bounded continuation: %v", page)
	}
	f.clock.Add(int64(time.Second))
	integrationPaymentCall(t, c.base, secret, "insert-between-pages", input, 201)
	// Cursor is durable rather than an in-process offset/session.
	f.restart()
	c.base = f.server.URL
	for cursor != "" {
		query.Set("cursor", cursor)
		page = read()
		items := page["items"].([]any)
		if len(items) > 2 {
			t.Fatal("unbounded page")
		}
		for _, item := range items {
			got = append(got, item.(map[string]any)["id"].(string))
		}
		cursor = page["next_cursor"].(string)
		if len(got) > 5 {
			t.Fatal("cursor repeated records or included new insert")
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(expected) {
		t.Fatalf("pagination skipped/repeated history: %v, want %v", got, expected)
	}
}
