package merchant

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"atlas-notipay/internal/identity"
)

var merchantCode = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
var phoneCharacters = regexp.MustCompile(`^\+?[0-9 ()-]+$`)
var internationalPhone = regexp.MustCompile(`^[1-9][0-9]{7,14}$`)

func hasControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func (input *Input) validate() error {
	fields := map[string]string{}
	input.Name = strings.TrimSpace(input.Name)
	input.QRISPayload = strings.TrimSpace(input.QRISPayload)
	input.ProviderToken = strings.TrimSpace(input.ProviderToken)
	input.OutletFilter = strings.TrimSpace(input.OutletFilter)
	input.WebhookURL = strings.TrimSpace(input.WebhookURL)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 || hasControl(input.Name) {
		fields["name"] = "Isi nama Merchant, maksimal 100 karakter tanpa karakter kontrol."
	}
	if !merchantCode.MatchString(input.Code) {
		fields["code"] = "Gunakan 1–64 huruf/angka, minus, atau underscore tanpa spasi. Kode tidak dapat diubah."
	}
	if input.Provider != "shopeepay" && input.Provider != "gopay" {
		fields["provider"] = "Pilih provider ShopeePay atau GoPay."
	}
	if input.Provider == "gopay" && input.ConnectionID == "" {
		fields["connection_id"] = "Hubungkan sesi GoPay dan pilih koneksi yang tersedia."
	}
	if input.ConnectionID == "" && (input.ProviderToken == "" || len(input.ProviderToken) > 8192 || hasControl(input.ProviderToken)) {
		fields["provider_token"] = "Isi token ShopeePay, maksimal 8.192 byte tanpa karakter kontrol."
	}
	if input.ConnectionID != "" && input.ProviderToken != "" {
		fields["provider_token"] = "Pilih koneksi yang sudah ada atau buat koneksi baru, bukan keduanya."
	}
	if utf8.RuneCountInString(input.OutletFilter) > 255 || hasControl(input.OutletFilter) {
		fields["outlet_filter"] = "Filter outlet maksimal 255 karakter tanpa karakter kontrol; boleh kosong."
	}
	// Normalize defaults once; the same inclusive bounds are validated and saved.
	if input.UniqueCodeMin == nil {
		input.UniqueCodeMin = new(int64(0))
	}
	if input.UniqueCodeMax == nil {
		input.UniqueCodeMax = new(int64(999))
	}
	min, max := *input.UniqueCodeMin, *input.UniqueCodeMax
	if min < 0 {
		fields["unique_code_min"] = "Minimum Kode unik harus bilangan bulat paling kecil 0."
	}
	if max < min || max < 0 {
		fields["unique_code_min"] = "Minimum tidak boleh melebihi maksimum."
		fields["unique_code_max"] = "Maksimum harus bilangan bulat setidaknya sebesar minimum."
	}
	phone := strings.TrimSpace(input.WhatsApp)
	if phoneCharacters.MatchString(phone) {
		phone = strings.NewReplacer(" ", "", "(", "", ")", "", "-", "").Replace(phone)
		phone = strings.TrimPrefix(phone, "+")
		if strings.HasPrefix(phone, "08") {
			phone = "62" + phone[1:]
		}
		if internationalPhone.MatchString(phone) {
			input.WhatsApp = "+" + phone
		} else {
			fields["whatsapp"] = "Isi nomor WhatsApp valid dengan kode negara, misalnya +6281234567890."
		}
	} else {
		fields["whatsapp"] = "Isi nomor WhatsApp valid dengan kode negara, misalnya +6281234567890."
	}
	if input.WebhookURL != "" {
		u, err := url.Parse(input.WebhookURL)
		if err != nil || len(input.WebhookURL) > 2048 || hasControl(input.WebhookURL) || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			fields["webhook_url"] = "Gunakan URL HTTP/HTTPS lengkap tanpa kredensial atau fragmen; boleh kosong."
		}
	}
	if err := validateStaticQRIS(input.QRISPayload); err != nil {
		fields["qris_payload"] = err.Error()
	}
	if len(fields) > 0 {
		return &identity.Error{Status: 400, Code: "validation_error", Message: "Periksa konfigurasi Merchant Anda.", Fields: fields}
	}
	return nil
}
