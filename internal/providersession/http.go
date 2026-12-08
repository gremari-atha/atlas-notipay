package providersession

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

// TestBaseURL redirects transport only in an explicitly injected test instance.
// Production never accepts endpoint overrides from requests or environment.
type HTTP struct {
	Client      *http.Client
	TestBaseURL string
}
type transport struct{ h HTTP }

func (h HTTP) transport() *transport { return &transport{h: h} }

func (b *transport) request(ctx context.Context, method, endpoint string, body any, headers map[string]string) ([]byte, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host != "api.gobiz.co.id" || u.User != nil || u.Fragment != "" {
		return nil, fail("unsafe_redirect")
	}
	var encoded []byte
	if body != nil {
		encoded, err = json.Marshal(body)
		if err != nil {
			return nil, fail("invalid_request")
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(encoded))
	if err != nil {
		return nil, fail("invalid_request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if b.h.TestBaseURL != "" {
		base, err := url.Parse(b.h.TestBaseURL)
		if err != nil || base.Host == "" {
			return nil, fail("invalid_request")
		}
		req.URL.Scheme, req.URL.Host = base.Scheme, base.Host
	}
	client := http.Client{Timeout: 10 * time.Second}
	if b.h.Client != nil {
		client = *b.h.Client
	}
	// No browser cookies or redirects are part of GoPay's token protocol.
	client.Jar = nil
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return nil, fail("temporary_failure")
	}
	defer res.Body.Close()
	content, err := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	if err != nil || len(content) > 1<<20 {
		return nil, fail("temporary_failure")
	}
	if res.StatusCode >= 300 && res.StatusCode <= 399 {
		return nil, failedHTTP("unsafe_redirect", res.StatusCode)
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

type object = map[string]json.RawMessage

func parse(data []byte) (object, error) {
	var o object
	if json.Unmarshal(data, &o) != nil || o == nil {
		return nil, fail("invalid_response")
	}
	return o, nil
}
func text(o object, k string) string { var s string; _ = json.Unmarshal(o[k], &s); return s }

var digits = regexp.MustCompile(`^[0-9]+$`)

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
func number(o object, k string) int { n, _ := strconv.Atoi(string(o[k])); return n }
func requestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b[:])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}

func (h HTTP) Start(ctx context.Context, in Input) (Session, error) {
	if in.Provider != "gopay" {
		return Session{}, fail("invalid_request")
	}
	if in.AccessToken == "" {
		return h.startGoPay(ctx, in)
	}
	// Explicit backend import remains for existing GoPay sessions, never raw
	// Merchant token writes. A feed scope must be selected by the caller.
	if in.Phone != "" || !validGoPayValue(in.AccessToken, 8192) || !validGoPayValue(in.MerchantID, 255) ||
		(in.RefreshToken != "" && !validGoPayValue(in.RefreshToken, 8192)) ||
		(in.StoreID != "" && !validGoPayValue(in.StoreID, 255)) {
		return Session{}, fail("invalid_request")
	}
	device := in.DeviceID
	if device == "" {
		device = requestID()
	}
	if !validGoPayValue(device, 128) {
		return Session{}, fail("invalid_request")
	}
	return Session{Version: 1, Provider: "gopay", DeviceID: device, AccessToken: in.AccessToken, RefreshToken: in.RefreshToken, MerchantID: in.MerchantID, StoreID: in.StoreID, Stage: "ready"}, nil
}
func (h HTTP) Step(ctx context.Context, s Session, action string, in Input) (Session, error) {
	if s.Provider != "gopay" {
		return s, fail("invalid_request")
	}
	return h.stepGoPay(ctx, s, action, in)
}
func (h HTTP) Refresh(ctx context.Context, s Session) (Session, error) {
	if s.Provider != "gopay" || s.RefreshToken == "" {
		return s, fail("reauth_required")
	}
	data, err := h.transport().request(ctx, "POST", goPayAccount+"/goid/token", map[string]any{"client_id": "go-biz-web-new", "grant_type": "refresh_token", "data": map[string]any{"refresh_token": s.RefreshToken}}, goPayHeaders(s, false))
	if err != nil {
		return s, err
	}
	o, err := parse(data)
	if err != nil || !validGoPayValue(text(o, "access_token"), 8192) {
		return s, fail("invalid_response")
	}
	s.AccessToken = text(o, "access_token")
	if token := text(o, "refresh_token"); token != "" {
		if !validGoPayValue(token, 8192) {
			return s, fail("invalid_response")
		}
		s.RefreshToken = token
	}
	s.ExpiresAt = nil
	if seconds := number(o, "expires_in"); seconds > 0 && seconds <= 365*24*3600 {
		at := time.Now().Add(time.Duration(seconds) * time.Second)
		s.ExpiresAt = &at
	}
	return s, nil
}
