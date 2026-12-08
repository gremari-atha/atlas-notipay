// Package shopeepay implements the portal HTTP contract accepted in ADR 0001.
// It is not an official API or independent verification of provider identity.
package shopeepay

import (
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/shopeepaywire"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const endpoint = "https://shopeepay.shopee.co.id/merchant/v1/partner-web/get-transaction-list"
const reference = "docs/shopeepay-contract.md; docs/adr/0001-shopeepay-http-dengan-bukti-terbatas.md"

type HTTP struct {
	// Endpoint/Client are injection points for controlled HTTP contract tests.
	// Production has no environment override for the credential destination.
	Endpoint string
	Client   *http.Client
}

func (h HTTP) Fetch(ctx context.Context, request provider.Request) (provider.Page, provider.Failure) {
	if request.Provider != "shopeepay" || request.ConnectionID == "" || request.Credential == "" {
		return provider.Page{}, provider.Unclassified
	}
	diagnostic := func(status int, failure provider.Failure, body []byte, codes []string) *provider.Diagnostic {
		d := diagnose(status, failure, body, codes)
		// A response may echo credentials even in otherwise allowlisted fields.
		if bytes.Contains(d.Body, []byte(request.Credential)) {
			d.Body = json.RawMessage(`{"redacted":true}`)
		}
		return d
	}
	body, _ := json.Marshal(map[string]any{"data": map[string]any{
		"metadata":      map[string]string{"token": request.Credential, "language": "id", "timezone": "Asia/Jakarta"},
		"pageSize":      30,
		"filter":        map[string]any{"paymentMethodList": []int{80058001}, "transactionTypeList": []int{1}, "serviceList": []int{1, 3}, "startTime": request.From.Unix(), "endTime": request.Until.Unix()},
		"sorter":        map[string]string{"field": "createTime", "order": "descend"},
		"next_position": request.Cursor,
	}})
	url := h.Endpoint
	if url == "" {
		url = endpoint
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return provider.Page{}, provider.Unclassified
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "https://partner.shopee.co.id")
	r.Header.Set("Referer", "https://partner.shopee.co.id/")
	r.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	r.Header.Set("X-Timestamp-Ms", strconv.FormatInt(time.Now().UnixMilli(), 10))
	client := http.Client{Timeout: 10 * time.Second}
	if h.Client != nil {
		client = *h.Client
	}
	// 307/308 can otherwise replay the token-bearing JSON to another origin.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(r)
	if err != nil {
		return provider.Page{Diagnostic: diagnostic(0, provider.Temporary, nil, []string{"transport_failure"})}, provider.Temporary
	}
	defer res.Body.Close()
	if res.StatusCode == 408 || res.StatusCode == 429 || res.StatusCode >= 500 && res.StatusCode <= 599 {
		return provider.Page{Diagnostic: diagnostic(res.StatusCode, provider.Temporary, nil, nil)}, provider.Temporary
	}
	if res.StatusCode != http.StatusOK {
		return provider.Page{Diagnostic: diagnostic(res.StatusCode, provider.Unclassified, nil, nil)}, provider.Unclassified
	}
	body, err = io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	if err != nil {
		return provider.Page{Diagnostic: diagnostic(res.StatusCode, provider.Temporary, nil, nil)}, provider.Temporary
	}
	observation := shopeepaywire.InspectPage(shopeepaywire.Page{
		HTTPStatus: res.StatusCode, RequestCursor: request.Cursor, Body: body,
		Evidence: shopeepaywire.Evidence{Kind: "provider_http", Reference: reference},
	}, shopeepaywire.Rules{AmountType: "string", AmountFormat: "grouped-dot", TimeUnit: "seconds"}, request.ConnectionID)
	if observation.Failure != "" {
		failure := provider.Failure(observation.Failure)
		return provider.Page{Diagnostic: diagnostic(res.StatusCode, failure, body, nil)}, failure
	}
	page := provider.Page{NextCursor: observation.NextCursor, Complete: observation.NextCursor == ""}
	// Record-level channel checks are mandatory even when server-side filters
	// were sent. Offline Blockers are evidence limits, not settlement permission.
	// Maps preserve exact JSON key spelling, matching the strict wire codec.
	// A struct decoder would let e.g. "List" overwrite "list" after validation.
	var envelope, data map[string]json.RawMessage
	var items []map[string]json.RawMessage
	if json.Unmarshal(body, &envelope) != nil || json.Unmarshal(envelope["data"], &data) != nil {
		return provider.Page{Diagnostic: diagnostic(res.StatusCode, provider.Incomplete, nil, nil)}, provider.Incomplete
	}
	if len(observation.Transactions) > 0 && (json.Unmarshal(data["list"], &items) != nil || len(items) != len(observation.Transactions)) {
		return provider.Page{Diagnostic: diagnostic(res.StatusCode, provider.Incomplete, nil, nil)}, provider.Incomplete
	}
	var codes []string
	for i, tx := range observation.Transactions {
		r := provider.Record{
			Provider: "shopeepay", ConnectionID: request.ConnectionID, ID: tx.ID,
			SourceMerchantID: tx.Source.MerchantID, OutletID: tx.Outlet.ID, OutletName: tx.Outlet.Name,
			Currency: "IDR", AmountBasis: "gross", Status: tx.Status.Value,
			SemanticsReference: tx.SemanticsReference,
			Evidence:           provider.Provenance{Kind: "provider_http", Reference: reference, BodySHA256: tx.Evidence.BodySHA256},
		}
		if !provider.ValidID(r.ID) {
			r.ID = ""
		}
		if r.ID == "" {
			codes = append(codes, "id_invalid")
		}
		if strings.ContainsRune(r.OutletName, 0) {
			r.OutletName = ""
			r.Status = "unknown"
		}
		if tx.Amount.Rupiah != nil {
			r.Amount = *tx.Amount.Rupiah
			r.RawAmount = string(tx.Amount.Raw)
		} else {
			codes = append(codes, "amount_invalid")
		}
		if tx.Time.Instant != nil {
			r.ReceivedAt, r.RawTime, r.TimeMeaning, r.TimePrecision = *tx.Time.Instant, string(tx.Time.Raw), tx.Time.Meaning, tx.Time.Precision
		}
		if tx.Time.Instant == nil {
			codes = append(codes, "time_invalid")
		}
		if tx.Status.Value == "unknown" {
			codes = append(codes, "status_unknown")
		}
		if tx.Status.Value != "unknown" {
			r.RawStatus = string(tx.Status.Raw)
		}
		fields := items[i]
		if string(fields["paymentMethod"]) != "80058001" || string(fields["transactionType"]) != "1" || (string(fields["service"]) != "1" && string(fields["service"]) != "3") {
			r.Status = "unknown"
			codes = append(codes, "channel_invalid")
		} else {
			r.PaymentMethod, r.TransactionType = 80058001, 1
			r.Service, _ = strconv.Atoi(string(fields["service"]))
		}
		if (request.SourceMerchantID != "" && r.SourceMerchantID != request.SourceMerchantID) || (request.OutletID != "" && r.OutletID != request.OutletID) {
			r.Status = "unknown"
			codes = append(codes, "scope_invalid")
		}
		page.Records = append(page.Records, r)
	}
	page.Diagnostic = diagnostic(res.StatusCode, "", body, codes)
	return page, ""
}
