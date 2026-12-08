package providersession

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"atlas-notipay/internal/provider/gopay"
)

const goPayAccount = "https://api.gobiz.co.id"

func goPayHeaders(s Session, authenticated bool) map[string]string {
	r, _ := http.NewRequest("GET", goPayAccount, nil)
	gopay.SetHeaders(r)
	h := map[string]string{"Authorization": "Bearer", "X-Uniqueid": s.DeviceID}
	if authenticated {
		h["Authorization"] = "Bearer " + s.AccessToken
	}
	for k, v := range r.Header {
		h[k] = v[0]
	}
	// Public portal request context, not browser cookies or fabricated telemetry.
	h["Origin"] = "https://portal.gofoodmerchant.co.id"
	h["Referer"] = "https://portal.gofoodmerchant.co.id/"
	h["Accept-Language"] = "id"
	return h
}

func validGoPayValue(value string, max int) bool {
	return value != "" && len(value) <= max && utf8.ValidString(value) && strings.TrimSpace(value) == value && !strings.ContainsFunc(value, unicode.IsControl)
}

func (h HTTP) startGoPay(ctx context.Context, in Input) (Session, error) {
	// GoID expects the subscriber number separately from country_code, unlike
	// Shopee's international phone wire. Never persist an OTP or password.
	phone := strings.TrimPrefix(strings.TrimSpace(in.Phone), "+")
	if strings.HasPrefix(phone, "62") {
		phone = phone[2:]
	} else {
		phone = strings.TrimPrefix(phone, "0")
	}
	s := Session{Version: 1, Provider: "gopay", Stage: "awaiting_challenge", Phone: "62" + phone, DeviceID: in.DeviceID}
	if !regexp.MustCompile(`^8[0-9]{7,12}$`).MatchString(phone) || in.RefreshToken != "" || in.MerchantID != "" || in.StoreID != "" || in.Password != "" || in.DeviceReport != "" || in.DeviceReportAt != 0 || in.DeviceUserAgent != "" {
		return s, fail("invalid_request")
	}
	if s.DeviceID == "" {
		s.DeviceID = requestID()
	}
	if !validGoPayValue(s.DeviceID, 128) {
		return s, fail("invalid_request")
	}
	data, err := h.browser(s).request(ctx, "POST", goPayAccount+"/goid/login/request", map[string]any{"client_id": "go-biz-web-new", "phone_number": phone, "country_code": "62"}, goPayHeaders(s, false))
	if err != nil {
		return s, err
	}
	o, err := parse(data)
	if err != nil {
		return s, err
	}
	if string(o["success"]) != "true" {
		return s, fail("provider_rejected")
	}
	d, err := parse(o["data"])
	if err != nil {
		return s, err
	}
	if string(d["captcha_required"]) == "true" {
		return s, fail("captcha_required")
	}
	s.OTPToken = text(d, "otp_token")
	if s.OTPToken == "" {
		s.OTPToken = text(d, "token")
	}
	if !validGoPayValue(s.OTPToken, 8192) {
		return s, fail("invalid_response")
	}
	return s, nil
}

