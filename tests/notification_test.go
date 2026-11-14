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
	"sync/atomic"
	"testing"
	"time"
)

func TestNotificationInboxPaginationReadAllOwnershipAndPersistence(t *testing.T) {
	f := newIdentityFixture(t)
	owner := verifiedOwner(t, f, "inbox@example.test")
	owner.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	other := verifiedOwner(t, f, "other-inbox@example.test")
	other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	// Arrange notifications from future feature triggers; assertions stay at HTTP.
	f.h.sql(`INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,link,created_at)
		SELECT 'notice-'||lpad(n::text,2,'0'),id,'admin_message','fixture/'||n,'Pesan '||n,'Pesan pengguna, bukan alasan internal.','/dashboard#kredit','2026-11-14T00:00:00Z'
		FROM users CROSS JOIN generate_series(1,22) n WHERE email='inbox@example.test'`)
	const base = "/api/v1/dashboard/notifications"
	page := owner.call("GET", base, "", 200)["data"].(map[string]any)
	items := page["items"].([]any)
	if len(items) != 20 || page["unread_count"] != float64(22) || items[0].(map[string]any)["id"] != "notice-22" {
		t.Fatalf("unexpected first page/count/order: %v", page)
	}
	cursor := page["next_cursor"].(string)
	page2 := owner.call("GET", base+"?cursor="+url.QueryEscape(cursor), "", 200)["data"].(map[string]any)
	if len(page2["items"].([]any)) != 2 || page2["next_cursor"] != "" || page2["unread_count"] != float64(22) {
		t.Fatalf("unexpected second page: %v", page2)
	}
	for range 2 {
		owner.call("POST", base+"/notice-22/read", `{}`, 200)
	}
	unread := owner.call("GET", base+"?unread=true", "", 200)["data"].(map[string]any)
	if unread["unread_count"] != float64(21) || unread["items"].([]any)[0].(map[string]any)["id"] != "notice-21" {
		t.Fatalf("read retry/filter mismatch: %v", unread)
	}
	isolated := other.call("GET", base+"?user_id=ignored", "", 200)["data"].(map[string]any)
	if len(isolated["items"].([]any)) != 0 || isolated["unread_count"] != float64(0) {
		t.Fatalf("other account saw inbox: %v", isolated)
	}
	other.call("POST", base+"/notice-22/read", `{}`, 404)
	other.call("POST", base+"/read-all", `{}`, 200)
	owner.call("GET", base+"?cursor=invalid", "", 400)
	owner.call("GET", base+"?unread=invalid", "", 400)
	owner.call("POST", base+"/read-all", `{}`, 200)
	var readers sync.WaitGroup
	for range 6 {
		readers.Go(func() { owner.call("POST", base+"/read-all", `{}`, 200) })
		readers.Go(func() { owner.call("POST", base+"/notice-21/read", `{}`, 200) })
	}
	readers.Wait()
	f.restart()
	owner.base = f.server.URL
	page = owner.call("GET", base+"?unread=true", "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 0 || page["unread_count"] != float64(0) {
		t.Fatalf("read-all did not persist: %v", page)
	}
	all := owner.call("GET", base, "", 200)["data"].(map[string]any)
	if all["items"].([]any)[0].(map[string]any)["read_at"] == nil {
		t.Fatal("missing persisted read timestamp")
	}
	newIdentityClient(t, f.server.URL).call("GET", base, "", 401)
	for _, origin := range []string{"", "https://evil.example"} {
		r := httptest.NewRequest(http.MethodPost, base+"/read-all", strings.NewReader(`{}`))
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		f.server.Config.Handler.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("untrusted origin accepted: %d", w.Code)
		}
	}
	owner.call("POST", base+"/notice-22/read", `null`, 400)
	owner.call("POST", base+"/read-all", `{"user_id":"other"}`, 400)
	f.h.sql(`UPDATE users SET payments_blocked=true WHERE email='inbox@example.test'`)
	owner.call("GET", base, "", 200)
	owner.call("POST", base+"/read-all", `{}`, 200)
	key := owner.call("POST", "/api/v1/dashboard/api-keys", `{"name":"Inbox isolation"}`, 201)["data"].(map[string]any)["secret"].(string)
	request, _ := http.NewRequest("GET", owner.base+base, nil)
	request.Header.Set("Authorization", "Bearer "+key)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatalf("API key bypassed session-only inbox: %d", response.StatusCode)
	}
	f.h.sql(`UPDATE users SET access_frozen=true WHERE email='inbox@example.test'`)
	owner.call("GET", base, "", 403)
	owner.call("GET", base+"/unread-count", "", 403)
	owner.call("POST", base+"/notice-22/read", `{}`, 403)
	owner.call("POST", base+"/read-all", `{}`, 403)
}

