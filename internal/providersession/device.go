package providersession

import (
	"strings"
	"time"
)

// Report metadata is caller supplied, not device attestation. Bind/consume it in
// the owner browser, limit its age, and never persist the raw report. The issuer
// remains authoritative about acceptance; an HTTP 200 is not proof of delivery.
func validateDeviceReport(in Input, now time.Time) error {
	if in.DeviceReport == "" && in.DeviceReportAt == 0 && in.DeviceUserAgent == "" {
		// Retains the existing transport seam for offline fixtures/older callers.
		// The interactive UI requires the owner-browser step before requesting OTP.
		return nil
	}
	age := now.UnixMilli() - in.DeviceReportAt
	if in.DeviceReportAt <= 0 || age < -15000 || age >= 120000 ||
		len(in.DeviceReport) == 0 || len(in.DeviceReport) > 256*1024 || !printable(in.DeviceReport) ||
		len(in.DeviceUserAgent) == 0 || len(in.DeviceUserAgent) > 512 || !printable(in.DeviceUserAgent) {
		return fail("device_context_required")
	}
	switch strings.TrimSpace(in.DeviceReport) {
	case "", "{}", "[]", "null":
		return fail("device_context_required")
	}
	return nil
}

func printable(value string) bool {
	for _, b := range []byte(value) {
		if b < 32 || b > 126 {
			return false
		}
	}
	return true
}
