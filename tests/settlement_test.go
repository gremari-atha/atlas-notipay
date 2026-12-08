package tests

import (
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/synthetic"
	"atlas-notipay/internal/providersession"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const fixtureEncryptionKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func settlementWorker(t *testing.T, f *identityFixture, endpoint string, concurrency ...int) *payment.Worker {
	t.Helper()
	credentials, err := merchant.New(f.pool, fixtureEncryptionKey)
	if err != nil {
		t.Fatal(err)
	}
	now := func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }
	workers := 2
	if len(concurrency) > 0 {
		workers = concurrency[0]
	}
	return payment.NewWorker(payment.New(f.pool, "http://atlas.example.test", now), credentials, synthetic.HTTP{Endpoint: endpoint}, payment.WorkerConfig{Concurrency: workers})
}

func TestSettlementNeverConsumesPartialPaginationAndChoosesEarliestStringID(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "pages@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "pages", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	late := evidenceRecord(p, connection, "2")
	late.ReceivedAt = late.ReceivedAt.Add(time.Second)
	early := evidenceRecord(p, connection, "10")
	tie := evidenceRecord(p, connection, "02")
	var calls atomic.Int64
	var complete atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := calls.Add(1)
		if !complete.Load() { // Valid candidate followed by a stuck repeated cursor.
			_ = json.NewEncoder(w).Encode(provider.Page{Records: []provider.Record{late}, NextCursor: "same"})
			return
		}
		switch call {
		case 1:
			_ = json.NewEncoder(w).Encode(provider.Page{Records: []provider.Record{late}, NextCursor: "same"})
		case 2:
			_ = json.NewEncoder(w).Encode(provider.Page{Records: []provider.Record{early}, NextCursor: "same"})
		case 3:
			_ = json.NewEncoder(w).Encode(provider.Page{Records: []provider.Record{tie}, NextCursor: "same"})
		default:
			_ = json.NewEncoder(w).Encode(provider.Page{Complete: true})
		}
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	id := p["id"].(string)
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)["status"]; got != "pending" {
		t.Fatalf("partial result settled: %v", got)
	}
	assertRegistrationBonus(t, c)
	calls.Store(0)
	complete.Store(true)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)
	if got["status"] != "success" || got["provider_evidence"].(map[string]any)["id"] != "02" || calls.Load() != 4 {
		t.Fatalf("must complete all pages then use earliest/string ordering: %v; calls=%d", got, calls.Load())
	}
}

