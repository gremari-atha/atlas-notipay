package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"time"

	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5/pgxpool"
)

type APIError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

func Handler(pool *pgxpool.Pool, mode, supportEmail string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := rand.Text()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Request-ID", requestID)
		fail := func(status int, code, message string) {
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{code, message, requestID}})
		}
		prefix := "/api"
		if mode == "worker" {
			prefix = ""
		}
		path := r.URL.Path
		known := path == prefix+"/health/live" || path == prefix+"/health/ready" || (mode == "api" && path == "/api/v1/public/settings")
		if !known {
			fail(404, "not_found", "Endpoint tidak ditemukan.")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
			return
		}
		if path == prefix+"/health/live" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"status": "alive", "service": mode}})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		settings, err := operations.ReadSettings(ctx, pool)
		if err != nil {
			fail(503, "database_unavailable", "Konfigurasi layanan belum tersedia. Silakan coba lagi.")
			return
		}
		if path == prefix+"/health/ready" {
			state := "ready"
			if mode == "worker" {
				state = "idle"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"status": state, "service": mode, "database": "ready"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": struct {
			operations.Settings
			SupportEmail string `json:"support_email,omitempty"`
		}{settings, supportEmail}})
	})
}
