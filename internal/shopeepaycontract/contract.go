// Package shopeepaycontract is an offline investigation tool, not a production
// ShopeePay adapter. Raw captures, owner-confirmed semantics, and remaining
// evidence limits are distinguished in docs/shopeepay-contract.md.
package shopeepaycontract

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Evidence struct {
	Kind       string `json:"kind"`
	Reference  string `json:"reference"`
	BodySHA256 string `json:"body_sha256"`
}

type Page struct {
	RequestCursor    string          `json:"request_cursor"`
	HTTPStatus       int             `json:"http_status"`
	TransportFailure bool            `json:"transport_failure,omitempty"`
	Body             json.RawMessage `json:"body"`
	Evidence         Evidence        `json:"evidence"`
}

type Rules struct {
	AmountType   string `json:"amount_type"`
	AmountFormat string `json:"amount_format"`
	TimeUnit     string `json:"time_unit"`
}

type Source struct {
	Provider         string `json:"provider"`
	Namespace        string `json:"namespace"`
	IdentityVerified bool   `json:"identity_verified"`
	MerchantID       string `json:"merchant_id,omitempty"`
}

type Amount struct {
	Raw      json.RawMessage `json:"raw"`
	Rupiah   *int64          `json:"rupiah"`
	Currency string          `json:"currency"`
	Basis    string          `json:"basis"`
}

type Status struct {
	Raw   json.RawMessage `json:"raw"`
	Value string          `json:"value"`
}

type Timestamp struct {
	Raw       json.RawMessage `json:"raw"`
	Field     string          `json:"field"`
	Instant   *time.Time      `json:"instant"`
	Unit      string          `json:"unit"`
	Precision string          `json:"precision"`
	Meaning   string          `json:"meaning"`
}

type Outlet struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Transaction contains observations, not settlement candidates. Blockers retain
// evidence limits and invalid fields; accepting the documented integration risks
// does not make this offline report production settlement input.
type Transaction struct {
	Source             Source          `json:"source"`
	ID                 string          `json:"id"`
	RawID              json.RawMessage `json:"raw_id"`
	DisplayID          string          `json:"display_id,omitempty"`
	Amount             Amount          `json:"amount"`
	Status             Status          `json:"status"`
	Time               Timestamp       `json:"time"`
	Outlet             Outlet          `json:"outlet"`
	Evidence           Evidence        `json:"evidence"`
	SemanticsReference string          `json:"semantics_reference"`
	Blockers           []string        `json:"blockers"`
}

type Report struct {
	Complete     bool          `json:"complete"`
	Hypotheses   Rules         `json:"hypotheses"`
	Failure      string        `json:"failure,omitempty"`
	Transactions []Transaction `json:"transactions,omitempty"`
}

// PageObservation exposes a page for investigation, never a complete search.
// Replay alone checks that the entire cursor sequence has terminated.
type PageObservation struct {
	Hypotheses   Rules         `json:"hypotheses"`
	NextCursor   string        `json:"next_cursor"`
	Failure      string        `json:"failure,omitempty"`
	Transactions []Transaction `json:"transactions,omitempty"`
}

// InspectPage decodes one sanitized response without inventing missing pages or
// changing its cursor. A successful parse does not verify payment semantics.
func InspectPage(page Page, rules Rules, namespace string) PageObservation {
	if strings.TrimSpace(namespace) == "" {
		return PageObservation{Failure: "invalid_source"}
	}
	if !validEvidence(page.Evidence) {
		return PageObservation{Failure: "invalid_evidence"}
	}
	if page.TransportFailure || page.HTTPStatus == 408 || page.HTTPStatus == 429 || (page.HTTPStatus >= 500 && page.HTTPStatus <= 599) {
		return PageObservation{Failure: "temporary"}
	}
	if page.HTTPStatus != 200 {
		return PageObservation{Failure: "unclassified"}
	}
	incomplete := PageObservation{Failure: "incomplete"}
	if len(page.Body) > 1<<20 || !uniqueJSON(page.Body) {
		return incomplete
	}
	var envelope map[string]json.RawMessage
	if json.Unmarshal(page.Body, &envelope) != nil {
		return incomplete
	}
	code, err := strconv.ParseInt(string(envelope["code"]), 10, 64)
	if err != nil {
		return incomplete
	}
	// Owner-authorized manual capture: HTTP 200, integer code 200020.
	// Other HTTP/application errors are not evidence of rejected credentials.
	if code == 200020 {
		return PageObservation{Failure: "credential_rejected"}
	}
	if code != 0 {
		return PageObservation{Failure: "unclassified"}
	}
	var data map[string]json.RawMessage
	if json.Unmarshal(envelope["data"], &data) != nil {
		return incomplete
	}
	if observedTerminal(data) {
		return PageObservation{Hypotheses: rules}
	}
	var items []json.RawMessage
	if string(data["list"]) == "null" || json.Unmarshal(data["list"], &items) != nil {
		return incomplete
	}
	var cursor string
	if string(data["next_position"]) == "null" || json.Unmarshal(data["next_position"], &cursor) != nil || cursor == "" {
		return incomplete
	}
	hash := sha256.Sum256(page.Body)
	evidence := page.Evidence
	evidence.BodySHA256 = hex.EncodeToString(hash[:])
	var transactions []Transaction
	for _, item := range items {
		var record map[string]json.RawMessage
		if json.Unmarshal(item, &record) != nil || record == nil {
			return incomplete
		}
		transactions = append(transactions, inspect(record, rules, namespace, evidence))
	}
	return PageObservation{Hypotheses: rules, NextCursor: cursor, Transactions: transactions}
}

