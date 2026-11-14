package shopeepay_test

import (
	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/shopeepay"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Synthetic HTTP responses exercise the real adapter, not live Shopee evidence.
const list = `{"code":0,"data":{"list":[{"transactionId":"000900719925474099312345","merchantId":19749191,"storeId":22926336,"storeName":"Toko Atlas","amount":"25.107","status":3,"createTime":1794544300,"paymentMethod":80058001,"transactionType":1,"service":1}],"next_position":"same","totalNetSales":"24900"}}`
const terminal = `{"code":0,"data":{"last_position":"same","total":"1","totalNetSales":"24900","totalCompletedCount":"1"}}`

func TestHTTPUsesPortalContractAndPreservesPaymentEvidence(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != "POST" || r.URL.Path != "/merchant/v1/partner-web/get-transaction-list" {
			t.Error("must use list-only portal endpoint")
		}
		if r.Header.Get("Origin") != "https://partner.shopee.co.id" || r.Header.Get("Referer") != "https://partner.shopee.co.id/" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("User-Agent") == "" {
			t.Error("missing portal headers")
		}
		stamp, err := strconv.ParseInt(r.Header.Get("X-Timestamp-Ms"), 10, 64)
		if err != nil || time.Since(time.UnixMilli(stamp)).Abs() > time.Minute {
			t.Error("timestamp must be current epoch milliseconds")
		}
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Fatal("bad JSON request")
		}
		data := body["data"].(map[string]any)
		meta := data["metadata"].(map[string]any)
		filter := data["filter"].(map[string]any)
		sorter := data["sorter"].(map[string]any)
		if len(data) != 5 || len(meta) != 3 || len(filter) != 5 || len(sorter) != 2 || data["pageSize"] != float64(30) || meta["token"] != "fixture-secret" || meta["language"] != "id" || meta["timezone"] != "Asia/Jakarta" || sorter["field"] != "createTime" || sorter["order"] != "descend" {
			t.Error("request differs from captured contract")
		}
		encoded, _ := json.Marshal(filter)
		if string(encoded) != `{"endTime":1794544400,"paymentMethodList":[80058001],"serviceList":[1,3],"startTime":1794544200,"transactionTypeList":[1]}` {
			t.Errorf("wrong search filters: %s", encoded)
		}
		if requests == 1 {
			if data["next_position"] != "" {
				t.Error("initial cursor not empty")
			}
			_, _ = io.WriteString(w, list)
		} else {
			if data["next_position"] != "same" {
				t.Error("cursor not preserved")
			}
			_, _ = io.WriteString(w, terminal)
		}
	}))
	defer server.Close()
	result := provider.Search(context.Background(), shopeepay.HTTP{Endpoint: server.URL + "/merchant/v1/partner-web/get-transaction-list"}, provider.Request{Provider: "shopeepay", ConnectionID: "persistent-account", Credential: "fixture-secret", From: time.Unix(1794544200, 0), Until: time.Unix(1794544400, 0)})
	if !result.Complete || result.Failure != "" || len(result.Records) != 1 || requests != 2 {
		t.Fatalf("incomplete HTTP search: %+v", result)
	}
	r := result.Records[0]
	if r.ID != "000900719925474099312345" || r.ConnectionID != "persistent-account" || r.Amount != 25107 || r.Currency != "IDR" || r.AmountBasis != "gross" || r.Status != "success" || r.RawStatus != "3" || r.ReceivedAt.Unix() != 1794544300 || r.RawTime != "1794544300" || r.TimeMeaning != "provider_received" || r.TimePrecision != "1s" || r.OutletName != "Toko Atlas" || r.OutletID != "22926336" || r.SourceMerchantID != "19749191" || r.Evidence.Kind != "provider_http" || len(r.Evidence.BodySHA256) != 64 {
		t.Fatalf("incorrect normalized payment evidence: %+v", r)
	}
	if r.RawAmount != `"25.107"` || r.PaymentMethod != 80058001 || r.TransactionType != 1 || r.Service != 1 || r.SemanticsReference == "" || r.SourceIdentityVerified {
		t.Fatalf("minimum evidence lost raw mapping/accepted identity limits: %+v", r)
	}
}

