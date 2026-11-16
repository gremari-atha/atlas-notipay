package tests

import (
	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/provider"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// The public HTTP/worker seam verifies the composition, not ledger table layout.
// The database lock only arranges concurrent postings at the same account.
func TestIntegratedBatchGrantAndConcurrentSettlementReconcileAfterRestart(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "integrated-credit@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a := atlasAdmin(t, f)
	one := paymentCall(t, c, "integrated-one", map[string]any{"merchant_code": "toko-01_A", "amount": 150000}, 201)["data"].(map[string]any)
	two := paymentCall(t, c, "integrated-two", map[string]any{"merchant_code": "toko-01_A", "amount": 150000}, 201)["data"].(map[string]any)
	input := map[string]any{"audience": "selected", "user_ids": []string{uid}, "amount": 200, "reason": "Concurrent recovery", "title": "Kredit tambahan", "body": "Satu pemberian"}
	batch := batchCall(t, a, "", "integrated-batch", input, 201)["data"].(map[string]any)
	id := batch["id"].(string)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(one, connection, "integrated-1"), evidenceRecord(two, connection, "integrated-2")}})
	}))
	defer server.Close()
	lock, err := pgx.Connect(context.Background(), f.h.databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close(context.Background())
	tx, err := lock.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(context.Background(), `SELECT user_id FROM credit_accounts WHERE user_id=$1 FOR UPDATE`, uid); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	batchDone := make(chan struct{})
	go func() { defer close(batchDone); admin.NewBatchWorker(f.pool).Run(ctx) }()
	defer func() { cancel(); <-batchDone }()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL)
	settled := make(chan error, 1)
	go func() { settled <- worker.Poll(ctx) }()
	deadline := time.Now().Add(10 * time.Second)
	var waiting int
	for time.Now().Before(deadline) {
		if err = f.pool.QueryRow(context.Background(), `SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock'`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting >= 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if waiting < 2 {
		t.Fatal("grant and settlement did not contend on the arranged account lock")
	}
	if err = tx.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = <-settled; err != nil {
		t.Fatal(err)
	}
	waitBatch(t, a, id, func(b map[string]any) bool { return b["status"] == "completed" })
	cancel()
	<-batchDone
	// The deferred cleanup may safely receive again from the closed channel.
	f.restart()
	c.base, a.base = f.server.URL, f.server.URL
	batchCall(t, a, "", "integrated-batch", input, 200)
	batchCall(t, a, "/"+id+"/resume", "", map[string]any{}, 200)
	f.clock.Add(int64(10 * time.Second))
	if err = settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	entries := credits["entries"].([]any)
	if credits["balance_exact"] != "-300" || len(entries) != 4 {
		t.Fatalf("1000 bonus + 200 grant - 750 - 750 must survive retry/restart: %v", credits)
	}
	var delta float64
	for _, raw := range entries {
		delta += raw.(map[string]any)["delta"].(float64)
	}
	if delta != -300 {
		t.Fatalf("ledger must reconcile against the independent worked example: %v", entries)
	}
	for _, p := range []map[string]any{one, two} {
		detail := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
		if detail["status"] != "success" {
			t.Fatalf("accepted payment lost when fee and grant raced: %v", detail)
		}
	}
	results := a.call("GET", "/api/v1/admin/credit-batches/"+id+"/recipients", "", 200)["data"].(map[string]any)["items"].([]any)
	if len(results) != 1 || results[0].(map[string]any)["attempts"] != float64(1) || results[0].(map[string]any)["status"] != "success" {
		t.Fatalf("batch progress duplicated after restart: %v", results)
	}
}
