package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/payment"
)

// Integration credentials never fall back to a browser session, even when both
// are presented. Dashboard configuration has a separate session-only namespace.
func serveIntegration(w http.ResponseWriter, r *http.Request, accounts *identity.Service, merchants *merchant.Service, payments *payment.Service, requestID string, fail func(int, string, string)) bool {
	const transactions = "/api/v1/transactions"
	isCollection := r.URL.Path == transactions
	isDetail := strings.HasPrefix(r.URL.Path, transactions+"/")
	isOrder := strings.HasPrefix(r.URL.Path, "/api/v1/orders/")
	if r.URL.Path != "/api/v1/merchants" && r.URL.Path != "/api/v1/credit-balance" && !isCollection && !isDetail && !isOrder {
		return false
	}
	transactionContract := isCollection || isDetail || isOrder
	if transactionContract {
		fail = func(status int, code, message string) { integrationError(w, status, code, message, requestID, nil) }
	}
	method := "GET"
	if isCollection && r.Method != "GET" {
		method = "POST"
	}
	if r.Method != method {
		allow := method
		if isCollection {
			allow = "GET, POST"
		}
		w.Header().Set("Allow", allow)
		fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
		return true
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	credential := strings.Fields(r.Header.Get("Authorization"))
	token := ""
	if len(r.Header.Values("Authorization")) == 1 && len(credential) == 2 && strings.EqualFold(credential[0], "Bearer") {
		token = credential[1]
	}
	u, err := accounts.AuthenticateAPIKey(ctx, token)
	if err == nil {
		err = identity.RequireDashboard(u, false)
	}
	var data any
	status := http.StatusOK
	if err == nil {
		if isCollection && method == "GET" {
			var page payment.Page
			page, err = payments.List(ctx, u.ID, r.URL.Query())
			items := make([]payment.Representation, 0, len(page.Items))
			for _, p := range page.Items {
				items = append(items, payment.Represent(p, 200))
			}
			data = map[string]any{"status_code": "200", "status_message": "Success, transactions are found", "items": items, "next_cursor": page.NextCursor}
		} else if isCollection {
			var input payment.Input
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim Merchant, Nominal pokok, dan mode sebagai JSON.")
				return true
			}
			var created bool
			var p payment.Payment
			p, created, err = payments.CreateIntegration(ctx, u, r.Header.Get("Idempotency-Key"), input)
			if created {
				status = http.StatusCreated
			}
			data = payment.Represent(p, status)
		} else if isOrder {
			id, ok := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/orders/"), "/status")
			if !ok || id == "" || strings.Contains(id, "/") {
				fail(404, "not_found", "Pembayaran tidak ditemukan.")
				return true
			}
			var p payment.Payment
			p, err = payments.ReadOrder(ctx, u.ID, id)
			data = payment.Represent(p, 200)
		} else if isDetail {
			var p payment.Payment
			p, err = payments.Read(ctx, u.ID, strings.TrimPrefix(r.URL.Path, transactions+"/"))
			data = payment.Represent(p, 200)
		} else if r.URL.Path == "/api/v1/credit-balance" {
			data = struct {
				Balance int64 `json:"balance"`
			}{u.CreditBalance}
		} else {
			var items []merchant.Merchant
			items, err = merchants.ReadMerchants(ctx, u.ID, "", r.URL.Query().Get("after"))
			public := make([]integrationMerchant, 0, len(items))
			for _, item := range items {
				public = append(public, integrationMerchant{item.ID, item.Code, item.Name, item.ConfigurationReady, item.UnreadyReason})
			}
			data = public
		}
	}
	if err != nil {
		var domain *identity.Error
		if errors.As(err, &domain) {
			if domain.Status == 401 {
				w.Header().Set("WWW-Authenticate", "Bearer")
			}
			if transactionContract {
				integrationError(w, domain.Status, domain.Code, domain.Message, requestID, domain.Fields)
			} else {
				w.WriteHeader(domain.Status)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{domain.Code, domain.Message, requestID, domain.Fields}})
			}
		} else {
			fail(503, "database_unavailable", "Data integrasi belum tersedia. Silakan coba lagi.")
		}
		return true
	}
	w.WriteHeader(status)
	if transactionContract {
		_ = json.NewEncoder(w).Encode(data)
	} else {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}
	return true
}

func integrationError(w http.ResponseWriter, status int, code, message, requestID string, fields map[string]string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"status_code": strconv.Itoa(status), "status_message": message, "error_messages": []string{message}, "request_id": requestID, "atlas": map[string]any{"error_code": code, "fields": fields}})
}

type integrationMerchant struct {
	ID                 string `json:"id"`
	Code               string `json:"code"`
	Name               string `json:"name"`
	ConfigurationReady bool   `json:"configuration_ready"`
	UnreadyReason      string `json:"unready_reason"`
}
