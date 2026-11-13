package shopeepaycontract_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"atlas-notipay/internal/shopeepaycontract"
)

const portalPaginationReport = "research-docs/uji-manual-api-shopeepay-pagination.md"

func portalPagination(t *testing.T) []shopeepaycontract.Page {
	t.Helper()
	hashes := [][2]string{
		{"04945d725cab9d04325525ec806140f0e3f90242ef56f61fe6736611ae042dee", "9a5a4cf0124a87e37f66a329dac8c461631d3c37a821066f68c1fc4233dd6f36"},
		{"a98eca24f959d041d5a12ce79f851dec10f7f349dfed03963595e56067679b30", "ad9baa94c977a5dd8860674138060487d7127537f64ed87f86da54d8fcce7e54"},
		{"a98eca24f959d041d5a12ce79f851dec10f7f349dfed03963595e56067679b30", "116e656c7097011219ea6ad180f6bf85f7e47b32fdf746c8830f9b08a59b35fd"},
		{"a98eca24f959d041d5a12ce79f851dec10f7f349dfed03963595e56067679b30", "6dc37b98904b5369bf7310a3abe2286a7d7b6e4649dab656093dbbdedce5d70c"},
	}
	var pages []shopeepaycontract.Page
	for index, pair := range hashes {
		request := reportJSON(t, portalPaginationReport, index*2, pair[0])
		var body struct {
			Data struct {
				Cursor string `json:"next_position"`
			} `json:"data"`
		}
		if err := json.Unmarshal(request.Body, &body); err != nil {
			t.Fatal(err)
		}
		response := reportJSON(t, portalPaginationReport, index*2+1, pair[1])
		response.RequestCursor = body.Data.Cursor
		pages = append(pages, response)
	}
	return pages
}

func TestPortalPaginationCompletesWithRepeatedCursorAndNewRecords(t *testing.T) {
	report := shopeepaycontract.Replay(portalPagination(t), manualRules(), "owner-connection")
	if !report.Complete || report.Failure != "" || len(report.Transactions) != 24 {
		t.Fatalf("recorded 10+10+4+terminal sequence did not complete: complete=%v failure=%s records=%d", report.Complete, report.Failure, len(report.Transactions))
	}
}

func TestPortalPaginationDoesNotCompleteOnShortThirdPage(t *testing.T) {
	report := shopeepaycontract.Replay(portalPagination(t)[:3], manualRules(), "owner-connection")
	if report.Complete || report.Failure != "incomplete" || len(report.Transactions) != 0 {
		t.Fatal("the four-record page still has a cursor and must not expose partial search results")
	}
}

func TestPortalPaginationPreservesEvidenceForEachDataPage(t *testing.T) {
	report := shopeepaycontract.Replay(portalPagination(t), manualRules(), "owner-connection")
	if !report.Complete || len(report.Transactions) != 24 {
		t.Fatal("recorded pagination could not be inspected")
	}
	for _, test := range []struct{ record, block int }{{0, 2}, {10, 4}, {20, 6}} {
		evidence := report.Transactions[test.record].Evidence
		if evidence.Kind != "authorized_capture" || evidence.Reference != portalPaginationReport+"#json-block-"+strconv.Itoa(test.block) {
			t.Fatal("record was attributed to the wrong response page")
		}
	}
}

func TestRepeatedCursorWithEndlessNewIDsStillHitsPageBudget(t *testing.T) {
	pages := make([]shopeepaycontract.Page, 101)
	for index := range pages {
		body, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{
			"list": []any{map[string]any{"transactionId": "synthetic-" + strconv.Itoa(index)}}, "next_position": "same",
		}})
		if err != nil {
			t.Fatal(err)
		}
		cursor := "same"
		if index == 0 {
			cursor = ""
		}
		pages[index] = shopeepaycontract.Page{
			HTTPStatus: 200, RequestCursor: cursor, Body: body,
			Evidence: shopeepaycontract.Evidence{Kind: "synthetic", Reference: t.Name()},
		}
	}
	pages[len(pages)-1].Body = json.RawMessage(`{"code":0,"data":{"last_position":"back","total":"100","totalNetSales":"0","totalCompletedCount":"0"}}`)
	report := shopeepaycontract.Replay(pages, manualRules(), "synthetic-connection")
	if report.Complete || report.Failure != "incomplete" || len(report.Transactions) != 0 {
		t.Fatal("new IDs must not bypass the page budget or expose partial results")
	}
}
