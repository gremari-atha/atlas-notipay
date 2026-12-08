package tests

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/url"
	"strings"

	"atlas-notipay/internal/providersession"
)

// Symbolic test input, expanded by the fixture client BEFORE production HTTP.
// Merchant configuration now requires a pre-existing authenticated connection.
// This arranges that prerequisite in disposable SQL; OTP persistence itself is
// exercised through real HTTP in gopay_login_test.go. No production bypass exists.
const fixtureConnection = "fixture:authenticated-gopay"

func (c *identityClient) arrangeMerchant(body string) string {
	var input map[string]any
	decoder := json.NewDecoder(strings.NewReader(body))
	// Arrangement must not round the int64 bounds that the HTTP tests exercise.
	decoder.UseNumber()
	if c.fixture == nil || decoder.Decode(&input) != nil || input["connection_id"] != fixtureConnection {
		return body
	}
	f := c.fixture
	userID, kind := "", "atlas"
	u, _ := url.Parse(c.base)
	for _, cookie := range c.http.Jar.Cookies(u) {
		if cookie.Name == "atlas_session" {
			user, err := f.accounts.Authenticate(context.Background(), cookie.Value)
			if err != nil {
				return body
			}
			userID, kind = user.ID, "user"
		}
	}
	// Reuse a fixture account for a code; tests needing shared connections pass
	// the actual ID. Distinct codes model explicitly different provider accounts.
	id := "fixture-" + kind + "-" + userID + "-" + input["code"].(string)
	session := providersession.Session{Version: 1, Provider: "gopay", AccessToken: "private-provider-token", MerchantID: "fixture-account", Stage: "ready"}
	encrypted := fixtureSecret(c.t, providersession.Encode(session), "provider_token/"+userID+"/"+id)
	_, err := f.pool.Exec(context.Background(), `INSERT INTO provider_connections(id,user_id,owner_kind,provider,token_encrypted,auth_state,provider_merchant_id)
	VALUES($1,NULLIF($2,''),$3,'gopay',$4,'ready','fixture-account') ON CONFLICT(id) DO NOTHING`, id, userID, kind, encrypted)
	if err != nil {
		c.t.Fatal(err)
	}
	input["connection_id"] = id
	return jsonInput(input)
}

// Reconnect through the production session endpoint, preserving namespace and
// exercising all session/version/job fencing instead of the removed token API.
func reconnectFixture(c *identityClient, connection, access string) {
	c.t.Helper()
	input := map[string]any{"provider": "gopay", "access_token": access, "merchant_id": "fixture-account", "connection_id": connection, "same_account_confirmed": true}
	if strings.HasPrefix(connection, "fixture-atlas-") {
		providerAuthCall(c.t, c, "/api/v1/admin/provider-auth", rand.Text(), jsonInput(input), 200)
	} else {
		providerAuthCall(c.t, c, "/api/v1/provider-auth", rand.Text(), jsonInput(input), 200)
	}
}
