package providersession_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"atlas-notipay/internal/providersession"
)

func TestShopeeHTTPLoginChallengeMerchantStoreAndRestartableSession(t *testing.T) {
	otps := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "Mozilla/5.0 owner-flow-fixture" {
			t.Error("owner browser agent lost across login/scope persistence")
		}
		var in map[string]any
		if r.Method == "POST" {
			_ = json.NewDecoder(r.Body).Decode(&in)
		}
		switch r.URL.Path {
		case "/login":
			http.SetCookie(w, &http.Cookie{Name: "csrftoken", Value: "csrf", Path: "/"})
			fmt.Fprint(w, "html")
		case "/v2/shpsec/web/report":
			fmt.Fprint(w, `{"code":0,"data":{"riskToken":"account-device-context"}}`)
		case "/api/v4/account/business/check_password_migrate", "/api/v4/account/business/check_account_exist_by_password", "/api/v4/account/business/authenticate_toc_by_password":
			fmt.Fprint(w, `{"error":0,"data":{}}`)
		case "/api/v4/account/business/get_otp_settings":
			fmt.Fprint(w, `{"error":0,"data":{"default_channel":3,"available_channel_list":[3]}}`)
		case "/api/v4/account/business/send_otp":
			otps++
			if in["channel"] != float64(3) {
				t.Error("channel not selected from settings")
			}
			fmt.Fprint(w, `{"error":0,"data":{"seed":"delivery-accepted-not-proven"}}`)
		case "/api/v4/account/business/verify_otp":
			if in["phone"] != "(+62) 812 3456 7890" {
				t.Errorf("wrong phone wire: %v", in)
			}
			fmt.Fprint(w, `{"error":0,"data":{"otp_token":"verified-otp"}}`)
		case "/api/v4/account/business/authenticate_toc_by_otp":
			http.SetCookie(w, &http.Cookie{Name: "SPC_CLIENTID", Value: "client", Path: "/"})
			fmt.Fprint(w, `{"error":0,"data":{"toc_nonce":"nonce","toc_account":{"userid":9007199254740993}}}`)
		case "/account/login/auth", "/authenticate/login/token/":
			fmt.Fprint(w, "ok")
		case "/nb/mss/mer-detect-api/PartnerMerchantDetectServer/MerchantDetect":
			if r.Header.Get("X-Merchant-ToC-Nonce") != "nonce" || r.Header.Get("X-Merchant-RequestId") == "" {
				t.Error("missing discovery headers")
			}
			fmt.Fprint(w, `{"errorCode":0,"data":{"selectMerchant":{"merchantList":[{"merchantId":33,"staffTobUid":22,"merchantName":"Fixture merchant","isActive":true,"isBanned":false}]}}}`)
		case "/api/v4/account/business/login_toc":
			fmt.Fprint(w, `{"error":0,"data":{"nonce":"code"}}`)
		case "/account/login/tob/auth":
			token := "e30." + base64.RawURLEncoding.EncodeToString([]byte(`{"token":"feed-secret","userid":22}`)) + ".sig"
			http.SetCookie(w, &http.Cookie{Name: "__shopee_partner_website_x_token_live", Value: token, Path: "/"})
			fmt.Fprint(w, "ok")
		case "/merchant/v1/partner-web/get-store-list":
			fmt.Fprint(w, `{"code":0,"data":{"list":[{"storeId":44,"storeName":"Outlet"}],"storeCount":1}}`)
		default:
			t.Errorf("unexpected HTTP call: %s", r.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer server.Close()
	h := providersession.HTTP{TestBaseURL: server.URL}
	ctx := context.Background()
	s, err := h.Start(ctx, providersession.Input{Provider: "shopeepay", Phone: "081234567890", DeviceReport: "synthetic-owner-flow-report", DeviceReportAt: time.Now().UnixMilli(), DeviceUserAgent: "Mozilla/5.0 owner-flow-fixture"})
	if err != nil || s.Stage != "awaiting_challenge" {
		t.Fatalf("start: %s %v", s.Stage, err)
	}
	// Each Step constructs a new cookie jar from persisted JSON, not shared memory.
	restore := func() {
		var copy providersession.Session
		_ = json.Unmarshal([]byte(providersession.Encode(s)), &copy)
		s = copy
	}
	restore()
	s, err = h.Step(ctx, s, "verify", providersession.Input{OTP: "123456"})
	if err != nil || s.Stage != "selecting_merchant" || s.AccountID != "9007199254740993" {
		t.Fatalf("verify: %+v %v", s, err)
	}
	restore()
	s, err = h.Step(ctx, s, "select_merchant", providersession.Input{MerchantID: "33"})
	if err != nil || s.Stage != "selecting_store" {
		t.Fatalf("merchant: %+v %v", s, err)
	}
	restore()
	s, err = h.Step(ctx, s, "select_store", providersession.Input{StoreID: "44"})
	if err != nil || s.Stage != "ready" || s.AccessToken != "feed-secret" || s.StoreID != "44" || otps != 1 {
		t.Fatalf("store: %+v %v requests=%d", s, err, otps)
	}
}