func TestHTTPRejectsUnsafeEvidenceAndClassifiesOnlyObservedCredentialFailure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		failure provider.Failure
	}{
		{"observed_rejection", 200, `{"code":200020,"msg":"fixture-secret"}`, provider.CredentialRejected},
		{"unauthorized_not_proven", 401, `{"code":200020}`, provider.Unclassified},
		{"forbidden_not_proven", 403, `{"msg":"invalid token"}`, provider.Unclassified},
		{"unknown_code", 200, `{"code":12345,"msg":"invalid token"}`, provider.Unclassified},
		{"rate_limit", 429, list, provider.Temporary},
		{"outage", 503, list, provider.Temporary},
		{"timeout_status", 408, list, provider.Temporary},
		{"truncated", 200, `{"code":0,"data":`, provider.Incomplete},
		{"duplicate", 200, strings.Replace(list, `"status":3`, `"status":4,"status":3`, 1), provider.Incomplete},
		{"invalid_utf8", 200, strings.Replace(list, "Toko Atlas", string([]byte{0xff}), 1), provider.Incomplete},
		{"null_list", 200, `{"code":0,"data":{"list":null,"next_position":"same"}}`, provider.Incomplete},
		{"false_terminal", 200, `{"code":0,"data":{"list":[],"next_position":""}}`, provider.Incomplete},
		{"oversized", 200, strings.Repeat(" ", 1<<20) + list, provider.Incomplete},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			result := provider.Search(context.Background(), shopeepay.HTTP{Endpoint: server.URL}, searchRequest())
			if result.Failure != tc.failure || result.Complete || len(result.Records) != 0 {
				t.Fatalf("unsafe response accepted: %+v", result)
			}
			if result.Diagnostic == nil {
				t.Fatal("missing sanitized failure diagnostic")
			}
			encoded, _ := json.Marshal(result.Diagnostic)
			if strings.Contains(string(encoded), "fixture-secret") {
				t.Fatal("secret leaked through diagnostics")
			}
		})
	}
}

func searchRequest() provider.Request {
	return provider.Request{Provider: "shopeepay", ConnectionID: "persistent-account", Credential: "fixture-secret", From: time.Unix(1794544200, 0), Until: time.Unix(1794544400, 0)}
}

func TestHTTPUnknownAndAmbiguousRecordFieldsNeverBecomeSuccess(t *testing.T) {
	for _, tc := range []struct{ name, old, value, code string }{
		{"decimal_not_grouping", `"25.107"`, `"15000.00"`, "amount_invalid"},
		{"comma_not_grouping", `"25.107"`, `"25,107"`, "amount_invalid"},
		{"number_not_string", `"25.107"`, `25107`, "amount_invalid"},
		{"fraction", `"25.107"`, `"25.107,50"`, "amount_invalid"},
		{"unknown_status", `"status":3`, `"status":4`, "status_unknown"},
		{"string_status", `"status":3`, `"status":"3"`, "status_unknown"},
		{"outgoing", `"transactionType":1`, `"transactionType":2`, "channel_invalid"},
		{"wrong_channel", `"paymentMethod":80058001`, `"paymentMethod":1`, "channel_invalid"},
		{"missing_channel", `"paymentMethod":80058001,`, ``, "channel_invalid"},
		{"service_unknown", `"service":1`, `"service":2`, "channel_invalid"},
		{"millisecond_time", `1794544300`, `1794544300000`, "time_invalid"},
		{"string_time", `1794544300`, `"1794544300"`, "time_invalid"},
		{"number_id", `"000900719925474099312345"`, `9007199254740993`, "id_invalid"},
		{"nul_id", `"000900719925474099312345"`, `"id\u0000"`, "id_invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, strings.Replace(list, tc.old, tc.value, 1))
			}))
			defer server.Close()
			page, failure := (shopeepay.HTTP{Endpoint: server.URL}).Fetch(context.Background(), searchRequest())
			if failure != "" || len(page.Records) != 1 {
				t.Fatalf("must retain observation for paging without accepting evidence: %+v %s", page, failure)
			}
			r := page.Records[0]
			if r.Status == "success" && r.Amount > 0 && provider.ValidID(r.ID) && !r.ReceivedAt.IsZero() {
				t.Fatalf("invalid record still eligible for settlement: %+v", r)
			}
			encoded, _ := json.Marshal(page.Diagnostic)
			if !strings.Contains(string(encoded), tc.code) {
				t.Fatalf("missing diagnostic %s: %s", tc.code, encoded)
			}
		})
	}
}

func TestHTTPNeverFollowsCredentialBearingRedirectsAndHonorsTimeout(t *testing.T) {
	var leaked atomic.Bool
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked.Store(true) }))
	defer destination.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, destination.URL, 307) }))
	defer redirect.Close()
	_, failure := (shopeepay.HTTP{Endpoint: redirect.URL, Client: &http.Client{}}).Fetch(context.Background(), searchRequest())
	if failure != provider.Unclassified || leaked.Load() {
		t.Fatal("redirect replayed credentials or was misclassified")
	}
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer slow.Close()
	defer close(release)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, failure = (shopeepay.HTTP{Endpoint: slow.URL}).Fetch(ctx, searchRequest())
	if failure != provider.Temporary {
		t.Fatalf("timeout must back off, not reject credentials: %s", failure)
	}
}

