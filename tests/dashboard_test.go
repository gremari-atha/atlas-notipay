package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider"
)

func TestDashboardSummaryReconcilesCustomerPaymentsAndCreditPurchases(t *testing.T) {
	f, c, secret := integrationPaymentOwner(t)
	m := c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)["merchants"].([]any)[0].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	input := merchantInput()
	delete(input, "provider_token")
	input["code"], input["connection_id"] = "second", connection
	input["unique_code_min"], input["unique_code_max"] = 7, 999
	c.call("POST", "/api/v1/dashboard/merchants", jsonInput(input), 201)
	create := func(key, code string, amount int) map[string]any {
		return integrationPaymentCall(t, c.base, secret, key, jsonInput(map[string]any{"merchant_code": code, "amount": amount, "mode": "qris_payload"}), 201)["data"].(map[string]any)
	}
	expired := create("expired", "toko-01_A", 100)
	end, _ := time.Parse(time.RFC3339Nano, expired["checking_ends_at"].(string))
	f.clock.Store(end.UnixNano())
	deadlines := payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
	if err := deadlines.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	one := create("success-one", "toko-01_A", 25100)
	two := create("success-two", "second", 9900)
	verifying := create("verifying", "second", 200)
	a := atlasAdmin(t, f)
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	atlasConnection := atlas["connection"].(map[string]any)["id"].(string)
	purchase := purchaseCall(t, c, "purchase-success", 10000, 201)["data"].(map[string]any)
	other := verifiedOwner(t, f, "dashboard-other@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	foreignKey := other.call("POST", apiKeysPath, `{"name":"Other"}`, 201)["data"].(map[string]any)["secret"].(string)
	foreign := integrationPaymentCall(t, c.base, foreignKey, "foreign", `{"merchant_code":"toko-01_A","amount":80000,"mode":"qris_payload"}`, 201)["data"].(map[string]any)
	foreignConnection := other.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any)[0].(map[string]any)["id"].(string)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		records := map[string][]provider.Record{
			connection:        {evidenceRecord(one, connection, "customer-one"), evidenceRecord(two, connection, "customer-two")},
			atlasConnection:   {evidenceRecord(purchase, atlasConnection, "purchase")},
			foreignConnection: {evidenceRecord(foreign, foreignConnection, "foreign")},
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: records[req.ConnectionID]})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL)
	for range 2 { // Three sources, with the harness's bounded two-source batch.
		if err := worker.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	expires, _ := time.Parse(time.RFC3339Nano, verifying["expires_at"].(string))
	f.clock.Store(expires.UnixNano())
	if err := deadlines.AdvanceDeadlines(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	create("pending", "toko-01_A", 300)
	purchaseCall(t, c, "purchase-pending", 20000, 201)
	f.h.sql(`UPDATE merchants SET archived_at=now() WHERE code='second'; UPDATE provider_connections SET status='credentials_rejected'`)
	data := c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)
	summary, ok := data["summary"].(map[string]any)
	if !ok {
		t.Fatalf("dashboard must expose an authorized summary: %v", data["summary"])
	}
	for key, want := range map[string]any{
		"active_count": float64(2), "success_count": float64(2), "payment_count": float64(5),
		"success_amount_exact": "35000", "success_total_exact": "35007",
		"problem_connection_count": float64(1), "active_merchant_count": float64(1), "balance_exact": "10824",
	} {
		if summary[key] != want {
			t.Fatalf("summary %s: want %v, got %v", key, want, summary[key])
		}
	}
	if data["credits"].(map[string]any)["balance_exact"] != "10824" {
		t.Fatal("summary balance must include registration bonus, purchase principal and both service fees")
	}
	for _, status := range []string{"active", "success"} {
		page := c.call("GET", "/api/v1/dashboard/transactions?kind=payment&status="+status, "", 200)["data"].(map[string]any)
		if len(page["items"].([]any)) != 2 {
			t.Fatalf("dashboard drill-down must reconcile %s, excluding purchases: %v", status, page)
		}
	}
}

