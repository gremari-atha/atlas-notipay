package admin

import (
	"strings"
	"unicode/utf8"
)

// Both individual and bulk grants use the same content and operation-key rules.
// Recipient selection and persistence remain the responsibility of each action.
func validateGrantContent(key string, input GrantInput) (GrantInput, error) {
	if strings.TrimSpace(key) == "" || utf8.RuneCountInString(key) > 128 || !plainText(key, false) {
		return input, invalidField("idempotency_key", "Idempotency-Key wajib diisi, maksimal 128 karakter tanpa karakter kontrol.")
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Amount <= 0 || input.Amount > 9007199254740991 {
		return input, invalidField("amount", "Jumlah Kredit harus integer positif, maksimal 9.007.199.254.740.991.")
	}
	if input.Reason == "" || len(input.Reason) > 1000 || !plainText(input.Reason, false) {
		return input, invalidField("reason", "Alasan internal wajib diisi, maksimal 1.000 byte tanpa karakter kontrol.")
	}
	if input.Title != "" || input.Body != "" {
		if strings.TrimSpace(input.Title) == "" || len(input.Title) > 200 || !plainText(input.Title, false) {
			return input, invalidField("title", "Isi judul bersama isi pesan, maksimal 200 byte teks biasa tanpa karakter kontrol.")
		}
		if strings.TrimSpace(input.Body) == "" || len(input.Body) > 4000 || !plainText(input.Body, true) {
			return input, invalidField("body", "Isi pesan bersama judul, maksimal 4.000 byte teks biasa.")
		}
	}
	return input, nil
}
