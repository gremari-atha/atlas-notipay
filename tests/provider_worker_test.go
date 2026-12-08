package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/synthetic"
	"atlas-notipay/internal/providersession"
)

func TestProviderSessionWorkerRefreshesThenSettlesWithNewVersionOnly(t *testing.T) {
	for _, name := range []string{"shopeepay", "gopay"} {
		t.Run(name, func(t *testing.T) {
			f, c, _ := integrationPaymentOwner(t)
			var owner, id string
			if err := f.pool.QueryRow(context.Background(), `SELECT user_id,id FROM provider_connections LIMIT 1`).Scan(&owner, &id); err != nil {
				t.Fatal(err)
			}
			session := providersession.Session{Version: 1, Provider: name, AccessToken: "old", RefreshToken: "refresh", AccountID: "11", MerchantID: "33", StoreID: "44", StaffID: "22", Nonce: "nonce", ClientID: "client", Stage: "ready"}
			sealFixtureConnection(t, f, owner, id, providersession.Encode(session))
			if _, err := f.pool.Exec(context.Background(), `UPDATE provider_connections SET provider=$2,auth_state='ready' WHERE id=$1`, id, name); err != nil {
				t.Fatal(err)
			}
			p := paymentCall(t, c, "refresh", map[string]any{"merchant_code": "toko-01_A", "amount": 25000}, 201)["data"].(map[string]any)
			record := evidenceRecord(p, id, "same-provider-id")
			record.Provider = name
			record.SourceMerchantID = "33"
			record.OutletID = "44"
			var refreshes, feeds atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/goid/token":
					refreshes.Add(1)
					fmt.Fprint(w, `{"access_token":"new","refresh_token":"new-refresh"}`)
				case "/api/v4/account/business/login_status":
					fmt.Fprint(w, `{"error":0,"data":{"userid":11}}`)
				case "/authenticate/login/token/":
					fmt.Fprint(w, "ok")
				case "/api/v4/account/business/login_toc":
					refreshes.Add(1)
					fmt.Fprint(w, `{"error":0,"data":{"nonce":"new-nonce"}}`)
				case "/account/login/tob/auth":
					http.SetCookie(w, &http.Cookie{Name: "__shopee_partner_website_x_token_live", Value: "e30.eyJ0b2tlbiI6Im5ldyIsInVzZXJpZCI6MjJ9.sig", Path: "/"})
					fmt.Fprint(w, "ok")
				case "/feed":
					feeds.Add(1)
					var req provider.Request
					_ = json.NewDecoder(r.Body).Decode(&req)
					if req.Credential == "old" {
						w.WriteHeader(401)
						return
					}
					if req.Credential != "new" || req.SourceMerchantID != "33" || req.OutletID != "44" {
						t.Error("worker did not use decoded scoped session")
					}
					_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{record}})
				default:
					t.Errorf("unexpected local path %s", r.URL.Path)
					w.WriteHeader(500)
				}
			}))
			defer server.Close()
			f.merchants.SetProviderHTTP(providersession.HTTP{TestBaseURL: server.URL})
			worker := payment.NewWorker(payment.New(f.pool, "http://atlas.example.test", func() time.Time { return time.Unix(0, f.clock.Load()).UTC() }), f.merchants, synthetic.HTTP{Endpoint: server.URL + "/feed"}, payment.WorkerConfig{Concurrency: 1})
			f.clock.Add(int64(10 * time.Second))
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got := c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			if got["status"] != "pending" || feeds.Load() != 1 || refreshes.Load() != 1 {
				t.Fatalf("refresh status=%v feeds=%d refreshes=%d", got["status"], feeds.Load(), refreshes.Load())
			}
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got = c.call("GET", "/api/v1/dashboard/transactions/"+p["id"].(string), "", 200)["data"].(map[string]any)
			if got["status"] != "success" || feeds.Load() != 2 || refreshes.Load() != 1 {
				t.Fatalf("renewed session did not settle: %v", got["status"])
			}
			if err := worker.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			if feeds.Load() != 2 {
				t.Fatal("idle connection was polled")
			}
		})
	}
}

func TestProviderSessionGoPayAtlasPurchaseUsesSharedFinancialPath(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "gopay-buyer@example.test")
	c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)
	admin := atlasAdmin(t, f)
	// Neither a user cookie on the Admin path nor an Admin cookie on the user
	// path can authenticate a provider-session operation.
	providerAuthCall(t, c, "/api/v1/admin/provider-auth", "user-denied", `{"provider":"gopay"}`, 401)
	providerAuthCall(t, admin, "/api/v1/provider-auth", "admin-denied", `{"provider":"gopay"}`, 401)
	a := providerAuthCall(t, admin, "/api/v1/admin/provider-auth", "platform", `{"provider":"gopay","merchant_id":"platform-merchant","access_token":"platform-fixture"}`, 200)["data"].(map[string]any)
	config := atlasInput()
	config["provider"] = "gopay"
	config["connection_id"] = a["connection_id"]
	delete(config, "provider_token")
	admin.call("PUT", "/api/v1/admin/atlas-merchant", jsonInput(config), 200)
	p := purchaseCall(t, c, "purchase-gopay", 50000, 201)["data"].(map[string]any)
	proof := evidenceRecord(p, a["connection_id"].(string), "gopay-platform-id")
	proof.Provider = "gopay"
	proof.SourceMerchantID = "platform-merchant"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req provider.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Provider != "gopay" || req.Credential != "platform-fixture" || req.SourceMerchantID != "platform-merchant" {
			t.Error("wrong platform scope")
		}
		_ = json.NewEncoder(w).Encode(provider.Page{Complete: true, Records: []provider.Record{proof}})
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	worker := settlementWorker(t, f, server.URL, 1)
	for range 2 {
		if err := worker.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	got := purchaseCall(t, c, "purchase-gopay", 50000, 200)["data"].(map[string]any)
	credits := c.call("GET", "/api/v1/credits", "", 200)["data"].(map[string]any)
	if got["status"] != "success" || got["fee"] != float64(0) || got["connection"] != nil || credits["balance"] != float64(51000) {
		t.Fatalf("GoPay purchase financial projection: %v %v", got["status"], credits["balance"])
	}
	var consumed, posted int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM provider_consumptions WHERE provider='gopay'`).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM credit_ledger WHERE kind='credit_purchase'`).Scan(&posted); err != nil {
		t.Fatal(err)
	}
	if consumed != 1 || posted != 1 {
		t.Fatal("duplicate purchase posting")
	}
}