func TestDashboardSummaryKeepsAccountGuardsEmptyAndNegativeBalances(t *testing.T) {
	f := newIdentityFixture(t)
	guest := newIdentityClient(t, f.server.URL)
	guest.call("GET", "/api/v1/dashboard", "", 401)
	c := newIdentityClient(t, f.server.URL)
	c.call("POST", "/api/v1/auth/register", `{"email":"summary-empty@example.test","password":"correct horse battery staple"}`, 201)
	verification := f.token()
	c.call("GET", "/api/v1/dashboard", "", 403)
	c.call("POST", "/api/v1/auth/verify", jsonInput(map[string]any{"token": verification}), 200)
	c.call("GET", "/api/v1/dashboard", "", 403)
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	secret := c.call("POST", apiKeysPath, `{"name":"Not a session"}`, 201)["data"].(map[string]any)["secret"].(string)
	bearerCall(t, c.base, secret, "/api/v1/dashboard", 401)
	read := func(client *identityClient) map[string]any {
		return client.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)["summary"].(map[string]any)
	}
	empty := read(c)
	for _, key := range []string{"payment_count", "active_count", "success_count", "problem_connection_count"} {
		if empty[key] != float64(0) {
			t.Fatalf("empty %s must be zero, not invented activity: %v", key, empty)
		}
	}
	if empty["balance_exact"] != "1000" || empty["success_amount_exact"] != "0" || empty["success_total_exact"] != "0" || empty["active_merchant_count"] != float64(1) {
		t.Fatalf("wrong empty summary: %v", empty)
	}
	f.h.sql(`UPDATE merchants SET archived_at=now(); UPDATE users SET payments_blocked=true; UPDATE credit_accounts SET balance=-9007199254740993`)
	negative := read(c)
	if negative["balance_exact"] != "-9007199254740993" || negative["active_merchant_count"] != float64(0) {
		t.Fatalf("negative balance/last archive must not hide the summary or lose precision: %v", negative)
	}
	// A different account must not see the negative balance or archived Merchant.
	other := verifiedOwner(t, f, "summary-isolated@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	isolated := read(other)
	if isolated["balance_exact"] != "1000" || isolated["active_merchant_count"] != float64(1) || isolated["payment_count"] != float64(0) {
		t.Fatalf("foreign summary leaked: %v", isolated)
	}
	foreignUser := other.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	ignored := c.call("GET", "/api/v1/dashboard?user_id="+foreignUser, "", 200)["data"].(map[string]any)["summary"].(map[string]any)
	if ignored["balance_exact"] != "-9007199254740993" {
		t.Fatalf("caller-supplied owner selected a different summary: %v", ignored)
	}
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='summary-empty@example.test'`)
	c.call("GET", "/api/v1/dashboard", "", 403)
}

func TestDashboardSummaryIsNotLimitedToRecentPaymentsOrMerchantPage(t *testing.T) {
	f, c, _ := integrationPaymentOwner(t)
	for i := range 61 {
		paymentCall(t, c, fmt.Sprintf("summary-page-%d", i), map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)
	}
	// Arrange older configuration beyond the bounded Merchant preview. This is
	// fixture setup only; all results are observed through the public HTTP seam.
	f.h.sql(`INSERT INTO provider_connections(id,user_id,token_encrypted,provider,status)
		SELECT 'summary-connection-'||n,user_id,token_encrypted,provider,
		CASE WHEN n=101 THEN 'temporary_failure' ELSE 'healthy' END
		FROM provider_connections CROSS JOIN generate_series(1,101) n;
		INSERT INTO merchants(id,user_id,name,code,qris_payload,connection_id,whatsapp,webhook_secret_encrypted)
		SELECT 'summary-merchant-'||n,user_id,'Merchant '||n,'summary-'||n,qris_payload,'summary-connection-'||n,whatsapp,webhook_secret_encrypted
		FROM merchants CROSS JOIN generate_series(1,101) n;
		INSERT INTO provider_credential_incidents(id,user_id,connection_id,opened_at)
		SELECT 'summary-incident',user_id,id,now() FROM provider_connections WHERE id='summary-connection-100'`)
	data := c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)
	summary := data["summary"].(map[string]any)
	if len(data["payments"].([]any)) != 50 || len(data["merchants"].([]any)) != 100 || summary["active_count"] != float64(61) || summary["payment_count"] != float64(61) || summary["active_merchant_count"] != float64(102) || summary["problem_connection_count"] != float64(2) {
		t.Fatalf("summary must not aggregate a bounded preview: %v", summary)
	}
	// Healthy/untested tokens with an open incident still need attention, including
	// after all Merchants are archived. Never infer recovery from token storage.
	f.h.sql(`UPDATE provider_connections SET status='untested' WHERE id='summary-connection-100'; UPDATE merchants SET archived_at=now()`)
	summary = c.call("GET", "/api/v1/dashboard", "", 200)["data"].(map[string]any)["summary"].(map[string]any)
	if summary["problem_connection_count"] != float64(2) || summary["active_merchant_count"] != float64(0) {
		t.Fatalf("archiving or token rotation hid unresolved incidents: %v", summary)
	}
	// Fail the aggregate read after the other previews succeeded; never return
	// zeros or a partially successful dashboard when the source is unavailable.
	f.h.sql(`ALTER TABLE payments RENAME COLUMN amount TO dashboard_unavailable_amount`)
	c.call("GET", "/api/v1/dashboard", "", 503)
}
