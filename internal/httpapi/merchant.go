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

func serveMerchantMutations(w http.ResponseWriter, r *http.Request, accounts *identity.Service, merchants *merchant.Service, requestID string, fail func(int, string, string)) bool {
	method, operation, id := "", "", ""
	if r.URL.Path == "/api/v1/dashboard/merchants" && r.Method == "POST" {
		method, operation = "POST", "create"
	}
	if tail, ok := strings.CutPrefix(r.URL.Path, "/api/v1/dashboard/merchants/"); ok {
		if merchantID, ok := strings.CutSuffix(tail, "/archive"); ok && merchantID != "" && !strings.Contains(merchantID, "/") {
			method, operation, id = "POST", "archive", merchantID
		} else if merchantID, ok := strings.CutSuffix(tail, "/webhook-secret"); ok && merchantID != "" && !strings.Contains(merchantID, "/") {
			method, operation, id = "POST", "webhook_secret", merchantID
		} else if tail != "" && !strings.Contains(tail, "/") && r.Method == "PATCH" {
			method, operation, id = "PATCH", "update", tail
		}
	}
	if tail, ok := strings.CutPrefix(r.URL.Path, "/api/v1/provider-connections/"); ok {
		if connectionID, ok := strings.CutSuffix(tail, "/token"); ok && connectionID != "" && !strings.Contains(connectionID, "/") {
			method, operation, id = "POST", "token", connectionID
		}
	}
	if operation == "" {
		return false
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
		return true
	}
	if r.Header.Get("Origin") != accounts.Origin() || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		fail(403, "origin_rejected", "Origin permintaan tidak diizinkan.")
		return true
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	token := ""
	if cookie, err := r.Cookie("atlas_session"); err == nil {
		token = cookie.Value
	}
	u, err := accounts.Authenticate(ctx, token)
	var data any
	if err == nil {
		err = identity.RequireDashboard(u, false)
	}
	if err == nil {
		switch operation {
		case "create":
			var input merchant.Input
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim konfigurasi Merchant sebagai JSON.")
				return true
			}
			data, err = merchants.Create(ctx, u, input)
		case "update":
			var input merchant.UpdateInput
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim perubahan Merchant sebagai JSON.")
				return true
			}
			data, err = merchants.Update(ctx, u, id, input)
		case "archive":
			data, err = merchants.Archive(ctx, u, id)
		case "webhook_secret":
			data, err = merchants.RotateWebhookSecret(ctx, u, id)
		case "token":
			var input merchant.TokenInput
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim token dan konfirmasi akun yang sama sebagai JSON.")
				return true
			}
			data, err = merchants.RotateToken(ctx, u, id, input)
		}
	}
	if err != nil {
		var domain *identity.Error
		if errors.As(err, &domain) {
			w.WriteHeader(domain.Status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{domain.Code, domain.Message, requestID, domain.Fields}})
		} else {
			fail(503, "database_unavailable", "Konfigurasi belum tersimpan. Muat ulang untuk memeriksa hasil.")
		}
		return true
	}
	status := 200
	if operation == "create" {
		status = 201
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	return true
}
