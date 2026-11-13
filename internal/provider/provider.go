// Package provider defines the network seam. It contains no Shopee HTTP client
// or credential configuration. Adapters must explicitly normalize evidence;
// payment recognition never interprets a provider's raw response.
package provider

import (
	"context"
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
	Provider         string     `json:"provider"`
	ConnectionID     string     `json:"connection_id"`
	ID               string     `json:"id"`
	SourceMerchantID string     `json:"source_merchant_id"`
	OutletID         string     `json:"outlet_id"`
	OutletName       string     `json:"outlet_name"`
	Amount           int64      `json:"amount"`
	Currency         string     `json:"currency"`
	AmountBasis      string     `json:"amount_basis"`
	Status           string     `json:"status"`
	RawStatus        string     `json:"raw_status"`
	ReceivedAt       time.Time  `json:"received_at"`
	RawTime          string     `json:"raw_time"`
	TimeMeaning      string     `json:"time_meaning"`
	TimePrecision    string     `json:"time_precision"`
	Evidence         Provenance `json:"provenance"`
}

type Request struct {
	Provider     string    `json:"provider"`
	ConnectionID string    `json:"connection_id"`
	Credential   string    `json:"credential"`
	From         time.Time `json:"from"`
	Until        time.Time `json:"until"`
	Cursor       string    `json:"cursor"`
}

type Failure string

const (
	Temporary          Failure = "temporary"
	CredentialRejected Failure = "credential_rejected"
	Incomplete         Failure = "incomplete"
	Unclassified       Failure = "unclassified"
)

// Complete means the adapter observed a proven terminal response, not simply a
// short or empty page. Complete and a next cursor are mutually exclusive.
type Page struct {
	Records    []Record `json:"records"`
	NextCursor string   `json:"next_cursor"`
	Complete   bool     `json:"complete"`
}
type Adapter interface {
	Fetch(context.Context, Request) (Page, Failure)
}
type Result struct {
	Records  []Record
	Complete bool
	Failure  Failure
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
	for range 100 {
		if ctx.Err() != nil {
			return Result{Failure: Temporary}
		}
		page, failure := adapter.Fetch(ctx, request)
		if failure != "" {
			return Result{Failure: failure}
		}
		if ctx.Err() != nil {
			return Result{Failure: Temporary}
		}
		if len(records)+len(page.Records) > 10000 {
			return Result{Failure: Incomplete}
		}
		progress := false
		for _, r := range page.Records {
			key := [3]string{r.SourceMerchantID, r.OutletID, r.ID}
			if ValidID(r.ID) && !seenRecords[key] {
				progress = true
				seenRecords[key] = true
			}
		}
		records = append(records, page.Records...)
		if page.Complete && page.NextCursor == "" {
			return Result{Records: records, Complete: true}
		}
		// A new cursor may accompany an empty page (ticket 02 contract). Only
		// a repeated cursor needs a new valid record tuple to prove progress.
		if page.Complete || page.NextCursor == "" || (seenCursors[page.NextCursor] && !progress) {
			return Result{Failure: Incomplete}
		}
		seenCursors[page.NextCursor] = true
		request.Cursor = page.NextCursor
	}
	return Result{Failure: Incomplete}
}
