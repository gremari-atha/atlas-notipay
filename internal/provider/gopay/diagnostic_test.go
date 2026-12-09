package gopay_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/gopay"
)

func TestGoPayFeedFailureDiagnosticsAndLogsAreSafe(t *testing.T) {
	for _, tc := range []struct {
		name, body, contentType, code string
		status                        int
		failure                       provider.Failure
	}{
		{"null-list", `{"from":0,"size":100,"total":0,"transactions":null,"message":"private-upstream-message"}`, "application/json; private=private-header", "transactions_null", 200, provider.Incomplete},
		{"missing-list", `{"from":0,"size":100,"total":0}`, "application/json", "transactions_missing", 200, provider.Incomplete},
		{"missing-from", `{"size":100,"total":0,"transactions":[]}`, "application/json", "from_missing", 200, provider.Incomplete},
		{"string-total", `{"from":0,"size":100,"total":"private-total","transactions":[]}`, "application/json", "total_string", 200, provider.Incomplete},
		{"wrong-size", `{"from":0,"size":20,"total":0,"transactions":[]}`, "application/json", "size_mismatch", 200, provider.Incomplete},
		{"wrong-offset", `{"from":1,"size":100,"total":0,"transactions":[]}`, "application/json", "from_mismatch", 200, provider.Incomplete},
		{"large-total", `{"from":0,"size":100,"total":9007199254740993,"transactions":[]}`, "application/json", "total_out_of_bounds", 200, provider.Incomplete},
		{"html", `<html>private-upstream-message</html>`, "text/html; private=private-header", "json_invalid", 200, provider.Incomplete},
		{"root-array", `[]`, "application/json", "root_not_object", 200, provider.Incomplete},
		{"root-null", `null`, "application/json", "root_not_object", 200, provider.Incomplete},
		{"empty-page", `{"from":0,"size":100,"total":2,"transactions":[]}`, "application/json", "page_empty_nonterminal", 200, provider.Incomplete},
		{"excess-page", `{"from":0,"size":100,"total":0,"transactions":[{"id":"private-transaction","gross_amount":987654321}]}`, "application/json", "page_exceeds_total", 200, provider.Incomplete},
		{"invalid-record", `{"from":0,"size":100,"total":1,"transactions":["private-transaction"]}`, "application/json", "record_invalid", 200, provider.Incomplete},
		{"oversized", strings.Repeat("x", (1<<20)+1), "application/json", "response_too_large", 200, provider.Incomplete},
		{"unauthorized", `{"message":"private-upstream-message"}`, "application/json", "http_unauthorized", 401, provider.CredentialRejected},
		{"forbidden", `{"message":"private-upstream-message"}`, "application/json", "http_unexpected", 403, provider.Unclassified},
		{"throttled", `{"message":"private-upstream-message"}`, "application/json", "http_throttled", 429, provider.Temporary},
		{"unavailable", `{"message":"private-upstream-message"}`, "application/json", "http_unavailable", 503, provider.Temporary},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.Header().Set("Set-Cookie", "private-cookie")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			result := provider.Search(context.Background(), gopay.HTTP{Endpoint: server.URL + "/private-path?secret=private-query"}, provider.Request{Provider: "gopay", ConnectionID: "connection-fixture", Credential: "private-access-token", SourceMerchantID: "private-merchant", DeviceID: "private-device"})
			if result.Failure != tc.failure || result.Complete || len(result.Records) != 0 {
				t.Fatal("diagnostics changed fail-closed behavior")
			}
			d := result.Diagnostic
			if d == nil || d.HTTPStatus != tc.status || d.Failure != tc.failure || !slices.Contains(d.Codes, tc.code) {
				t.Fatalf("missing safe failure reason %s", tc.code)
			}
			encoded, err := json.Marshal(d)
			if err != nil || len(encoded) > 8192 {
				t.Fatal("diagnostic must fit the persisted bound")
			}
			var event map[string]any
			if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &event); err != nil {
				t.Fatal("expected exactly one structured failure log")
			}
			if event["msg"] != "provider feed check failed" || event["connection_id"] != "connection-fixture" || event["http_status"] != float64(tc.status) || event["provider"] != "gopay" {
				t.Fatal("failure log lacks correlation/status")
			}
			for _, secret := range []string{"private-upstream-message", "private-header", "private-cookie", "private-transaction", "987654321", "9007199254740993", "private-total", "private-access-token", "private-merchant", "private-device", "private-path", "private-query"} {
				if bytes.Contains(encoded, []byte(secret)) || strings.Contains(logs.String(), secret) {
					t.Fatalf("private data escaped through diagnostics/logs: marker %s", secret)
				}
			}
			if !strings.Contains(logs.String(), tc.code) {
				t.Fatal("failure reason missing from container log")
			}
		})
	}
}

