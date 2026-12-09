package provider

import (
	"bytes"
	"context"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

type diagnosticAdapter func(context.Context, Request) (Page, Failure)

func (f diagnosticAdapter) Fetch(ctx context.Context, in Request) (Page, Failure) { return f(ctx, in) }

func TestSearchDiagnosticsExplainBoundsAndPreserveAtomicEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		page       Page
	}{
		{"cursor", "search_cursor_invalid", Page{Complete: true, NextCursor: "private-cursor"}},
		{"no-cursor", "search_cursor_invalid", Page{}},
		{"repetition", "search_no_progress", Page{NextCursor: "private-cursor"}},
		{"records", "search_record_limit", Page{Records: make([]Record, 10001)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			result := Search(context.Background(), diagnosticAdapter(func(context.Context, Request) (Page, Failure) { return tc.page, "" }), Request{Provider: "gopay", ConnectionID: "fixture", Credential: "private-token"})
			if result.Failure != Incomplete || result.Complete || len(result.Records) != 0 || result.Diagnostic == nil || !slices.Contains(result.Diagnostic.Codes, tc.code) {
				t.Fatal("missing safe search failure diagnostic")
			}
			if strings.Contains(logs.String(), "private-") || !strings.Contains(logs.String(), tc.code) {
				t.Fatal("missing reason or unsafe cursor/credential logging")
			}
		})
	}
}
