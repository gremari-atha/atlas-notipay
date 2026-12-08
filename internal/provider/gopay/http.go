// Package gopay reads the private merchant analytics feed. Its wire assumptions
// are source-derived hypotheses, not an official API or a live certification.
package gopay

import (
	"atlas-notipay/internal/provider"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type HTTP struct {
	Endpoint string
	Client   *http.Client
}

func (h HTTP) Fetch(ctx context.Context, in provider.Request) (provider.Page, provider.Failure) {
	if in.Provider != "gopay" || in.Credential == "" || in.ConnectionID == "" || !provider.ValidID(in.SourceMerchantID) {
		return provider.Page{}, provider.Unclassified
	}
	offset := 0
	expectedTotal := -1
	if in.Cursor != "" {
		var err error
		position, total, ok := strings.Cut(in.Cursor, ":")
		if !ok {
			return provider.Page{}, provider.Incomplete
		}
		expectedTotal, err = strconv.Atoi(total)
		if err != nil || expectedTotal < 0 || expectedTotal > 10000 {
			return provider.Page{}, provider.Incomplete
		}
		offset, err = strconv.Atoi(position)
		if err != nil || offset < 0 || offset > 10000 {
			return provider.Page{}, provider.Incomplete
		}
	}
	endpoint := h.Endpoint
	if endpoint == "" {
		endpoint = "https://api.gojekapi.com/merchant-analytics/v2/merchants/transactions"
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return provider.Page{}, provider.Unclassified
	}
	q := u.Query()
	q.Set("from", strconv.Itoa(offset))
	q.Set("size", "100")
	q.Set("merchant_ids", in.SourceMerchantID)
	q.Set("start_time", in.From.UTC().Format(time.RFC3339))
	q.Set("end_time", in.Until.UTC().Format(time.RFC3339))
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return provider.Page{}, provider.Unclassified
	}
	SetHeaders(req)
	if in.DeviceID != "" {
		req.Header.Set("X-Uniqueid", in.DeviceID)
	}
	req.Header.Set("Authorization", "Bearer "+in.Credential)
	client := http.Client{Timeout: 10 * time.Second}
	if h.Client != nil {
		client = *h.Client
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return provider.Page{}, provider.Temporary
	}
	defer res.Body.Close()
	if res.StatusCode == 401 {
		return provider.Page{}, provider.CredentialRejected
	}
	if res.StatusCode == 408 || res.StatusCode == 429 || res.StatusCode >= 500 {
		return provider.Page{}, provider.Temporary
	}
	if res.StatusCode != 200 {
		return provider.Page{}, provider.Unclassified
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	if err != nil {
		return provider.Page{}, provider.Temporary
	}
	if len(body) > 1<<20 {
		return provider.Page{}, provider.Incomplete
	}
	var payload struct {
		From         *int              `json:"from"`
		Size         *int              `json:"size"`
		Total        *int              `json:"total"`
		Transactions []json.RawMessage `json:"transactions"`
	}
	if json.Unmarshal(body, &payload) != nil || payload.From == nil || *payload.From != offset || payload.Size == nil || *payload.Size != 100 || payload.Total == nil || *payload.Total < 0 || *payload.Total > 10000 || payload.Transactions == nil || len(payload.Transactions) > 100 {
		return provider.Page{}, provider.Incomplete
	}
	if expectedTotal >= 0 && *payload.Total != expectedTotal {
		return provider.Page{}, provider.Incomplete
	}
	next := offset + len(payload.Transactions)
	if next > *payload.Total || (next < *payload.Total && len(payload.Transactions) == 0) {
		return provider.Page{}, provider.Incomplete
	}
	page := provider.Page{Records: []provider.Record{}, Complete: next == *payload.Total}
	if !page.Complete {
		page.NextCursor = strconv.Itoa(next) + ":" + strconv.Itoa(*payload.Total)
	}
	hash := sha256.Sum256(body)
	for _, raw := range payload.Transactions {
		var tx struct {
			ID, MerchantID, Status, PaymentType, Currency, Time, OutletID, OutletName string
			Gross                                                                     json.RawMessage
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil {
			return provider.Page{}, provider.Incomplete
		}
		for key, target := range map[string]*string{"id": &tx.ID, "merchant_id": &tx.MerchantID, "transaction_status": &tx.Status, "payment_type": &tx.PaymentType, "currency": &tx.Currency, "transaction_time": &tx.Time, "store_id": &tx.OutletID, "store_name": &tx.OutletName} {
			_ = json.Unmarshal(fields[key], target)
		}
		tx.Gross = fields["gross_amount"]
		r := provider.Record{Provider: "gopay", ConnectionID: in.ConnectionID, ID: tx.ID, SourceMerchantID: tx.MerchantID, OutletID: tx.OutletID, OutletName: tx.OutletName, Currency: tx.Currency, Status: "unknown", RawStatus: tx.Status, RawAmount: string(tx.Gross), RawTime: tx.Time, AmountBasis: "gross", TimeMeaning: "provider_received", TimePrecision: "1s", SemanticsReference: "research-docs/provider-reference-comparison.md", Evidence: provider.Provenance{Kind: "provider_http", Reference: "merchantid@1fa55b3e1024861ef74968f9cdb1bb1bfb899fea; docs/gopay-contract.md", BodySHA256: hex.EncodeToString(hash[:])}}
		// JSON integer minor units only. No string/float/exponent/gross-net fallback.
		minor, amountErr := strconv.ParseInt(string(tx.Gross), 10, 64)
		at, timeErr := time.Parse(time.RFC3339Nano, tx.Time)
		if timeErr == nil {
			r.ReceivedAt = at.UTC()
		}
		if amountErr == nil && minor > 0 && minor%100 == 0 {
			r.Amount = minor / 100
		}
		if provider.ValidID(r.ID) && tx.MerchantID == in.SourceMerchantID && (in.OutletID == "" || tx.OutletID == in.OutletID) && tx.Currency == "IDR" && strings.EqualFold(tx.Status, "settlement") && strings.EqualFold(tx.PaymentType, "qris") && amountErr == nil && r.Amount > 0 && timeErr == nil {
			r.Status = "success"
		}
		page.Records = append(page.Records, r)
	}
	return page, ""
}

func SetHeaders(r *http.Request) {
	// Public portal build observed 2026-12-08; see docs/gopay-contract.md.
	// A current build tag is request metadata, not proof of provider acceptance.
	r.Header.Set("X-AppVersion", "platform-v3.131.0-93e290ae")
	r.Header.Set("Accept", "application/json")
	for k, v := range map[string]string{"Authentication-Type": "go-id", "X-PhoneMake": "Web", "X-PhoneModel": "Web", "X-DeviceOS": "Web", "X-User-Locale": "id", "Gojek-Country-Code": "ID", "Gojek-Timezone": "Asia/Jakarta", "X-Platform": "Web", "X-User-Type": "merchant", "X-AppId": "go-biz-web-dashboard"} {
		r.Header.Set(k, v)
	}
}
