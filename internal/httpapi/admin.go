package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
)

func serveAdmin(w http.ResponseWriter, r *http.Request, service *admin.Service, merchants *merchant.Service, requestID string, fail func(int, string, string)) bool {
	method := map[string]string{"/api/v1/admin/auth/login": "POST", "/api/v1/admin/auth/logout": "POST", "/api/v1/admin/dashboard": "GET", "/api/v1/admin/atlas-merchant": "GET"}[r.URL.Path]
	if r.URL.Path == "/api/v1/admin/atlas-merchant" && r.Method == "PUT" {
		method = "PUT"
	}
	if method == "" {
		return false
	}
	if r.Method != method {
		allow := method
		if r.URL.Path == "/api/v1/admin/atlas-merchant" {
			allow = "GET, PUT"
		}
		w.Header().Set("Allow", allow)
		fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
		return true
	}
	if method != "GET" && (r.Header.Get("Origin") != service.Origin() || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
		fail(403, "origin_rejected", "Origin permintaan tidak diizinkan.")
		return true
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	var data any
	var err error
	if r.URL.Path == "/api/v1/admin/auth/login" {
		var input struct {
			Token string `json:"token"`
			Code  string `json:"code"`
		}
		if decode(w, r, &input) != nil {
			fail(400, "validation_error", "Kirim token Admin dan kode TOTP sebagai JSON.")
			return true
		}
		var opaque string
		data, opaque, err = service.Login(ctx, input.Token, input.Code)
		if err == nil {
			http.SetCookie(w, adminCookie(service, opaque))
		}
	} else {
		cookie, _ := r.Cookie("atlas_admin_session")
		opaque := ""
		if cookie != nil {
			opaque = cookie.Value
		}
		if r.URL.Path == "/api/v1/admin/atlas-merchant" {
			if method == "GET" {
				data, err = service.ReadAtlas(ctx, opaque, merchants)
			} else {
				var input merchant.AtlasInput
				if decode(w, r, &input) != nil {
					fail(400, "validation_error", "Kirim konfigurasi Merchant Atlas sebagai JSON.")
					return true
				}
				data, err = service.SaveAtlas(ctx, opaque, merchants, input)
			}
		} else if r.URL.Path == "/api/v1/admin/auth/logout" {
			err = service.Logout(ctx, opaque)
			if err == nil {
				http.SetCookie(w, adminCookie(service, ""))
			}
			data = map[string]bool{"logged_out": true}
		} else {
			data, err = service.ReadDashboard(ctx, opaque)
		}
	}
	if err != nil {
		var domain *admin.Error
		if errors.As(err, &domain) {
			fail(domain.Status, domain.Code, domain.Message)
		} else {
			var validation *identity.Error
			if errors.As(err, &validation) {
				w.WriteHeader(validation.Status)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{validation.Code, validation.Message, requestID, validation.Fields}})
			} else {
				fail(503, "admin_unavailable", "Layanan Admin belum tersedia. Silakan coba lagi.")
			}
		}
		return true
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	return true
}

func adminCookie(service *admin.Service, opaque string) *http.Cookie {
	maxAge := int(admin.SessionLifetime.Seconds())
	if opaque == "" {
		maxAge = -1
	}
	return &http.Cookie{Name: "atlas_admin_session", Value: opaque, Path: "/", MaxAge: maxAge, HttpOnly: true, Secure: service.SecureCookie(), SameSite: http.SameSiteLaxMode}
}
