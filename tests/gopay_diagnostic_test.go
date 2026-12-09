package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider/gopay"
)

func TestGoPayFeedDiagnosticsPersistThroughWorkerAndRecover(t *testing.T) {
	for _, shared := range []bool{false, true} {
		t.Run(fmt.Sprintf("shared=%t", shared), func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "diagnostic-owner@example.test")
			m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
			connection := m["connection"].(map[string]any)["id"].(string)
			if shared {
				a := atlasAdmin(t, f)
				a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(sharedAtlasConfig(t, f, c, m)), 200)
			}
			p := paymentCall(t, c, "diagnostic", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
			var healthy atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if healthy.Load() {
					fmt.Fprint(w, `{"from":0,"size":100,"total":0,"transactions":[]}`)
				} else {
					fmt.Fprint(w, `{"from":0,"size":100,"total":0,"message":"private-provider-message"}`)
				}
			}))
			defer server.Close()
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			now := func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }
			worker := payment.NewWorker(payment.New(f.pool, "http://atlas.example.test", now), f.merchants, gopay.HTTP{Endpoint: server.URL}, payment.WorkerConfig{Concurrency: 1})
			f.clock.Add(int64(10 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			read := func() map[string]any {
				return c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
			}
			got := read()
			if got["status"] != "temporary_failure" || got["last_failure"] != "incomplete" || got["diagnostic_state"] != "available" {
				t.Fatal("worker did not persist failure diagnostics")
			}
			d := got["diagnostic"].(map[string]any)
			if d["http_status"] != float64(200) || d["codes"].([]any)[0] != "transactions_missing" || (d["body"] == nil) != shared {
				t.Fatal("safe reason must survive shared-connection body redaction")
			}
			encoded, _ := json.Marshal(got)
			for _, secret := range []string{"private-provider-message", "private-provider-token", "fixture-account"} {
				if strings.Contains(logs.String(), secret) {
					t.Fatal("provider secrets escaped into worker log")
				}
			}
			if bytes.Contains(encoded, []byte("private-provider-message")) || !strings.Contains(logs.String(), "transactions_missing") || !strings.Contains(logs.String(), connection) {
				t.Fatal("unsafe or missing container diagnostic")
			}
			before := logs.Len()
			if err := worker.Poll(context.Background()); err != nil || logs.Len() != before {
				t.Fatal("backoff should prevent duplicate attempts/log spam")
			}
			healthy.Store(true)
			if shared {
				// Reconnect resets status to untested, but is not feed recovery.
				reconnectFixture(c, connection, "private-reconnected-token")
				if strings.Contains(logs.String(), "provider feed recovered") {
					t.Fatal("saving a session must not claim feed recovery")
				}
			}
			f.clock.Add(int64(11 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got = read()
			d = got["diagnostic"].(map[string]any)
			if got["status"] != "healthy" || len(d["codes"].([]any)) != 0 || !strings.Contains(logs.String(), "provider feed recovered") {
				t.Fatal("recovery must replace old failure diagnostic and emit a log")
			}
			before = logs.Len()
			f.clock.Add(int64(11 * time.Second))
			if err := worker.Poll(context.Background()); err != nil || logs.Len() != before {
				t.Fatal("healthy polling must not repeat the recovery log")
			}
			payment := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			if payment["status"] != "pending" {
				t.Fatal("diagnostics must never manufacture payment success")
			}
			f.h.sql(`UPDATE provider_connections SET diagnostic_expires_at=now()-interval '1 second'`)
			got = read()
			if got["diagnostic_state"] != "expired" || got["diagnostic"] != nil {
				t.Fatal("diagnostic retention projection changed")
			}
		})
	}
}

func TestGoPayWorkerSessionFailureLogsWithoutLeakingCredentials(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "diagnostic-session@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	paymentCall(t, c, "session-diagnostic", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)
	f.h.sql(`UPDATE provider_connections SET token_encrypted=decode(repeat('00',64),'hex')`)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("worker must not contact provider when session cannot be opened")
	}))
	defer server.Close()
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	f.clock.Add(int64(10 * time.Second))
	now := func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }
	worker := payment.NewWorker(payment.New(f.pool, "http://atlas.example.test", now), f.merchants, gopay.HTTP{Endpoint: server.URL}, payment.WorkerConfig{Concurrency: 1})
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
	d := got["diagnostic"].(map[string]any)
	if got["last_failure"] != "temporary" || d["codes"].([]any)[0] != "session_decrypt_failed" || !strings.Contains(logs.String(), "session_decrypt_failed") {
		t.Fatal("missing worker session diagnostic")
	}
	for _, secret := range []string{fixtureEncryptionKey, "private-provider-token", "cipher:", "authentication failed"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("raw session error/credential was logged")
		}
	}
}