func TestSettlementConcurrentFeesNegativeBalanceAndAtomicNotification(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "negative@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	// A second logical provider account makes both settlements contend on the
	// same credit account, not just serialize behind one connection claim.
	f.h.sql(`INSERT INTO provider_connections(id,user_id,provider,token_encrypted) SELECT 'second-account',user_id,provider,token_encrypted FROM provider_connections; INSERT INTO merchants(id,user_id,name,code,qris_payload,connection_id,unique_code_min,unique_code_max,whatsapp,webhook_secret_encrypted) SELECT 'second-shop',user_id,'Second','second',qris_payload,'second-account',0,999,whatsapp,webhook_secret_encrypted FROM merchants; UPDATE global_settings SET rate_percent=0.5`)
	// The copied encrypted credential has different AAD, so arrange a genuinely
	// sealed fixture token for the second connection using the public onboarding
	// service's envelope format, not a production credential write endpoint.
	sealFixtureConnection(t, f, c.call("GET", "/api/v1/auth/me", "", 200)["data"].(map[string]any)["id"].(string), "second-account")
	p1 := paymentCall(t, c, "fee-one", map[string]any{"merchant_code": "toko-01_A", "amount": 150000}, 201)["data"].(map[string]any)
	p2 := paymentCall(t, c, "fee-two", map[string]any{"merchant_code": "second", "amount": 150000}, 201)["data"].(map[string]any)
	p3 := paymentCall(t, c, "fee-three", map[string]any{"merchant_code": "toko-01_A", "amount": 100}, 201)["data"].(map[string]any)
	assertRegistrationBonus(t, c)
	var third atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		p := p1
		if req.ConnectionID == "second-account" {
			p = p2
		} else if third.Load() {
			p = p3
		}
		providerID := "shared-id"
		if third.Load() && req.ConnectionID != "second-account" {
			providerID = "third-id"
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, req.ConnectionID, providerID)}})
	}))
	defer server.Close()
	// Fail only the second posting's negative notification. This must roll back
	// its evidence consumption, status, debit, event, and amount release too.
	f.h.sql(`CREATE FUNCTION reject_negative_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture'; END $$; CREATE TRIGGER reject_negative_fixture BEFORE INSERT ON user_notifications FOR EACH ROW EXECUTE FUNCTION reject_negative_fixture()`)
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL)
	if err := worker.Poll(context.Background()); err == nil {
		t.Fatal("notification failure must fail one settlement")
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(250) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("partial debit escaped: %v", credits)
	}
	f.h.sql(`DROP TRIGGER reject_negative_fixture ON user_notifications; DROP FUNCTION reject_negative_fixture()`)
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
	credits = c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(-500) || len(credits["entries"].([]any)) != 3 {
		t.Fatalf("two fees must post once despite negative balance: %v", credits)
	}
	for _, p := range []map[string]any{p1, p2} {
		got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
		if got["status"] != "success" {
			t.Fatalf("accepted payment lost: %v", got)
		}
	}
	if e := paymentCall(t, c, "new", map[string]any{"merchant_code": "toko-01_A", "amount": 1}, 409)["error"].(map[string]any); e["code"] != "insufficient_credit" {
		t.Fatalf("negative balance allowed creation: %v", e)
	}
	third.Store(true)
	f.clock.Add(int64(31 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	credits = c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(-501) || len(credits["entries"].([]any)) != 4 {
		t.Fatalf("accepted third fee must post while negative: %v", credits)
	}
	notices := c.call("GET", "/api/v1/dashboard/notifications", "", 200)["data"].(map[string]any)
	items := notices["items"].([]any)
	if len(items) != 1 || notices["unread_count"] != float64(1) || items[0].(map[string]any)["kind"] != "negative_balance" || items[0].(map[string]any)["link"] == "" {
		t.Fatalf("negative crossing must notify once, not for every fee/payment: %v", notices)
	}
	f.restart()
	c.base = f.server.URL
	if count := c.call("GET", "/api/v1/dashboard/notifications/unread-count", "", 200)["data"].(map[string]any)["unread_count"]; count != float64(1) {
		t.Fatalf("crossing notification lost after restart: %v", count)
	}
}

func sealFixtureConnection(t *testing.T, f *identityFixture, userID, id string, tokens ...string) {
	t.Helper()
	token := providersession.Encode(providersession.Session{Version: 1, Provider: "gopay", AccessToken: "private-provider-token", MerchantID: "fixture-account", Stage: "ready"})
	if len(tokens) > 0 {
		token = tokens[0]
	}
	envelope := fixtureSecret(t, token, "provider_token/"+userID+"/"+id)
	f.h.sql(fmt.Sprintf(`UPDATE provider_connections SET token_encrypted=decode('%s','hex') WHERE id='%s'`, hex.EncodeToString(envelope), id))
}

func fixtureSecret(t *testing.T, token, aad string) []byte {
	t.Helper()
	key, _ := hex.DecodeString(fixtureEncryptionKey)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte{1}, aead.Seal(nil, nil, []byte(token), []byte(aad))...)
}

