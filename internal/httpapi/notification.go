package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/notification"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func serveNotifications(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, accounts *identity.Service, requestID string, fail func(int, string, string)) bool {
	const base = "/api/v1/dashboard/notifications"
	if r.URL.Path != base && !strings.HasPrefix(r.URL.Path, base+"/") {
		return false
	}
	path := strings.TrimPrefix(r.URL.Path, base)
	id, singleRead := strings.CutSuffix(strings.TrimPrefix(path, "/"), "/read")
	singleRead = singleRead && id != "" && !strings.Contains(id, "/")
	method := http.MethodGet
	if path == "/read-all" || singleRead {
		method = http.MethodPost
	} else if path != "" && path != "/unread-count" {
		fail(404, "not_found", "Notifikasi tidak ditemukan.")
		return true
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
		return true
	}
	if method == http.MethodPost && (r.Header.Get("Origin") != accounts.Origin() || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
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
	if err == nil {
		switch {
		case method == http.MethodPost:
			var input *struct{}
			if decode(w, r, &input) != nil || input == nil {
				fail(400, "validation_error", "Kirim objek JSON kosong untuk menandai dibaca.")
				return true
			}
			if singleRead {
				err = notification.MarkRead(ctx, pool, u.ID, id)
			} else {
				err = notification.MarkAllRead(ctx, pool, u.ID)
			}
			data = map[string]bool{"marked_read": true}
		case path == "/unread-count":
			var count int64
			count, err = notification.Count(ctx, pool, u.ID)
			data = map[string]int64{"unread_count": count}
		default:
			unread := r.URL.Query().Get("unread")
			if unread != "" && unread != "true" && unread != "false" {
				fail(400, "validation_error", "Filter belum dibaca harus true atau false.")
				return true
			}
			data, err = notification.List(ctx, pool, u.ID, r.URL.Query().Get("cursor"), unread == "true")
		}
	}
	if err != nil {
		var domain *identity.Error
		switch {
		case errors.As(err, &domain):
			w.WriteHeader(domain.Status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{domain.Code, domain.Message, requestID, domain.Fields}})
		case errors.Is(err, notification.InvalidCursor):
			fail(400, "validation_error", "Cursor notifikasi tidak valid.")
		case errors.Is(err, pgx.ErrNoRows):
			fail(404, "not_found", "Notifikasi tidak ditemukan.")
		default:
			fail(503, "database_unavailable", "Notifikasi belum tersedia. Muat ulang untuk memeriksa hasil.")
		}
		return true
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	return true
}
