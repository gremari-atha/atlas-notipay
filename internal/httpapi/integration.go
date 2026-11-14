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
)

// Integration credentials never fall back to a browser session, even when both
// are presented. Dashboard configuration has a separate session-only namespace.
func serveIntegration(w http.ResponseWriter, r *http.Request, accounts *identity.Service, merchants *merchant.Service, requestID string, fail func(int, string, string)) bool {
	if r.URL.Path != "/api/v1/merchants" && r.URL.Path != "/api/v1/credit-balance" {
		return false
	}
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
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
	if err == nil {
		if r.URL.Path == "/api/v1/credit-balance" {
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
