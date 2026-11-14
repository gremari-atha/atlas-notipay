package httpapi

import (
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/payment"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

func serveCreditPurchases(w http.ResponseWriter, r *http.Request, accounts *identity.Service, payments *payment.Service, requestID string, fail func(int, string, string)) bool {
	if r.URL.Path != "/api/v1/dashboard/credit-purchases" {
		return false
	}
	if r.Method != "GET" && r.Method != "POST" {
		w.Header().Set("Allow", "GET, POST")
		fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
		return true
	}
	if r.Method == "POST" && (r.Header.Get("Origin") != accounts.Origin() || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
		fail(403, "origin_rejected", "Origin permintaan tidak diizinkan.")
		return true
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	opaque := ""
	if c, err := r.Cookie("atlas_session"); err == nil {
		opaque = c.Value
	}
	u, err := accounts.Authenticate(ctx, opaque)
	if err == nil {
		err = identity.RequireDashboard(u, false)
	}
	var data any
	status := 200
	if err == nil && r.Method == "POST" {
		var input struct {
			Amount int64 `json:"amount"`
		}
		if decode(w, r, &input) != nil {
			fail(400, "validation_error", "Kirim Nominal pokok bulat sebagai JSON.")
			return true
		}
		var created bool
		data, created, err = payments.CreatePurchase(ctx, u, r.Header.Get("Idempotency-Key"), input.Amount)
		if created {
			status = 201
		}
	} else if err == nil {
		var available payment.PurchaseAvailability
		available, err = payments.PurchaseAvailability(ctx)
		if err == nil {
			query := r.URL.Query()
			query.Set("kind", "credit_purchase")
			var history payment.Page
			history, err = payments.List(ctx, u.ID, query)
			data = struct {
				payment.PurchaseAvailability
				History payment.Page `json:"history"`
			}{available, history}
		}
	}
	if err != nil {
		var domain *identity.Error
		if errors.As(err, &domain) {
			w.WriteHeader(domain.Status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{domain.Code, domain.Message, requestID, domain.Fields}})
		} else {
			fail(503, "database_unavailable", "Pembelian Kredit belum tersedia. Coba lagi dengan key yang sama.")
		}
		return true
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	return true
}
