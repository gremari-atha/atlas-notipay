package gopay

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"strings"

	"atlas-notipay/internal/provider"
)

// Only fixed labels and bounded pagination counts may leave the adapter. Never
// include raw errors, URLs, headers, arbitrary field names or transaction values.
type feedField struct {
	Type          string `json:"type"`
	Value         *int   `json:"value,omitempty"`
	OutsideBounds bool   `json:"outside_bounds,omitempty"`
}

type feedObservation struct {
	Redacted      bool                 `json:"redacted"`
	ContentType   string               `json:"content_type"`
	RootType      string               `json:"root_type"`
	RequestedFrom int                  `json:"requested_from"`
	ExpectedTotal *int                 `json:"expected_total,omitempty"`
	Fields        map[string]feedField `json:"fields,omitempty"`
	RecordCount   *int                 `json:"record_count,omitempty"`
}

func feedDiagnostic(failure provider.Failure, codes []string, status int, observation feedObservation) *provider.Diagnostic {
	body, _ := json.Marshal(observation) // Contains only concrete safe types.
	return &provider.Diagnostic{Source: "gopay_http", HTTPStatus: status, Failure: failure, Codes: codes, Body: body}
}

func feedFailure(connection string, failure provider.Failure, reason string, status int, observation feedObservation) (provider.Page, provider.Failure) {
	d := feedDiagnostic(failure, []string{reason}, status, observation)
	// Log attempts even if the DB result later loses its lease/version fence.
	// Recovery is logged separately only after the worker commits.
	slog.Warn("provider feed check failed", "provider", "gopay", "connection_id", connection,
		"failure", string(failure), "reason", reason, "http_status", status, "response", string(d.Body))
	return provider.Page{Diagnostic: d}, failure
}

func contentClass(value string) string {
	media := strings.ToLower(strings.TrimSpace(strings.SplitN(value, ";", 2)[0]))
	switch media {
	case "application/json":
		return "json"
	case "text/html", "application/xhtml+xml":
		return "html"
	case "text/plain":
		return "text"
	case "":
		return "missing"
	default:
		return "other"
	}
}

func jsonKind(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return "missing"
	}
	switch raw[0] {
	case 'n':
		return "null"
	case '{':
		return "object"
	case '[':
		return "array"
	case '"':
		return "string"
	case 't', 'f':
		return "boolean"
	default:
		if !bytes.ContainsAny(raw, ".eE") {
			return "integer"
		}
		return "number"
	}
}

func (o *feedObservation) observe(body []byte) {
	if !json.Valid(body) {
		o.RootType = "invalid"
		return
	}
	o.RootType = jsonKind(body)
	if o.RootType != "object" {
		return
	}
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(body, &fields)
	o.Fields = make(map[string]feedField, 4)
	for _, name := range []string{"from", "size", "total", "transactions"} {
		raw := fields[name]
		field := feedField{Type: jsonKind(raw)}
		if name != "transactions" && field.Type == "integer" {
			var n int
			if json.Unmarshal(raw, &n) == nil && n >= 0 && n <= 10000 {
				field.Value = &n
			} else {
				field.OutsideBounds = true
			}
		}
		o.Fields[name] = field
	}
}

func transportReason(err error) string {
	var dns *net.DNSError
	var certificate *tls.CertificateVerificationError
	var network net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "transport_timeout"
	case errors.Is(err, context.Canceled):
		return "transport_canceled"
	case errors.As(err, &dns):
		return "transport_dns"
	case errors.As(err, &certificate):
		return "transport_tls"
	case errors.As(err, &network) && network.Timeout():
		return "transport_timeout"
	default:
		return "transport_failure"
	}
}
