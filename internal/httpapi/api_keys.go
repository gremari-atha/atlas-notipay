package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"atlas-notipay/internal/identity"
)

func serveAPIKeys(w http.ResponseWriter, r *http.Request, accounts *identity.Service, requestID string, fail func(int, string, string)) bool {
	const base = "/api/v1/dashboard/api-keys"
	if r.URL.Path != base && !strings.HasPrefix(r.URL.Path, base+"/") {
		return false
	}
	id, revoke := "", false
	if r.URL.Path != base {
		id = strings.TrimPrefix(r.URL.Path, base+"/")
		id, revoke = strings.CutSuffix(id, "/revoke")
		if id == "" || strings.Contains(id, "/") {
			fail(404, "not_found", "API key tidak ditemukan.")
			return true
		}
	}
	allow := "GET"
	if id == "" {
		allow = "GET, POST"
	} else if revoke {
		allow = "POST"
	}
	if r.Method != "GET" && r.Method != "POST" || r.Method == "POST" && id != "" && !revoke || r.Method == "GET" && revoke {
		w.Header().Set("Allow", allow)
		fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
		return true
	}
	if r.Method == "POST" && (r.Header.Get("Origin") != accounts.Origin() || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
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
	if err == nil {
		err = identity.RequireDashboard(u, false)
	}
	var data any
	status := 200
	if err == nil {
		switch {
		case revoke:
			var input *struct{}
			if decode(w, r, &input) != nil || input == nil {
				fail(400, "validation_error", "Kirim objek JSON kosong untuk mencabut API key.")
				return true
			}
			data, err = accounts.RevokeAPIKey(ctx, u.ID, id)
		case r.Method == "POST":
			var input struct {
				Name string `json:"name"`
			}
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim nama API key sebagai JSON.")
				return true
			}
			data, err = accounts.CreateAPIKey(ctx, u, input.Name)
			status = 201
		default:
			var items []identity.APIKey
			items, err = accounts.ReadAPIKeys(ctx, u.ID, id, r.URL.Query().Get("after"))
			data = items
			if err == nil && id != "" {
				if len(items) == 0 {
					err = &identity.Error{Status: 404, Code: "not_found", Message: "API key tidak ditemukan."}
				} else {
					data = items[0]
				}
			}
		}
	}
	if err != nil {
		var domain *identity.Error
		if errors.As(err, &domain) {
			w.WriteHeader(domain.Status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{domain.Code, domain.Message, requestID, domain.Fields}})
		} else {
			fail(503, "database_unavailable", "API key belum tersedia. Muat ulang untuk memeriksa hasil sebelum mencoba lagi.")
		}
		return true
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	return true
}
