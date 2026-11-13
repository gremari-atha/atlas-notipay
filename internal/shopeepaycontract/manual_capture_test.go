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

const manualListHash = "db97994e7f0710353063abab5e0700064de32029eba96ff604117517cba80cfa"

func manualRules() shopeepaycontract.Rules {
	return shopeepaycontract.Rules{AmountType: "string", AmountFormat: "grouped-dot", TimeUnit: "seconds"}
}

// Read the owner's sanitized report as the fixture, without executing its shell
// example or manufacturing a terminal response that was never observed.
func manualJSON(t *testing.T, block int, wantHash string) shopeepaycontract.Page {
	t.Helper()
	return reportJSON(t, "research-docs/uji-manual-api-shopeepay.md", block, wantHash)
}

func reportJSON(t *testing.T, source string, block int, wantHash string) shopeepaycontract.Page {
	t.Helper()
	document, err := os.ReadFile("../../" + source)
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
			Reference: source + "#json-block-" + strconv.Itoa(block+1),
		},
	}
}

func TestOwnerAfterLastPageShapeIsTerminal(t *testing.T) {
	page := reportJSON(t, "research-docs/uji-manual-api-shopeepay-lanjutan.md", 0, "c3e78ef32bb10b62b5cb45711ad3fec7a76c13eb4d87bd0a35b8d37988f8b000")
	observation := shopeepaycontract.InspectPage(page, manualRules(), "owner-connection")
	if observation.Failure != "" || observation.NextCursor != "" || len(observation.Transactions) != 0 {
		t.Fatalf("reported after-last page must terminate with no records: failure=%s count=%d", observation.Failure, len(observation.Transactions))
	}
}

func TestOwnersAbridgedContinuationIsNotACompleteTransactionFixture(t *testing.T) {
	page := reportJSON(t, "research-docs/uji-manual-api-shopeepay-lanjutan.md", 1, "f296b6763cf7f0860f9fb07ab86a3aa08436598b344601dde3ffa7315f3de7b8")
	page.Evidence.Kind = "documentation"
	observation := shopeepaycontract.InspectPage(page, manualRules(), "owner-connection")
	if observation.Failure != "incomplete" || len(observation.Transactions) != 0 {
		t.Fatal("a list replaced by explanatory text is not a parsable payment page")
	}
}

func TestEmptyForwardCursorIsNotAnObservedTerminal(t *testing.T) {
	page := shopeepaycontract.Page{
		HTTPStatus: 200,
		Body:       json.RawMessage(`{"code":0,"data":{"list":[],"next_position":""}}`),
		Evidence:   shopeepaycontract.Evidence{Kind: "synthetic", Reference: t.Name()},
	}
	report := shopeepaycontract.Replay([]shopeepaycontract.Page{page}, manualRules(), "owner-connection")
	if report.Complete || report.Failure != "incomplete" {
		t.Fatal("the retired empty-cursor hypothesis must not complete a search")
	}
}

func TestManualInvalidTokenIsRejectedDespiteHTTP200(t *testing.T) {
	page := manualJSON(t, 3, "f4af23cae8f2fd6fb93c06c3eb25f96ae9af37ea615b49b0168925e167fb0b72")
	report := shopeepaycontract.Replay([]shopeepaycontract.Page{page}, manualRules(), "owner-connection")
	if report.Complete || report.Failure != "credential_rejected" || len(report.Transactions) != 0 {
		t.Fatalf("HTTP 200 with observed code 200020 must reject credentials: complete=%v failure=%s", report.Complete, report.Failure)
	}
}

func manualObservation(t *testing.T) shopeepaycontract.PageObservation {
	t.Helper()
	observation := shopeepaycontract.InspectPage(manualJSON(t, 1, manualListHash), manualRules(), "owner-connection")
	if observation.Failure != "" {
		t.Fatalf("manual page could not be inspected: %s", observation.Failure)
	}
	return observation
}

func manualFirstRecord(t *testing.T) shopeepaycontract.Transaction {
	t.Helper()
	observation := manualObservation(t)
	if len(observation.Transactions) == 0 {
		t.Fatal("manual page lost all records")
	}
	return observation.Transactions[0]
}

