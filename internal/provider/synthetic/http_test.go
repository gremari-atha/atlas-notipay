package synthetic_test

import (
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/synthetic"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSyntheticHTTPRejectsOversizedBodyEvenWithValidJSONPrefix(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"complete":true}`+strings.Repeat(" ", 1<<20))
	}))
	defer server.Close()
	result := provider.Search(context.Background(), synthetic.HTTP{Endpoint: server.URL}, provider.Request{})
	if result.Complete || result.Failure != provider.Incomplete {
		t.Fatalf("oversized response was treated as complete: %+v", result)
	}
}

func TestSyntheticSearchDiscardsEveryCandidateUntilPaginationCompletes(t *testing.T) {
	for _, scenario := range []string{"stuck_cursor", "invalid_id_progress", "missing_terminal", "page_limit", "record_limit", "transport_failure", "truncated_json"} {
		t.Run(scenario, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				record := provider.Record{ID: "candidate", SourceMerchantID: "account", OutletID: "outlet", Evidence: provider.Provenance{Kind: "synthetic"}}
				page := provider.Page{Records: []provider.Record{record}, NextCursor: "same"}
				switch scenario {
				case "invalid_id_progress":
					if calls > 1 {
						page.Records = []provider.Record{{ID: " "}}
					}
				case "missing_terminal":
					if calls > 1 {
						page = provider.Page{}
					}
				case "page_limit":
					page.Records[0].ID = fmt.Sprint(calls)
				case "record_limit":
					page.Complete = true
					page.NextCursor = ""
					page.Records = make([]provider.Record, 10001)
					for i := range page.Records {
						page.Records[i] = record
					}
				case "transport_failure":
					if calls > 1 {
						w.WriteHeader(503)
						return
					}
				case "truncated_json":
					if calls > 1 {
						_, _ = io.WriteString(w, `{"complete":`)
						return
					}
				}
				_ = json.NewEncoder(w).Encode(page)
			}))
			defer server.Close()
			result := provider.Search(context.Background(), synthetic.HTTP{Endpoint: server.URL}, provider.Request{})
			if result.Complete || len(result.Records) != 0 || result.Failure == "" {
				t.Fatalf("partial evidence escaped failed %s: %+v", scenario, result)
			}
			if calls > 100 {
				t.Fatalf("page budget ignored: %d", calls)
			}
		})
	}
}

func TestSyntheticSearchDoesNotCountNULIdentityAsRepeatedCursorProgress(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		page := provider.Page{NextCursor: "same", Records: []provider.Record{{ID: "candidate", Evidence: provider.Provenance{Kind: "synthetic"}}}}
		if calls == 2 {
			page.Records[0].ID = "invalid\x00id"
		}
		if calls == 3 {
			page = provider.Page{Complete: true}
		}
		_ = json.NewEncoder(w).Encode(page)
	}))
	defer server.Close()
	result := provider.Search(context.Background(), synthetic.HTTP{Endpoint: server.URL}, provider.Request{})
	if result.Complete || result.Failure != provider.Incomplete || calls != 2 {
		t.Fatalf("invalid ID allowed false pagination progress: %+v, calls=%d", result, calls)
	}
}

func TestSyntheticSearchAllowsEmptyPageWithNewCursorPerTicket02Contract(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		page := provider.Page{NextCursor: "new-cursor", Records: []provider.Record{{ID: "candidate", Evidence: provider.Provenance{Kind: "synthetic"}}}}
		if calls == 2 {
			page = provider.Page{NextCursor: "another-new-cursor"}
		}
		if calls == 3 {
			page = provider.Page{Complete: true}
		}
		_ = json.NewEncoder(w).Encode(page)
	}))
	defer server.Close()
	result := provider.Search(context.Background(), synthetic.HTTP{Endpoint: server.URL}, provider.Request{})
	if !result.Complete || result.Failure != "" || len(result.Records) != 1 || calls != 3 {
		t.Fatalf("empty page/new cursor incorrectly rejected: %+v calls=%d", result, calls)
	}
}
