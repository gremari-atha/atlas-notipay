// Package provider defines the network seam. Adapters explicitly normalize evidence;
// payment recognition never interprets a provider's raw response.
package provider

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"
)

type Provenance struct {
	Kind       string `json:"kind"`
	Reference  string `json:"reference"`
	BodySHA256 string `json:"body_sha256"`
}

type Record struct {
	Provider         string `json:"provider"`
	ConnectionID     string `json:"connection_id"`
	ID               string `json:"id"`
	SourceMerchantID string `json:"source_merchant_id"`
	OutletID         string `json:"outlet_id"`
	OutletName       string `json:"outlet_name"`
	Amount           int64  `json:"amount"`
	RawAmount        string `json:"raw_amount,omitempty"`
	// Legacy evidence fields remain decodable for immutable historical records.
	PaymentMethod          int        `json:"payment_method,omitempty"`
	TransactionType        int        `json:"transaction_type,omitempty"`
	Service                int        `json:"service,omitempty"`
	SemanticsReference     string     `json:"semantics_reference,omitempty"`
	SourceIdentityVerified bool       `json:"source_identity_verified"`
	Currency               string     `json:"currency"`
	AmountBasis            string     `json:"amount_basis"`
	Status                 string     `json:"status"`
	RawStatus              string     `json:"raw_status"`
	ReceivedAt             time.Time  `json:"received_at"`
	RawTime                string     `json:"raw_time"`
	TimeMeaning            string     `json:"time_meaning"`
	TimePrecision          string     `json:"time_precision"`
	Evidence               Provenance `json:"provenance"`
}

type Request struct {
	Provider         string    `json:"provider"`
	ConnectionID     string    `json:"connection_id"`
	Credential       string    `json:"credential"`
	SourceMerchantID string    `json:"source_merchant_id,omitempty"`
	OutletID         string    `json:"outlet_id,omitempty"`
	DeviceID         string    `json:"device_id,omitempty"`
	From             time.Time `json:"from"`
	Until            time.Time `json:"until"`
	Cursor           string    `json:"cursor"`
}

type Failure string

const (
	Temporary          Failure = "temporary"
	CredentialRejected Failure = "credential_rejected"
	Incomplete         Failure = "incomplete"
	Unclassified       Failure = "unclassified"
)

// Complete marks an adapter terminal response, never merely a short page.
// FilteredTotal additionally requires Search to prove merchant/window coverage;
// an empty terminal with missing coverage still fails. Complete and a next
// cursor are mutually exclusive.
type Page struct {
	Records    []Record    `json:"records"`
	NextCursor string      `json:"next_cursor"`
	Complete   bool        `json:"complete"`
	Diagnostic *Diagnostic `json:"diagnostic,omitempty"`
	// FilteredTotal is the merchant/window count from the GoPay feed, not the
	// raw array length. Optional so synthetic/other adapters retain their contract.
	FilteredTotal *int `json:"filtered_total,omitempty"`
}

// Diagnostic contains only the adapter's bounded, allowlisted response projection,
// never a request or arbitrary provider messages. It expires separately from evidence.
type Diagnostic struct {
	Source     string          `json:"source"`
	HTTPStatus int             `json:"http_status"`
	Failure    Failure         `json:"failure"`
	Codes      []string        `json:"codes"`
	Body       json.RawMessage `json:"body"`
}
type Adapter interface {
	Fetch(context.Context, Request) (Page, Failure)
}
type Result struct {
	Records    []Record
	Complete   bool
	Failure    Failure
	Diagnostic *Diagnostic
}

// ValidID preserves exact provider strings, including leading zeros. Invalid
// identifiers must neither settle payments nor masquerade as paging progress.
func ValidID(id string) bool {
	return utf8.ValidString(id) && strings.TrimSpace(id) != "" && !strings.ContainsRune(id, 0)
}

