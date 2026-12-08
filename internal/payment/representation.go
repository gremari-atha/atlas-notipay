package payment

import (
	"atlas-notipay/internal/provider"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// Representation is an integration-only projection. It is never embedded into
// the payer projection or used to decode provider evidence.
type Representation struct {
	StatusCode        string    `json:"status_code"`
	StatusMessage     string    `json:"status_message"`
	TransactionID     string    `json:"transaction_id"`
	OrderID           string    `json:"order_id,omitempty"`
	MerchantID        string    `json:"merchant_id,omitempty"`
	GrossAmount       string    `json:"gross_amount"`
	Currency          string    `json:"currency"`
	PaymentType       string    `json:"payment_type"`
	TransactionStatus string    `json:"transaction_status"`
	TransactionTime   string    `json:"transaction_time"`
	ExpiryTime        string    `json:"expiry_time"`
	SettlementTime    string    `json:"settlement_time,omitempty"`
	QRString          string    `json:"qr_string"`
	Actions           []Action  `json:"actions"`
	RedirectURL       string    `json:"redirect_url"`
	Atlas             Extension `json:"atlas"`
}

type Action struct {
	Name   string `json:"name"`
	Method string `json:"method"`
	URL    string `json:"url"`
}

type Extension struct {
	MerchantName         string           `json:"merchant_name"`
	ProviderEvidence     *provider.Record `json:"provider_evidence,omitempty"`
	SettingsVersion      int64            `json:"settings_version,omitzero"`
	PaymentExpirySeconds int              `json:"payment_expiry_seconds,omitzero"`
	Kind                 string           `json:"kind"`
	Status               string           `json:"status"`
	StatusVersion        int              `json:"status_version"`
	MerchantCode         string           `json:"merchant_code"`
	Provider             string           `json:"provider,omitempty"`
	Mode                 string           `json:"mode"`
	PrincipalAmount      int64            `json:"principal_amount"`
	UniqueCode           int64            `json:"unique_code"`
	ServiceFee           int64            `json:"service_fee"`
	RatePercent          string           `json:"rate_percent"`
	ReferenceID          string           `json:"reference_id"`
	Metadata             json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt            time.Time        `json:"created_at"`
	ExpiresAt            time.Time        `json:"expires_at"`
	CheckingEndsAt       time.Time        `json:"checking_ends_at"`
	ServerNow            time.Time        `json:"server_now,omitzero"`
}

// Represent keeps operation success distinct from payment finality. Whole IDR
// is formatted without floats; timestamps explicitly use WIB regardless of TZ.
func Represent(p Payment, code int) Representation {
	format := func(at time.Time) string { return at.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02 15:04:05") }
	status := "pending"
	if p.Status == "success" {
		status = "settlement"
	}
	if p.Status == "expired" {
		status = "expire"
	}
	message := "Success, transaction is found"
	if code == 201 {
		message = "QRIS transaction is created"
	}
	r := Representation{StatusCode: strconv.Itoa(code), StatusMessage: message, TransactionID: p.ID, OrderID: p.OrderID, MerchantID: p.MerchantID, GrossAmount: strconv.FormatInt(p.Total, 10) + ".00", Currency: "IDR", PaymentType: "qris", TransactionStatus: status, TransactionTime: format(p.CreatedAt), ExpiryTime: format(p.ExpiresAt), QRString: p.QRISPayload, Actions: []Action{}, RedirectURL: p.PaymentURL,
		Atlas: Extension{Kind: p.Kind, Status: p.Status, StatusVersion: p.StatusVersion, MerchantCode: p.MerchantCode, Provider: p.Provider, Mode: p.Mode, PrincipalAmount: p.Amount, UniqueCode: p.UniqueCode, ServiceFee: p.Fee, RatePercent: p.RatePercent, ReferenceID: p.ReferenceID, Metadata: p.Metadata, CreatedAt: p.CreatedAt, ExpiresAt: p.ExpiresAt, CheckingEndsAt: p.CheckingEndsAt, ServerNow: p.ServerNow}}
	if p.Status == "success" && p.SettledAt != nil {
		r.SettlementTime = format(*p.SettledAt)
	}
	r.Atlas.MerchantName, r.Atlas.ProviderEvidence, r.Atlas.SettingsVersion, r.Atlas.PaymentExpirySeconds = p.MerchantName, p.ProviderEvidence, p.SettingsVersion, p.PaymentExpirySeconds
	if p.Status == "pending" && (p.ServerNow.IsZero() || p.ServerNow.Before(p.ExpiresAt)) {
		if origin, token, ok := strings.Cut(p.PaymentURL, "/pay/"); ok && token != "" {
			r.Actions = append(r.Actions, Action{"generate-qr-code", "GET", origin + "/api/v1/public/payments/" + token + "/qris.png"})
		}
	}
	return r
}
