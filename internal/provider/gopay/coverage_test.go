package gopay_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/gopay"
)

func coverageRequest() provider.Request {
	return provider.Request{Provider: "gopay", ConnectionID: "fixture", Credential: "private-token", SourceMerchantID: "merchant", From: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC), Until: time.Date(2026, 12, 9, 11, 0, 0, 0, time.UTC)}
}

func coverageRecord(id string, changes ...string) string {
	fields := map[string]any{"id": id, "merchant_id": "merchant", "transaction_time": "2026-12-09T10:30:00Z", "gross_amount": 10000, "currency": "IDR", "payment_type": "qris", "transaction_status": "settlement"}
	for i := 0; i < len(changes); i += 2 {
		fields[changes[i]] = changes[i+1]
	}
	b, _ := json.Marshal(fields)
	return string(b)
}

func coverageBody(offset, total int, records ...string) string {
	return fmt.Sprintf(`{"from":%d,"size":100,"total":%d,"transactions":[%s]}`, offset, total, strings.Join(records, ","))
}

func TestGoPayFilteredCoverageCompletesBeforeObservedWraparound(t *testing.T) {
	full := []string{}
	secondFull := []string{}
	for i := 0; i < 100; i++ {
		full = append(full, coverageRecord(strconv.Itoa(i)))
		secondFull = append(secondFull, coverageRecord(strconv.Itoa(i+100)))
	}
	for _, tc := range []struct {
		name   string
		bodies []string
		count  int
	}{
		{"observed-extra-old-records", []string{coverageBody(0, 1, coverageRecord("a"), coverageRecord("b", "transaction_time", "2026-12-09T09:00:00Z"), coverageRecord("c", "transaction_time", "2026-12-08T09:00:00Z"), coverageRecord("d", "transaction_time", "2026-12-07T09:00:00Z"), coverageRecord("e", "transaction_time", "2026-12-06T09:00:00Z"))}, 5},
		{"observed-six-records", []string{coverageBody(0, 6, coverageRecord("a"), coverageRecord("b")), coverageBody(2, 6, coverageRecord("c"), coverageRecord("d")), coverageBody(4, 6, coverageRecord("e"), coverageRecord("f"))}, 6},
		{"exact-full-page", []string{coverageBody(0, 100, full...)}, 100},
		{"exact-two-full-pages", []string{coverageBody(0, 200, full...), coverageBody(100, 200, secondFull...)}, 200},
		{"overlap-counts-once", []string{coverageBody(0, 3, coverageRecord("a"), coverageRecord("b")), coverageBody(2, 3, coverageRecord("b"), coverageRecord("c"))}, 3},
		{"all-statuses-methods-and-money-count", []string{coverageBody(0, 3, coverageRecord("a"), coverageRecord("b", "transaction_status", "pending", "payment_type", "card"), coverageRecord("c", "gross_amount", "bad"))}, 3},
		{"scope-and-future-excluded", []string{coverageBody(0, 1, coverageRecord("a"), coverageRecord("b", "merchant_id", "other"), coverageRecord("c", "transaction_time", "2026-12-09T11:00:01Z"))}, 3},
		{"zero-with-old-record", []string{coverageBody(0, 0, coverageRecord("a", "transaction_time", "2026-12-09T09:00:00Z"))}, 1},
		{"request-boundaries-inclusive", []string{coverageBody(0, 2, coverageRecord("a", "transaction_time", "2026-12-09T10:00:00Z"), coverageRecord("b", "transaction_time", "2026-12-09T11:00:00Z"))}, 2},
		{"zero-empty", []string{coverageBody(0, 0)}, 0},
		{"zero-null", []string{`{"from":0,"size":100,"total":0,"transactions":null}`}, 0},
		{"duplicate-within-page-counts-once", []string{coverageBody(0, 1, coverageRecord("a"), coverageRecord("a"))}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			var window string
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls >= len(tc.bodies) {
					t.Error("requested wraparound page after complete coverage")
					w.WriteHeader(500)
					return
				}
				q := r.URL.Query()
				current := q.Get("start_time") + q.Get("end_time") + q.Get("merchant_ids")
				if window != "" && window != current {
					t.Error("scope/window changed")
				}
				window = current
				var p struct {
					From int `json:"from"`
				}
				_ = json.Unmarshal([]byte(tc.bodies[calls]), &p)
				if q.Get("from") != strconv.Itoa(p.From) {
					t.Error("wrong raw-record offset")
				}
				fmt.Fprint(w, tc.bodies[calls])
				calls++
			}))
			defer s.Close()
			r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, coverageRequest())
			if !r.Complete || r.Failure != "" || len(r.Records) != tc.count || calls != len(tc.bodies) {
				t.Fatalf("coverage incomplete: complete=%v failure=%s records=%d calls=%d", r.Complete, r.Failure, len(r.Records), calls)
			}
		})
	}
}

