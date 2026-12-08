package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/synthetic"
	"atlas-notipay/internal/providersession"
)

func sharedAtlasConfig(t *testing.T, f *identityFixture, owner *identityClient, m map[string]any) map[string]any {
	t.Helper()
	id := owner.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"]
	in := atlasInput()
	in["connection_source"] = "internal_user"
	in["connection_owner_id"] = id
	in["connection_id"] = m["connection"].(map[string]any)["id"]
	in["internal_confirmed"] = true
	return in
}

func TestAtlasSharedConnectionAuthorizationPrivacyAndSwitch(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "internal@example.test")
	m := owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	buyer := verifiedOwner(t, f, "shared-buyer@example.test")
	buyer.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	in := sharedAtlasConfig(t, f, owner, m)
	connection := in["connection_id"].(string)
	ownerID := in["connection_owner_id"].(string)
	path := "/api/v1/admin/users/" + ownerID + "/provider-connections"
	buyer.call("GET", path, "", 401)
	page := a.call("GET", path, "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 1 || page["items"].([]any)[0].(map[string]any)["eligible"] != true {
		t.Fatalf("candidate: %v", page)
	}
	var before int
	f.pool.QueryRow(context.Background(), `SELECT count(*) FROM provider_connections`).Scan(&before)
	in["internal_confirmed"] = false
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 400)
	in["internal_confirmed"] = true
	in["connection_owner_id"] = "forged-owner"
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 404)
	in["connection_owner_id"] = ownerID
	atlas := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)["data"].(map[string]any)
	if atlas["connection_source"] != "internal_user" || atlas["connection_owner_email"] != "internal@example.test" || atlas["connection"].(map[string]any)["id"] != connection {
		t.Fatal(atlas)
	}
	var after int
	f.pool.QueryRow(context.Background(), `SELECT count(*) FROM provider_connections`).Scan(&after)
	if before != after {
		t.Fatal("sharing created a duplicate connection")
	}
	connections := owner.call("GET", "/api/v1/provider-connections", "", 200)["data"].([]any)
	if connections[0].(map[string]any)["used_by_atlas"] != true {
		t.Fatal("missing ownership warning")
	}
	// DB enforcement remains effective even outside the HTTP handler.
	if _, err := f.pool.Exec(context.Background(), `UPDATE merchants SET connection_id=$1 WHERE user_id<>$2 AND owner_kind='user'`, connection, ownerID); err == nil {
		t.Fatal("cross-user assignment accepted")
	}
	if _, err := f.pool.Exec(context.Background(), `UPDATE provider_connections SET user_id=(SELECT id FROM users WHERE email='shared-buyer@example.test') WHERE id=$1`, connection); err == nil {
		t.Fatal("connection ownership was mutable")
	}
	// Shared raw diagnostics stay hidden, including after detachment.
	f.h.sql(fmt.Sprintf(`UPDATE provider_connections SET diagnostic='{"source":"synthetic","http_status":200,"codes":[],"failure":"","body":{"private_buyer":"NEVER-EXPOSE-SHARED-FEED"}}',diagnostic_recorded_at=now(),diagnostic_expires_at=now()+interval '1 day' WHERE id='%s'`, connection))
	sale := paymentCall(t, owner, "privacy-sale", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	key := owner.call("POST", apiKeysPath, `{"name":"Shared privacy"}`, 201)["data"].(map[string]any)["secret"].(string)
	for _, p := range []string{"/api/v1/provider-connections", "/api/v1/provider-connections/" + connection, "/api/v1/dashboard/merchants", "/api/v1/dashboard", "/api/v1/dashboard/transactions/" + sale["id"].(string)} {
		body, _ := json.Marshal(owner.call("GET", p, "", 200))
		if strings.Contains(string(body), "NEVER-EXPOSE") {
			t.Fatal("shared diagnostics leaked")
		}
	}
	for _, p := range []string{"/api/v1/merchants", "/api/v1/transactions/" + sale["id"].(string)} {
		body, _ := json.Marshal(bearerCall(t, owner.base, key, p, 200))
		if strings.Contains(string(body), "NEVER-EXPOSE") {
			t.Fatal("integration shared diagnostics leaked")
		}
	}
	// Auth remains owned, even if Admin has a usage grant.
	providerAuthCall(t, a, "/api/v1/admin/provider-auth", "cannot-reconnect", jsonInput(map[string]any{"provider": "gopay", "connection_id": connection, "same_account_confirmed": true, "access_token": "fixture", "merchant_id": "fixture-merchant"}), 404)
	newMerchant := merchantInput()
	newMerchant["code"] = "stolen"
	newMerchant["connection_id"] = connection
	buyer.call("POST", "/api/v1/dashboard/merchants", jsonInput(newMerchant), 404)
	p := purchaseCall(t, buyer, "shared-purchase", 10000, 201)["data"].(map[string]any)
	if p["connection"] != nil {
		t.Fatal("buyer saw connection")
	}
	dedicated := atlasInput()
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(dedicated), 409)
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='internal@example.test'`)
	purchaseCall(t, buyer, "blocked-by-owner", 10000, 409)
	if retry := purchaseCall(t, buyer, "shared-purchase", 10000, 200)["data"].(map[string]any); retry["id"] != p["id"] {
		t.Fatal("freeze lost retry")
	}
	f.h.sql(`UPDATE users SET access_frozen=false,payments_blocked=true WHERE email='internal@example.test'`)
	purchaseCall(t, buyer, "owner-payment-block-not-freeze", 11000, 201)
	f.clock.Add(int64(18 * time.Minute))
	if err := payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()) }).AdvanceDeadlines(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(dedicated), 200)
	body, _ := json.Marshal(owner.call("GET", "/api/v1/provider-connections", "", 200))
	if strings.Contains(string(body), "NEVER-EXPOSE") {
		t.Fatal("detachment restored raw feed")
	}
}

func TestAtlasSharedConnectionAllocatesAndSettlesAcrossKindsOnce(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "shared-settlement-owner@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"] = 7, 9
	m := owner.call("POST", "/api/v1/onboarding", jsonInput(config), 201)["data"].(map[string]any)
	buyer := verifiedOwner(t, f, "shared-settlement-buyer@example.test")
	buyer.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	in := sharedAtlasConfig(t, f, owner, m)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)
	connection := in["connection_id"].(string)
	var p, q map[string]any
	var wg sync.WaitGroup
	wg.Go(func() {
		p = paymentCall(t, owner, "shared-sale", map[string]any{"merchant_code": "toko-01_A", "amount": 10000}, 201)["data"].(map[string]any)
	})
	wg.Go(func() { q = purchaseCall(t, buyer, "shared-topup", 10000, 201)["data"].(map[string]any) })
	wg.Wait()
	if p["total"] == q["total"] {
		t.Fatal("cross-kind allocation collision")
	}
	var jobs int
	f.pool.QueryRow(context.Background(), `SELECT count(*) FROM connection_jobs WHERE connection_id=$1`, connection).Scan(&jobs)
	if jobs != 1 {
		t.Fatal("multiple polling jobs")
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var req provider.Request
		json.NewDecoder(r.Body).Decode(&req)
		if req.ConnectionID != connection || req.Credential != "private-provider-token" {
			t.Error("worker used buyer/platform credentials")
		}
		json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "sale-evidence"), evidenceRecord(q, connection, "purchase-evidence")}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	// Freeze owner after acceptance; worker must still settle both.
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='shared-settlement-owner@example.test'`)
	for range 4 {
		wg.Go(func() {
			if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("expected shared feed call, got %d", calls.Load())
	}
	f.h.sql(`UPDATE users SET access_frozen=false WHERE email='shared-settlement-owner@example.test'`)
	for _, x := range []struct {
		c       *identityClient
		p       map[string]any
		balance float64
	}{{owner, p, 950}, {buyer, q, 11000}} {
		d := x.c.call("GET", "/api/v1/dashboard/transactions/"+x.p["id"].(string), "", 200)["data"].(map[string]any)
		if d["status"] != "success" {
			t.Fatal(d)
		}
		credits := x.c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
		if credits["balance"] != x.balance {
			t.Fatalf("wrong account/kind ledger: %v", credits)
		}
	}
	f.restart()
	owner.base, buyer.base = f.server.URL, f.server.URL
	if p := purchaseCall(t, buyer, "shared-topup", 10000, 200)["data"].(map[string]any); p["status"] != "success" {
		t.Fatal("restart lost result")
	}
	var consumed int
	f.pool.QueryRow(context.Background(), `SELECT count(*) FROM provider_consumptions WHERE connection_id=$1`, connection).Scan(&consumed)
	if consumed != 2 {
		t.Fatal("consumption not exactly once")
	}
}

func TestAtlasSharedConnectionMigrationPreservesDedicatedHistory(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "shared-migration@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)
	p := purchaseCall(t, c, "before-sharing-migration", 10000, 201)["data"].(map[string]any)
	// Recreate the pre-030 boundary in this disposable database, then apply the
	// actual migration with dedicated config and immutable event/payment rows.
	f.h.sql(`CREATE OR REPLACE VIEW provider_connection_details AS SELECT c.id,c.user_id,c.owner_kind,c.provider,c.token_encrypted,c.credential_version,c.status,c.created_at,c.last_checked_at,c.last_failure,c.diagnostic,c.diagnostic_recorded_at,c.diagnostic_expires_at,
	CASE WHEN diagnostic_expires_at>now() THEN diagnostic ELSE NULL END AS active_diagnostic,
	CASE WHEN diagnostic_recorded_at IS NULL THEN 'unavailable' WHEN diagnostic IS NULL OR diagnostic_expires_at<=now() THEN 'expired' ELSE 'available' END AS diagnostic_state,
	(SELECT jsonb_build_object('id',i.id,'opened_at',i.opened_at) FROM provider_credential_incidents i WHERE i.connection_id=c.id AND i.user_id=c.user_id AND i.recovered_at IS NULL) AS credential_incident FROM provider_connections c;
	DROP TRIGGER zz_preserve_provider_connection_owner ON provider_connections; DROP FUNCTION preserve_provider_connection_owner(); DROP TABLE atlas_shared_connections; DROP FUNCTION preserve_shared_connection_privacy(); ALTER TABLE merchants DROP COLUMN connection_source; ALTER TABLE admin_audit DROP COLUMN details`)
	var before, after string
	query := `SELECT row_to_json(p)::text || (SELECT string_agg(row_to_json(e)::text,'' ORDER BY id) FROM payment_events e WHERE payment_id=p.id) || (SELECT jsonb_agg(to_jsonb(l) ORDER BY id)::text FROM credit_ledger l) FROM payments p WHERE id=$1`
	if err := f.pool.QueryRow(context.Background(), query, p["id"]).Scan(&before); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../internal/operations/migrations/030_atlas_internal_connection.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.pool.Exec(context.Background(), string(migration)); err != nil {
		t.Fatal(err)
	}
	if err = f.pool.QueryRow(context.Background(), query, p["id"]).Scan(&after); err != nil || before != after {
		t.Fatal("migration rewrote immutable history", err)
	}
	if a.call("GET", "/api/v1/admin/atlas-merchant", "", 200)["data"].(map[string]any)["connection_source"] != "dedicated" {
		t.Fatal("dedicated configuration lost")
	}
}

func TestAtlasSharedConnectionFreezeAndSaveSerializeWithCreation(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "shared-race-owner@example.test")
	m := owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	buyer := verifiedOwner(t, f, "shared-race-buyer@example.test")
	buyer.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	in := sharedAtlasConfig(t, f, owner, m)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)
	// Hold the production exclusive source gate before creation takes its buyer
	// lock. Freeze commits first and the waiting creation must reject, not deadlock.
	tx, err := f.pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if err = merchant.LockAtlasSource(context.Background(), tx, true); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); purchaseCall(t, buyer, "freeze-race", 10000, 409) }()
	waitAtlasSourceGate(t, f)
	if _, err = tx.Exec(context.Background(), `UPDATE users SET access_frozen=true WHERE id=$1`, in["connection_owner_id"]); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("create deadlocked with source freeze")
	}
	f.h.sql(`UPDATE users SET access_frozen=false WHERE email='shared-race-owner@example.test'`)
	// Concurrent configuration edits and creates must finish without 503/deadlock.
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() { purchaseCall(t, buyer, fmt.Sprintf("concurrent-purchase-%d", i), 10000+i*1000, 201) })
		wg.Go(func() { a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200) })
	}
	wg.Wait()
}

