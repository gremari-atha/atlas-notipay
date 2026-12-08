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
)

func serveAdmin(w http.ResponseWriter, r *http.Request, service *admin.Service, merchants *merchant.Service, requestID string, fail func(int, string, string)) bool {
	method := map[string]string{"/api/v1/admin/auth/login": "POST", "/api/v1/admin/auth/logout": "POST", "/api/v1/admin/dashboard": "GET", "/api/v1/admin/atlas-merchant": "GET"}[r.URL.Path]
	userID := ""
	userRestriction := false
	userCredits := false
	userConnections := false
	grantID := ""
	adjustmentID := ""
	purchaseID := ""
	batchID := ""
	batchAction := ""
	transactionID := ""
	for _, path := range []string{"/api/v1/admin/operations/connections", "/api/v1/admin/operations/jobs", "/api/v1/admin/audit", "/api/v1/admin/webhook-runs"} {
		if r.URL.Path == path {
			method = "GET"
		}
	}
	if r.URL.Path == "/api/v1/admin/atlas-connections" {
		method, userConnections = "GET", true
	}
	if r.URL.Path == "/api/v1/admin/transactions" {
		method = "GET"
	} else if id, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/transactions/"); ok && id != "" && !strings.Contains(id, "/") {
		method, transactionID = "GET", id
	}
	if r.URL.Path == "/api/v1/admin/users" {
		method = "GET"
	} else if rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/users/"); ok && strings.HasSuffix(rest, "/provider-connections") {
		id := strings.TrimSuffix(rest, "/provider-connections")
		if id != "" && !strings.Contains(id, "/") {
			method, userID, userConnections = "GET", id, true
		}
	} else if rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/users/"); ok && strings.HasSuffix(rest, "/credits") {
		id := strings.TrimSuffix(rest, "/credits")
		if id != "" && !strings.Contains(id, "/") {
			method, userID, userCredits = "GET", id, true
		}
	} else if rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/users/"); ok && strings.HasSuffix(rest, "/restrictions") {
		id := strings.TrimSuffix(rest, "/restrictions")
		if id != "" && !strings.Contains(id, "/") {
			method, userID, userRestriction = "POST", id, true
		}
	} else if id, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/users/"); ok && id != "" && !strings.Contains(id, "/") {
		method, userID = "GET", id
	}
	if r.URL.Path == "/api/v1/admin/credit-adjustments" {
		method = "POST"
	} else if id, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/credit-adjustments/"); ok && id != "" && !strings.Contains(id, "/") {
		method, adjustmentID = "GET", id
	}
	if r.URL.Path == "/api/v1/admin/credit-purchases" {
		method = "GET"
	} else if id, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/credit-purchases/"); ok && id != "" && !strings.Contains(id, "/") {
		method, purchaseID = "GET", id
	}
	if r.URL.Path == "/api/v1/admin/credit-grants" {
		method = "POST"
	} else if id, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/credit-grants/"); ok && id != "" && !strings.Contains(id, "/") {
		method, grantID = "GET", id
	}
	if r.URL.Path == "/api/v1/admin/credit-batches" {
		method = "POST"
		if r.Method == "GET" {
			method = "GET"
		}
	} else if rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/admin/credit-batches/"); ok {
		id, action, _ := strings.Cut(rest, "/")
		if id != "" && (action == "" || action == "recipients" || action == "resume") {
			method, batchID, batchAction = "GET", id, action
			if action == "resume" {
				method = "POST"
			}
		}
	}
	if r.URL.Path == "/api/v1/admin/atlas-merchant" && r.Method == "PUT" {
		method = "PUT"
	}
	if r.URL.Path == "/api/v1/admin/settings" {
		method = "GET"
		if r.Method == "PUT" {
			method = "PUT"
		}
	}
	if method == "" {
		return false
	}
	if r.Method != method {
		allow := method
		if r.URL.Path == "/api/v1/admin/atlas-merchant" || r.URL.Path == "/api/v1/admin/settings" {
			allow = "GET, PUT"
		}
		if r.URL.Path == "/api/v1/admin/credit-batches" {
			allow = "GET, POST"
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
	status := 200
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
		if userConnections {
			data, err = service.AtlasCandidates(ctx, opaque, merchants, userID, r.URL.Query().Get("after"))
		} else if r.URL.Path == "/api/v1/admin/operations/connections" {
			data, err = service.Connections(ctx, opaque, r.URL.Query())
		} else if r.URL.Path == "/api/v1/admin/operations/jobs" {
			data, err = service.Jobs(ctx, opaque, r.URL.Query())
		} else if r.URL.Path == "/api/v1/admin/audit" {
			data, err = service.Audit(ctx, opaque, r.URL.Query())
		} else if r.URL.Path == "/api/v1/admin/webhook-runs" {
			data, err = service.WebhookRuns(ctx, opaque, r.URL.Query())
		} else if r.URL.Path == "/api/v1/admin/transactions" {
			data, err = service.SearchTransactions(ctx, opaque, r.URL.Query())
		} else if transactionID != "" {
			data, err = service.InspectTransaction(ctx, opaque, transactionID)
		} else if r.URL.Path == "/api/v1/admin/settings" {
			if method == "GET" {
				data, err = service.ReadSettings(ctx, opaque)
			} else {
				var input admin.SettingsInput
				if decodeErr := decode(w, r, &input); decodeErr != nil {
					fields := map[string]string{}
					var invalidType *json.UnmarshalTypeError
					if errors.As(decodeErr, &invalidType) {
						fields[invalidType.Field] = "Tipe atau nilai tidak valid. Tarif wajib string decimal; durasi dan versi wajib integer yang dapat direpresentasikan."
					}
					w.WriteHeader(400)
					_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{"validation_error", "Kirim tarif decimal, durasi pembayaran, versi, dan alasan sebagai JSON.", requestID, fields}})
					return true
				}
				data, err = service.SaveSettings(ctx, opaque, input)
			}
		} else if r.URL.Path == "/api/v1/admin/credit-purchases" {
			data, err = service.SearchPurchases(ctx, opaque, r.URL.Query().Get("q"), r.URL.Query().Get("status"), r.URL.Query().Get("cursor"))
		} else if purchaseID != "" {
			data, err = service.ReadPurchase(ctx, opaque, purchaseID)
		} else if r.URL.Path == "/api/v1/admin/credit-adjustments" {
			var input admin.AdjustmentInput
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim delta integer bertanda, alasan, dan referensi sumber sebagai JSON.")
				return true
			}
			var created bool
			data, created, err = service.AdjustCredit(ctx, opaque, r.Header.Get("Idempotency-Key"), input)
			if created {
				status = 201
			}
		} else if adjustmentID != "" {
			data, err = service.ReadAdjustment(ctx, opaque, adjustmentID)
		} else if r.URL.Path == "/api/v1/admin/users" {
			data, err = service.SearchUsers(ctx, opaque, r.URL.Query().Get("q"), r.URL.Query().Get("cursor"))
		} else if userID != "" {
			if userCredits {
				data, err = service.UserCredits(ctx, opaque, userID, r.URL.Query())
			} else if userRestriction {
				var input admin.RestrictionInput
				if decode(w, r, &input) != nil {
					fail(400, "validation_error", "Kirim tindakan pembatasan dan alasan internal sebagai JSON.")
					return true
				}
				var created bool
				data, created, err = service.RestrictAccount(ctx, opaque, userID, r.Header.Get("Idempotency-Key"), input)
				if created {
					status = 201
				}
			} else {
				data, err = service.ReadUser(ctx, opaque, userID)
			}
		} else if r.URL.Path == "/api/v1/admin/credit-batches" {
			if method == "GET" {
				data, err = service.ListBatches(ctx, opaque, r.URL.Query().Get("cursor"))
			} else {
				var input admin.BatchInput
				if decodeLimit(w, r, &input, 160*1024) != nil {
					fail(400, "validation_error", "Kirim pilihan penerima, jumlah Kredit integer, alasan internal, dan pesan opsional sebagai JSON.")
					return true
				}
				var created bool
				data, created, err = service.CreateBatch(ctx, opaque, r.Header.Get("Idempotency-Key"), input)
				if created {
					status = 201
				}
			}
		} else if batchID != "" {
			if batchAction == "recipients" {
				data, err = service.BatchResults(ctx, opaque, batchID, r.URL.Query().Get("cursor"))
			} else if batchAction == "resume" {
				data, err = service.ResumeBatch(ctx, opaque, batchID)
			} else {
				data, err = service.ReadBatch(ctx, opaque, batchID)
			}
		} else if r.URL.Path == "/api/v1/admin/credit-grants" {
			var input admin.GrantInput
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim penerima, jumlah Kredit integer, alasan internal, dan pesan opsional sebagai JSON.")
				return true
			}
			var created bool
			data, created, err = service.GrantCredit(ctx, opaque, r.Header.Get("Idempotency-Key"), input)
			if created {
				status = 201
			}
		} else if grantID != "" {
			data, err = service.ReadGrant(ctx, opaque, grantID)
		} else if r.URL.Path == "/api/v1/admin/atlas-merchant" {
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
	w.WriteHeader(status)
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
