package gopay_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/gopay"
)

func TestGoPayPaginationRejectsMissingOrMalformedLaterPageAndLogs(t *testing.T) {
	for _, tc := range []struct {
		body, code string
		status     int
	}{
		{`{"from":1,"size":100,"total":2}`, "transactions_missing", 200},
		{`{"from":1,"size":100,"total":2,"transactions":{}}`, "transactions_object", 200},
		{`{"from":1,"size":100,"total":2,"transactions":"null"}`, "transactions_string", 200},
		{`{"from":1,"size":100,"total":2,"transactions":null`, "json_invalid", 200},
		{`{"from":0,"size":100,"total":2,"transactions":null}`, "from_mismatch", 200},
		{`{"from":1,"size":100,"transactions":[]}`, "total_missing", 200},
		{`{"from":1,"size":100,"total":"private-total","transactions":[]}`, "total_string", 200},
		{`{"message":"private-upstream-error"}`, "http_unavailable", 503},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Query().Get("from") == "0" {
					fmt.Fprint(w, coverageBody(0, 2, coverageRecord("candidate")))
					return
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer s.Close()
			r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, coverageRequest())
			failure := provider.Incomplete
			if tc.status == 503 {
				failure = provider.Temporary
			}
			if r.Complete || r.Failure != failure || len(r.Records) != 0 || calls != 2 {
				t.Fatal("later-page error exposed partial candidates")
			}
			var event struct {
				Reason     string `json:"reason"`
				Status     int    `json:"http_status"`
				Response   string `json:"response"`
				Connection string `json:"connection_id"`
			}
			if json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &event) != nil || event.Reason != tc.code || event.Status != tc.status || event.Connection != "fixture" || !strings.Contains(event.Response, `"requested_from":1`) || strings.Contains(logs.String(), "private-") {
				t.Fatal("missing safe later-page log")
			}
		})
	}
}

func TestGoPayPaginationWithoutCoverageHitsPageLimitAndLogs(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, coverageBody(calls-1, 101, coverageRecord(fmt.Sprintf("record-%d", calls))))
	}))
	defer s.Close()
	r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, coverageRequest())
	if r.Complete || r.Failure != provider.Incomplete || len(r.Records) != 0 || calls != 100 || !strings.Contains(logs.String(), "search_page_limit") || strings.Contains(logs.String(), "private-") {
		t.Fatal("page cap must log and withhold all candidates")
	}
}