func TestAtlasSharedConnectionRefreshAndCrossKindEvidenceReuse(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "shared-refresh@example.test")
	m := owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	a := atlasAdmin(t, f)
	in := sharedAtlasConfig(t, f, owner, m)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)
	connection, ownerID := in["connection_id"].(string), in["connection_owner_id"].(string)
	sealFixtureConnection(t, f, ownerID, connection, providersession.Encode(providersession.Session{Version: 1, Provider: "gopay", AccessToken: "old", RefreshToken: "refresh", MerchantID: "fixture-account", Stage: "ready"}))
	p := paymentCall(t, owner, "shared-refresh-sale", map[string]any{"merchant_code": "toko-01_A", "amount": 10000}, 201)["data"].(map[string]any)
	q := purchaseCall(t, owner, "shared-refresh-purchase", 10000, 201)["data"].(map[string]any)
	var mu sync.Mutex
	records := []provider.Record{evidenceRecord(p, connection, "shared-proof-sale"), evidenceRecord(q, connection, "shared-proof-purchase")}
	var refreshes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/goid/token" {
			refreshes.Add(1)
			fmt.Fprint(w, `{"access_token":"new","refresh_token":"new-refresh"}`)
			return
		}
		var req provider.Request
		json.NewDecoder(r.Body).Decode(&req)
		if req.Credential == "old" {
			w.WriteHeader(401)
			return
		}
		if req.Credential != "new" && req.Credential != "reconnected" {
			t.Error("wrong credential")
		}
		mu.Lock()
		defer mu.Unlock()
		json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: records})
	}))
	defer server.Close()
	f.merchants.SetProviderHTTP(providersession.HTTP{TestBaseURL: server.URL})
	worker := payment.NewWorker(payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()) }), f.merchants, synthetic.HTTP{Endpoint: server.URL + "/feed"}, payment.WorkerConfig{Concurrency: 4})
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if refreshes.Load() != 1 {
		t.Fatal("refresh was not shared")
	}
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, x := range []map[string]any{p, q} {
		if owner.call("GET", "/api/v1/dashboard/transactions/"+x["id"].(string), "", 200)["data"].(map[string]any)["status"] != "success" {
			t.Fatal("shared rotated session did not settle")
		}
	}
	// Evidence already consumed by an ordinary sale cannot settle a later top-up,
	// even when its amount/time are arranged to match the new request.
	third := purchaseCall(t, owner, "reused-sale-proof", 10000, 201)["data"].(map[string]any)
	mu.Lock()
	records = []provider.Record{evidenceRecord(third, connection, "shared-proof-sale")}
	mu.Unlock()
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if owner.call("GET", "/api/v1/dashboard/transactions/"+third["id"].(string), "", 200)["data"].(map[string]any)["status"] != "pending" {
		t.Fatal("cross-kind evidence reused")
	}
	// A worker response obtained before owner reconnect must not commit.
	started, release := make(chan struct{}), make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(third, connection, "stale-proof")}})
	}))
	defer slow.Close()
	f.clock.Add(int64(10 * time.Second))
	done := make(chan error, 1)
	go func() { done <- settlementWorker(t, f, slow.URL, 1).Poll(context.Background()) }()
	<-started
	reconnectFixture(owner, connection, "reconnected")
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if owner.call("GET", "/api/v1/dashboard/transactions/"+third["id"].(string), "", 200)["data"].(map[string]any)["status"] != "pending" {
		t.Fatal("stale shared worker committed")
	}
	if a.call("GET", "/api/v1/admin/atlas-merchant", "", 200)["data"].(map[string]any)["connection"].(map[string]any)["id"] != connection {
		t.Fatal("reconnect changed shared identity")
	}
}