func TestSettlementRejectsInvalidEvidenceAndExclusiveTimeBoundaries(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "matching@example.test")
	config := merchantInput()
	config["outlet_filter"] = "Toko Atlas"
	m := c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "matching", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	var records []provider.Record
	for i, change := range []func(*provider.Record){
		func(r *provider.Record) { r.Amount-- }, func(r *provider.Record) { r.Amount++ }, func(r *provider.Record) { r.Amount = 12550 }, func(r *provider.Record) { r.Status = "unknown" }, func(r *provider.Record) { r.Status = "processing" }, func(r *provider.Record) { r.Provider = "other" }, func(r *provider.Record) { r.ConnectionID = "other" }, func(r *provider.Record) { r.OutletName = "Toko Atlas extra" }, func(r *provider.Record) { r.OutletName = "" }, func(r *provider.Record) { r.ReceivedAt = r.ReceivedAt.Add(-time.Microsecond) }, func(r *provider.Record) { r.ReceivedAt, _ = time.Parse(time.RFC3339Nano, p["expires_at"].(string)) }, func(r *provider.Record) { r.ID = " " }, func(r *provider.Record) { r.Currency = "USD" }, func(r *provider.Record) { r.TimeMeaning = "created" }, func(r *provider.Record) { r.Evidence.BodySHA256 = strings.Repeat("x", 64) },
	} {
		r := evidenceRecord(p, connection, string(rune('a'+i)))
		change(&r)
		records = append(records, r)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: records})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "pending" {
		t.Fatalf("invalid evidence accepted: %v", got)
	}
	assertRegistrationBonus(t, c)
}

func TestSettlementStaleLeaseAndRotatedCredentialsCannotApplyHTTPResults(t *testing.T) {
	for _, mode := range []string{"expired_lease", "new_generation", "new_credential"} {
		t.Run(mode, func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "stale@example.test")
			m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
			connection := m["connection"].(map[string]any)["id"].(string)
			p := paymentCall(t, c, "stale", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
			entered, release := make(chan struct{}, 1), make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				entered <- struct{}{}
				<-release
				_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "stale-evidence")}})
			}))
			defer server.Close()
			f.clock.Add(int64(10 * time.Second))
			// Isolate the old claimant. A second goroutine starting after the
			// clock jump could legally take over the expired lease instead.
			worker := settlementWorker(t, f, server.URL, 1)
			done := make(chan error, 1)
			go func() { done <- worker.Poll(context.Background()) }()
			select {
			case <-entered:
			case <-time.After(5 * time.Second):
				close(release)
				t.Fatal("worker never reached HTTP")
			}
			// This DB update during a blocked HTTP call also proves there is no DB
			// transaction/connection lock retained for the duration of network I/O.
			switch mode {
			case "expired_lease":
				f.clock.Add(int64(30 * time.Second))
			case "new_generation":
				f.h.sql(`UPDATE connection_jobs SET generation=generation+1`)
			case "new_credential":
				f.h.sql(`UPDATE provider_connections SET credential_version=credential_version+1`)
			}
			close(release)
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "pending" {
				t.Fatalf("stale worker changed result: %v", got)
			}
			assertRegistrationBonus(t, c)
		})
	}
}

func TestSettlementSchedulerSpreadsConnectionsAndNeverPollsIdleOrOnReads(t *testing.T) {
	f := newIdentityFixture(t)
	var owners []*identityClient
	for i := range 4 {
		c := verifiedOwner(t, f, fmt.Sprintf("schedule-%d@example.test", i))
		c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
		owners = append(owners, c)
		if i < 3 {
			paymentCall(t, c, "schedule", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)
		}
	}
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true})
	}))
	defer server.Close()
	worker := settlementWorker(t, f, server.URL)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 0 {
		t.Fatal("initial provider jobs must be spread over the first ten seconds, not burst at creation")
	}
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("concurrency batch bound not respected: %d", calls.Load())
	}
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("shared connection due interval or idle selection incorrect: %d", calls.Load())
	}
	for _, c := range owners {
		c.call("GET", "/api/v1/dashboard", "", 200)
		c.call("GET", "/api/v1/provider-connections", "", 200)
	}
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatal("reads or idle connections caused extra provider calls")
	}
	f.clock.Add(int64(9 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatal("ten-second target interval ignored")
	}
}

