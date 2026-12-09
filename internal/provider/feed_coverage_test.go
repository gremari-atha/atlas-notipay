package provider

import (
	"bytes"
	"context"
	"log/slog"
	"slices"
	"testing"
	"time"
)

func TestFilteredCoverageFailsClosedAtAdapterBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, code    string
		pages         []Page
		invalidWindow bool
	}{
		{"lost-total", "search_total_missing", []Page{{NextCursor: "1", FilteredTotal: new(2)}, {Complete: true}}, false},
		{"negative-total", "search_total_out_of_bounds", []Page{{FilteredTotal: new(-1)}}, false},
		{"oversized-total", "search_total_out_of_bounds", []Page{{FilteredTotal: new(10001)}}, false},
		{"invalid-window", "search_window_invalid", []Page{{FilteredTotal: new(0), Complete: true}}, true},
		{"terminal-with-cursor", "search_cursor_invalid", []Page{{FilteredTotal: new(0), Complete: true, NextCursor: "1"}}, false},
		{"record-bound", "search_record_limit", []Page{{FilteredTotal: new(1), Records: make([]Record, 10001)}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
			r := Request{Provider: "gopay", From: at, Until: at.Add(time.Hour)}
			if tc.invalidWindow {
				r.Until = r.From
			}
			calls := 0
			got := Search(context.Background(), diagnosticAdapter(func(context.Context, Request) (Page, Failure) {
				p := tc.pages[calls]
				calls++
				if calls == 1 && tc.code == "search_total_missing" {
					p.Records = []Record{{ID: "a", SourceMerchantID: "merchant", RawTime: at.Format(time.RFC3339), ReceivedAt: at}}
				}
				return p, ""
			}), r)
			if got.Complete || got.Failure != Incomplete || len(got.Records) != 0 || got.Diagnostic == nil || !slices.Contains(got.Diagnostic.Codes, tc.code) {
				t.Fatal("unsafe adapter coverage accepted")
			}
		})
	}
}
