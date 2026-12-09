package gopay_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"atlas-notipay/internal/provider"
	"atlas-notipay/internal/provider/gopay"
)

func TestSearchUsesEmptyTerminalMinorUnitsAndRejectsPartial(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Authorization") != "Bearer fixture" || r.URL.Query().Get("merchant_ids") != "outlet-1" || r.URL.Query().Get("size") != "100" {
			t.Error("missing scope/auth/page parameters")
		}
		if r.Header.Get("X-Uniqueid") != "fixture-device" || r.Header.Get("X-AppVersion") == "" {
			t.Error("missing stable device/source headers")
		}
		if r.URL.Query().Get("from") == "0" {
			fmt.Fprint(w, `{"from":0,"size":100,"total":2,"transactions":[{"id":"00012345678901234567890","merchant_id":"outlet-1","gross_amount":2512300,"currency":"IDR","transaction_status":"SETTLEMENT","payment_type":"qris","transaction_time":"2026-12-05T10:01:00Z"}]}`)
		} else if r.URL.Query().Get("from") == "1" {
			fmt.Fprint(w, `{"from":1,"size":100,"total":2,"transactions":[{"id":"other","merchant_id":"outlet-1","gross_amount":2512301,"currency":"IDR","transaction_status":"CAPTURE","payment_type":"card","transaction_time":"bad"}]}`)
		} else {
			fmt.Fprint(w, `{"from":2,"size":100,"transactions":[]}`)
		}
	}))
	defer server.Close()
	request := provider.Request{Provider: "gopay", ConnectionID: "connection", Credential: "fixture", DeviceID: "fixture-device", SourceMerchantID: "outlet-1", From: time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC), Until: time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC)}
	r := provider.Search(context.Background(), gopay.HTTP{Endpoint: server.URL}, request)
	if !r.Complete || calls != 3 || len(r.Records) != 2 {
		t.Fatalf("incomplete search: %+v calls=%d", r, calls)
	}
	if r.Records[0].Amount != 25123 || r.Records[0].ID != "00012345678901234567890" || r.Records[0].Status != "success" || r.Records[1].Status == "success" {
		t.Fatalf("unsafe normalization: %+v", r.Records)
	}
}

func TestGoPayNormalizationFailsClosedForUnknownMoneyTimeFinalityAndScope(t *testing.T) {
	base := `{"id":"id","merchant_id":"m","store_id":"s","gross_amount":10000,"currency":"IDR","transaction_status":"settlement","payment_type":"qris","transaction_time":"2026-12-05T10:01:00Z"}`
	for _, tc := range []struct{ name, from, to string }{
		{"string-money", `10000`, `"10000"`}, {"decimal-money", `10000`, `10000.0`}, {"exponent-money", `10000`, `1e4`}, {"fractional-rupiah", `10000`, `10001`}, {"overflow", `10000`, `9223372036854775808`},
		{"net-only", `"gross_amount"`, `"net_amount"`}, {"currency", `"IDR"`, `"USD"`}, {"capture", `"settlement"`, `"capture"`}, {"non-qris", `"qris"`, `"gopay"`}, {"wrong-merchant", `"merchant_id":"m"`, `"merchant_id":"other"`}, {"wrong-store", `"store_id":"s"`, `"store_id":"other"`}, {"no-zone", `2026-12-05T10:01:00Z`, `2026-12-05T10:01:00`}, {"numeric-id", `"id":"id"`, `"id":9007199254740993`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(base, tc.from, tc.to, 1)
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("from") != "0" {
					fmt.Fprint(w, `{"from":1,"size":100,"transactions":null}`)
					return
				}
				fmt.Fprintf(w, `{"from":0,"size":100,"total":1,"transactions":[%s]}`, body)
			}))
			defer s.Close()
			result := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, provider.Request{Provider: "gopay", ConnectionID: "c", Credential: "t", SourceMerchantID: "m", OutletID: "s"})
			if !result.Complete || len(result.Records) != 1 || result.Records[0].Status == "success" {
				t.Fatalf("unsafe record accepted: %v", result)
			}
		})
	}
}

func TestGoPayChangingTotalDoesNotRejectExplicitEmptyTerminal(t *testing.T) {
	for _, changed := range []bool{false, true} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("from") == "0" {
				fmt.Fprint(w, `{"from":0,"size":100,"total":2,"transactions":[{"id":"one"}]}`)
				return
			}
			total := 2
			if changed {
				total = 1
			}
			fmt.Fprintf(w, `{"from":1,"size":100,"total":%d,"transactions":[]}`, total)
		}))
		result := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, provider.Request{Provider: "gopay", ConnectionID: "c", Credential: "t", SourceMerchantID: "m"})
		s.Close()
		if !result.Complete || result.Failure != "" || len(result.Records) != 1 {
			t.Fatal("total must not override explicit terminal")
		}
	}
}

func TestSearchNeverReturnsCandidatesAfterLaterPageFailure(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("from") != "0" {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, `{"from":0,"size":100,"total":2,"transactions":[{"id":"one","merchant_id":"m","gross_amount":100,"currency":"IDR","transaction_status":"settlement","payment_type":"qris","transaction_time":"2026-12-05T10:01:00Z"}]}`)
	}))
	defer s.Close()
	r := provider.Search(context.Background(), gopay.HTTP{Endpoint: s.URL}, provider.Request{Provider: "gopay", ConnectionID: "c", Credential: "t", SourceMerchantID: "m"})
	if r.Complete || r.Failure != provider.Temporary || len(r.Records) != 0 {
		t.Fatalf("partial evidence escaped: %+v", r)
	}
}
