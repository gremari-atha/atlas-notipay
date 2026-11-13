package shopeepaycontract_test

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"atlas-notipay/internal/shopeepaycontract"
)

func inspectRecord(t *testing.T, fields map[string]json.RawMessage, rules shopeepaycontract.Rules) shopeepaycontract.Transaction {
	t.Helper()
	record := map[string]json.RawMessage{
		"transactionId": json.RawMessage(`"000900719925474099312345"`),
		"amount":        json.RawMessage(`"15000"`),
		"status":        json.RawMessage(`3`),
		"createTime":    json.RawMessage(`1794400000`),
	}
	for key, value := range fields {
		record[key] = value
	}
	body, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"list": []any{record}, "next_position": ""}})
	if err != nil {
		t.Fatal(err)
	}
	report := shopeepaycontract.Replay([]shopeepaycontract.Page{{
		HTTPStatus: 200, Body: body,
		Evidence: shopeepaycontract.Evidence{Kind: "synthetic", Reference: t.Name()},
	}}, rules, "connection-synthetic-a")
	if !report.Complete || len(report.Transactions) != 1 {
		t.Fatalf("expected one inspected record, got complete=%v count=%d failure=%s", report.Complete, len(report.Transactions), report.Failure)
	}
	return report.Transactions[0]
}