// The owner observed one extra page after the last data page: no list or forward
// cursor, but a nonempty backward cursor and the three string aggregate fields.
// Missing fields alone never establish completion; aggregates are not counters
// for records on this page and are never used for payment matching.
func observedTerminal(data map[string]json.RawMessage) bool {
	if _, present := data["list"]; present {
		return false
	}
	if _, present := data["next_position"]; present {
		return false
	}
	for _, key := range []string{"last_position", "total", "totalNetSales", "totalCompletedCount"} {
		var value string
		if json.Unmarshal(data[key], &value) != nil || strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}

// Replay inspects a finite sequence of sanitized HTTP responses. Completeness
// means only that supplied pages follow the observed cursor/terminal protocol,
// not that a changing provider dataset was a snapshot or a payment was proved.
func Replay(pages []Page, rules Rules, namespace string) Report {
	if strings.TrimSpace(namespace) == "" {
		return Report{Failure: "invalid_source"}
	}
	incomplete := Report{Failure: "incomplete"}
	if len(pages) == 0 || len(pages) > 100 {
		return incomplete
	}
	cursor := ""
	seen := map[string]bool{}
	// The portal capture repeats an opaque cursor while returning new records.
	// Track record identities only for progress, not for payment consumption.
	type recordKey struct{ merchant, outlet, id string }
	seenRecords := map[recordKey]bool{}
	var transactions []Transaction
	for index, page := range pages {
		if page.RequestCursor != cursor {
			return incomplete
		}
		observation := InspectPage(page, rules, namespace)
		if observation.Failure != "" {
			return Report{Failure: observation.Failure}
		}
		progress := false
		for _, tx := range observation.Transactions {
			if tx.ID == "" {
				continue
			}
			key := recordKey{tx.Source.MerchantID, tx.Outlet.ID, tx.ID}
			if !seenRecords[key] {
				progress = true
				seenRecords[key] = true
			}
		}
		transactions = append(transactions, observation.Transactions...)
		cursor = observation.NextCursor
		if cursor == "" {
			if index != len(pages)-1 {
				return incomplete
			}
			return Report{Complete: true, Hypotheses: rules, Transactions: transactions}
		}
		if seen[cursor] && !progress {
			return incomplete
		}
		seen[cursor] = true
	}
	return incomplete
}

// Legacy encoding/json accepts duplicate names and replaces invalid UTF-8.
// Reject both before interpreting money/status, and never return decoder errors
// containing raw data. Maps below keep member names case-sensitive.
func uniqueJSON(raw []byte) bool {
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if !uniqueValue(decoder, 0) {
		return false
	}
	_, err := decoder.Token()
	return err == io.EOF
}

func uniqueValue(decoder *json.Decoder, depth int) bool {
	if depth > 64 {
		return false
	}
	token, err := decoder.Token()
	if err != nil {
		return false
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return true
	}
	switch delimiter {
	case '{':
		keys := map[string]bool{}
		for decoder.More() {
			token, err := decoder.Token()
			if err != nil {
				return false
			}
			key, ok := token.(string)
			if !ok || keys[key] || !uniqueValue(decoder, depth+1) {
				return false
			}
			keys[key] = true
		}
	case '[':
		for decoder.More() {
			if !uniqueValue(decoder, depth+1) {
				return false
			}
		}
	default:
		return false
	}
	_, err = decoder.Token()
	return err == nil // json.Valid already checked matching delimiters.
}

func inspect(fields map[string]json.RawMessage, rules Rules, namespace string, evidence Evidence) Transaction {
	tx := Transaction{
		Source:             Source{Provider: "shopeepay", Namespace: namespace},
		RawID:              fields["transactionId"],
		Amount:             Amount{Raw: fields["amount"], Currency: "IDR", Basis: "gross"},
		Status:             Status{Raw: fields["status"], Value: "unknown"},
		Time:               Timestamp{Raw: fields["createTime"], Field: "createTime", Unit: rules.TimeUnit, Meaning: "provider_received"},
		Evidence:           evidence,
		SemanticsReference: "research-docs/uji-manual-api-shopeepay-lanjutan.md#konfirmasi-pemilik",
		Blockers:           []string{"contract_unverified", "source_identity_unverified"},
	}
	_ = json.Unmarshal(fields["transactionId"], &tx.ID)
	if strings.TrimSpace(tx.ID) == "" {
		tx.ID = ""
		tx.Blockers = append(tx.Blockers, "id_invalid")
	}
	_ = json.Unmarshal(fields["displayTransactionId"], &tx.DisplayID)
	tx.Source.MerchantID = observedIdentifier(fields["merchantId"])
	tx.Outlet.ID = observedIdentifier(fields["storeId"])
	_ = json.Unmarshal(fields["storeName"], &tx.Outlet.Name)
	tx.Amount.Rupiah = parseAmount(tx.Amount.Raw, rules)
	if tx.Amount.Rupiah == nil {
		tx.Blockers = append(tx.Blockers, "amount_invalid")
	}
	switch string(tx.Status.Raw) {
	case "1":
		tx.Status.Value = "processing"
	case "3":
		tx.Status.Value = "success"
	case "5":
		tx.Status.Value = "failed"
	}
	if tx.Status.Value != "success" {
		tx.Blockers = append(tx.Blockers, "status_not_success")
	}
	tx.Time.Instant, tx.Time.Precision = parseTime(tx.Time.Raw, rules.TimeUnit)
	if tx.Time.Instant == nil {
		tx.Blockers = append(tx.Blockers, "time_invalid")
	}
	return tx
}

// Optional merchant/store IDs are observed as numeric JSON in the manual
// capture. Preserve their integer lexeme without float64 or int64 conversion;
// observing them does not establish uniqueness or stability across credentials.
func observedIdentifier(raw json.RawMessage) string {
	if amountPatterns["integer"].Match(raw) {
		return string(raw)
	}
	return ""
}

func validEvidence(evidence Evidence) bool {
	if strings.TrimSpace(evidence.Reference) == "" {
		return false
	}
	switch evidence.Kind {
	case "synthetic", "documentation", "authorized_capture":
		return true
	default:
		return false
	}
}

func parseTime(raw json.RawMessage, unit string) (*time.Time, string) {
	precision := ""
	switch unit {
	case "seconds":
		precision = "1s"
	case "milliseconds":
		precision = "1ms"
	default:
		return nil, precision
	}
	if !amountPatterns["integer"].Match(raw) {
		return nil, precision
	}
	value, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return nil, precision
	}
	var instant time.Time
	if unit == "seconds" {
		// Bound before time.Unix: avoid int64 wrap and non-RFC3339 instants.
		if value > 253402300799 {
			return nil, precision
		}
		instant = time.Unix(value, 0).UTC()
	} else {
		if value > 253402300799999 {
			return nil, precision
		}
		instant = time.UnixMilli(value).UTC()
	}
	return &instant, precision
}

