package gopay_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/gopay"
)

func TestGoPayPaginationIgnoresTotalUntilExplicitEmptyOrNull(t *testing.T) {
	for _, terminal := range []string{"[]", "null"} {
		t.Run(terminal, func(t *testing.T) {
			var offsets []string
			var window string
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				offsets = append(offsets, q.Get("from"))
				current := q.Get("start_time") + "/" + q.Get("end_time") + "/" + q.Get("merchant_ids")
				if window != "" && window != current {
					t.Error("pagination changed time window or scope")
				}
				window = current
				switch q.Get("from") {
				case "0":
					fmt.Fprint(w, `{"from":0,"size":100,"total":1,"transactions":[{"id":"a"},{"id":"b"},{"id":"c"},{"id":"d"}]}`)
				case "4":
					// Even a short page is not terminal, nor is total=0.
					fmt.Fprint(w, `{"from":4,"size":100,"total":0,"transactions":[{"id":"e"}]}`)
				case "5":
					fmt.Fprintf(w, `{"from":5,"size":100,"total":"ignored","transactions":%s}`, terminal)
				default:
					t.Error("unexpected offset")
					w.WriteHeader(500)
				}
			}))
			defer s.Close()
			in := provider.Request{Provider: "gopay", ConnectionID: "fixture", Credential: "fixture-token", SourceMerchantID: "fixture-merchant", From: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC), Until: time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC)}
			got := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, in)
			if !got.Complete || got.Failure != "" || len(got.Records) != 5 || !reflect.DeepEqual(offsets, []string{"0", "4", "5"}) {
				t.Fatalf("must scan short pages until explicit terminal, got complete=%v failure=%s records=%d offsets=%v", got.Complete, got.Failure, len(got.Records), offsets)
			}
		})
	}
}

func TestGoPayPaginationRejectsMissingOrMalformedTerminal(t *testing.T) {
	for _, terminal := range []string{
		`{"from":1,"size":100}`, // Missing is not explicit null.
		`{"from":1,"size":100,"transactions":{}}`,
		`{"from":1,"size":100,"transactions":"null"}`,
		`{"from":1,"size":100,"transactions":null`,
		`{"from":0,"size":100,"transactions":null}`, // Offset must still match.
	} {
		t.Run(terminal, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Query().Get("from") == "0" {
					fmt.Fprint(w, `{"from":0,"size":100,"transactions":[{"id":"candidate"}]}`)
				} else {
					fmt.Fprint(w, terminal)
				}
			}))
			defer s.Close()
			r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, provider.Request{Provider: "gopay", ConnectionID: "fixture", Credential: "fixture-token", SourceMerchantID: "fixture-merchant"})
			if r.Complete || r.Failure != provider.Incomplete || len(r.Records) != 0 {
				t.Fatal("malformed terminal exposed partial candidates")
			}
			var event struct {
				Reason     string `json:"reason"`
				Status     int    `json:"http_status"`
				Connection string `json:"connection_id"`
				Response   string `json:"response"`
			}
			if calls != 2 || json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &event) != nil || event.Reason == "" || event.Status != 200 || event.Connection != "fixture" || !strings.Contains(event.Response, `"requested_from":1`) {
				t.Fatal("missing safe later-page failure log with offset/status/reason")
			}
		})
	}
}

func TestGoPayLaterPageHTTPFailureIsLoggedAndDiscardsCandidates(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("from") == "0" {
			fmt.Fprint(w, `{"from":0,"size":100,"transactions":[{"id":"candidate"}]}`)
			return
		}
		w.WriteHeader(503)
		fmt.Fprint(w, `{"message":"private-upstream-error"}`)
	}))
	defer s.Close()
	r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, provider.Request{Provider: "gopay", ConnectionID: "fixture", Credential: "private-token", SourceMerchantID: "private-merchant"})
	if r.Complete || r.Failure != provider.Temporary || len(r.Records) != 0 || r.Diagnostic == nil || r.Diagnostic.HTTPStatus != 503 {
		t.Fatal("later-page HTTP error exposed partial candidates")
	}
	var event struct {
		Reason   string `json:"reason"`
		Status   int    `json:"http_status"`
		Response string `json:"response"`
	}
	if json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &event) != nil || event.Reason != "http_unavailable" || event.Status != 503 || !strings.Contains(event.Response, `"requested_from":1`) || strings.Contains(logs.String(), "private-") {
		t.Fatal("HTTP failure log missing or leaking raw provider data")
	}
}

func TestGoPayPaginationStopsRepeatedRecordsDespiteAdvancingOffset(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprintf(w, `{"from":%s,"size":100,"total":1,"transactions":[{"id":"repeated","merchant_id":"fixture-merchant"}]}`, r.URL.Query().Get("from"))
	}))
	defer s.Close()
	r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, provider.Request{Provider: "gopay", ConnectionID: "fixture", Credential: "fixture-token", SourceMerchantID: "fixture-merchant"})
	if r.Complete || r.Failure != provider.Incomplete || len(r.Records) != 0 || calls != 2 {
		t.Fatalf("repeated page not bounded: calls=%d failure=%s", calls, r.Failure)
	}
}

func TestGoPayPaginationWithoutTerminalHitsPageLimitAndLogs(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		offset := r.URL.Query().Get("from")
		fmt.Fprintf(w, `{"from":%s,"size":100,"total":1,"transactions":[{"id":"record-%s"}]}`, offset, offset)
	}))
	defer s.Close()
	r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, provider.Request{Provider: "gopay", ConnectionID: "fixture", Credential: "private-token", SourceMerchantID: "private-merchant"})
	if r.Complete || r.Failure != provider.Incomplete || len(r.Records) != 0 || calls != 100 || !strings.Contains(logs.String(), "search_page_limit") {
		t.Fatal("page cap must log failure and withhold all candidates without a terminal page")
	}
	if strings.Contains(logs.String(), "private-") {
		t.Fatal("page-limit log leaked credentials/scope")
	}
}
