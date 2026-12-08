package tests

import (
	"encoding/json"
	"strings"
	"testing"
)

// Existing lifecycle/history tests share dashboard assertions. Normalize only
// their HTTP fixture result after asserting the new wire contract; raw contract
// tests in midtrans_contract_test.go never use this compatibility test helper.
func fixtureIntegrationProjection(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	if body["error"] != nil || body["data"] != nil {
		t.Fatal("old transaction integration envelope")
	}
	if body["error_messages"] != nil {
		ext := body["atlas"].(map[string]any)
		return map[string]any{"error": map[string]any{"code": ext["error_code"], "message": body["status_message"], "request_id": body["request_id"], "fields": ext["fields"]}}
	}
	convert := func(p map[string]any) map[string]any {
		if p["transaction_id"] == nil || p["gross_amount"] == nil || p["status_code"] != "200" && p["status_code"] != "201" {
			t.Fatalf("invalid transaction representation: %v", p)
		}
		ext := p["atlas"].(map[string]any)
		out := map[string]any{}
		for k, v := range ext {
			out[k] = v
		}
		out["id"], out["qris_payload"], out["payment_url"], out["amount"], out["fee"] = p["transaction_id"], p["qr_string"], p["redirect_url"], ext["principal_amount"], ext["service_fee"]
		out["total"] = ext["principal_amount"].(float64) + ext["unique_code"].(float64)
		return out
	}
	if items, ok := body["items"].([]any); ok {
		out := []any{}
		for _, v := range items {
			out = append(out, convert(v.(map[string]any)))
		}
		return map[string]any{"data": map[string]any{"items": out, "next_cursor": body["next_cursor"]}}
	}
	return map[string]any{"data": convert(body)}
}

func fixtureOrderInput(t *testing.T, input, key string) string {
	t.Helper()
	var body map[string]json.RawMessage
	if json.Unmarshal([]byte(input), &body) != nil || body == nil {
		return input
	}
	if _, ok := body["order_id"]; !ok {
		value, _ := json.Marshal("test-" + strings.NewReplacer(" ", "-", "/", "-", ":", "-").Replace(key))
		body["order_id"] = value
	}
	encoded, _ := json.Marshal(body)
	return string(encoded)
}
