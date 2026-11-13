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
	prefix := "/api"
	state := "ready"
	if mode == "worker" {
		prefix = ""
		state = "idle"
	}
	// Register each path and its behavior together; the common HTTP wrapper owns
	// methods, errors, request identifiers, and serialization for every endpoint.
	routes := map[string]func(context.Context) (any, error){
		prefix + "/health/live": func(context.Context) (any, error) {
			return map[string]string{"status": "alive", "service": mode}, nil
		},
		prefix + "/health/ready": func(ctx context.Context) (any, error) {
			if _, err := operations.ReadSettings(ctx, pool); err != nil {
				return nil, err
			}
			return map[string]string{"status": state, "service": mode, "database": "ready"}, nil
		},
	}
	if mode == "api" {
		routes["/api/v1/public/settings"] = func(ctx context.Context) (any, error) {
			settings, err := operations.ReadSettings(ctx, pool)
			return struct {
				operations.Settings
				SupportEmail string `json:"support_email,omitempty"`
			}{settings, supportEmail}, err
		}
	}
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
		endpoint, found := routes[r.URL.Path]
		if !found {
			fail(404, "not_found", "Endpoint tidak ditemukan.")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		data, err := endpoint(ctx)
		if err != nil {
			fail(503, "database_unavailable", "Konfigurasi layanan belum tersedia. Silakan coba lagi.")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	})
}
