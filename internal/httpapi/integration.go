package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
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
	if r.URL.Path != "/api/v1/merchants" && r.URL.Path != "/api/v1/credit-balance" && !isCollection && !isDetail {
		return false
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
			data, err = payments.List(ctx, u.ID, r.URL.Query())
		} else if isCollection {
			var input payment.Input
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim Merchant, Nominal pokok, dan mode sebagai JSON.")
				return true
			}
			var created bool
			data, created, err = payments.CreateIntegration(ctx, u, r.Header.Get("Idempotency-Key"), input)
			if created {
				status = http.StatusCreated
			}
		} else if isDetail {
			data, err = payments.Read(ctx, u.ID, strings.TrimPrefix(r.URL.Path, transactions+"/"))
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
			w.WriteHeader(domain.Status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{domain.Code, domain.Message, requestID, domain.Fields}})
		} else {
			fail(503, "database_unavailable", "Data integrasi belum tersedia. Silakan coba lagi.")
		}
		return true
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	return true
}

type integrationMerchant struct {
	ID                 string `json:"id"`
	Code               string `json:"code"`
	Name               string `json:"name"`
	ConfigurationReady bool   `json:"configuration_ready"`
	UnreadyReason      string `json:"unready_reason"`
}