func TestNotificationCredentialIncidentSurvivesRejectedRotationsUntilRealRecovery(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "incident@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	paymentCall(t, c, "incident-active", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)
	var status atomic.Int64
	var calls atomic.Int64
	status.Store(503)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(int(status.Load()))
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true})
	}))
	defer server.Close()
	worker := settlementWorker(t, f, server.URL)
	poll := func() {
		t.Helper()
		f.clock.Add(int64(31 * time.Second))
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				if err := worker.Poll(context.Background()); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
	}
	const inbox = "/api/v1/dashboard/notifications"
	assertKinds := func(kinds ...string) []any {
		t.Helper()
		page := c.call("GET", inbox, "", 200)["data"].(map[string]any)
		items := page["items"].([]any)
		if len(items) != len(kinds) {
			t.Fatalf("want kinds %v: %v", kinds, page)
		}
		for i, kind := range kinds {
			if items[i].(map[string]any)["kind"] != kind {
				t.Fatalf("want kinds %v: %v", kinds, page)
			}
		}
		return items
	}
	poll()
	assertKinds()
	status.Store(401)
	poll()
	items := assertKinds("credential_rejected")
	incident := c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)["credential_incident"].(map[string]any)
	if items[0].(map[string]any)["link"] != "/koneksi#connection-"+connection || incident["id"] == "" {
		t.Fatalf("missing repair link/incident: %v %v", items, incident)
	}
	before := calls.Load()
	poll()
	if calls.Load() != before {
		t.Fatal("rejected token kept polling")
	}
	rotate := func() {
		c.call("POST", "/api/v1/provider-connections/"+connection+"/token", `{"provider_token":"new-token","same_account_confirmed":true}`, 200)
	}
	rotate()
	assertKinds("credential_rejected") // Saving is not recovery.
	poll()
	assertKinds("credential_rejected") // New rejected token is the same incident.
	c.call("POST", inbox+"/read-all", `{}`, 200)
	f.restart()
	c.base = f.server.URL
	worker = settlementWorker(t, f, server.URL)
	rotate()
	status.Store(503)
	poll()
	assertKinds("credential_rejected") // Temporary failure does not close it.
	status.Store(200)
	poll()
	assertKinds("connection_recovered", "credential_rejected")
	connectionData := c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
	if connectionData["credential_incident"] != nil || connectionData["status"] != "healthy" {
		t.Fatalf("incident not closed: %v", connectionData)
	}
	poll()
	assertKinds("connection_recovered", "credential_rejected")
	status.Store(401)
	poll()
	assertKinds("credential_rejected", "connection_recovered", "credential_rejected")
	if count := c.call("GET", inbox+"/unread-count", "", 200)["data"].(map[string]any)["unread_count"]; count != float64(2) {
		t.Fatalf("read-all/new incident count: %v", count)
	}
}

