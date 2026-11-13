package merchant

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var digits = regexp.MustCompile(`^[0-9]+$`)
var decimalAmount = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)
var guiDomain = regexp.MustCompile(`^[A-Za-z0-9]+([.-][A-Za-z0-9]+)+$`)
var guiHex = regexp.MustCompile(`^[0-9A-Fa-f]{10,32}$`)
var crcHex = regexp.MustCompile(`^[0-9A-Fa-f]{4}$`)
var languageCode = regexp.MustCompile(`^[a-z]{2}$`)

type field struct{ tag, value string }

// TLV lengths count characters; CRC runs over the original UTF-8 bytes. Never
// search/replace inside raw payloads: a nested value can contain tag-like text.
func parseTLV(payload string) ([]field, map[string]string, error) {
	runes := []rune(payload)
	fields := []field{}
	values := map[string]string{}
	for len(runes) > 0 {
		if len(runes) < 4 {
			return nil, nil, fmt.Errorf("Struktur TLV terpotong; tempel ulang payload lengkap.")
		}
		tag, length := string(runes[:2]), string(runes[2:4])
		if !digits.MatchString(tag) || !digits.MatchString(length) {
			return nil, nil, fmt.Errorf("Tag/panjang TLV harus dua digit angka.")
		}
		n, _ := strconv.Atoi(length)
		if n == 0 || len(runes) < 4+n {
			return nil, nil, fmt.Errorf("Panjang tag %s tidak sesuai payload.", tag)
		}
		if _, exists := values[tag]; exists {
			return nil, nil, fmt.Errorf("Tag %s duplikat; gunakan QRIS asli tanpa tag ganda.", tag)
		}
		value := string(runes[4 : 4+n])
		fields = append(fields, field{tag, value})
		values[tag] = value
		runes = runes[4+n:]
	}
	return fields, values, nil
}

func validateTemplate(tag, payload string, gui bool) error {
	fields, values, err := parseTLV(payload)
	if err != nil {
		return fmt.Errorf("Isi tag %s: %s", tag, err)
	}
	// EMV GUI may be a reverse domain, a UUID (32 hex digits), or an AID
	// (5–16 bytes). This is syntax validation, not a registry/network lookup.
	identifier := values["00"]
	validGUI := guiDomain.MatchString(identifier) || (len(identifier)%2 == 0 && guiHex.MatchString(identifier))
	if gui && (!validGUI || len(identifier) > 32 || len(fields) < 2) {
		return fmt.Errorf("Tag %s memerlukan identitas akun dan GUI yang valid.", tag)
	}
	if tag == "64" {
		if !languageCode.MatchString(values["00"]) || strings.TrimSpace(values["01"]) == "" || utf8.RuneCountInString(values["01"]) > 25 {
			return fmt.Errorf("Tag 64 memerlukan kode bahasa dua huruf kecil (00) dan nama Merchant (01), maksimal 25 karakter.")
		}
		if utf8.RuneCountInString(values["02"]) > 15 {
			return fmt.Errorf("Kota Merchant bahasa alternatif (64/02) maksimal 15 karakter.")
		}
	}
	if tag == "62" {
		for _, f := range fields {
			if f.tag >= "50" {
				if err := validateTemplate(f.tag, f.value, true); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateStaticQRIS(payload string) error {
	return validateQRIS(payload, "11")
}

func validateQRIS(payload, initiation string) error {
	if payload == "" || len(payload) > 4096 || !utf8.ValidString(payload) {
		return fmt.Errorf("Tempel payload QRIS statis lengkap (maksimal 4.096 byte).")
	}
	for _, r := range payload {
		if unicode.IsControl(r) {
			return fmt.Errorf("Payload tidak boleh mengandung baris baru atau karakter kontrol.")
		}
	}
	fields, values, err := parseTLV(payload)
	if err != nil {
		return err
	}
	if len(fields) < 2 || fields[0].tag != "00" || values["00"] != "01" {
		return fmt.Errorf("QRIS harus diawali tag 00 bernilai 01.")
	}
	last := fields[len(fields)-1]
	if last.tag != "63" || len(last.value) != 4 || !crcHex.MatchString(last.value) {
		return fmt.Errorf("QRIS harus diakhiri CRC tag 63 sepanjang empat digit heksadesimal.")
	}
	want, _ := strconv.ParseUint(last.value, 16, 16)
	if uint16(want) != crc16CCITT(payload[:len(payload)-4]) {
		return fmt.Errorf("CRC QRIS tidak cocok. Salin ulang payload asli tanpa perubahan.")
	}
	if values["01"] != initiation {
		return fmt.Errorf("Gunakan QRIS statis (tag 01=11), bukan QRIS dinamis.")
	}
	if values["53"] != "360" || values["58"] != "ID" {
		return fmt.Errorf("Gunakan QRIS Indonesia dengan mata uang IDR (53=360, 58=ID).")
	}
	if len(values["52"]) != 4 || !digits.MatchString(values["52"]) {
		return fmt.Errorf("Kode kategori Merchant (tag 52) harus empat digit.")
	}
	for tag, max := range map[string]int{"59": 25, "60": 15} {
		if strings.TrimSpace(values[tag]) == "" || utf8.RuneCountInString(values[tag]) > max {
			return fmt.Errorf("Nama/kota Merchant tag %s wajib terisi, maksimal %d karakter.", tag, max)
		}
	}
	if amount, ok := values["54"]; ok && (len(amount) > 13 || !decimalAmount.MatchString(amount)) {
		return fmt.Errorf("Nominal pada tag 54 tidak valid.")
	}
	account := false
	for _, f := range fields {
		isAccount := f.tag >= "26" && f.tag <= "51"
		if isAccount || f.tag == "62" || f.tag == "64" || f.tag >= "80" {
			if err := validateTemplate(f.tag, f.value, isAccount || f.tag >= "80"); err != nil {
				return err
			}
		}
		account = account || isAccount
	}
	if !account {
		return fmt.Errorf("Informasi akun Merchant (tag 26–51) wajib tersedia.")
	}
	return nil
}

// PaymentQRIS changes only initiation, amount, and CRC; nested fields and their
// original order survive unchanged. Conversion is local and deterministic.
func PaymentQRIS(payload string, total int64) (string, error) {
	if err := validateStaticQRIS(payload); err != nil {
		return "", err
	}
	if total < 1 || total > 10000000 {
		return "", fmt.Errorf("Nominal QRIS di luar batas kanal.")
	}
	fields, _, _ := parseTLV(payload)
	var out strings.Builder
	amountWritten := false
	for _, f := range fields {
		if f.tag == "63" {
			continue
		}
		if !amountWritten && f.tag > "54" {
			value := strconv.FormatInt(total, 10)
			fmt.Fprintf(&out, "54%02d%s", len(value), value)
			amountWritten = true
		}
		if f.tag == "01" {
			f.value = "12"
		}
		if f.tag == "54" {
			if amountWritten {
				continue
			}
			f.value = strconv.FormatInt(total, 10)
			amountWritten = true
		}
		fmt.Fprintf(&out, "%s%02d%s", f.tag, utf8.RuneCountInString(f.value), f.value)
	}
	out.WriteString("6304")
	fmt.Fprintf(&out, "%04X", crc16CCITT(out.String()))
	result := out.String()
	return result, validateQRIS(result, "12")
}

func crc16CCITT(payload string) uint16 {
	var crc uint16 = 0xffff
	for _, b := range []byte(payload) {
		crc ^= uint16(b) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