// Search does not expose any candidate until every page completes. A repeated
// cursor is legal only with new (source merchant, outlet, valid ID) identities.
// Limits and context bound memory, HTTP work, and the lifetime of the job lease.
func Search(ctx context.Context, adapter Adapter, request Request) Result {
	seenCursors := map[string]bool{"": true}
	seenRecords := map[[3]string]bool{}
	var records []Record
	var diagnostic *Diagnostic
	coverage := newFeedCoverage(request)
	pageNumber, recordCount, newIDs, invalidIDs := 0, 0, 0, 0
	requestedFrom := 0
	responseTotal := -1
	fail := func(failure Failure, reason string) Result {
		if reason != "" {
			d := Diagnostic{Source: "provider_search"}
			if diagnostic != nil {
				d = *diagnostic
			}
			d.Failure = failure
			d.Codes = append(append([]string(nil), d.Codes...), reason)
			diagnostic = &d
			status := 0
			if diagnostic != nil {
				status = diagnostic.HTTPStatus
			}
			expectedTotal := -1
			if coverage.total != nil {
				expectedTotal = *coverage.total
			}
			slog.Warn("provider search failed", "provider", request.Provider, "connection_id", request.ConnectionID, "failure", string(failure), "reason", reason,
				"http_status", status, "page_number", pageNumber, "requested_from", requestedFrom, "record_count", recordCount,
				"new_id_count", newIDs, "invalid_id_count", invalidIDs, "covered_count", coverage.count, "expected_total", expectedTotal, "response_total", responseTotal)
		}
		return Result{Failure: failure, Diagnostic: diagnostic}
	}
	for range 100 {
		if ctx.Err() != nil {
			return fail(Temporary, "search_context_done")
		}
		requestedFrom = coverage.offset
		page, failure := adapter.Fetch(ctx, request)
		pageNumber++
		recordCount, newIDs, invalidIDs = len(page.Records), 0, 0
		responseTotal = -1
		if page.FilteredTotal != nil && *page.FilteredTotal >= 0 && *page.FilteredTotal <= 10000 {
			responseTotal = *page.FilteredTotal
		}
		if page.Diagnostic != nil && (request.Provider == "gopay" || diagnostic == nil || len(page.Diagnostic.Codes) > 0 || failure != "") {
			diagnostic = page.Diagnostic
		}
		if failure != "" {
			return fail(failure, "")
		}
		if ctx.Err() != nil {
			return fail(Temporary, "search_context_done")
		}
		if len(records)+len(page.Records) > 10000 {
			return fail(Incomplete, "search_record_limit")
		}
		if request.Provider == "gopay" && page.FilteredTotal != nil {
			if page.Complete && page.NextCursor != "" {
				return fail(Incomplete, "search_cursor_invalid")
			}
			unique, complete, reason := coverage.add(page)
			newIDs, invalidIDs = coverage.newIDs, coverage.invalidIDs
			if reason != "" {
				return fail(Incomplete, reason)
			}
			records = append(records, unique...)
			if complete {
				return Result{Records: records, Complete: true, Diagnostic: diagnostic}
			}
			if page.Complete || page.NextCursor == "" {
				return fail(Incomplete, "search_cursor_invalid")
			}
			if seenCursors[page.NextCursor] {
				return fail(Incomplete, "search_cursor_invalid")
			}
			seenCursors[page.NextCursor] = true
			request.Cursor = page.NextCursor
			coverage.offset += len(page.Records)
			continue
		}
		if coverage.total != nil {
			return fail(Incomplete, "search_total_missing")
		}
		progress := false
		for _, r := range page.Records {
			key := [3]string{r.SourceMerchantID, r.OutletID, r.ID}
			if ValidID(r.ID) && !seenRecords[key] {
				progress = true
				seenRecords[key] = true
			}
		}
		// The offset-based GoPay feed can echo the same records with a different
		// offset. An advancing cursor alone does not prove scan progress.
		if request.Provider == "gopay" && request.Cursor != "" && len(page.Records) > 0 && !progress {
			return fail(Incomplete, "search_no_progress")
		}
		records = append(records, page.Records...)
		if page.Complete && page.NextCursor == "" {
			return Result{Records: records, Complete: true, Diagnostic: diagnostic}
		}
		// A new cursor may accompany an empty page (ticket 02 contract). Only
		// a repeated cursor needs a new valid record tuple to prove progress.
		if page.Complete || page.NextCursor == "" {
			return fail(Incomplete, "search_cursor_invalid")
		}
		if seenCursors[page.NextCursor] && !progress {
			return fail(Incomplete, "search_no_progress")
		}
		seenCursors[page.NextCursor] = true
		request.Cursor = page.NextCursor
	}
	return fail(Incomplete, "search_page_limit")
}