func TestGoPayFilteredCoverageFailsClosedAndLogsSafeCounts(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		bodies     []string
	}{
		{"repeat-before-covered", "search_no_progress", []string{coverageBody(0, 2, coverageRecord("a")), coverageBody(1, 2, coverageRecord("a"))}},
		{"empty-before-covered", "search_empty_before_total", []string{coverageBody(0, 2, coverageRecord("a")), coverageBody(1, 2)}},
		{"null-before-covered", "search_empty_before_total", []string{coverageBody(0, 2, coverageRecord("a")), `{"from":1,"size":100,"total":2,"transactions":null}`}},
		{"total-changed", "search_total_changed", []string{coverageBody(0, 2, coverageRecord("a")), coverageBody(1, 1)}},
		{"total-increased", "search_total_changed", []string{coverageBody(0, 2, coverageRecord("a")), coverageBody(1, 3, coverageRecord("b"))}},
		{"exceeds-total", "search_coverage_exceeds_total", []string{coverageBody(0, 1, coverageRecord("a"), coverageRecord("b"))}},
		{"invalid-id", "search_record_invalid", []string{coverageBody(0, 1, coverageRecord(""))}},
		{"numeric-id", "search_record_invalid", []string{coverageBody(0, 1, `{"id":123,"merchant_id":"merchant","transaction_time":"2026-12-09T10:30:00Z"}`)}},
		{"invalid-time", "search_record_invalid", []string{coverageBody(0, 1, coverageRecord("a", "transaction_time", "bad"))}},
		{"missing-merchant", "search_record_invalid", []string{coverageBody(0, 1, coverageRecord("a", "merchant_id", ""))}},
		{"conflicting-id", "search_record_conflict", []string{coverageBody(0, 2, coverageRecord("a")), coverageBody(1, 2, coverageRecord("a", "transaction_status", "pending"), coverageRecord("b"))}},
		{"same-id-different-outlet", "search_record_conflict", []string{coverageBody(0, 1, coverageRecord("a", "store_id", "one"), coverageRecord("a", "store_id", "two"))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls >= len(tc.bodies) {
					w.WriteHeader(500)
					return
				}
				fmt.Fprint(w, tc.bodies[calls])
				calls++
			}))
			defer s.Close()
			r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, coverageRequest())
			if r.Complete || r.Failure != provider.Incomplete || len(r.Records) != 0 || r.Diagnostic == nil || !slices.Contains(r.Diagnostic.Codes, tc.code) {
				t.Fatalf("wrong coverage rejection: complete=%v failure=%s diagnostic=%v", r.Complete, r.Failure, r.Diagnostic)
			}
			var event map[string]any
			if json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &event) != nil || event["reason"] != tc.code || event["http_status"] != float64(200) || event["requested_from"] == nil || event["covered_count"] == nil || event["record_count"] == nil || event["new_id_count"] == nil || event["invalid_id_count"] == nil || strings.Contains(logs.String(), "private-") {
				t.Fatal("coverage failure lacks safe pagination counts")
			}
		})
	}
}

func TestGoPayCoverageUsesWireWindowPrecision(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("start_time") != "2026-12-09T10:00:00Z" || r.URL.Query().Get("end_time") != "2026-12-09T11:00:00Z" {
			t.Error("unexpected wire precision")
		}
		fmt.Fprint(w, coverageBody(0, 1, coverageRecord("a", "transaction_time", "2026-12-09T10:00:00.100Z")))
	}))
	defer s.Close()
	in := coverageRequest()
	in.From = in.From.Add(500 * time.Millisecond)
	in.Until = in.Until.Add(500 * time.Millisecond)
	r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, in)
	if !r.Complete || len(r.Records) != 1 {
		t.Fatal("coverage must use exact wire window, not untransmitted nanoseconds")
	}
}

func TestGoPayCoverageCountsAllMerchantOutletsButPreservesSettlementScope(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, coverageBody(0, 2, coverageRecord("a", "store_id", "chosen"), coverageRecord("b", "store_id", "other")))
	}))
	defer s.Close()
	in := coverageRequest()
	in.OutletID = "chosen"
	r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, in)
	if !r.Complete || len(r.Records) != 2 || r.Records[0].Status != "success" || r.Records[1].Status == "success" {
		t.Fatal("outlet must constrain settlement, not merchant-wide feed total")
	}
}