func TestHTTPReplaysAuthorizedPaginationCaptureWithoutChangingItsCursor(t *testing.T) {
	document, err := os.ReadFile("../../../research-docs/uji-manual-api-shopeepay-pagination.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)```json\n(.*?)\n```").FindAllSubmatch(document, -1)
	hashes := []string{"9a5a4cf0124a87e37f66a329dac8c461631d3c37a821066f68c1fc4233dd6f36", "ad9baa94c977a5dd8860674138060487d7127537f64ed87f86da54d8fcce7e54", "116e656c7097011219ea6ad180f6bf85f7e47b32fdf746c8830f9b08a59b35fd", "6dc37b98904b5369bf7310a3abe2286a7d7b6e4649dab656093dbbdedce5d70c"}
	if len(blocks) != 8 {
		t.Fatal("capture must contain four request/response pairs")
	}
	for i, hash := range hashes {
		got := sha256.Sum256(blocks[i*2+1][1])
		if hex.EncodeToString(got[:]) != hash {
			t.Fatal("capture changed; recheck provenance before updating expected observations")
		}
	}
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(calls.Add(1) - 1)
		if i >= 4 {
			t.Error("continued after proven terminal")
			w.WriteHeader(500)
			return
		}
		var got, captured struct {
			Data struct {
				Cursor string `json:"next_position"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		_ = json.Unmarshal(blocks[i*2][1], &captured)
		if got.Data.Cursor != captured.Data.Cursor {
			t.Error("cursor differs from original capture")
		}
		_, _ = w.Write(blocks[i*2+1][1])
	}))
	defer server.Close()
	result := provider.Search(context.Background(), shopeepay.HTTP{Endpoint: server.URL}, searchRequest())
	if !result.Complete || len(result.Records) != 24 || calls.Load() != 4 {
		t.Fatalf("10+10+4+terminal capture failed: complete=%v failure=%s records=%d", result.Complete, result.Failure, len(result.Records))
	}
	if result.Records[0].ID != "159227271809973273" || result.Records[0].Amount != 6000 {
		t.Fatal("capture values changed in HTTP normalization")
	}
}

func TestHTTPNeverExposesPartialSearchOrExceedsWorkBudget(t *testing.T) {
	for _, mode := range []string{"stuck", "endless_new_ids", "final_error"} {
		t.Run(mode, func(t *testing.T) {
			var calls atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				i := calls.Add(1)
				body := list
				if mode == "endless_new_ids" {
					body = strings.Replace(body, "000900719925474099312345", strconv.FormatInt(i, 10), 1)
				}
				if mode == "final_error" && i > 1 {
					w.WriteHeader(503)
					return
				}
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()
			result := provider.Search(context.Background(), shopeepay.HTTP{Endpoint: server.URL}, searchRequest())
			if result.Complete || result.Failure == "" || len(result.Records) != 0 || calls.Load() > 100 {
				t.Fatal("partial/unbounded search accepted")
			}
		})
	}
}

func TestHTTPFailureDiagnosticsRedactCredentialsEvenInAllowlistedScalars(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"code":200020,"msg":"secret"}`)
	}))
	defer server.Close()
	request := searchRequest()
	request.Credential = "200020"
	page, failure := (shopeepay.HTTP{Endpoint: server.URL}).Fetch(context.Background(), request)
	if failure != provider.CredentialRejected || page.Diagnostic == nil || strings.Contains(string(page.Diagnostic.Body), "200020") {
		t.Fatal("failed response diagnostic echoed the credential")
	}
}

func TestHTTPCaseVariantsCannotReplaceExactListOrData(t *testing.T) {
	for _, body := range []string{
		strings.TrimSuffix(list, "}") + `,"Data":{"list":[]}}`,
		strings.Replace(list, `"next_position":"same"`, `"List":[],"next_position":"same"`, 1),
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, body) }))
		page, failure := (shopeepay.HTTP{Endpoint: server.URL}).Fetch(context.Background(), searchRequest())
		server.Close()
		if failure != "" || len(page.Records) != 1 || page.Records[0].Amount != 25107 || page.Records[0].Status != "success" {
			t.Fatalf("case-variant field replaced exact-key evidence: %+v %s", page, failure)
		}
	}
}
