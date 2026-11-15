package tests

import (
	"atlas-notipay/internal/provider"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAdminSummarySeparatesPaymentPrincipalPurchasesFeesGrantsAndAdjustments(t *testing.T) {
	f, c, _ := integrationPaymentOwner(t)
	a := atlasAdmin(t, f)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	m := c.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any)[0].(map[string]any)
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	connection := m["id"].(string)
	atlasConnection := atlas["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "summary-paid", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	purchase := purchaseCall(t, c, "summary-purchase", 10000, 201)["data"].(map[string]any)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		records := map[string][]provider.Record{connection: {evidenceRecord(p, connection, "summary-customer")}, atlasConnection: {evidenceRecord(purchase, atlasConnection, "summary-purchase")}}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: records[req.ConnectionID]})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	grantCall(t, a, "summary-grant", map[string]any{"user_id": uid, "amount": 700, "reason": "Promosi bukan pembelian"}, 201)
	adjustmentCall(t, a, "summary-adjustment", map[string]any{"user_id": uid, "delta": -20, "reason": "Koreksi", "source_reference": "support-26"}, 201)
	paymentCall(t, c, "summary-pending", map[string]any{"merchant_code": "toko-01_A", "amount": 200}, 201)
	c.call("GET", "/api/v1/admin/dashboard", "", 401)
	data := a.call("GET", "/api/v1/admin/dashboard", "", 200)["data"].(map[string]any)
	summary, ok := data["summary"].(map[string]any)
	if !ok {
		t.Fatalf("Admin requires persistent platform summary: %v", data)
	}
	for key, want := range map[string]any{
		"user_count": float64(1), "payment_count": float64(2), "active_payment_count": float64(1), "successful_payment_count": float64(1),
		"payment_principal_exact": "25100", "payment_total_exact": "25100", "purchase_count": float64(1), "purchase_principal_exact": "10000", "purchase_total_exact": "10007",
		"service_fees_exact": "126", "grants_exact": "700", "adjustments_exact": "-20", "registration_bonus_exact": "1000", "credit_balance_exact": "11554",
	} {
		if summary[key] != want {
			t.Fatalf("%s: want %v got %v (%v)", key, want, summary[key], summary)
		}
	}
}

func TestAdminShowsRunningProviderAttemptBeforeResultAndLastSuccessSurvivesFailure(t *testing.T) {
	f, c, _ := integrationPaymentOwner(t)
	a := atlasAdmin(t, f)
	m := c.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any)[0].(map[string]any)
	id := m["id"].(string)
	paymentCall(t, c, "running-provider", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)
	entered, release := make(chan struct{}, 1), make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true})
	}))
	defer server.Close()
	defer once.Do(func() { close(release) })
	f.clock.Add(int64(10 * time.Second))
	done := make(chan error, 1)
	go func() { done <- settlementWorker(t, f, server.URL).Poll(context.Background()) }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("provider attempt never started")
	}
	base := "/api/v1/admin/operations/connections?q=" + id
	conn := a.call("GET", base, "", 200)["data"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if conn["last_attempt_at"] == nil || conn["last_checked_at"] != nil || conn["last_success_at"] != nil {
		t.Fatalf("running attempt must be distinguished from a completed check: %v", conn)
	}
	jobs := a.call("GET", "/api/v1/admin/operations/jobs?kind=connection&status=running", "", 200)["data"].(map[string]any)
	if len(jobs["items"].([]any)) != 1 {
		t.Fatalf("missing leased work: %v", jobs)
	}
	once.Do(func() { close(release) })
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	conn = a.call("GET", base, "", 200)["data"].(map[string]any)["items"].([]any)[0].(map[string]any)
	success := conn["last_success_at"]
	if success == nil {
		t.Fatal("successful worker result must persist last success")
	}
	fail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer fail.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, fail.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	conn = a.call("GET", base, "", 200)["data"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if conn["last_success_at"] != success || conn["last_failure"] != "temporary" || conn["last_attempt_at"] == conn["last_success_at"] {
		t.Fatalf("failed check erased success or attempt: %v", conn)
	}
	failedAt := conn["last_failure_at"]
	if failedAt == nil {
		t.Fatal("last failed check time must persist")
	}
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	conn = a.call("GET", base, "", 200)["data"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if conn["last_failure_at"] != failedAt || conn["last_failure"] != "" || conn["last_success_at"] == success {
		t.Fatalf("recovery erased last failure timestamp: %v", conn)
	}
}

func TestAdminUserCreditHistoryPagesBeyondPreviewAndFiltersKinds(t *testing.T) {
	f, c, _ := integrationPaymentOwner(t)
	a := atlasAdmin(t, f)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	for i := range 101 {
		grantCall(t, a, fmt.Sprintf("history-%d", i), map[string]any{"user_id": uid, "amount": 1, "reason": "history paging"}, 201)
	}
	base := "/api/v1/admin/users/" + uid + "/credits"
	c.call("GET", base, "", 401)
	seen := map[string]bool{}
	cursor := ""
	for range 3 {
		page := a.call("GET", base+"?cursor="+url.QueryEscape(cursor), "", 200)["data"].(map[string]any)
		items := page["items"].([]any)
		if len(items) > 50 {
			t.Fatal("unbounded history")
		}
		for _, raw := range items {
			id := raw.(map[string]any)["id"].(string)
			if seen[id] {
				t.Fatal("duplicate history entry")
			}
			seen[id] = true
		}
		cursor = page["next_cursor"].(string)
	}
	if len(seen) != 102 || cursor != "" {
		t.Fatalf("older postings inaccessible: %d, cursor %q", len(seen), cursor)
	}
	page := a.call("GET", base+"?kind=registration_bonus", "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 1 || page["items"].([]any)[0].(map[string]any)["kind"] != "registration_bonus" {
		t.Fatalf("history kind filter: %v", page)
	}
	a.call("GET", base+"?kind=invalid", "", 400)
	a.call("GET", base+"?cursor=invalid", "", 400)
	a.call("GET", "/api/v1/admin/users/missing/credits", "", 404)
}

func TestAdminDiagnosticEndpointsRejectUserCredentialsAndExpiredAdminSessions(t *testing.T) {
	f, c, key := integrationPaymentOwner(t)
	a := atlasAdmin(t, f)
	guest := newIdentityClient(t, f.server.URL)
	paths := []string{"/api/v1/admin/dashboard", "/api/v1/admin/transactions", "/api/v1/admin/transactions/missing", "/api/v1/admin/operations/connections", "/api/v1/admin/operations/jobs", "/api/v1/admin/webhook-runs", "/api/v1/admin/audit"}
	for _, path := range paths {
		guest.call("GET", path, "", 401)
		c.call("GET", path, "", 401)
		req, _ := http.NewRequest("GET", c.base+path, nil)
		req.Header.Set("Authorization", "Bearer "+key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 401 {
			t.Fatalf("bearer authorized %s", path)
		}
	}
	f.clock.Add(int64(time.Hour))
	for _, path := range paths {
		a.call("GET", path, "", 401)
	}
}

func TestAdminInspectionIncludesLinkedManualEvidenceWithoutRewritingExpiredPurchase(t *testing.T) {
	f, c, _ := integrationPaymentOwner(t)
	a := atlasAdmin(t, f)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	p := expiredPurchase(t, f, c, "inspect-manual")
	result := adjustmentCall(t, a, "inspect-manual", map[string]any{"user_id": uid, "delta": 10000, "reason": "Konfirmasi terpisah", "source_reference": "laporan-26", "payment_id": p["id"], "provider_id": "000900719925474099399999", "payment_reviewed": true}, 201)["data"].(map[string]any)
	detail := a.call("GET", "/api/v1/admin/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	review, ok := detail["adjustment"].(map[string]any)
	if !ok || review["id"] != result["id"] || review["provider_id"] != "000900719925474099399999" || review["source_reference"] != "laporan-26" {
		t.Fatalf("missing linked manual evidence: %v", detail)
	}
	if len(detail["postings"].([]any)) != 1 || detail["payment"].(map[string]any)["status"] != "expired" || detail["payment"].(map[string]any)["provider_evidence"] != nil {
		t.Fatal("manual evidence was presented as automatic success")
	}
}

func TestAdminOperationsReadsWorkerStateAndPagesExistingAudit(t *testing.T) {
	f, c, _ := integrationPaymentOwner(t)
	a := atlasAdmin(t, f)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "ops-payment", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	connections := c.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any)
	id := connections[0].(map[string]any)["id"].(string)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer receiver.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, receiver.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	base := "/api/v1/admin/operations/connections"
	c.call("GET", base, "", 401)
	page := a.call("GET", base+"?status=temporary_failure&q="+id, "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 1 {
		t.Fatalf("missing worker connection: %v", page)
	}
	conn := page["items"].([]any)[0].(map[string]any)
	if conn["last_checked_at"] == nil || conn["last_success_at"] != nil || conn["last_failure"] != "temporary" || conn["user_id"] != uid || conn["diagnostic"] != nil {
		t.Fatalf("invented health or diagnostics: %v", conn)
	}
	jobs := a.call("GET", "/api/v1/admin/operations/jobs?kind=connection&status=retry", "", 200)["data"].(map[string]any)
	if len(jobs["items"].([]any)) != 1 {
		t.Fatalf("missing persisted retry: %v", jobs)
	}
	job := jobs["items"].([]any)[0].(map[string]any)
	if job["id"] != id || job["attempts"] != float64(1) || job["status"] != "retry" {
		t.Fatalf("wrong job projection: %v", job)
	}
	f.h.sql(`INSERT INTO admin_audit(actor,action,occurred_at,target,reason,result) SELECT 'admin','fixture_operation',now(),'fixture-target','fixture reason','success' FROM generate_series(1,55)`)
	audit := a.call("GET", "/api/v1/admin/audit?action=fixture_operation&target=fixture-target", "", 200)["data"].(map[string]any)
	if len(audit["items"].([]any)) != 50 || audit["next_cursor"] == "" {
		t.Fatalf("unbounded audit: %v", audit)
	}
	next := a.call("GET", "/api/v1/admin/audit?action=fixture_operation&cursor="+audit["next_cursor"].(string), "", 200)["data"].(map[string]any)
	if len(next["items"].([]any)) != 5 || next["next_cursor"] != "" {
		t.Fatalf("audit pagination: %v", next)
	}
	a.call("GET", "/api/v1/admin/audit?cursor=bad", "", 400)
	a.call("GET", base+"?status=invalid", "", 400)
	a.call("GET", "/api/v1/admin/operations/jobs?kind=invalid", "", 400)
	a.call("GET", "/api/v1/admin/transactions/"+p["id"].(string), "", 200)
	if strings.Contains(jsonInput(page), "token") || strings.Contains(jsonInput(page), "encrypted") {
		t.Fatal("operations must not be a token dashboard")
	}
}

func TestAdminInvestigatesPaymentAndPurchaseSourcesWithBoundedSearch(t *testing.T) {
	f, c, _ := integrationPaymentOwner(t)
	a := atlasAdmin(t, f)
	uid := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	for i := range 51 {
		paymentCall(t, c, fmt.Sprintf("inspect-%d", i), map[string]any{"merchant_code": "toko-01_A", "amount": 100 + i, "reference_id": "order-26"}, 201)
	}
	base := "/api/v1/admin/transactions"
	c.call("GET", base, "", 401)
	page := a.call("GET", base+"?kind=payment&q=order-26", "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 50 || page["next_cursor"] == "" {
		t.Fatalf("unbounded search: %v", page)
	}
	last := a.call("GET", base+"?kind=payment&q=order-26&cursor="+url.QueryEscape(page["next_cursor"].(string)), "", 200)["data"].(map[string]any)
	if len(last["items"].([]any)) != 1 || last["next_cursor"] != "" {
		t.Fatalf("unstable pagination: %v", last)
	}
	first := page["items"].([]any)[0].(map[string]any)["payment"].(map[string]any)
	inspect := a.call("GET", base+"/"+first["id"].(string), "", 200)["data"].(map[string]any)
	if inspect["user_id"] != uid || len(inspect["events"].([]any)) != 1 || len(inspect["postings"].([]any)) != 0 || inspect["merchant_id"] == "" {
		t.Fatalf("missing source relationships: %v", inspect)
	}
	before := c.call("GET", "/api/v1/dashboard/transactions/"+first["id"].(string), "", 200)
	a.call("GET", base+"/"+first["id"].(string), "", 200)
	if jsonInput(c.call("GET", "/api/v1/dashboard/transactions/"+first["id"].(string), "", 200)) != jsonInput(before) {
		t.Fatal("inspection mutated payment")
	}
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	purchase := purchaseCall(t, c, "inspection-purchase", 10000, 201)["data"].(map[string]any)
	filtered := a.call("GET", base+"?kind=credit_purchase&user_id="+uid, "", 200)["data"].(map[string]any)
	if len(filtered["items"].([]any)) != 1 {
		t.Fatalf("purchase filter: %v", filtered)
	}
	for _, query := range []string{"kind=grant", "status=failed", "cursor=invalid", "q=" + strings.Repeat("x", 255)} {
		a.call("GET", base+"?"+query, "", 400)
	}
	a.call("GET", base+"/missing", "", 404)
	c.call("GET", base+"/"+purchase["id"].(string), "", 401)
	for _, forbidden := range []string{adminTestToken, "fixture-admin-environment-token", "token_encrypted", "webhook_secret", "totp_encrypted", "token-untested"} {
		if strings.Contains(jsonInput(inspect), forbidden) {
			t.Fatalf("inspection leaked %s", forbidden)
		}
	}
}