func TestNotificationIncidentAndRecoveryRollbackWithConnectionStatus(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "atomic-incident@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	id := m["connection"].(map[string]any)["id"].(string)
	paymentCall(t, c, "atomic-incident", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)
	var status atomic.Int64
	status.Store(401)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(int(status.Load()))
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true})
	}))
	defer server.Close()
	worker := settlementWorker(t, f, server.URL, 1)
	failNotifications := func() {
		f.h.sql(`CREATE FUNCTION reject_notice_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture'; END $$; CREATE TRIGGER reject_notice_fixture BEFORE INSERT ON user_notifications FOR EACH ROW EXECUTE FUNCTION reject_notice_fixture()`)
	}
	allowNotifications := func() {
		f.h.sql(`DROP TRIGGER reject_notice_fixture ON user_notifications; DROP FUNCTION reject_notice_fixture()`)
	}
	connection := func() map[string]any {
		return c.call("GET", "/api/v1/provider-connections/"+id, "", 200)["data"].(map[string]any)
	}
	failNotifications()
	f.clock.Add(int64(31 * time.Second))
	if err := worker.Poll(context.Background()); err == nil {
		t.Fatal("notification insert should fail")
	}
	if got := connection(); got["status"] != "untested" || got["credential_incident"] != nil {
		t.Fatalf("partial incident commit: %v", got)
	}
	allowNotifications()
	f.clock.Add(int64(31 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	incident := connection()["credential_incident"].(map[string]any)["id"]
	c.call("POST", "/api/v1/provider-connections/"+id+"/token", `{"provider_token":"working-token","same_account_confirmed":true}`, 200)
	status.Store(200)
	failNotifications()
	if err := worker.Poll(context.Background()); err == nil {
		t.Fatal("recovery notification should fail")
	}
	if got := connection(); got["status"] != "untested" || got["credential_incident"].(map[string]any)["id"] != incident {
		t.Fatalf("partial recovery commit: %v", got)
	}
	allowNotifications()
	f.clock.Add(int64(31 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	page := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 2 || connection()["credential_incident"] != nil {
		t.Fatalf("recovery retry lost or duplicated notice: %v", page)
	}
}

func TestNotificationObjectLinksRespectOwnershipArchiveAndUnavailableData(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "links@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	other := verifiedOwner(t, f, "other-links@example.test")
	otherMerchant := other.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	otherPayment := paymentCall(t, other, "private-link", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	ownerID := c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string)
	for _, fixture := range []struct{ id, kind, object, link string }{
		{"archived", "merchant", m["id"].(string), "/merchant#merchant-" + m["id"].(string)},
		{"foreign", "payment", otherPayment["id"].(string), "/transaksi/" + otherPayment["id"].(string)},
		{"missing", "connection", "removed", "/koneksi#connection-removed"},
		{"unsafe", "", "", "https://evil.example"},
		{"foreign-connection", "connection", otherMerchant["connection"].(map[string]any)["id"].(string), "/koneksi#connection-" + otherMerchant["connection"].(map[string]any)["id"].(string)},
	} {
		f.h.sql(fmt.Sprintf(`INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,link,object_type,object_id,created_at) VALUES('%s','%s','fixture','%s','Judul','Isi','%s','%s','%s',now())`, fixture.id, ownerID, fixture.id, fixture.link, fixture.kind, fixture.object))
	}
	c.call("POST", "/api/v1/dashboard/merchants/"+m["id"].(string)+"/archive", `{}`, 200)
	page := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
	for _, raw := range page["items"].([]any) {
		item := raw.(map[string]any)
		if item["id"] == "archived" {
			if item["object_state"] != "archived" || item["link"] == "" {
				t.Fatalf("archive target lost: %v", item)
			}
		} else if item["object_state"] != "unavailable" || item["link"] != "" {
			t.Fatalf("unsafe or missing object link exposed: %v", item)
		}
	}
	c.call("GET", "/api/v1/dashboard/transactions/"+otherPayment["id"].(string), "", 404)
	c.call("GET", "/api/v1/provider-connections/"+otherMerchant["connection"].(map[string]any)["id"].(string), "", 404)
}

func TestNotificationStaleRejectedCredentialResultCannotOpenIncident(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "stale-incident@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	id := m["connection"].(map[string]any)["id"].(string)
	paymentCall(t, c, "stale-incident", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)
	entered, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(entered); <-release; w.WriteHeader(401) }))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL, 1)
	done := make(chan error, 1)
	go func() { done <- worker.Poll(context.Background()) }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("worker did not reach provider")
	}
	c.call("POST", "/api/v1/provider-connections/"+id+"/token", `{"provider_token":"newer-token","same_account_confirmed":true}`, 200)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	page := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
	connection := c.call("GET", "/api/v1/provider-connections/"+id, "", 200)["data"].(map[string]any)
	if len(page["items"].([]any)) != 0 || connection["credential_incident"] != nil || connection["status"] != "untested" {
		t.Fatalf("stale credential failure escaped fencing: %v %v", page, connection)
	}
}
