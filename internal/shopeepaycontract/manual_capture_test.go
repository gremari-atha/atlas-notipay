package shopeepaycontract_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strconv"
	"testing"

	"atlas-notipay/internal/shopeepaycontract"
)

// Read the owner's sanitized report as the fixture, without executing its shell
// example or manufacturing a terminal response that was never observed.
func manualJSON(t *testing.T, block int, wantHash string) shopeepaycontract.Page {
	t.Helper()
	document, err := os.ReadFile("../../research-docs/uji-manual-api-shopeepay.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)```json\n(.*?)\n```").FindAllSubmatch(document, -1)
	if block >= len(blocks) {
		t.Fatal("manual evidence JSON block missing")
	}
	body := json.RawMessage(blocks[block][1])
	hash := sha256.Sum256(body)
	if hex.EncodeToString(hash[:]) != wantHash {
		t.Fatal("manual evidence changed: review provenance and expected observations before updating hash")
	}
	return shopeepaycontract.Page{
		HTTPStatus: 200, Body: body,
		Evidence: shopeepaycontract.Evidence{
			Kind:      "authorized_capture",
			Reference: "research-docs/uji-manual-api-shopeepay.md#json-block-" + strconv.Itoa(block+1),
		},
	}
}

func TestManualInvalidTokenIsRejectedDespiteHTTP200(t *testing.T) {
	page := manualJSON(t, 3, "f4af23cae8f2fd6fb93c06c3eb25f96ae9af37ea615b49b0168925e167fb0b72")
	report := shopeepaycontract.Replay([]shopeepaycontract.Page{page}, shopeepaycontract.Rules{AmountType: "string", AmountFormat: "grouped-dot", TimeUnit: "seconds"}, "owner-connection")
	if report.Complete || report.Failure != "credential_rejected" || len(report.Transactions) != 0 {
		t.Fatalf("HTTP 200 with observed code 200020 must reject credentials: complete=%v failure=%s", report.Complete, report.Failure)
	}
}

func TestManualPageCanBeInspectedWithoutClaimingCompleteSearch(t *testing.T) {
	const bodyHash = "db97994e7f0710353063abab5e0700064de32029eba96ff604117517cba80cfa"
	page := manualJSON(t, 1, bodyHash)
	rules := shopeepaycontract.Rules{AmountType: "string", AmountFormat: "grouped-dot", TimeUnit: "seconds"}
	observation := shopeepaycontract.InspectPage(page, rules, "owner-connection")
	if observation.Failure != "" || len(observation.Transactions) != 30 || observation.NextCursor == "" || observation.Hypotheses != rules {
		t.Fatalf("expected an inspectable, nonterminal 30-record page: failure=%s count=%d", observation.Failure, len(observation.Transactions))
	}
	first := observation.Transactions[0]
	if first.ID != "164470797352615547" || first.DisplayID != first.ID || first.Amount.Rupiah == nil || *first.Amount.Rupiah != 5000 || string(first.Amount.Raw) != `"5.000"` {
		t.Fatal("observed string ID and grouped-dot amount were not preserved/decoded")
	}
	if first.Time.Instant == nil || first.Time.Instant.Format("2006-01-02T15:04:05Z07:00") != "2026-11-13T04:31:40Z" || first.Time.Meaning != "unknown" || first.Amount.Basis != "unknown" || first.Source.IdentityVerified {
		t.Fatal("manual list alone must not prove gross amount, success time, or permanent account identity")
	}
	if first.Evidence.Kind != "authorized_capture" || first.Evidence.BodySHA256 != bodyHash || !slices.Contains(first.Blockers, "contract_unverified") {
		t.Fatal("manual observations lost provenance or were promoted to settlement candidates")
	}
	report := shopeepaycontract.Replay([]shopeepaycontract.Page{page}, rules, "owner-connection")
	if report.Complete || report.Failure != "incomplete" || len(report.Transactions) != 0 {
		t.Fatal("a real first page with a cursor is not a complete search")
	}
}

func TestManualMerchantAndOutletIDsDoNotBecomeVerifiedNamespace(t *testing.T) {
	page := manualJSON(t, 1, "db97994e7f0710353063abab5e0700064de32029eba96ff604117517cba80cfa")
	observation := shopeepaycontract.InspectPage(page, shopeepaycontract.Rules{AmountType: "string", AmountFormat: "grouped-dot", TimeUnit: "seconds"}, "owner-connection")
	if observation.Failure != "" || len(observation.Transactions) != 30 {
		t.Fatal("manual page could not be inspected")
	}
	tx := observation.Transactions[0]
	if tx.Source.MerchantID != "19749191" || tx.Outlet.ID != "22926336" || tx.Outlet.Name != "Houlive" {
		t.Fatal("observed merchantId/storeId/storeName were not retained")
	}
	if tx.Source.Namespace != "owner-connection" || tx.Source.IdentityVerified || !slices.Contains(tx.Blockers, "source_identity_unverified") {
		t.Fatal("one observed merchant/store ID must not prove stable source identity across tokens")
	}
}