func evidenceRecord(p map[string]any, connection, id string) provider.Record {
	at, _ := time.Parse(time.RFC3339Nano, p["created_at"].(string))
	hash := sha256.Sum256([]byte("synthetic fixture, not live provider evidence"))
	return provider.Record{Provider: "gopay", ConnectionID: connection, ID: id, Amount: int64(p["total"].(float64)), Currency: "IDR", AmountBasis: "gross", Status: "success", ReceivedAt: at, TimeMeaning: "provider_received", TimePrecision: "1us", RawTime: at.Format(time.RFC3339Nano), RawStatus: "synthetic_success", OutletID: "fixture-outlet", OutletName: "Toko Atlas", SourceMerchantID: "fixture-account", Evidence: provider.Provenance{Kind: "synthetic", Reference: "ticket-09-controlled-fixture", BodySHA256: hex.EncodeToString(hash[:])}}
}

func TestSettlementSuccessAndFeeSurviveReloadAndReplay(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "settle@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "settle", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	record := evidenceRecord(p, connection, "000900719925474099312345")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var search provider.Request
		if err := json.NewDecoder(r.Body).Decode(&search); err != nil {
			t.Error(err)
		}
		if search.Credential != "private-provider-token" || search.ConnectionID != connection || search.From.After(record.ReceivedAt) || !search.Until.After(record.ReceivedAt) {
			t.Error("invalid source, credential, or search range")
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{record}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	id := p["id"].(string)
	got := c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)
	if got["status"] != "success" {
		t.Fatalf("payment not recognized: %v", got)
	}
	evidence := got["provider_evidence"].(map[string]any)
	if evidence["id"] != record.ID || evidence["provenance"].(map[string]any)["kind"] != "synthetic" {
		t.Fatalf("missing evidence: %v", evidence)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(874) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("fee must post once: %v", credits)
	}
	f.restart()
	c.base = f.server.URL
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	got = c.call("GET", "/api/v1/dashboard/transactions/"+id, "", 200)["data"].(map[string]any)
	if got["status"] != "success" || got["fee"] != float64(126) {
		t.Fatalf("lost settlement: %v", got)
	}
	credits = c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(874) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("replay charged twice: %v", credits)
	}
}