type diagnosticTransport func(*http.Request) (*http.Response, error)

func (f diagnosticTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type diagnosticReadError struct{}

func (diagnosticReadError) Read([]byte) (int, error) { return 0, errors.New("private-body-error") }
func (diagnosticReadError) Close() error             { return nil }

func TestGoPayTransportFailureLogsNeverExposeRawErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		code string
	}{
		{"dns", &net.DNSError{Err: "private-dns-error", Name: "private-host"}, "transport_dns"},
		{"tls", &tls.CertificateVerificationError{Err: errors.New("private-certificate")}, "transport_tls"},
		{"timeout", context.DeadlineExceeded, "transport_timeout"},
		{"canceled", context.Canceled, "transport_canceled"},
		{"network", errors.New("private-network-error"), "transport_failure"},
		{"read", nil, "response_read_failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			client := &http.Client{Transport: diagnosticTransport(func(*http.Request) (*http.Response, error) {
				if tc.err != nil {
					return nil, tc.err
				}
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: diagnosticReadError{}}, nil
			})}
			r := provider.Search(context.Background(), gopay.HTTP{Client: client}, provider.Request{Provider: "gopay", ConnectionID: "fixture", Credential: "private-token", SourceMerchantID: "private-merchant"})
			if r.Failure != provider.Temporary || r.Diagnostic == nil || !slices.Contains(r.Diagnostic.Codes, tc.code) {
				t.Fatal("missing transport failure classification")
			}
			encoded, _ := json.Marshal(r.Diagnostic)
			if bytes.Contains(encoded, []byte("private-")) || strings.Contains(logs.String(), "private-") || !strings.Contains(logs.String(), tc.code) {
				t.Fatal("transport error missing or raw data leaked")
			}
		})
	}
}

func TestGoPayFeedMetadataAndPaginationDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, second, code string }{
		{"success", `{"from":1,"size":100,"total":2,"transactions":[{"id":"private-id"}]}`, ""},
		{"changing-total", `{"from":1,"size":100,"total":3,"transactions":[]}`, "total_changed"},
		{"empty-terminal", `{"from":1,"size":100,"total":2,"transactions":[]}`, "page_empty_nonterminal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Query().Get("from") == "0" {
					io.WriteString(w, `{"from":0,"size":100,"total":2,"transactions":[{"id":"one"}]}`)
				} else {
					io.WriteString(w, tc.second)
				}
			}))
			defer s.Close()
			r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, provider.Request{Provider: "gopay", ConnectionID: "fixture", Credential: "private-token", SourceMerchantID: "private-merchant"})
			if r.Diagnostic == nil {
				t.Fatal("missing metadata")
			}
			if tc.code == "" {
				if !r.Complete || logs.Len() != 0 || len(r.Diagnostic.Codes) != 0 {
					t.Fatal("success must clear diagnostic codes without per-poll log spam")
				}
				return
			}
			if r.Complete || len(r.Records) != 0 || !slices.Contains(r.Diagnostic.Codes, tc.code) {
				t.Fatal("partial evidence escaped")
			}
			var summary struct {
				ContentType   string `json:"content_type"`
				RequestedFrom int    `json:"requested_from"`
				ExpectedTotal int    `json:"expected_total"`
				Fields        map[string]struct {
					Type  string `json:"type"`
					Value int    `json:"value"`
				} `json:"fields"`
			}
			if json.Unmarshal(r.Diagnostic.Body, &summary) != nil || summary.ContentType != "json" || summary.RequestedFrom != 1 || summary.ExpectedTotal != 2 || summary.Fields["transactions"].Type != "array" || summary.Fields["size"].Value != 100 {
				t.Fatal("missing bounded pagination/type summary")
			}
		})
	}
}
