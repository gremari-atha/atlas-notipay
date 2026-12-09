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
	observation := feedObservation{Redacted: true, ContentType: "unavailable", RootType: "unavailable"}
	status := 0
	fail := func(failure provider.Failure, reason string) (provider.Page, provider.Failure) {
		return feedFailure(in.ConnectionID, failure, reason, status, observation)
	}
	if in.Provider != "gopay" || in.Credential == "" || in.ConnectionID == "" || !provider.ValidID(in.SourceMerchantID) {
		return fail(provider.Unclassified, "request_invalid")
	}
	offset := 0
	expectedTotal := -1
	if in.Cursor != "" {
		var err error
		position, total, ok := strings.Cut(in.Cursor, ":")
		if !ok {
			return fail(provider.Incomplete, "cursor_invalid")
		}
		expectedTotal, err = strconv.Atoi(total)
		if err != nil || expectedTotal < 0 || expectedTotal > 10000 {
			return fail(provider.Incomplete, "cursor_invalid")
		}
		offset, err = strconv.Atoi(position)
		if err != nil || offset < 0 || offset > 10000 {
			return fail(provider.Incomplete, "cursor_invalid")
		}
		observation.ExpectedTotal = &expectedTotal
	}
	observation.RequestedFrom = offset
	endpoint := h.Endpoint
	if endpoint == "" {
		endpoint = "https://api.gojekapi.com/merchant-analytics/v2/merchants/transactions"
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return fail(provider.Unclassified, "request_invalid")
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
		return fail(provider.Unclassified, "request_invalid")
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
		return fail(provider.Temporary, transportReason(err))
	}
	defer res.Body.Close()
	status = res.StatusCode
	observation.ContentType = contentClass(res.Header.Get("Content-Type"))
	if res.StatusCode == 401 {
		return fail(provider.CredentialRejected, "http_unauthorized")
	}
	if res.StatusCode == 429 {
		return fail(provider.Temporary, "http_throttled")
	}
	if res.StatusCode == 408 || res.StatusCode >= 500 {
		return fail(provider.Temporary, "http_unavailable")
	}
	if res.StatusCode != 200 {
		return fail(provider.Unclassified, "http_unexpected")
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	if err != nil {
		return fail(provider.Temporary, "response_read_failed")
	}
	if len(body) > 1<<20 {
		return fail(provider.Incomplete, "response_too_large")
	}
	observation.observe(body)
	var payload struct {
		From         *int              `json:"from"`
		Size         *int              `json:"size"`
		Total        *int              `json:"total"`
		Transactions []json.RawMessage `json:"transactions"`
	}
	decodeErr := json.Unmarshal(body, &payload)
	if observation.RootType == "invalid" {
		return fail(provider.Incomplete, "json_invalid")
	}
	if observation.RootType != "object" {
		return fail(provider.Incomplete, "root_not_object")
	}
	// Inspect types to explain an existing rejection, not to introduce a second
	// parser with different acceptance rules from the typed wire decoder.
	if decodeErr != nil || payload.From == nil || payload.Size == nil || payload.Total == nil || payload.Transactions == nil {
		for _, name := range []string{"from", "size", "total", "transactions"} {
			kind := observation.Fields[name].Type
			if (name == "transactions" && kind != "array") || (name != "transactions" && kind != "integer") {
				return fail(provider.Incomplete, name+"_"+kind)
			}
		}
		return fail(provider.Incomplete, "schema_invalid")
	}
	count := len(payload.Transactions)
	if count <= 100 {
		observation.RecordCount = &count
	}
	if *payload.From != offset {
		return fail(provider.Incomplete, "from_mismatch")
	}
	if *payload.Size != 100 {
		return fail(provider.Incomplete, "size_mismatch")
	}
	if *payload.Total < 0 || *payload.Total > 10000 {
		return fail(provider.Incomplete, "total_out_of_bounds")
	}
	if count > 100 {
		return fail(provider.Incomplete, "page_too_large")
	}
	if expectedTotal >= 0 && *payload.Total != expectedTotal {
		return fail(provider.Incomplete, "total_changed")
	}
	next := offset + len(payload.Transactions)
	if next > *payload.Total {
		return fail(provider.Incomplete, "page_exceeds_total")
	}
	if next < *payload.Total && len(payload.Transactions) == 0 {
		return fail(provider.Incomplete, "page_empty_nonterminal")
	}
	page := provider.Page{Records: []provider.Record{}, Complete: next == *payload.Total, Diagnostic: feedDiagnostic("", []string{}, status, observation)}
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
			return fail(provider.Incomplete, "record_invalid")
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
