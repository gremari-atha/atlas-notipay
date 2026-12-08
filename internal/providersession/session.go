// Package providersession owns HTTP-only provider authentication. Sessions are
// secrets: only encrypted persistence may serialize them outside this module.
package providersession

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Cookie struct {
	Origin string      `json:"origin"`
	Value  http.Cookie `json:"cookie"`
}
type Choice struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	StaffID string `json:"staff_id,omitempty"`
}
type Session struct {
	Version       int            `json:"version"`
	Provider      string         `json:"provider"`
	DeviceID      string         `json:"device_id,omitempty"`
	AccessToken   string         `json:"access_token"`
	RefreshToken  string         `json:"refresh_token,omitempty"`
	ExpiresAt     *time.Time     `json:"expires_at,omitempty"`
	AccountID     string         `json:"account_id,omitempty"`
	MerchantID    string         `json:"merchant_id,omitempty"`
	StoreID       string         `json:"store_id,omitempty"`
	StoreName     string         `json:"store_name,omitempty"`
	StaffID       string         `json:"staff_id,omitempty"`
	Nonce         string         `json:"nonce,omitempty"`
	ClientID      string         `json:"client_id,omitempty"`
	RiskToken     string         `json:"risk_token,omitempty"`
	UserAgent     string         `json:"user_agent,omitempty"`
	Cookies       []Cookie       `json:"cookies,omitempty"`
	Phone         string         `json:"phone,omitempty"`
	Channel       int            `json:"channel,omitempty"`
	OTPToken      string         `json:"otp_token,omitempty"`
	Stage         string         `json:"stage"`
	Merchants     []Choice       `json:"merchants,omitempty"`
	Stores        []Choice       `json:"stores,omitempty"`
	FailureDetail *FailureDetail `json:"failure_detail,omitempty"`
}

type Input struct {
	DeviceID             string `json:"device_id,omitempty"`
	Provider             string `json:"provider"`
	Phone                string `json:"phone"`
	Password             string `json:"password,omitempty"`
	OTP                  string `json:"otp,omitempty"`
	Channel              int    `json:"channel,omitempty"`
	DeviceReport         string `json:"device_report,omitempty"`
	DeviceReportAt       int64  `json:"device_report_at,omitempty"`
	DeviceUserAgent      string `json:"device_user_agent,omitempty"`
	MerchantID           string `json:"merchant_id,omitempty"`
	StoreID              string `json:"store_id,omitempty"`
	AccessToken          string `json:"access_token,omitempty"`
	RefreshToken         string `json:"refresh_token,omitempty"`
	ConnectionID         string `json:"connection_id,omitempty"`
	SameAccountConfirmed bool   `json:"same_account_confirmed"`
}

type FailureDetail struct {
	Stage        string           `json:"stage"`
	Cause        string           `json:"cause"`
	ProviderCode string           `json:"provider_code,omitempty"`
	HTTPStatus   int              `json:"http_status,omitempty"`
	Redirect     *RedirectFailure `json:"redirect,omitempty"`
}

// Fixed labels only, never the provider's Location value or raw URL parts.
type RedirectFailure struct {
	Reason string `json:"reason"`
	Host   string `json:"host"`
	Route  string `json:"route"`
	Hop    int    `json:"hop"`
}

type Error struct {
	Reason string
	Detail *FailureDetail `json:"detail,omitempty"`
}

func (e *Error) Error() string { return "provider authentication: " + e.Reason }
func fail(reason string) error { return &Error{Reason: reason} }
func Code(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Reason
	}
	if err == nil {
		return ""
	}
	return "temporary_failure"
}

func Encode(s Session) string { b, _ := json.Marshal(s); return string(b) }
func Decode(value, provider string) (Session, error) {
	var s Session
	if !strings.HasPrefix(value, "{") {
		if provider == "shopeepay" && value != "" {
			return Session{Version: 0, Provider: provider, AccessToken: value, Stage: "legacy"}, nil
		}
		return s, fail("reauth_required")
	}
	if json.Unmarshal([]byte(value), &s) != nil || s.Version != 1 || s.Provider != provider || s.AccessToken == "" {
		return s, fail("reauth_required")
	}
	return s, nil
}
