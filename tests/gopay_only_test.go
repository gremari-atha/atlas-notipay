package tests

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"atlas-notipay/internal/merchant"
)

func TestGoPayOnlyRejectsRemovedProviderAndManualTokenRoutes(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "gopay-only@example.test")
	for _, body := range []string{
		`{"provider":"shopeepay","phone":"081234567890"}`,
		`{"provider":"gopay","phone":"081234567890","device_report":"removed"}`,
		`{"provider":"gopay","phone":"081234567890","password":"removed"}`,
	} {
		providerAuthCall(t, c, "/api/v1/provider-auth", rand.Text(), body, 400)
	}
	input := merchantInput()
	input["provider"] = "shopeepay"
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 400)
	input["provider"] = "gopay"
	input["provider_token"] = "removed"
	c.call("POST", "/api/v1/onboarding", jsonInput(input), 400)
	c.call("POST", "/api/v1/provider-connections/removed/token", `{"provider_token":"removed","same_account_confirmed":true}`, 404)
	c.call("POST", "/api/v1/provider-auth/removed/select_store", `{"store_id":"removed"}`, 404)
}

func TestGoPayOnlyMigrationPreservesHistoricalRowsButStopsOperations(t *testing.T) {
	f := newIdentityFixture(t)
	c := verifiedOwner(t, f, "historical-provider@example.test")
	m := c.call("POST", "/api/v1/onboarding", jsonInput(merchantInput()), 201)["data"].(map[string]any)
	connection := m["connection"].(map[string]any)["id"].(string)
	goPay := providerAuthCall(t, c, "/api/v1/provider-auth", "preserved-gopay", `{"provider":"gopay","access_token":"preserved-access","refresh_token":"preserved-refresh","merchant_id":"preserved-scope"}`, 200)["data"].(map[string]any)["connection_id"].(string)
	p := paymentCall(t, c, "historical", map[string]any{"merchant_code": "toko-01_A", "amount": 1000}, 201)["data"].(map[string]any)
	// Arrange the pre-retirement database boundary in this disposable database.
	// No historical migration is rewritten and no production cleanup is executed.
	f.h.sql(`DROP TRIGGER supported_connection_provider ON provider_connections; DROP TRIGGER supported_auth_provider ON provider_auth_attempts; DROP FUNCTION require_supported_provider(); ALTER TABLE provider_connections DISABLE TRIGGER zz_preserve_provider_connection_owner`)
	if _, err := f.pool.Exec(context.Background(), `UPDATE provider_connections SET provider='shopeepay' WHERE id=$1`, connection); err != nil {
		t.Fatal(err)
	}
	f.h.sql(`ALTER TABLE provider_connections ENABLE TRIGGER zz_preserve_provider_connection_owner`)
	var before string
	query := `SELECT (SELECT string_agg(row_to_json(c)::text,'' ORDER BY id) FROM provider_connections c WHERE id=$1 OR provider='gopay') || (SELECT row_to_json(p)::text FROM payments p WHERE id=$2) || (SELECT string_agg(row_to_json(e)::text,'' ORDER BY id) FROM payment_events e WHERE payment_id=$2)`
	if err := f.pool.QueryRow(context.Background(), query, connection, p["id"]).Scan(&before); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../internal/operations/migrations/029_gopay_only.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.pool.Exec(context.Background(), string(migration)); err != nil {
		t.Fatal(err)
	}
	var after string
	if err = f.pool.QueryRow(context.Background(), query, connection, p["id"]).Scan(&after); err != nil || before != after {
		t.Fatal("retirement migration changed history")
	}
	// Maintenance still works on old rows, unlike a NOT VALID CHECK constraint.
	if _, err = f.pool.Exec(context.Background(), `UPDATE provider_connections SET last_failure='temporary' WHERE id=$1`, connection); err != nil {
		t.Fatal(err)
	}
	if _, err = f.pool.Exec(context.Background(), `INSERT INTO provider_connections(id,user_id,provider,token_encrypted) SELECT $2,user_id,'shopeepay',token_encrypted FROM provider_connections WHERE id=$1`, connection, rand.Text()); err == nil || !strings.Contains(err.Error(), "Only GoPay connections are supported") {
		t.Fatal("removed provider insert accepted")
	}
	if _, err = f.pool.Exec(context.Background(), `UPDATE provider_connections SET provider='shopeepay' WHERE id=$1`, goPay); err == nil || !strings.Contains(err.Error(), "Only GoPay connections are supported") {
		t.Fatal("removed provider update accepted")
	}
	if _, err = f.pool.Exec(context.Background(), `INSERT INTO provider_auth_attempts(id,actor,start_key,provider,state,encrypted,expires_at) SELECT $2,'user/'||user_id,$2,'shopeepay','starting',token_encrypted,now()+interval '15 minutes' FROM provider_connections WHERE id=$1`, connection, rand.Text()); err == nil || !strings.Contains(err.Error(), "Only GoPay connections are supported") {
		t.Fatal("removed auth insert accepted")
	}
	read := c.call("GET", "/api/v1/dashboard/merchants/"+m["id"].(string), "", 200)["data"].(map[string]any)
	if read["configuration_ready"] != false || read["unready_reason"] != "unsupported_provider" {
		t.Fatal("historical provider advertised as ready")
	}
	paymentCall(t, c, "no-new-legacy", map[string]any{"merchant_code": "toko-01_A", "amount": 2000}, 409)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("historical provider polled")
		fmt.Fprint(w, `{}`)
	}))
	defer server.Close()
	f.clock.Add(int64(10 * time.Second))
	if err = settlementWorker(t, f, server.URL).Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	service, err := merchant.New(f.pool, fixtureEncryptionKey)
	if err != nil {
		t.Fatal(err)
	}
	var owner string
	if err = f.pool.QueryRow(context.Background(), `SELECT user_id FROM provider_connections WHERE id=$1`, connection).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if err = service.RefreshProvider(context.Background(), owner, connection, 1); err == nil {
		t.Fatal("historical session refresh admitted")
	}
}
