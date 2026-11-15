package shopeepay

import (
	"atlas-notipay/internal/provider"
	"encoding/json"
	"regexp"
	"sort"
)

var diagnosticInteger = regexp.MustCompile(`^(0|[1-9][0-9]{0,19})$`)
var diagnosticAmount = regexp.MustCompile(`^[0-9.,]{1,32}$`)

// Omit IDs, names, cursors, messages, unknown members and every arbitrary string.
// Keep only bounded scalar observations needed to investigate mapping failures.
func diagnose(status int, failure provider.Failure, body []byte, codes []string) *provider.Diagnostic {
	projection := map[string]any{"redacted": true}
	if len(body) <= 1<<20 && failure != provider.Incomplete {
		var envelope map[string]json.RawMessage
		if json.Unmarshal(body, &envelope) == nil {
			if diagnosticInteger.Match(envelope["code"]) {
				projection["code"] = envelope["code"]
			}
			var data map[string]json.RawMessage
			var records []map[string]json.RawMessage
			if json.Unmarshal(envelope["data"], &data) == nil && json.Unmarshal(data["list"], &records) == nil && records != nil {
				projection["record_count"] = len(records)
				items := []map[string]json.RawMessage{}
				for _, record := range records[:min(5, len(records))] {
					item := map[string]json.RawMessage{}
					for _, key := range []string{"status", "createTime", "paymentMethod", "transactionType", "service"} {
						if diagnosticInteger.Match(record[key]) {
							item[key] = record[key]
						}
					}
					var amount string
					if json.Unmarshal(record["amount"], &amount) == nil && diagnosticAmount.MatchString(amount) {
						item["amount"] = record["amount"]
					}
					items = append(items, item)
				}
				projection["list"] = items
			}
		}
	}
	unique := map[string]bool{}
	for _, code := range codes {
		unique[code] = true
	}
	codes = []string{}
	for code := range unique {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	sanitized, _ := json.Marshal(projection)
	return &provider.Diagnostic{Source: "shopeepay_http", HTTPStatus: status, Failure: failure, Codes: codes, Body: sanitized}
}
