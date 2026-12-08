package providersession

import (
	"bytes"
	"context"
	"crypto/md5" // Only the provider's legacy wire transform; never password storage.
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"atlas-notipay/internal/provider/gopay"
)

const account = "https://partner.business.accounts.shopee.co.id"
const partner = "https://partner.shopee.co.id"
const partnerAPI = "https://api.partner.shopee.co.id"
const pay = "https://shopeepay.shopee.co.id"
const risk = "https://df.infra.sz.shopee.co.id/v2/shpsec/web/report"
const business = "/api/v4/account/business/"
const tokenCookie = "__shopee_partner_website_x_token_live"

// TestBaseURL redirects transport only in an explicitly injected test instance.
// Production constructors have no env or user supplied destination override.
type HTTP struct {
	Client      *http.Client
	TestBaseURL string
}
type browser struct {
	h         HTTP
	jar       *cookiejar.Jar
	saved     []Cookie
	userAgent string
}
type suffixes struct{}

func (suffixes) String() string { return "provider-host-suffixes" }
func (suffixes) PublicSuffix(domain string) string {
	if domain == "co.id" || strings.HasSuffix(domain, ".co.id") {
		return "co.id"
	}
	parts := strings.Split(domain, ".")
	return parts[len(parts)-1]
}
func (h HTTP) browser(s Session) *browser {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: suffixes{}})
	b := &browser{h: h, jar: jar, saved: append([]Cookie(nil), s.Cookies...), userAgent: s.UserAgent}
	for _, entry := range s.Cookies {
		if u, err := url.Parse(entry.Origin); err == nil && allowed(u) {
			c := entry.Value
			jar.SetCookies(u, []*http.Cookie{&c})
		}
	}
	return b
}
func allowed(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Host {
	case "partner.business.accounts.shopee.co.id", "partner.shopee.co.id", "api.partner.shopee.co.id", "shopeepay.shopee.co.id", "df.infra.sz.shopee.co.id", "api.gobiz.co.id":
		return true
	}
	return false
}
func (b *browser) request(ctx context.Context, method, endpoint string, body any, headers map[string]string) ([]byte, error) {
	u, err := url.Parse(endpoint)
	if err != nil || !allowed(u) {
		return nil, fail("unsafe_redirect")
	}
	for hop := 0; hop < 8; hop++ {
		var encoded []byte
		if body != nil {
			if text, ok := body.(string); ok {
				encoded = []byte(text)
			} else {
				encoded, err = json.Marshal(body)
				if err != nil {
					return nil, fail("invalid_request")
				}
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(encoded))
		if err != nil {
			return nil, fail("invalid_request")
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/131.0.0.0 Safari/537.36")
		if b.userAgent != "" {
			if len(b.userAgent) > 512 || !printable(b.userAgent) {
				return nil, fail("invalid_request")
			}
			req.Header.Set("User-Agent", b.userAgent)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		for _, c := range b.jar.Cookies(u) {
			req.AddCookie(c)
		}
		if b.h.TestBaseURL != "" {
			base, err := url.Parse(b.h.TestBaseURL)
			if err != nil {
				return nil, fail("invalid_request")
			}
			req.URL.Scheme, req.URL.Host = base.Scheme, base.Host
		}
		client := http.Client{Timeout: 10 * time.Second}
		if b.h.Client != nil {
			client = *b.h.Client
		}
		client.Jar = nil
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		res, err := client.Do(req)
		if err != nil {
			return nil, fail("temporary_failure")
		}
		content, readErr := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
		res.Body.Close()
		if readErr != nil || len(content) > 1<<20 {
			return nil, fail("temporary_failure")
		}
		for _, c := range res.Cookies() {
			if c.Path == "" {
				c.Path = u.Path
				if index := strings.LastIndex(c.Path, "/"); index >= 0 {
					c.Path = c.Path[:index]
				}
				if c.Path == "" || c.Path[0] != '/' {
					c.Path = "/"
				}
			}
			if c.MaxAge > 0 {
				c.Expires = time.Now().Add(time.Duration(c.MaxAge) * time.Second)
				c.MaxAge = 0
			}
			b.jar.SetCookies(u, []*http.Cookie{c})
			origin := u.Scheme + "://" + u.Host
			kept := b.saved[:0]
			for _, old := range b.saved {
				if old.Origin != origin || old.Value.Name != c.Name || old.Value.Path != c.Path || old.Value.Domain != c.Domain {
					kept = append(kept, old)
				}
			}
			b.saved = kept
			b.saved = append(b.saved, Cookie{origin, *c})
			if len(b.saved) > 200 {
				return nil, fail("invalid_response")
			}
		}
		if res.StatusCode >= 300 && res.StatusCode <= 399 {
			if method != "GET" || u.Host == "api.gobiz.co.id" {
				return nil, rejectedRedirect("method", nil, res.StatusCode, hop+1)
			}
			location := res.Header.Get("Location")
			if location == "" {
				return nil, rejectedRedirect("missing_location", nil, res.StatusCode, hop+1)
			}
			next, err := u.Parse(location)
			if err != nil {
				return nil, rejectedRedirect("invalid_location", nil, res.StatusCode, hop+1)
			}
			if !allowed(next) {
				return nil, rejectedRedirect("disallowed_origin", next, res.StatusCode, hop+1)
			}
			if next.Fragment != "" {
				return nil, rejectedRedirect("fragment", next, res.StatusCode, hop+1)
			}
			if !ssoDestination(next) {
				return nil, rejectedRedirect("disallowed_route", next, res.StatusCode, hop+1)
			}
			if hop == 7 {
				return nil, rejectedRedirect("hop_limit", next, res.StatusCode, hop+1)
			}
			u = next
			headers = map[string]string{"Accept": "text/html"}
			continue
		}
		if res.StatusCode == 429 || res.StatusCode == 408 || res.StatusCode >= 500 {
			return nil, failedHTTP("temporary_failure", res.StatusCode)
		}
		if res.StatusCode == 401 {
			return nil, failedHTTP("reauth_required", res.StatusCode)
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return nil, failedHTTP("provider_rejected", res.StatusCode)
		}
		return content, nil
	}
	return nil, fail("unsafe_redirect")
}
func ssoDestination(u *url.URL) bool {
	if u.Fragment != "" {
		return false
	}
	if u.Host == "partner.shopee.co.id" {
		return u.Path == "/" || u.Path == "/login/auth" || u.Path == "/account/login/auth" || u.Path == "/account/login/tob/auth"
	}
	return u.Host == "partner.business.accounts.shopee.co.id" && (u.Path == "/authenticate/login/token/" || u.Path == "/authenticate/login/")
}
func (b *browser) cookie(origin, name string) string {
	u, _ := url.Parse(origin)
	for _, c := range b.jar.Cookies(u) {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}
func (b *browser) accountHeaders(riskToken string) map[string]string {
	h := map[string]string{"Origin": account, "Referer": loginReferer(), "X-App-Type": "2", "Sec-Fetch-Dest": "empty", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Site": "same-origin"}
	if riskToken != "" {
		h["af-ac-enc-sz-token"] = riskToken
		h["x-sz-sdk-version"] = "1.12.26-user.1"
	}
	if csrf := b.cookie(account, "csrftoken"); csrf != "" {
		h["X-CSRFToken"] = csrf
	}
	return h
}

type object = map[string]json.RawMessage

func parse(data []byte) (object, error) {
	var o object
	if json.Unmarshal(data, &o) != nil || o == nil {
		return nil, fail("invalid_response")
	}
	return o, nil
}
func text(o object, k string) string { var s string; _ = json.Unmarshal(o[k], &s); return s }
func id(o object, k string) string {
	if s := text(o, k); s != "" {
		return s
	}
	n := string(o[k])
	if digits.MatchString(n) {
		return n
	}
	return ""
}

var digits = regexp.MustCompile(`^[0-9]+$`)

func number(o object, k string) int { n, _ := strconv.Atoi(string(o[k])); return n }
func unpack(data []byte, field string) (object, error) {
	o, err := parse(data)
	if err != nil {
		return nil, err
	}
	code, exists := o[field]
	if !exists {
		return nil, fail("invalid_response")
	}
	if string(code) != "0" {
		if string(code) == "48500102" || string(code) == "200020" || string(code) == "2010000" {
			return nil, failedProvider("reauth_required", string(code))
		}
		return nil, failedProvider("provider_rejected", string(code))
	}
	d, err := parse(o["data"])
	if err != nil {
		return nil, err
	}
	if string(d["captcha_required"]) == "true" {
		return nil, fail("captcha_required")
	}
	return d, nil
}
func (b *browser) accountCall(ctx context.Context, path string, body any, riskToken string) (object, error) {
	data, err := b.request(ctx, "POST", account+business+path, body, b.accountHeaders(riskToken))
	if err != nil {
		return nil, err
	}
	return unpack(data, "error")
}
func state() string {
	q := url.Values{"business_next": {partner + "/login/auth"}, "business_state": {partner}, "business_client_id": {"1"}}
	return partner + "/?" + q.Encode()
}
func loginReferer() string {
	q := url.Values{"lang": {"id"}, "should_hide_back": {"true"}, "state": {state()}, "client_id": {"5"}, "next": {partner + "/account/login/auth"}}
	return account + "/authenticate/login/?" + q.Encode()
}
func (h HTTP) Start(ctx context.Context, in Input) (Session, error) {
	if in.Provider == "gopay" {
		if in.AccessToken == "" {
			return h.startGoPay(ctx, in)
		}
		// Retain explicit imports for existing sessions, not as the primary UI.
		if in.Phone != "" || in.DeviceReport != "" || in.DeviceReportAt != 0 || in.DeviceUserAgent != "" {
			return Session{}, fail("invalid_request")
		}
		if in.AccessToken == "" || in.MerchantID == "" || strings.ContainsAny(in.AccessToken, "\r\n") {
			return Session{}, fail("invalid_request")
		}
		device := in.DeviceID
		if device == "" {
			device = requestID()
		}
		return Session{Version: 1, Provider: "gopay", DeviceID: device, AccessToken: in.AccessToken, RefreshToken: in.RefreshToken, MerchantID: in.MerchantID, StoreID: in.StoreID, Stage: "ready"}, nil
	}
	if in.Provider != "shopeepay" {
		return Session{}, fail("invalid_request")
	}
	if err := validateDeviceReport(in, time.Now()); err != nil {
		return Session{}, err
	}
	phone := strings.TrimPrefix(strings.TrimSpace(in.Phone), "+")
	if strings.HasPrefix(phone, "08") {
		phone = "62" + phone[1:]
	}
	if !regexp.MustCompile(`^628[0-9]{7,12}$`).MatchString(phone) {
		return Session{}, fail("invalid_phone")
	}
	s := Session{Version: 1, Provider: "shopeepay", Phone: phone, Stage: "awaiting_challenge", UserAgent: in.DeviceUserAgent}
	b := h.browser(s)
	if _, err := b.request(ctx, "GET", account+"/login?lang=id", nil, map[string]string{"Accept": "text/html"}); err != nil {
		return s, err
	}
	var report any = map[string]any{}
	headers := map[string]string{"Origin": account, "Referer": account + "/"}
	if in.DeviceReport != "" {
		if len(in.DeviceReport) > 256*1024 {
			return s, fail("invalid_request")
		}
		report = in.DeviceReport
		headers["Content-Type"] = "text/plain;charset=UTF-8"
		headers["szdet"] = strconv.FormatInt(in.DeviceReportAt, 10)
	}
	data, err := b.request(ctx, "POST", risk, report, headers)
	if err != nil {
		return s, err
	}
	riskData, err := unpack(data, "code")
	if err != nil {
		return s, err
	}
	s.RiskToken = text(riskData, "riskToken")
	if s.RiskToken == "" {
		return s, fail("device_context_required")
	}
	// Upstream documents this degraded token shape: OTP may be silently
	// suppressed despite success responses. It is not proof of delivery.
	// The source describes segment lengths; real responses use a pipe. Keep
	// the dot form accepted by existing fixtures without letting pipe-delimited
	// degraded tokens proceed to a misleading OTP challenge.
	segments := strings.FieldsFunc(s.RiskToken, func(r rune) bool { return r == '.' || r == '|' })
	if len(segments) > 1 && len(segments[0]) == 24 && len(segments[1]) == 76 {
		return s, fail("device_context_required")
	}
	if _, err = b.accountCall(ctx, "check_password_migrate", map[string]any{"phone": phone}, s.RiskToken); err != nil {
		return s, err
	}
	password := ""
	if in.Password != "" {
		md := md5.Sum([]byte(in.Password))
		sha := sha256.Sum256([]byte(hex.EncodeToString(md[:])))
		password = hex.EncodeToString(sha[:])
	}
	if _, err = b.request(ctx, "POST", account+business+"check_account_exist_by_password", map[string]any{"phone": phone, "password": password}, b.accountHeaders(s.RiskToken)); err != nil {
		return s, err
	}
	data, err = b.request(ctx, "POST", account+business+"authenticate_toc_by_password", map[string]any{"phone": phone, "password": password, "security_device_fingerprint": s.RiskToken}, b.accountHeaders(s.RiskToken))
	if err != nil {
		return s, err
	}
	auth, err := parse(data)
	if err != nil {
		return s, err
	}
	if string(auth["error"]) == "48401102" {
		if password == "" {
			return s, fail("password_required")
		}
	} else {
		if _, err = unpack(data, "error"); err != nil {
			return s, err
		}
	}
	body := map[string]any{"operation": 50001, "phone": phone, "security_device_fingerprint": s.RiskToken, "support_session": false, "supported_channels": []int{1, 2, 3, 5}}
	settings, err := b.accountCall(ctx, "get_otp_settings", body, s.RiskToken)
	if err != nil {
		return s, err
	}
	s.Channel = in.Channel
	if s.Channel == 0 {
		s.Channel = number(settings, "default_channel")
	}
	if s.Channel == 0 {
		return s, fail("invalid_response")
	}
	var channels []int
	if json.Unmarshal(settings["available_channel_list"], &channels) == nil && len(channels) > 0 {
		found := false
		for _, c := range channels {
			if c == s.Channel {
				found = true
			}
		}
		if !found {
			return s, fail("channel_unavailable")
		}
	}
	body["channel"], body["captcha_signature"], body["supported_channels"] = s.Channel, "", []int{1, 2, 3, 5, 4}
	if _, err = b.accountCall(ctx, "send_otp", body, s.RiskToken); err != nil {
		return s, err
	}
	s.Cookies = b.saved
	return s, nil
}

func (h HTTP) Step(ctx context.Context, s Session, action string, in Input) (out Session, stepErr error) {
	if s.Provider == "gopay" {
		return h.stepGoPay(ctx, s, action, in)
	}
	b := h.browser(s)
	switch action {
	case "verify":
		if s.Provider != "shopeepay" || s.Stage != "awaiting_challenge" || !regexp.MustCompile(`^[0-9]{4,10}$`).MatchString(in.OTP) {
			return s, fail("invalid_request")
		}
		// Once verification is sent, a lost response may conceal consumption.
		// Once accepted, every later failure must stop challenge resubmission.
		// Explicit rejection at verification itself may still allow a corrected OTP.
		consumed := false
		stage := "verify_otp"
		defer func() {
			if stepErr == nil {
				return
			}
			code := Code(stepErr)
			terminal := code != "reauth_required" && code != "captcha_required" && (consumed || code == "temporary_failure" || code == "invalid_response")
			if terminal {
				out.Stage = "failed"
			}
			stepErr = failureAtStage(stage, stepErr, terminal)
		}()
		subscriber := strings.TrimPrefix(s.Phone, "62")
		phone := "(+62) " + subscriber[:3] + " " + subscriber[3:7] + " " + subscriber[7:]
		verified, err := b.accountCall(ctx, "verify_otp", map[string]any{"operation": 50001, "otp": in.OTP, "phone": phone, "security_device_fingerprint": s.RiskToken, "support_session": false}, s.RiskToken)
		if err != nil {
			return s, err
		}
		consumed = true
		otpToken := text(verified, "otp_token")
		if otpToken == "" {
			return s, fail("invalid_response")
		}
		stage = "authenticate_otp"
		auth, err := b.accountCall(ctx, "authenticate_toc_by_otp", map[string]any{"otp_token": otpToken, "security_device_fingerprint": s.RiskToken, "is_signup": false}, s.RiskToken)
		if err != nil {
			return s, err
		}
		stage = "account_identity"
		toc, _ := parse(auth["toc_account"])
		s.AccountID = id(toc, "userid")
		s.Nonce = text(auth, "toc_nonce")
		s.ClientID = b.cookie(account, "SPC_CLIENTID")
		if s.AccountID == "" || s.Nonce == "" || s.ClientID == "" {
			return s, fail("invalid_response")
		}
		q := url.Values{"lang": {"id"}, "spc_clientid": {s.ClientID}, "state": {state()}, "toc_nonce": {s.Nonce}}
		stage = "account_sso"
		if _, err = b.request(ctx, "GET", partner+"/account/login/auth?"+q.Encode(), nil, nil); err != nil {
			return s, err
		}
		stage = "merchant_discovery"
		data, err := b.request(ctx, "POST", partnerAPI+"/nb/mss/mer-detect-api/PartnerMerchantDetectServer/MerchantDetect", map[string]any{}, partnerHeaders(s.Nonce))
		if err != nil {
			return s, err
		}
		detected, err := unpack(data, "errorCode")
		if err != nil {
			return s, err
		}
		selection, _ := parse(detected["selectMerchant"])
		var merchants []object
		if json.Unmarshal(selection["merchantList"], &merchants) != nil {
			return s, fail("invalid_response")
		}
		s.Merchants = nil
		for _, m := range merchants {
			if string(m["isActive"]) == "true" && string(m["isBanned"]) != "true" && id(m, "merchantId") != "" && id(m, "staffTobUid") != "" {
				s.Merchants = append(s.Merchants, Choice{id(m, "merchantId"), text(m, "merchantName"), id(m, "staffTobUid")})
			}
		}
		if len(s.Merchants) == 0 {
			return s, fail("no_merchant")
		}
		s.Stage = "selecting_merchant"
	case "select_merchant":
		if s.Stage != "selecting_merchant" {
			return s, fail("invalid_request")
		}
		found := false
		for _, m := range s.Merchants {
			if m.ID == in.MerchantID {
				s.MerchantID, s.StaffID = m.ID, m.StaffID
				found = true
			}
		}
		if !found {
			return s, fail("scope_invalid")
		}
		var err error
		s, err = b.mint(ctx, s)
		if err != nil {
			return s, err
		}
		s.Stores, err = b.stores(ctx, s.AccessToken)
		if err != nil {
			return s, err
		}
		if len(s.Stores) == 0 {
			return s, fail("no_store")
		}
		s.Stage = "selecting_store"
	case "select_store":
		if s.Stage != "selecting_store" {
			return s, fail("invalid_request")
		}
		found := false
		for _, store := range s.Stores {
			if store.ID == in.StoreID {
				s.StoreID, s.StoreName = store.ID, store.Name
				found = true
			}
		}
		if !found {
			return s, fail("scope_invalid")
		}
		s.Stage = "ready"
	default:
		return s, fail("invalid_request")
	}
	s.Cookies = b.saved
	return s, nil
}

func requestID() string {
	var bytes [16]byte
	_, _ = rand.Read(bytes[:])
	bytes[6] = (bytes[6] & 15) | 64
	bytes[8] = (bytes[8] & 63) | 128
	id := hex.EncodeToString(bytes[:])
	return id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
}
func partnerHeaders(nonce string) map[string]string {
	return map[string]string{"Origin": partner, "Referer": partner + "/", "X-Merchant-ToB-Clientid": "undefined", "X-Merchant-Login-From": "12", "X-Merchant-From": "12", "X-Merchant-Language": "id", "X-Merchant-Timezone": "Asia/Jakarta", "X-Merchant-RequestId": requestID(), "shopee-baggage": "PFB=undefined", "X-Merchant-Token": "", "X-Merchant-ToC-Nonce": nonce}
}

func (b *browser) mint(ctx context.Context, s Session) (Session, error) {
	if s.Nonce == "" || s.ClientID == "" || s.StaffID == "" {
		return s, fail("reauth_required")
	}
	q := url.Values{"lang": {"id"}, "spc_clientid": {s.ClientID}, "state": {state()}, "tob_userid": {s.StaffID}, "next": {partner + "/account/login/tob/auth"}, "client_id": {"5"}, "toc_nonce": {s.Nonce}}
	if _, err := b.request(ctx, "GET", account+"/authenticate/login/token/?"+q.Encode(), nil, nil); err != nil {
		return s, err
	}
	staff, err := strconv.ParseUint(s.StaffID, 10, 64)
	if err != nil {
		return s, fail("scope_invalid")
	}
	login, err := b.accountCall(ctx, "login_toc", map[string]any{"toc_nonce": s.Nonce, "tob_userid": staff, "security_device_fingerprint": s.RiskToken}, s.RiskToken)
	if err != nil {
		return s, err
	}
	nonce := text(login, "nonce")
	if nonce == "" {
		return s, fail("invalid_response")
	}
	q = url.Values{"code": {nonce}, "lang": {"id"}, "spc_clientid": {s.ClientID}, "state": {state()}}
	if _, err = b.request(ctx, "GET", partner+"/account/login/tob/auth?"+q.Encode(), nil, nil); err != nil {
		return s, err
	}
	jwt := b.cookie(partner, tokenCookie)
	segments := strings.Split(jwt, ".")
	if len(segments) != 3 {
		return s, fail("invalid_response")
	}
	payload, err := base64.RawURLEncoding.DecodeString(segments[1])
	if err != nil {
		return s, fail("invalid_response")
	}
	claims, err := parse(payload)
	if err != nil || text(claims, "token") == "" || id(claims, "userid") != s.StaffID {
		return s, fail("scope_invalid")
	}
	// This JWT is decoded only as a provider response credential, never treated
	// as proof of a caller's authentication or of QRIS ownership.
	s.AccessToken = text(claims, "token")
	s.Cookies = b.saved
	return s, nil
}
func (b *browser) stores(ctx context.Context, token string) ([]Choice, error) {
	stores := []Choice{}
	last := json.Number("0")
	seen := map[string]bool{}
	for page := 0; page < 100; page++ {
		data, err := b.request(ctx, "POST", pay+"/merchant/v1/partner-web/get-store-list", map[string]any{"data": map[string]any{"metadata": map[string]any{"token": token, "language": "id", "timezone": "Asia/Jakarta"}, "storeName": "", "lastStoreId": last, "pageSize": 30}}, map[string]string{"Origin": partner, "Referer": partner + "/"})
		if err != nil {
			return nil, err
		}
		d, err := unpack(data, "code")
		if err != nil {
			return nil, err
		}
		var list []object
		if json.Unmarshal(d["list"], &list) != nil {
			return nil, fail("invalid_response")
		}
		for _, store := range list {
			storeID := id(store, "storeId")
			if storeID == "" || seen[storeID] {
				return nil, fail("invalid_response")
			}
			seen[storeID] = true
			stores = append(stores, Choice{ID: storeID, Name: text(store, "storeName")})
		}
		if len(list) < 30 {
			return stores, nil
		}
		cursor := id(list[len(list)-1], "storeId")
		if !digits.MatchString(cursor) || cursor == string(last) {
			return nil, fail("invalid_response")
		}
		last = json.Number(cursor)
	}
	return nil, fail("invalid_response")
}
func (h HTTP) Refresh(ctx context.Context, s Session) (Session, error) {
	if s.Provider == "gopay" {
		return h.refreshGoPay(ctx, s)
	}
	if s.Provider != "shopeepay" || s.Nonce == "" || s.ClientID == "" {
		return s, fail("reauth_required")
	}
	b := h.browser(s)
	status, err := b.accountCall(ctx, "login_status", map[string]any{}, "")
	if err != nil {
		return s, err
	}
	if s.AccountID != "" && id(status, "userid") != s.AccountID {
		return s, fail("scope_invalid")
	}
	s, err = b.mint(ctx, s)
	if err != nil {
		return s, err
	}
	s.Cookies = b.saved
	return s, nil
}
func (h HTTP) refreshGoPay(ctx context.Context, s Session) (Session, error) {
	if s.RefreshToken == "" {
		return s, fail("reauth_required")
	}
	b := h.browser(s)
	req, _ := http.NewRequest("POST", "https://api.gobiz.co.id/goid/token", nil)
	gopay.SetHeaders(req)
	if s.DeviceID != "" {
		req.Header.Set("X-Uniqueid", s.DeviceID)
	}
	headers := map[string]string{"Authorization": "Bearer"}
	for k, v := range req.Header {
		headers[k] = v[0]
	}
	data, err := b.request(ctx, "POST", "https://api.gobiz.co.id/goid/token", map[string]any{"client_id": "go-biz-web-new", "grant_type": "refresh_token", "data": map[string]any{"refresh_token": s.RefreshToken}}, headers)
	if err != nil {
		return s, err
	}
	o, err := parse(data)
	if err != nil || text(o, "access_token") == "" {
		return s, fail("invalid_response")
	}
	s.AccessToken = text(o, "access_token")
	if token := text(o, "refresh_token"); token != "" {
		s.RefreshToken = token
	}
	s.ExpiresAt = nil
	if seconds := number(o, "expires_in"); seconds > 0 && seconds <= 365*24*3600 {
		at := time.Now().Add(time.Duration(seconds) * time.Second)
		s.ExpiresAt = &at
	}
	return s, nil
}
