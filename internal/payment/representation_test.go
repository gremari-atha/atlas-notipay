package payment_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"atlas-notipay/internal/payment"
)

func TestIntegrationRepresentationKeepsGrossAndCheckingDistinct(t *testing.T) {
	at := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	p := payment.Payment{ID: "tx", OrderID: "order-1", MerchantID: "merchant", Provider: "gopay", Amount: 25000, UniqueCode: 123, Total: 25123, Fee: 125, Status: "verifying", StatusVersion: 2, CreatedAt: at, ExpiresAt: at.Add(15 * time.Minute), CheckingEndsAt: at.Add(17 * time.Minute), QRISPayload: "historical", PaymentURL: "https://atlas.test/pay/token", ServerNow: at.Add(16 * time.Minute), OutletFilter: "private-outlet", WhatsApp: "private-contact"}
	body, err := json.Marshal(payment.Represent(p, 200))
	if err != nil {
		t.Fatal(err)
	}
	var response map[string]any
	_ = json.Unmarshal(body, &response)
	if response["gross_amount"] != "25123.00" || response["transaction_status"] != "pending" || response["transaction_time"] != "2026-12-05 17:00:00" || response["status_code"] != "200" {
		t.Fatalf("wrong integration projection: %s", body)
	}
	ext := response["atlas"].(map[string]any)
	if ext["status"] != "verifying" || ext["principal_amount"] != float64(25000) || ext["service_fee"] != float64(125) {
		t.Fatalf("missing Atlas semantics: %s", body)
	}
	if len(response["actions"].([]any)) != 0 {
		t.Fatal("verifying must not advertise QR action")
	}
	for _, forbidden := range []string{"private-outlet", "private-contact", "fraud_status", "signature_key", "\"data\""} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("unexpected field %s", forbidden)
		}
	}
}

func TestIntegrationRepresentationAllLifecycleStates(t *testing.T) {
	at := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		internal, external string
		qr                 bool
	}{{"pending", "pending", true}, {"verifying", "pending", false}, {"success", "settlement", false}, {"expired", "expire", false}} {
		t.Run(tc.internal, func(t *testing.T) {
			p := payment.Payment{Status: tc.internal, Total: 25123, CreatedAt: at, ExpiresAt: at.Add(time.Minute), PaymentURL: "https://atlas.test/pay/token", ServerNow: at}
			if tc.internal == "success" {
				p.SettledAt = &at
			}
			r := payment.Represent(p, 200)
			if r.TransactionStatus != tc.external || (len(r.Actions) > 0) != tc.qr || (r.SettlementTime != "") != (tc.internal == "success") {
				t.Fatalf("wrong lifecycle: %+v", r)
			}
		})
	}
}