func TestSettlementRechecksDeadlineAndLeaseAfterWaitingForBalanceLock(t *testing.T) {
	for _, boundary := range []string{"checking_end", "lease_end"} {
		t.Run(boundary, func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "locked@example.test")
			m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
			connection := m["connection"].(map[string]any)["id"].(string)
			p := paymentCall(t, c, "locked", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
			f.clock.Add(int64(10 * time.Second))
			block, err := f.pool.Begin(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer block.Rollback(context.Background())
			if _, err = block.Exec(context.Background(), `SELECT balance FROM credit_accounts FOR UPDATE`); err != nil {
				t.Fatal(err)
			}
			responded := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "locked")}})
				close(responded)
			}))
			defer server.Close()
			worker := settlementWorker(t, f, server.URL, 1)
			done := make(chan error, 1)
			go func() { done <- worker.Poll(context.Background()) }()
			<-responded
			// Synchronize on the externally imposed DB lock, not a sleep or worker
			// internals. Waiting transactions are an arrangement/coordination only;
			// all assertions of payment and accounting behavior remain HTTP.
			deadline := time.Now().Add(5 * time.Second)
			for {
				var waiting bool
				err = f.pool.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND datname=current_database())`).Scan(&waiting)
				if err != nil {
					t.Fatal(err)
				}
				if waiting {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("worker did not reach balance lock")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if boundary == "checking_end" {
				at, _ := time.Parse(time.RFC3339Nano, p["checking_ends_at"].(string))
				f.clock.Store(at.UnixNano())
			} else {
				f.clock.Add(int64(30 * time.Second))
			}
			if err = block.Commit(context.Background()); err != nil {
				t.Fatal(err)
			}
			if err = <-done; err != nil {
				t.Fatal(err)
			}
			got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			if got["status"] == "success" {
				t.Fatalf("settlement committed after %s while waiting on DB lock", boundary)
			}
			assertRegistrationBonus(t, c)
		})
	}
}

func TestSettlementConnectionFailureBackoffAndCredentialRejectionAreVisible(t *testing.T) {
	for _, tc := range []struct {
		name            string
		httpStatus      int
		status, failure string
	}{{"timeout", 503, "temporary_failure", "temporary"}, {"rejected", 401, "credentials_rejected", "credential_rejected"}, {"malformed", 200, "temporary_failure", "incomplete"}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "failures@example.test")
			m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
			connection := m["connection"].(map[string]any)["id"].(string)
			p := paymentCall(t, c, "failure", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
			var calls atomic.Int64
			var healthy atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if healthy.Load() {
					_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "recovered")}})
					return
				}
				w.WriteHeader(tc.httpStatus)
				_, _ = w.Write([]byte(`{"synthetic_malformed":true}`))
			}))
			defer server.Close()
			f.clock.Add(int64(10 * time.Second))
			worker := settlementWorker(t, f, server.URL)
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got := c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
			if got["status"] != tc.status || got["last_failure"] != tc.failure || got["last_checked_at"] == nil {
				t.Fatalf("connection failure not actionable: %v", got)
			}
			newStatus := 201
			if tc.failure == "credential_rejected" {
				newStatus = 409
			}
			paymentCall(t, c, "new-while-failing", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, newStatus)
			f.clock.Add(int64(9 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			if calls.Load() != 1 {
				t.Fatal("backoff ignored")
			}
			if tc.failure == "credential_rejected" {
				f.clock.Add(int64(time.Minute))
				if err := worker.Poll(context.Background()); err != nil {
					t.Fatal(err)
				}
				if calls.Load() != 1 {
					t.Fatal("rejected token retried without rotation")
				}
				f.h.sql(`UPDATE provider_connections SET status='untested',credential_version=credential_version+1`)
			} else {
				f.clock.Add(int64(time.Second))
				if err := worker.Poll(context.Background()); err != nil {
					t.Fatal(err)
				}
				if calls.Load() != 2 {
					t.Fatal("temporary failure did not retry")
				}
				f.clock.Add(int64(19 * time.Second))
				if err := worker.Poll(context.Background()); err != nil {
					t.Fatal(err)
				}
				if calls.Load() != 2 {
					t.Fatal("exponential backoff ignored")
				}
				f.clock.Add(int64(time.Second))
			}
			healthy.Store(true)
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got = c.call("GET", "/api/v1/provider-connections/"+connection, "", 200)["data"].(map[string]any)
			if got["status"] != "healthy" || got["last_failure"] != "" {
				t.Fatalf("real access recovery not shown: %v", got)
			}
		})
	}
}

func TestSettlementConsumedIdentitySurvivesTokenRotationAndAmountReuse(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "dedupe@example.test")
	config := merchantInput()
	config["unique_code_min"], config["unique_code_max"] = 7, 7
	m := c.call("POST", "/api/v1/onboarding", jsonInput(config), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	input := map[string]any{"merchant_code": "toko-01_A", "amount": 25100}
	p := paymentCall(t, c, "first", input, 201)["data"].(map[string]any)
	var mu sync.Mutex
	record := evidenceRecord(p, connection, "0000123")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{record, record}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Same total is immediately reusable after success; consumption is not.
	p2 := paymentCall(t, c, "second", input, 201)["data"].(map[string]any)
	if p2["total"] != p["total"] {
		t.Fatal("success did not release amount")
	}
	mu.Lock()
	record = evidenceRecord(p2, connection, "0000123")
	mu.Unlock()
	f.h.sql(`UPDATE provider_connections SET credential_version=credential_version+1,status='untested'`)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := c.call("GET", "/api/v1/dashboard/transactions/"+p2["id"].(string), "", 200)["data"].(map[string]any)
	if got["status"] != "pending" {
		t.Fatal("consumed ID reused after token rotation")
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(874) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("duplicate charged fee: %v", credits)
	}
	mu.Lock()
	record.ID = "123"
	mu.Unlock() // Leading zero is part of the string identity.
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	got = c.call("GET", "/api/v1/dashboard/transactions/"+p2["id"].(string), "", 200)["data"].(map[string]any)
	if got["status"] != "success" {
		t.Fatal("distinct string provider identity was collapsed")
	}
	events := c.call("GET", "/api/v1/dashboard/transactions/"+p2["id"].(string)+"/events", "", 200)["data"].([]any)
	if len(events) != 2 || !strings.Contains(events[1].(map[string]any)["body"].(string), `"provider_evidence"`) {
		t.Fatalf("success evidence/event not atomic: %v", events)
	}
}

func TestSettlementExpiryRaceAndLateResultsNeverReopenFinalStatus(t *testing.T) {
	for _, onTime := range []bool{true, false} {
		t.Run(fmt.Sprintf("within_window_%t", onTime), func(t *testing.T) {
			f := newIdentityFixture(t)
			c := verifiedOwner(t, f, "race-expiry@example.test")
			m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
			connection := m["connection"].(map[string]any)["id"].(string)
			p := paymentCall(t, c, "race", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
			expires, _ := time.Parse(time.RFC3339Nano, p["expires_at"].(string))
			end, _ := time.Parse(time.RFC3339Nano, p["checking_ends_at"].(string))
			at := expires
			if !onTime {
				at = end
			}
			// Start just before a logical boundary, return the HTTP result exactly
			// at it, while the independent production expiry worker runs too.
			f.clock.Store(at.Add(-time.Second).UnixNano())
			entered, release := make(chan struct{}), make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				close(entered)
				<-release
				_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "on-time-provider-evidence")}})
			}))
			defer server.Close()
			worker := settlementWorker(t, f, server.URL)
			done := make(chan error, 1)
			go func() { done <- worker.Poll(context.Background()) }()
			<-entered
			f.clock.Store(at.UnixNano())
			deadlines := payment.New(f.pool, "", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() })
			var wg sync.WaitGroup
			wg.Go(func() {
				if err := deadlines.AdvanceDeadlines(context.Background(), 100); err != nil {
					t.Error(err)
				}
			})
			close(release)
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			wg.Wait()
			want := "expired"
			balance := float64(1000)
			if onTime {
				want = "success"
				balance = 874
			}
			got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			if got["status"] != want {
				t.Fatalf("expiry/settlement race: want %s got %v", want, got)
			}
			credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
			if credits["balance"] != balance {
				t.Fatalf("wrong accounting after expiry race: %v", credits)
			}
			f.clock.Store(end.Add(time.Hour).UnixNano())
			if err := deadlines.AdvanceDeadlines(context.Background(), 100); err != nil {
				t.Fatal(err)
			}
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got = c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			if got["status"] != want {
				t.Fatal("terminal status was reopened")
			}
		})
	}
}

func TestSettlementRestartBeforeCommitRetriesOriginalEvidenceWithoutLostEffects(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "restart-settle@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "restart", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	var requestsMu sync.Mutex
	var ranges []provider.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		requestsMu.Lock()
		ranges = append(ranges, req)
		requestsMu.Unlock()
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, "retry-evidence")}})
	}))
	defer server.Close()
	f.h.sql(`CREATE FUNCTION reject_success_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.body::jsonb->>'type'='payment.success' THEN RAISE EXCEPTION 'fixture'; END IF; RETURN NEW; END $$; CREATE TRIGGER reject_success_fixture BEFORE INSERT ON payment_events FOR EACH ROW EXECUTE FUNCTION reject_success_fixture()`)
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL)
	if err := worker.Poll(context.Background()); err == nil {
		t.Fatal("success event fault did not abort settlement")
	}
	assertRegistrationBonus(t, c)
	got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if got["status"] != "pending" {
		t.Fatal("status escaped failed commit")
	}
	f.h.sql(`DROP TRIGGER reject_success_fixture ON payment_events; DROP FUNCTION reject_success_fixture()`)
	f.restart()
	c.base = f.server.URL
	f.clock.Add(int64(30 * time.Second))
	if err := settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	got = c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
	if got["status"] != "success" || got["checking_ends_at"] != p["checking_ends_at"] {
		t.Fatalf("restart lost work or extended window: %v", got)
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(874) || len(credits["entries"].([]any)) != 2 {
		t.Fatalf("restart duplicated/lost fee: %v", credits)
	}
	requestsMu.Lock()
	defer requestsMu.Unlock()
	if len(ranges) != 2 || !ranges[0].From.Equal(ranges[1].From) || !ranges[0].Until.Equal(ranges[1].Until) {
		t.Fatal("restart advanced search checkpoint instead of overlapping active window")
	}
}

func TestSettlementLeaseTakeoverIgnoresOldWorkerAndSharesOneConnectionFetch(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "takeover@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	p := paymentCall(t, c, "takeover", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	p2 := paymentCall(t, c, "shared", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := calls.Add(1)
		id := "new-worker"
		if call == 1 {
			close(entered)
			<-release
			id = "old-worker"
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, connection, id), evidenceRecord(p2, connection, id+"-second")}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL, 1)
	done := make(chan error, 1)
	go func() { done <- worker.Poll(context.Background()) }()
	<-entered
	for range 4 {
		if err := worker.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("multiple workers polled a leased connection")
	}
	f.clock.Add(int64(30 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	for i, item := range []map[string]any{p, p2} {
		got := c.call("GET", "/api/v1/dashboard/transactions/"+item["id"].(string), "", 200)["data"].(map[string]any)
		want := "new-worker"
		if i == 1 {
			want += "-second"
		}
		if got["status"] != "success" || got["provider_evidence"].(map[string]any)["id"] != want {
			t.Fatalf("stale result overwrote new worker: %v", got)
		}
	}
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if credits["balance"] != float64(748) || len(credits["entries"].([]any)) != 3 || calls.Load() != 2 {
		t.Fatalf("shared fetch/fee dedupe failed: %v calls=%d", credits, calls.Load())
	}
}

func TestSettlementFailingConnectionDoesNotPreventAnotherConnectionSuccess(t *testing.T) {
	f := newIdentityFixture(t)
	one := verifiedOwner(t, f, "outage-one@example.test")
	two := verifiedOwner(t, f, "outage-two@example.test")
	m1 := one.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	m2 := two.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	c1 := m1["connection"].(map[string]any)["id"].(string)
	c2 := m2["connection"].(map[string]any)["id"].(string)
	p1 := paymentCall(t, one, "outage-one", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	p2 := paymentCall(t, two, "outage-two", map[string]any{"merchant_code": "toko-01_A", "amount": 25100}, 201)["data"].(map[string]any)
	var recoverConnection atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.ConnectionID == c1 && !recoverConnection.Load() {
			w.WriteHeader(503)
			return
		}
		p := p2
		if req.ConnectionID == c1 {
			p = p1
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{evidenceRecord(p, req.ConnectionID, "same-id-in-independent-accounts")}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL)
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := one.call("GET", "/api/v1/dashboard/transactions/"+p1["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "pending" {
		t.Fatal("outage produced success")
	}
	if got := two.call("GET", "/api/v1/dashboard/transactions/"+p2["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "success" {
		t.Fatal("one connection outage blocked another")
	}
	assertRegistrationBonus(t, one)
	// Late-appearing provider data is found by re-reading the same active range.
	recoverConnection.Store(true)
	f.clock.Add(int64(10 * time.Second))
	if err := worker.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := one.call("GET", "/api/v1/dashboard/transactions/"+p1["id"].(string), "", 200)["data"].(map[string]any)["status"]; got != "success" {
		t.Fatal("late provider data was skipped")
	}
	connection := two.call("GET", "/api/v1/provider-connections/"+c2, "", 200)["data"].(map[string]any)
	if connection["status"] != "healthy" {
		t.Fatal("healthy connection was marked failed")
	}
}
