package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"atlas-notipay/internal/identity"
)

// Validate the integration-only contract before entering the shared creation
// operation. Dashboard callers may omit mode and callback for hosted checkout.
func (s *Service) CreateIntegration(ctx context.Context, user identity.User, key string, input Input) (Payment, bool, error) {
	if !validOrderID.MatchString(input.OrderID) {
		// A pre-change locally bound intent may be recovered verbatim, never
		// assigned a fabricated order ID or allowed to create a new payment.
		var historical bool
		if input.OrderID == "" {
			if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM payment_intents WHERE user_id=$1 AND operation='create_payment' AND key=$2)`, user.ID, key).Scan(&historical); err != nil {
				return Payment{}, false, err
			}
		}
		if !historical {
			return Payment{}, false, failure(400, "validation_error", "order_id wajib 1–50 huruf/angka ASCII, minus, underscore, titik atau tilde.")
		}
	}
	if input.Mode == "" || (input.Mode == "payment_page" && input.CallbackURL == "") {
		return Payment{}, false, failure(400, "validation_error", "Mode wajib diisi; payment_page memerlukan callback_url.")
	}
	return s.Create(ctx, user, key, input)
}

var validOrderID = regexp.MustCompile(`^[A-Za-z0-9_.~-]{1,50}$`)

func (input *Input) validateAndNormalize() error {
	if input.OrderID != "" && !validOrderID.MatchString(input.OrderID) {
		return failure(400, "validation_error", "order_id tidak valid.")
	}
	if input.Mode != "payment_page" && input.Mode != "qris_payload" {
		return failure(400, "validation_error", "Mode harus payment_page atau qris_payload.")
	}
	for _, text := range []string{input.MerchantCode, input.Description, input.ReferenceID, input.CallbackURL} {
		if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
			return failure(400, "validation_error", "Teks pembayaran harus UTF-8 tanpa karakter NUL.")
		}
	}
	if utf8.RuneCountInString(input.ReferenceID) > 128 || utf8.RuneCountInString(input.Description) > 255 {
		return failure(400, "validation_error", "Referensi maksimal 128 karakter; deskripsi maksimal 255 karakter.")
	}
	if input.CallbackURL != "" {
		u, err := url.Parse(input.CallbackURL)
		if err != nil || len(input.CallbackURL) > 2048 || strings.ContainsFunc(input.CallbackURL, unicode.IsControl) || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
			return failure(400, "validation_error", "Callback harus URL HTTP/HTTPS lengkap tanpa kredensial atau fragmen.")
		}
		if _, err := url.ParseQuery(u.RawQuery); err != nil {
			return failure(400, "validation_error", "Query callback tidak valid.")
		}
		// Go accepts bracketed non-IP hosts, scoped IPv6 and arbitrary numeric
		// ports that browser navigation rejects. Callbacks must work in a browser.
		if strings.HasPrefix(u.Host, "[") {
			address, err := netip.ParseAddr(u.Hostname())
			if err != nil || !address.Is6() || address.Zone() != "" {
				return failure(400, "validation_error", "Host IPv6 callback tidak valid.")
			}
		}
		if port := u.Port(); port != "" {
			if _, err := strconv.ParseUint(port, 10, 16); err != nil {
				return failure(400, "validation_error", "Port callback harus berada dalam rentang 0–65535.")
			}
		}
		if !strings.HasPrefix(u.Host, "[") && !validURLIPv4Host(u.Hostname()) {
			return failure(400, "validation_error", "Host IPv4 callback tidak valid.")
		}
	}
	if len(input.Metadata) > 0 {
		// UseNumber preserves large integers across snapshots, events and retries.
		decoder := json.NewDecoder(bytes.NewReader(input.Metadata))
		decoder.UseNumber()
		var object map[string]any
		if err := decoder.Decode(&object); err != nil || object == nil {
			return failure(400, "validation_error", "Metadata harus object JSON, maksimal 4 KiB UTF-8.")
		}
		var encoded bytes.Buffer
		encoder := json.NewEncoder(&encoded)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(object); err != nil {
			return failure(400, "validation_error", "Metadata tidak valid.")
		}
		canonical := bytes.TrimSuffix(encoded.Bytes(), []byte{'\n'})
		if len(canonical) > 4096 {
			return failure(400, "validation_error", "Metadata maksimal 4 KiB UTF-8.")
		}
		input.Metadata = canonical
	}
	return nil
}

// Browser URLs interpret hosts ending in a number as IPv4, not DNS names.
// Support their 1–4 component decimal/octal/hex forms while rejecting invalid
// numeric hosts that net/url accepts as ordinary DNS (e.g. example.123).
func validURLIPv4Host(host string) bool {
	parts := strings.Split(strings.TrimSuffix(host, "."), ".")
	last := parts[len(parts)-1]
	_, numeric := urlIPv4Number(last)
	digits := last != "" && strings.Trim(last, "0123456789") == ""
	hex := strings.HasPrefix(strings.ToLower(last), "0x") && strings.Trim(last[2:], "0123456789abcdefABCDEF") == ""
	if !numeric && !digits && !hex {
		return true // DNS hostname, not an IPv4 URL host.
	}
	if len(parts) > 4 {
		return false
	}
	for i, part := range parts {
		n, ok := urlIPv4Number(part)
		if !ok || (i < len(parts)-1 && n > 255) || (i == len(parts)-1 && n >= uint64(1)<<(8*(5-len(parts)))) {
			return false
		}
	}
	return true
}

func urlIPv4Number(part string) (uint64, bool) {
	if part == "" {
		return 0, false
	}
	base := 10
	if strings.HasPrefix(strings.ToLower(part), "0x") {
		base, part = 16, part[2:]
	} else if len(part) > 1 && part[0] == '0' {
		base, part = 8, part[1:]
	}
	if part == "" {
		return 0, true
	}
	n, err := strconv.ParseUint(part, base, 32)
	return n, err == nil
}