func TestGoPayFeedPaginationSettlesOnlyAfterFilteredCoverage(t *testing.T) {
	for _, terminal := range []string{"[]", "null", "http503"} {
		t.Run(terminal, func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "feed-pagination@example.test")
			m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
			connection := m["connection"].(map[string]any)["id"].(string)
			p := paymentCall(t, c, "pagination", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
			var complete atomic.Bool
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.URL.Query().Get("from") == "0" {
					fmt.Fprintf(w, `{"from":0,"size":100,"total":2,"transactions":[{"id":"accepted-once","merchant_id":"fixture-account","gross_amount":%d,"currency":"IDR","transaction_status":"settlement","payment_type":"qris","transaction_time":%q},{"id":"other-1","merchant_id":"fixture-account","transaction_time":"2020-01-01T00:00:00Z"},{"id":"other-2","merchant_id":"fixture-account","transaction_time":"2020-01-01T00:00:00Z"},{"id":"other-3","merchant_id":"fixture-account","transaction_time":"2020-01-01T00:00:00Z"}]}`, int64(p["total"].(float64))*100, p["created_at"])
					return
				}
				if r.URL.Query().Get("from") != "4" {
					t.Error("unexpected pagination offset")
				}
				if !complete.Load() {
					if terminal == "http503" {
						w.WriteHeader(503)
					} else {
						fmt.Fprintf(w, `{"from":4,"size":100,"total":2,"transactions":%s}`, terminal)
					}
					return
				}
				fmt.Fprintf(w, `{"from":4,"size":100,"total":2,"transactions":[{"id":"nonmatching-but-counted","merchant_id":"fixture-account","transaction_time":%q,"transaction_status":"pending","payment_type":"card"}]}`, p["created_at"])
			}))
			defer server.Close()
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			now := func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }
			worker := payment.NewWorker(payment.New(f.pool, "http://atlas.example.test", now), f.merchants, gopay.HTTP{Endpoint: server.URL}, payment.WorkerConfig{Concurrency: 1})
			f.clock.Add(int64(10 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			code := "search_empty_before_total"
			offsetLog := `"requested_from":4`
			if terminal == "http503" {
				code = "http_unavailable"
				offsetLog = `\"requested_from\":4`
			}
			if got["status"] != "pending" || !strings.Contains(logs.String(), code) || !strings.Contains(logs.String(), offsetLog) {
				t.Fatal("later-page error must log and withhold settlement")
			}
			assertRegistrationBonus(t, c)
			complete.Store(true)
			f.clock.Add(int64(11 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got = c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			if got["status"] != "success" || calls.Load() != 4 {
				t.Fatal("complete filtered coverage should allow matching despite extra old records")
			}
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			var consumed, fees int
			if err := f.pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM provider_consumptions WHERE connection_id=$1),(SELECT count(*) FROM credit_ledger WHERE kind='service_fee')`, connection).Scan(&consumed, &fees); err != nil {
				t.Fatal(err)
			}
			if consumed != 1 || fees != 1 || calls.Load() != 4 {
				t.Fatal("pagination/retry duplicated effects or polled idle connection")
			}
		})
	}
}

func TestGoPayFeedObservedCoverageStopsBeforeWraparoundAndSettlesOnce(t *testing.T) {
	for _, fullPage := range []bool{false, true} {
		t.Run(fmt.Sprintf("full-page=%t", fullPage), func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "observed-coverage@example.test")
			m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
			connection := m["connection"].(map[string]any)["id"].(string)
			p := paymentCall(t, c, "observed-coverage", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.URL.Query().Get("from") != "0" {
					t.Error("must not request known wraparound offset")
					w.WriteHeader(500)
					return
				}
				total, extra := 1, 4
				if fullPage {
					total, extra = 100, 99
				}
				fmt.Fprintf(w, `{"from":0,"size":100,"total":%d,"transactions":[{"id":"real-match","merchant_id":"fixture-account","gross_amount":%d,"currency":"IDR","transaction_status":"settlement","payment_type":"qris","transaction_time":%q}`, total, int64(p["total"].(float64))*100, p["created_at"])
				for i := 0; i < extra; i++ {
					at := "2020-01-01T00:00:00Z"
					if fullPage {
						at = p["created_at"].(string)
					}
					fmt.Fprintf(w, `,{"id":"other-%d","merchant_id":"fixture-account","transaction_time":%q,"transaction_status":"pending","payment_type":"card"}`, i, at)
				}
				fmt.Fprint(w, `]}`)
			}))
			defer server.Close()
			now := func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }
			worker := payment.NewWorker(payment.New(f.pool, "http://atlas.example.test", now), f.merchants, gopay.HTTP{Endpoint: server.URL}, payment.WorkerConfig{Concurrency: 1})
			f.clock.Add(int64(10 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			if got["status"] != "success" || calls.Load() != 1 {
				t.Fatal("filtered coverage failed to settle before wraparound")
			}
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			var consumed, fees int
			if err := f.pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM provider_consumptions WHERE connection_id=$1),(SELECT count(*) FROM credit_ledger WHERE kind='service_fee')`, connection).Scan(&consumed, &fees); err != nil {
				t.Fatal(err)
			}
			if consumed != 1 || fees != 1 || calls.Load() != 1 {
				t.Fatal("filtered coverage duplicated financial effects")
			}
		})
	}
}