func (h HTTP) stepGoPay(ctx context.Context, s Session, action string, in Input) (out Session, stepErr error) {
	switch action {
	case "verify":
		if s.Stage != "awaiting_challenge" || !validGoPayValue(s.OTPToken, 8192) || !regexp.MustCompile(`^[0-9]{4,10}$`).MatchString(in.OTP) {
			return s, fail("invalid_request")
		}
		// Token exchange may consume the challenge even if the response is lost.
		// A discovery failure after a successful exchange must not replay the OTP.
		accepted := false
		defer func() {
			if stepErr == nil {
				return
			}
			code := Code(stepErr)
			if code == "reauth_required" || code == "captcha_required" {
				return
			}
			if accepted || code != "provider_rejected" {
				out.Stage = "failed"
				stepErr = fail("recovery_required")
			}
		}()
		b := h.browser(s)
		data, err := b.request(ctx, "POST", goPayAccount+"/goid/token", map[string]any{"client_id": "go-biz-web-new", "grant_type": "otp", "data": map[string]any{"otp": in.OTP, "otp_token": s.OTPToken}}, goPayHeaders(s, false))
		if err != nil {
			return s, err
		}
		o, err := parse(data)
		if err != nil {
			return s, err
		}
		if string(o["success"]) == "false" {
			return s, fail("provider_rejected")
		}
		accepted = true
		s.AccessToken, s.RefreshToken = text(o, "access_token"), text(o, "refresh_token")
		if !validGoPayValue(s.AccessToken, 8192) || !validGoPayValue(s.RefreshToken, 8192) {
			return s, fail("invalid_response")
		}
		if seconds := number(o, "expires_in"); seconds > 0 && seconds <= 365*24*3600 {
			at := time.Now().Add(time.Duration(seconds) * time.Second)
			s.ExpiresAt = &at
		}
		s.OTPToken = ""
		data, err = b.request(ctx, "GET", goPayAccount+"/v1/users/me", nil, goPayHeaders(s, true))
		if err != nil {
			return s, err
		}
		profile, err := parse(data)
		if err != nil {
			return s, err
		}
		user, err := parse(profile["user"])
		if err != nil {
			return s, err
		}
		s.AccountID = id(user, "id")
		if !validGoPayValue(s.AccountID, 255) {
			return s, fail("invalid_response")
		}
		s.Merchants, err = b.goPayMerchants(ctx, s)
		if err != nil {
			return s, err
		}
		if len(s.Merchants) == 0 {
			return s, fail("no_merchant")
		}
		s.Stage = "selecting_merchant"
		return s, nil
	case "select_merchant":
		if s.Stage != "selecting_merchant" || s.AccessToken == "" || s.AccountID == "" {
			return s, fail("invalid_request")
		}
		for _, choice := range s.Merchants {
			if choice.ID == in.MerchantID {
				// Merchant search IDs scope the transaction feed. POP IDs identify
				// QR endpoints; their equivalence to feed store_id is not proven.
				s.MerchantID, s.StoreID, s.Stage = choice.ID, "", "ready"
				s.Merchants, s.Stores, s.OTPToken = nil, nil, ""
				return s, nil
			}
		}
		return s, fail("scope_invalid")
	default:
		return s, fail("invalid_request")
	}
}

func (b *browser) goPayMerchants(ctx context.Context, s Session) ([]Choice, error) {
	choices := []Choice{}
	seen := map[string]bool{}
	expectedTotal := -1
	for offset, page := 0, 0; page < 100; page++ {
		data, err := b.request(ctx, "POST", goPayAccount+"/v1/merchants/search", map[string]any{"from": offset, "size": 100, "_source": []string{"id", "merchant_name", "outlet_name"}}, goPayHeaders(s, true))
		if err != nil {
			return nil, err
		}
		var result struct {
			Total   *int     `json:"total"`
			Success *bool    `json:"success"`
			Hits    []object `json:"hits"`
		}
		if json.Unmarshal(data, &result) != nil || result.Total == nil || *result.Total < 0 || *result.Total > 10000 || result.Hits == nil || len(result.Hits) > 100 || (result.Success != nil && !*result.Success) {
			return nil, fail("invalid_response")
		}
		if expectedTotal != -1 && *result.Total != expectedTotal {
			return nil, fail("invalid_response")
		}
		expectedTotal = *result.Total
		for _, hit := range result.Hits {
			merchantID := text(hit, "id")
			if !validGoPayValue(merchantID, 255) || seen[merchantID] {
				return nil, fail("invalid_response")
			}
			seen[merchantID] = true
			name := text(hit, "merchant_name")
			if outlet := text(hit, "outlet_name"); outlet != "" {
				name += " · " + outlet
			}
			if len(name) > 1024 || !utf8.ValidString(name) || strings.ContainsFunc(name, unicode.IsControl) {
				return nil, fail("invalid_response")
			}
			choices = append(choices, Choice{ID: merchantID, Name: name})
		}
		offset += len(result.Hits)
		if offset == expectedTotal {
			return choices, nil
		}
		if offset > expectedTotal || len(result.Hits) == 0 {
			return nil, fail("invalid_response")
		}
	}
	return nil, fail("invalid_response")
}
