package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/providersession"
	"github.com/jackc/pgx/v5"
)

func serveProviderAuth(w http.ResponseWriter, r *http.Request, accounts *identity.Service, administrator *admin.Service, merchants *merchant.Service, requestID string, fail func(int, string, string)) bool {
	base := "/api/v1/provider-auth"
	isAdmin := strings.HasPrefix(r.URL.Path, "/api/v1/admin/provider-auth")
	if isAdmin {
		base = "/api/v1/admin/provider-auth"
	}
	if r.URL.Path != base && !strings.HasPrefix(r.URL.Path, base+"/") {
		return false
	}
	method := "POST"
	id, action := "", ""
	if tail, ok := strings.CutPrefix(r.URL.Path, base+"/"); ok {
		id, action, _ = strings.Cut(tail, "/")
		if id == "" || strings.Contains(action, "/") || (action != "" && action != "verify" && action != "select_merchant" && action != "select_store") {
			fail(404, "not_found", "Percobaan autentikasi tidak ditemukan.")
			return true
		}
		if action == "" {
			method = "GET"
		}
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
		return true
	}
	if merchants == nil {
		fail(503, "secrets_unconfigured", "Koneksi provider belum dikonfigurasi.")
		return true
	}
	origin := ""
	if accounts != nil {
		origin = accounts.Origin()
	}
	if isAdmin && administrator != nil {
		origin = administrator.Origin()
	}
	if method != "GET" && (r.Header.Get("Origin") != origin || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
		fail(403, "origin_rejected", "Origin permintaan tidak diizinkan.")
		return true
	}
	ctx, cancel := context.WithTimeout(r.Context(), 70*time.Second)
	defer cancel()
	userID := ""
	var err error
	var guard merchant.AuthGuard
	if isAdmin {
		if administrator == nil {
			fail(401, "admin_unauthorized", "Masuk sebagai Admin.")
			return true
		}
		token := ""
		if c, e := r.Cookie("atlas_admin_session"); e == nil {
			token = c.Value
		}
		_, err = administrator.ReadDashboard(ctx, token)
		guard = administrator.ProviderSessionGuard(token)
	} else {
		if accounts == nil {
			fail(401, "unauthenticated", "Masuk kembali.")
			return true
		}
		token := ""
		if c, e := r.Cookie("atlas_session"); e == nil {
			token = c.Value
		}
		var u identity.User
		u, err = accounts.Authenticate(ctx, token)
		if err == nil {
			err = identity.RequireVerified(u)
		}
		userID = u.ID
		guard = func(ctx context.Context, tx pgx.Tx) error {
			return identity.RevalidateCredential(ctx, tx, u, time.Now().UTC())
		}
	}
	var data merchant.AuthView
	if err == nil {
		if method == "GET" {
			data, err = merchants.ReadProviderAuth(ctx, userID, id)
		} else {
			var in providersession.Input
			limit := int64(16384)
			if id == "" {
				// Owner-browser reports are bounded separately at 256 KiB. Do not
				// relax the global JSON limit or the OTP/scope step limits.
				limit = 384 * 1024
			}
			if decodeLimit(w, r, &in, limit) != nil {
				fail(400, "validation_error", "Kirim tahap autentikasi provider sebagai JSON.")
				return true
			}
			if id == "" {
				data, err = merchants.StartProviderAuth(ctx, userID, r.Header.Get("Idempotency-Key"), in, guard)
			} else {
				data, err = merchants.StepProviderAuth(ctx, userID, id, action, in, guard)
			}
		}
	}
	if err != nil {
		var domain *identity.Error
		var ae *admin.Error
		if errors.As(err, &domain) {
			fail(domain.Status, domain.Code, domain.Message)
		} else if errors.As(err, &ae) {
			fail(ae.Status, ae.Code, ae.Message)
		} else {
			fail(503, "provider_auth_unavailable", "Status autentikasi belum dapat dipastikan. Muat ulang sebelum mencoba lagi.")
		}
		return true
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	return true
}
