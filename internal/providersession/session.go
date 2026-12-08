// Package providersession owns HTTP-only provider authentication. Sessions are
// secrets: only encrypted persistence may serialize them outside this module.
package providersession

import (
	"encoding/json"
	"errors"
	"time"
)

type Choice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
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
	Phone         string         `json:"phone,omitempty"`
	OTPToken      string         `json:"otp_token,omitempty"`
	Stage         string         `json:"stage"`
	Merchants     []Choice       `json:"merchants,omitempty"`
	FailureDetail *FailureDetail `json:"failure_detail,omitempty"`
}

type Input struct {
	DeviceID             string `json:"device_id,omitempty"`
	Provider             string `json:"provider"`
	Phone                string `json:"phone"`
	OTP                  string `json:"otp,omitempty"`
	MerchantID           string `json:"merchant_id,omitempty"`
	StoreID              string `json:"store_id,omitempty"`
	AccessToken          string `json:"access_token,omitempty"`
	RefreshToken         string `json:"refresh_token,omitempty"`
	ConnectionID         string `json:"connection_id,omitempty"`
	SameAccountConfirmed bool   `json:"same_account_confirmed"`
}

type FailureDetail struct {
	Stage      string `json:"stage"`
	Cause      string `json:"cause"`
	HTTPStatus int    `json:"http_status,omitempty"`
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
	if provider != "gopay" || json.Unmarshal([]byte(value), &s) != nil || s.Version != 1 || s.Provider != provider || s.AccessToken == "" {
		return s, fail("reauth_required")
	}
	return s, nil
}