func TestManualPageContainsThirtyRecords(t *testing.T) {
	if len(manualObservation(t).Transactions) != 30 {
		t.Fatal("manual page did not retain all 30 records")
	}
}

func TestManualPagePreservesNextCursor(t *testing.T) {
	if manualObservation(t).NextCursor != "AXntAfmx+ZaFU5Ur8VfNFcxnBHc71Z7inQ8uHu1puUPXhIOg//OXN0DeaxdplMsHzowuwxnxpWyj3LHRer8lMw==--f" {
		t.Fatal("observed next cursor was changed or lost")
	}
}

func TestManualRecordPreservesTransactionIdentity(t *testing.T) {
	first := manualFirstRecord(t)
	if first.ID != "164470797352615547" || first.DisplayID != "164470797352615547" || string(first.RawID) != `"164470797352615547"` {
		t.Fatal("observed string transaction identity was changed")
	}
}

func TestManualRecordDecodesGroupedAmount(t *testing.T) {
	amount := manualFirstRecord(t).Amount
	if amount.Rupiah == nil || *amount.Rupiah != 5000 || string(amount.Raw) != `"5.000"` {
		t.Fatal("grouped-dot observation did not decode exactly to 5000")
	}
}

func TestManualAmountFollowsOwnersGrossPaymentConfirmation(t *testing.T) {
	first := manualFirstRecord(t)
	if first.Amount.Basis != "gross" || slices.Contains(first.Blockers, "amount_basis_unknown") || first.SemanticsReference != "research-docs/uji-manual-api-shopeepay-lanjutan.md#konfirmasi-pemilik" {
		t.Fatal("gross amount semantics must follow the separately recorded owner confirmation")
	}
}

func TestManualTimestampSecondsDecodeToUTC(t *testing.T) {
	instant := manualFirstRecord(t).Time.Instant
	if instant == nil || instant.Format("2006-01-02T15:04:05Z07:00") != "2026-11-13T04:31:40Z" {
		t.Fatal("explicit seconds hypothesis did not produce the expected UTC instant")
	}
}

func TestManualTimestampMeansProviderReceiptNotCreation(t *testing.T) {
	first := manualFirstRecord(t)
	if first.Time.Meaning != "provider_received" || slices.Contains(first.Blockers, "time_meaning_unknown") {
		t.Fatal("createTime must follow the owner's receipt-time clarification, not be named creation time")
	}
}

func TestManualRecordPreservesCaptureProvenance(t *testing.T) {
	evidence := manualFirstRecord(t).Evidence
	if evidence.Kind != "authorized_capture" || evidence.BodySHA256 != manualListHash || evidence.Reference != "research-docs/uji-manual-api-shopeepay.md#json-block-2" {
		t.Fatal("manual capture lost its evidence type, reference, or hash")
	}
}

func TestManualRecordDoesNotVerifyEntireContract(t *testing.T) {
	if !slices.Contains(manualFirstRecord(t).Blockers, "contract_unverified") {
		t.Fatal("a real list response must not prove every payment contract requirement")
	}
}

func TestManualFirstPageDoesNotCompleteSearch(t *testing.T) {
	report := shopeepaycontract.Replay([]shopeepaycontract.Page{manualJSON(t, 1, manualListHash)}, manualRules(), "owner-connection")
	if report.Complete || report.Failure != "incomplete" || len(report.Transactions) != 0 {
		t.Fatal("a real first page with a cursor is not a complete search")
	}
}

func TestManualMerchantIDIsRetained(t *testing.T) {
	if manualFirstRecord(t).Source.MerchantID != "19749191" {
		t.Fatal("observed merchantId was not retained")
	}
}

func TestManualOutletIDAndNameAreRetained(t *testing.T) {
	outlet := manualFirstRecord(t).Outlet
	if outlet.ID != "22926336" || outlet.Name != "Houlive" {
		t.Fatal("observed storeId/storeName were not retained")
	}
}

func TestManualSourceIDsDoNotVerifyPermanentNamespace(t *testing.T) {
	tx := manualFirstRecord(t)
	if tx.Source.Namespace != "owner-connection" || tx.Source.IdentityVerified || !slices.Contains(tx.Blockers, "source_identity_unverified") {
		t.Fatal("one observed merchant/store ID must not prove stable source identity across tokens")
	}
}