func TestReplayRequiresAllPagesAndDoesNotGuessCredentialRejection(t *testing.T) {
	body, err := os.ReadFile("testdata/replay-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Evidence shopeepaycontract.Evidence `json:"evidence"`
		Cases    []struct {
			Name     string                   `json:"name"`
			Pages    []shopeepaycontract.Page `json:"pages"`
			Complete bool                     `json:"complete"`
			Failure  string                   `json:"failure"`
			Count    int                      `json:"count"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Evidence.Kind != "synthetic" || fixture.Evidence.Reference == "" || len(fixture.Cases) == 0 {
		t.Fatal("missing fixture provenance/cases")
	}
	for _, test := range fixture.Cases {
		t.Run(test.Name, func(t *testing.T) {
			for index := range test.Pages {
				test.Pages[index].Evidence = fixture.Evidence
			}
			report := shopeepaycontract.Replay(test.Pages, shopeepaycontract.Rules{AmountType: "string", AmountFormat: "integer", TimeUnit: "seconds"}, "connection-synthetic-a")
			if report.Complete != test.Complete || report.Failure != test.Failure || len(report.Transactions) != test.Count {
				t.Fatalf("complete=%v failure=%s count=%d; want complete=%v failure=%s count=%d", report.Complete, report.Failure, len(report.Transactions), test.Complete, test.Failure, test.Count)
			}
			encoded, err := json.Marshal(report)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(encoded), "SENSITIVE-EXAMPLE") {
				t.Fatal("error diagnostic echoed provider message")
			}
		})
	}
}

func TestTimestampUnitPrecisionAndMeaningRemainSeparate(t *testing.T) {
	body, err := os.ReadFile("testdata/time-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Evidence shopeepaycontract.Evidence `json:"evidence"`
		Cases    []struct {
			Name      string          `json:"name"`
			Raw       json.RawMessage `json:"raw"`
			Unit      string          `json:"unit"`
			Precision string          `json:"precision"`
			Want      string          `json:"want"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Evidence.Kind != "synthetic" || fixture.Evidence.Reference == "" || len(fixture.Cases) == 0 {
		t.Fatal("missing fixture provenance/cases")
	}
	for _, test := range fixture.Cases {
		t.Run(test.Name, func(t *testing.T) {
			tx := inspectRecord(t, map[string]json.RawMessage{"createTime": test.Raw}, shopeepaycontract.Rules{AmountType: "string", AmountFormat: "integer", TimeUnit: test.Unit})
			if test.Want == "" {
				if tx.Time.Instant != nil || !slices.Contains(tx.Blockers, "time_invalid") {
					t.Fatal("invalid timestamp was accepted")
				}
			} else if tx.Time.Instant == nil || tx.Time.Instant.Format(time.RFC3339Nano) != test.Want {
				t.Fatal("timestamp did not follow explicit unit")
			}
			if tx.Time.Precision != test.Precision || tx.Time.Meaning != "unknown" || string(tx.Time.Raw) != string(test.Raw) {
				t.Fatal("timestamp lost precision/raw data or invented payment semantics")
			}
		})
	}
}

func TestStatusMappingIsProvisionalAndUnknownDoesNotBecomeSuccess(t *testing.T) {
	body, err := os.ReadFile("testdata/status-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Evidence shopeepaycontract.Evidence `json:"evidence"`
		Cases    []struct {
			Raw  json.RawMessage `json:"raw"`
			Want string          `json:"want"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Evidence.Kind != "synthetic" || fixture.Evidence.Reference == "" || len(fixture.Cases) == 0 {
		t.Fatal("missing fixture provenance/cases")
	}
	for index, test := range fixture.Cases {
		t.Run(strconv.Itoa(index), func(t *testing.T) {
			tx := inspectRecord(t, map[string]json.RawMessage{"status": test.Raw}, shopeepaycontract.Rules{AmountType: "string", AmountFormat: "integer", TimeUnit: "seconds"})
			if tx.Status.Value != test.Want || string(tx.Status.Raw) != string(test.Raw) {
				t.Fatal("unexpected provisional status mapping")
			}
			if test.Want != "success" && !slices.Contains(tx.Blockers, "status_not_success") {
				t.Fatal("non-success status must block matching")
			}
			if !slices.Contains(tx.Blockers, "contract_unverified") {
				t.Fatal("even a known example status does not prove the contract")
			}
		})
	}
}

func TestAmountRulesNeverGuessSeparatorsOrJSONTypes(t *testing.T) {
	body, err := os.ReadFile("testdata/amount-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Evidence shopeepaycontract.Evidence `json:"evidence"`
		Cases    []struct {
			Name   string          `json:"name"`
			Raw    json.RawMessage `json:"raw"`
			Type   string          `json:"type"`
			Format string          `json:"format"`
			Want   *int64          `json:"want"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Evidence.Kind != "synthetic" || fixture.Evidence.Reference == "" || len(fixture.Cases) == 0 {
		t.Fatal("missing fixture provenance/cases")
	}
	for _, test := range fixture.Cases {
		t.Run(test.Name, func(t *testing.T) {
			tx := inspectRecord(t, map[string]json.RawMessage{"amount": test.Raw}, shopeepaycontract.Rules{AmountType: test.Type, AmountFormat: test.Format, TimeUnit: "seconds"})
			if test.Want == nil {
				if tx.Amount.Rupiah != nil || !slices.Contains(tx.Blockers, "amount_invalid") {
					t.Fatal("ambiguous/invalid amount was accepted")
				}
			} else if tx.Amount.Rupiah == nil || *tx.Amount.Rupiah != *test.Want {
				t.Fatal("amount did not follow explicit format rule")
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, test.Raw); err != nil {
				t.Fatal(err)
			}
			if string(tx.Amount.Raw) != compact.String() {
				t.Fatal("raw amount was changed")
			}
		})
	}
}

func TestDocumentationExampleDoesNotProvePayment(t *testing.T) {
	body, err := os.ReadFile("testdata/documentation-list.json")
	if err != nil {
		t.Fatal(err)
	}
	report := shopeepaycontract.Replay([]shopeepaycontract.Page{{
		HTTPStatus: 200, Body: body,
		Evidence: shopeepaycontract.Evidence{Kind: "documentation", Reference: "research-docs/shopeepay-merchant-transaction.md#struktur-respons-yang-digunakan-repository"},
	}}, shopeepaycontract.Rules{AmountType: "string", AmountFormat: "integer", TimeUnit: "seconds"}, "connection-example")
	if report.Complete || report.Failure != "incomplete" {
		t.Fatalf("cursor still present: complete=%v failure=%s", report.Complete, report.Failure)
	}
	if len(report.Transactions) != 0 {
		t.Fatal("incomplete search exposed partial candidates")
	}
}

func TestProviderIDIsNeverCoercedOrReplacedByDisplayID(t *testing.T) {
	for _, raw := range []string{`900719925474099312345`, `null`, `""`, `true`, `{}`, `[]`} {
		t.Run(raw, func(t *testing.T) {
			tx := inspectRecord(t, map[string]json.RawMessage{
				"transactionId":        json.RawMessage(raw),
				"displayTransactionId": json.RawMessage(`"DISPLAY-ONLY"`),
			}, shopeepaycontract.Rules{AmountType: "string", AmountFormat: "integer", TimeUnit: "seconds"})
			if tx.ID != "" || string(tx.RawID) != raw || tx.DisplayID != "DISPLAY-ONLY" || !slices.Contains(tx.Blockers, "id_invalid") {
				t.Fatal("invalid provider ID became usable or lost its original representation")
			}
		})
	}
}

func TestProvenanceDoesNotVerifySourceOrResetNamespace(t *testing.T) {
	body, err := os.ReadFile("testdata/synthetic-list.json")
	if err != nil {
		t.Fatal(err)
	}
	rules := shopeepaycontract.Rules{AmountType: "string", AmountFormat: "integer", TimeUnit: "seconds"}
	for _, kind := range []string{"synthetic", "documentation", "authorized_capture"} {
		t.Run(kind, func(t *testing.T) {
			page := shopeepaycontract.Page{HTTPStatus: 200, Body: body, Evidence: shopeepaycontract.Evidence{Kind: kind, Reference: "sanitized-evidence-example", BodySHA256: "untrusted-input-hash"}}
			first := shopeepaycontract.Replay([]shopeepaycontract.Page{page}, rules, "persistent-connection-a")
			if first.Hypotheses != rules {
				t.Fatal("inspection report lost the rules used to interpret raw fields")
			}
			page.Evidence.Reference = "after-credential-rotation"
			rotated := shopeepaycontract.Replay([]shopeepaycontract.Page{page}, rules, "persistent-connection-a")
			other := shopeepaycontract.Replay([]shopeepaycontract.Page{page}, rules, "persistent-connection-b")
			if len(first.Transactions) != 1 || len(rotated.Transactions) != 1 || len(other.Transactions) != 1 {
				t.Fatal("valid provenance was not inspectable")
			}
			a, b, c := first.Transactions[0], rotated.Transactions[0], other.Transactions[0]
			if a.Source != b.Source || a.ID != b.ID || a.Source == c.Source || a.Source.IdentityVerified || b.Source.IdentityVerified || c.Source.IdentityVerified {
				t.Fatal("logical identity changed on rotation or was assumed globally unique/verified")
			}
			if a.Evidence.Kind != kind || a.Evidence.BodySHA256 == "untrusted-input-hash" || a.Evidence.BodySHA256 != b.Evidence.BodySHA256 {
				t.Fatal("provenance was dropped or supplied hash trusted")
			}
			if !slices.Contains(b.Blockers, "contract_unverified") {
				t.Fatal("a capture label alone is not proof of field semantics")
			}
		})
	}
	for _, test := range []struct{ kind, reference, namespace, failure string }{
		{"", "ref", "connection", "invalid_evidence"},
		{"verified", "ref", "connection", "invalid_evidence"},
		{"synthetic", "", "connection", "invalid_evidence"},
		{"synthetic", "ref", "", "invalid_source"},
	} {
		report := shopeepaycontract.Replay([]shopeepaycontract.Page{{HTTPStatus: 200, Body: body, Evidence: shopeepaycontract.Evidence{Kind: test.kind, Reference: test.reference}}}, rules, test.namespace)
		if report.Complete || report.Failure != test.failure || len(report.Transactions) != 0 {
			t.Fatal("unattributed evidence/source was accepted")
		}
	}
}

func TestReplayRejectsMalformedOrUnboundedInput(t *testing.T) {
	rules := shopeepaycontract.Rules{AmountType: "string", AmountFormat: "integer", TimeUnit: "seconds"}
	terminal := `{"code":0,"data":{"list":[],"next_position":""}}`
	for _, test := range []struct{ name, body string }{
		{"truncated", `{"code":0,"data":`},
		{"trailing document", terminal + `{}`},
		{"invalid UTF-8", `{"code":0,"data":{"list":[],"next_position":"","ignored":"` + string([]byte{0xff}) + `"}}`},
		{"escaped duplicate key", `{"code":0,"data":{"list":[],"next_position":"more","next_\u0070osition":""}}`},
		{"oversized", terminal + strings.Repeat(" ", 1<<20)},
		{"deeply nested", `{"code":0,"data":{"list":[],"next_position":"","extra":` + strings.Repeat("[", 70) + "0" + strings.Repeat("]", 70) + `}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			report := shopeepaycontract.Replay([]shopeepaycontract.Page{{HTTPStatus: 200, Body: json.RawMessage(test.body), Evidence: shopeepaycontract.Evidence{Kind: "synthetic", Reference: t.Name()}}}, rules, "connection-synthetic")
			if report.Complete || report.Failure != "incomplete" || len(report.Transactions) != 0 {
				t.Fatal("malformed or unbounded response was accepted")
			}
		})
	}
	pages := make([]shopeepaycontract.Page, 101)
	for index := range pages {
		request, next := "", "cursor-1"
		if index > 0 {
			request = "cursor-" + strconv.Itoa(index)
		}
		next = "cursor-" + strconv.Itoa(index+1)
		if index == len(pages)-1 {
			next = ""
		}
		pages[index] = shopeepaycontract.Page{
			RequestCursor: request, HTTPStatus: 200,
			Body:     json.RawMessage(`{"code":0,"data":{"list":[],"next_position":"` + next + `"}}`),
			Evidence: shopeepaycontract.Evidence{Kind: "synthetic", Reference: t.Name()},
		}
	}
	report := shopeepaycontract.Replay(pages, rules, "connection-synthetic")
	if report.Complete || report.Failure != "incomplete" {
		t.Fatal("page budget exhaustion was treated as a completed search")
	}
}

func TestSyntheticRecordPreservesIdentityAndUnprovedSemantics(t *testing.T) {
	body, err := os.ReadFile("testdata/synthetic-list.json")
	if err != nil {
		t.Fatal(err)
	}
	report := shopeepaycontract.Replay([]shopeepaycontract.Page{{
		HTTPStatus: 200, Body: body,
		Evidence: shopeepaycontract.Evidence{Kind: "synthetic", Reference: "testdata/synthetic-list.json"},
	}}, shopeepaycontract.Rules{AmountType: "string", AmountFormat: "integer", TimeUnit: "seconds"}, "connection-synthetic-a")
	if !report.Complete || len(report.Transactions) != 1 {
		t.Fatalf("expected one inspected record, got complete=%v count=%d failure=%s", report.Complete, len(report.Transactions), report.Failure)
	}
	tx := report.Transactions[0]
	if tx.ID != "000900719925474099312345" || tx.DisplayID != "DISPLAY-SYNTHETIC-1" {
		t.Fatal("provider identifiers were not preserved as distinct strings")
	}
	if tx.Amount.Rupiah == nil || *tx.Amount.Rupiah != 15000 || string(tx.Amount.Raw) != `"15000"` || tx.Amount.Currency != "IDR" {
		t.Fatal("individual amount must not use totalNetSales or floating point")
	}
	if tx.Status.Value != "success" || tx.Time.Instant == nil || tx.Time.Instant.Format("2006-01-02T15:04:05Z07:00") != "2026-11-11T12:26:40Z" {
		t.Fatal("explicit provisional status/time rules were not applied")
	}
	if tx.Time.Field != "createTime" || tx.Time.Meaning != "unknown" || tx.Time.Precision != "1s" || tx.Amount.Basis != "unknown" {
		t.Fatal("decoding must not infer gross amount or successful-payment time")
	}
	if tx.Source.Provider != "shopeepay" || tx.Source.Namespace != "connection-synthetic-a" || tx.Source.IdentityVerified || tx.Outlet.Name != "OUTLET-SYNTHETIC" || tx.Outlet.ID != "" {
		t.Fatal("logical source/outlet must not become a verified provider identity")
	}
	if tx.Evidence.Kind != "synthetic" || tx.Evidence.Reference != "testdata/synthetic-list.json" || len(tx.Evidence.BodySHA256) != 64 {
		t.Fatal("record lost fixture provenance")
	}
	for _, blocker := range []string{"contract_unverified", "source_identity_unverified", "amount_basis_unknown", "time_meaning_unknown"} {
		if !slices.Contains(tx.Blockers, blocker) {
			t.Fatalf("missing matching blocker %s", blocker)
		}
	}
}