var amountPatterns = map[string]*regexp.Regexp{
	"integer":       regexp.MustCompile(`^(0|[1-9][0-9]*)$`),
	"decimal-dot-2": regexp.MustCompile(`^(0|[1-9][0-9]*)\.00$`),
	"grouped-dot":   regexp.MustCompile(`^[1-9][0-9]{0,2}(\.[0-9]{3})+$`),
	"grouped-comma": regexp.MustCompile(`^[1-9][0-9]{0,2}(,[0-9]{3})+$`),
}

func parseAmount(raw json.RawMessage, rules Rules) *int64 {
	value := string(raw)
	switch rules.AmountType {
	case "string":
		if len(raw) == 0 || raw[0] != '"' || json.Unmarshal(raw, &value) != nil {
			return nil
		}
	case "number":
		if len(raw) == 0 || raw[0] == '"' || strings.HasPrefix(rules.AmountFormat, "grouped-") {
			return nil
		}
	default:
		return nil
	}
	pattern := amountPatterns[rules.AmountFormat]
	if pattern == nil || !pattern.MatchString(value) {
		return nil
	}
	switch rules.AmountFormat {
	case "decimal-dot-2":
		value = strings.TrimSuffix(value, ".00")
	case "grouped-dot":
		value = strings.ReplaceAll(value, ".", "")
	case "grouped-comma":
		value = strings.ReplaceAll(value, ",", "")
	}
	rupiah, err := strconv.ParseInt(value, 10, 64)
	if err != nil || rupiah <= 0 {
		return nil
	}
	return &rupiah
}