func TestAtlasSharedConnectionCandidatesGuardsReadinessAndAudit(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "shared-candidates@example.test")
	m := owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	a := atlasAdmin(t, f)
	in := sharedAtlasConfig(t, f, owner, m)
	connection, ownerID := in["connection_id"].(string), in["connection_owner_id"].(string)
	path := "/api/v1/admin/users/" + ownerID + "/provider-connections"
	// Bound a long list without exporting encrypted columns or provider diagnostics.
	if _, err := f.pool.Exec(context.Background(), `INSERT INTO provider_connections(id,user_id,provider,token_encrypted,credential_version,status,owner_kind,auth_state,provider_merchant_id)
		SELECT 'candidate-'||lpad(n::text,3,'0'),user_id,provider,token_encrypted,credential_version,status,owner_kind,'ready',provider_merchant_id FROM provider_connections CROSS JOIN generate_series(1,51) n WHERE id=$1`, connection); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	cursor := ""
	for {
		page := a.call("GET", path+"?after="+cursor, "", 200)["data"].(map[string]any)
		items := page["items"].([]any)
		if len(items) > 50 {
			t.Fatal("unbounded candidates")
		}
		for _, item := range items {
			c := item.(map[string]any)
			id := c["id"].(string)
			if seen[id] || c["owner_id"] != ownerID {
				t.Fatal("duplicate or foreign candidate")
			}
			seen[id] = true
			for _, forbidden := range []string{"token", "token_encrypted", "diagnostic", "phone", "access_token"} {
				if _, ok := c[forbidden]; ok {
					t.Fatal("candidate exposed", forbidden)
				}
			}
		}
		cursor = page["next_cursor"].(string)
		if cursor == "" {
			break
		}
	}
	if len(seen) != 52 {
		t.Fatal("candidate pagination lost rows", len(seen))
	}
	key := owner.call("POST", apiKeysPath, `{"name":"Candidate isolation"}`, 201)["data"].(map[string]any)["secret"].(string)
	bearerCall(t, owner.base, key, path, 401)
	bearerCall(t, owner.base, key, "/api/v1/admin/atlas-connections", 401)
	owner.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 401)
	for _, origin := range []string{"", "https://evil.example"} {
		req, _ := http.NewRequest("PUT", a.base+"/api/v1/admin/atlas-merchant", strings.NewReader(jsonInput(in)))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		res, err := a.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 403 {
			t.Fatal("source save bypassed Origin", res.StatusCode)
		}
	}
	for _, state := range []string{"reauth_required", "temporary_failure", "refreshing"} {
		if _, err := f.pool.Exec(context.Background(), `UPDATE provider_connections SET auth_state=$2 WHERE id=$1`, connection, state); err != nil {
			t.Fatal(err)
		}
		a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 409)
	}
	if _, err := f.pool.Exec(context.Background(), `UPDATE provider_connections SET auth_state='ready' WHERE id=$1`, connection); err != nil {
		t.Fatal(err)
	}
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)
	var details map[string]any
	var raw []byte
	if err := f.pool.QueryRow(context.Background(), `SELECT details FROM admin_audit WHERE action='atlas_merchant_configured' ORDER BY id DESC LIMIT 1`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &details); err != nil {
		t.Fatal(err)
	}
	if details["source"] != "internal_user" || details["connection_id"] != connection || details["owner_id"] != ownerID {
		t.Fatal("incomplete source audit", details)
	}
	// Outage metadata edits remain possible, but new purchases do not.
	if _, err := f.pool.Exec(context.Background(), `UPDATE provider_connections SET auth_state='reauth_required' WHERE id=$1`, connection); err != nil {
		t.Fatal(err)
	}
	in["name"] = "Atlas metadata during outage"
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)
	purchaseCall(t, owner, "unready-source", 10000, 409)
	if _, err := f.pool.Exec(context.Background(), `UPDATE provider_connections SET auth_state='ready' WHERE id=$1`, connection); err != nil {
		t.Fatal(err)
	}
	owner.call("POST", "/api/v1/dashboard/merchants/"+m["id"].(string)+"/archive", `{}`, 200)
	purchaseCall(t, owner, "archived-merchant-not-connection", 10000, 201)
	var before, after int
	f.pool.QueryRow(context.Background(), `SELECT count(*) FROM admin_audit WHERE action='atlas_merchant_configured' AND details<>'{}'::jsonb`).Scan(&before)
	a.call("GET", "/api/v1/admin/atlas-merchant", "", 200)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)
	f.pool.QueryRow(context.Background(), `SELECT count(*) FROM admin_audit WHERE action='atlas_merchant_configured' AND details<>'{}'::jsonb`).Scan(&after)
	if before != after {
		t.Fatal("unchanged source appended source audit")
	}
	f.h.sql(`UPDATE admin_sessions SET expires_at=created_at+interval '1 second'`)
	f.clock.Add(int64(2 * time.Second))
	a.call("GET", path, "", 401)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 401)
}

func TestAtlasSharedConnectionSourceSwitchAndCreateCommitOrder(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "shared-source-race@example.test")
	m := owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	buyer := verifiedOwner(t, f, "shared-source-buyer@example.test")
	buyer.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	a := atlasAdmin(t, f)
	dedicated := a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(atlasInput()), 200)["data"].(map[string]any)
	in := sharedAtlasConfig(t, f, owner, m)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)
	// Save holds the same production exclusive gate until commit. Creation is
	// launched before commit and must observe the newly committed dedicated ID.
	config := atlasInput()
	config["connection_id"] = dedicated["connection"].(map[string]any)["id"]
	var input merchant.AtlasInput
	if err := json.Unmarshal([]byte(jsonInput(config)), &input); err != nil {
		t.Fatal(err)
	}
	tx, err := f.pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if err = f.merchants.SaveAtlas(context.Background(), tx, input, time.Unix(0, f.clock.Load())); err != nil {
		t.Fatal(err)
	}
	done := make(chan map[string]any, 1)
	go func() {
		done <- purchaseCall(t, buyer, "source-switch-before-create", 10000, 201)["data"].(map[string]any)
	}()
	waitAtlasSourceGate(t, f)
	if err = tx.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	var p map[string]any
	select {
	case p = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("source switch/create deadlocked")
	}
	var connection string
	if err := f.pool.QueryRow(context.Background(), `SELECT connection_id FROM payments WHERE id=$1`, p["id"]).Scan(&connection); err != nil {
		t.Fatal(err)
	}
	if connection != config["connection_id"] {
		t.Fatal("creation used stale internal source")
	}
	// Opposite commit order: an accepted creation prevents the next switch.
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 409)
	if a.call("GET", "/api/v1/admin/atlas-merchant", "", 200)["data"].(map[string]any)["connection_source"] != "dedicated" {
		t.Fatal("rejected switch changed source")
	}
	if retry := purchaseCall(t, buyer, "source-switch-before-create", 10000, 200)["data"].(map[string]any); retry["id"] != p["id"] {
		t.Fatal("switch lost original retry")
	}
}

func waitAtlasSourceGate(t *testing.T, f *identityFixture) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var waiting bool
		if err := f.pool.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND wait_event='advisory' AND datname=current_database())`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("request did not wait on the source gate")
}

func TestAtlasSharedConnectionSaveRevalidatesAdminAfterWaiting(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "shared-expired-save@example.test")
	m := owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	a := atlasAdmin(t, f)
	in := sharedAtlasConfig(t, f, owner, m)
	tx, err := f.pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if err = merchant.LockAtlasSource(context.Background(), tx, true); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 401) }()
	waitAtlasSourceGate(t, f)
	f.clock.Add(int64(time.Hour))
	if err = tx.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("expired save did not finish")
	}
	var count int
	if err = f.pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM merchants WHERE owner_kind='atlas')+(SELECT count(*) FROM atlas_shared_connections)+(SELECT count(*) FROM admin_audit WHERE action='atlas_merchant_configured')`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("expired save committed partial relationship/audit/privacy grant")
	}
}

func TestAtlasSharedConnectionSettlementDoesNotDeadlockOwnerCreation(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "shared-settle-race@example.test")
	m := owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	a := atlasAdmin(t, f)
	in := sharedAtlasConfig(t, f, owner, m)
	a.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(in), 200)
	connection := in["connection_id"].(string)
	p := purchaseCall(t, owner, "settling-while-owner-creates", 10000, 201)["data"].(map[string]any)
	block, err := f.pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer block.Rollback(context.Background())
	if _, err = block.Exec(context.Background(), `SELECT balance FROM credit_accounts FOR UPDATE`); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "settle-owner-lock")}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	workerDone := make(chan error, 1)
	go func() { workerDone <- settlementWorker(t, f, server.URL, 1).Poll(context.Background()) }()
	waitLocks := func(count int) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			var waiting int
			if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM pg_stat_activity WHERE wait_event_type='Lock' AND datname=current_database()`).Scan(&waiting); err != nil {
				t.Fatal(err)
			}
			if waiting >= count {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("did not reach deterministic settlement/creation lock boundary")
	}
	waitLocks(1) // Worker holds connection and waits on the imposed balance lock.
	createDone := make(chan struct{})
	go func() {
		defer close(createDone)
		paymentCall(t, owner, "owner-create-during-settlement", map[string]any{"merchant_code": "toko-01_A", "amount": 10000}, 201)
	}()
	waitLocks(2) // Creation holds owner NO KEY UPDATE and waits on the connection.
	if err = block.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case err = <-workerDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("settlement deadlocked with owner creation")
	}
	select {
	case <-createDone:
	case <-time.After(5 * time.Second):
		t.Fatal("creation deadlocked with settlement")
	}
	if owner.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)["status"] != "success" {
		t.Fatal("concurrent accepted purchase was not settled")
	}
	if owner.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)["balance"] != float64(11000) {
		t.Fatal("concurrency lost principal posting")
	}
}
