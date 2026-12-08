package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/credit"
	"atlas-notipay/internal/dashboard"
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/operations"
	"atlas-notipay/internal/payment"
	"github.com/jackc/pgx/v5/pgxpool"
)

type APIError struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestID string            `json:"request_id"`
	Fields    map[string]string `json:"fields,omitempty"`
}

func Handler(pool *pgxpool.Pool, mode, supportEmail string, accounts *identity.Service, merchants *merchant.Service, administrator *admin.Service, paymentServices ...*payment.Service) http.Handler {
	var payments *payment.Service
	if accounts != nil {
		payments = payment.New(pool, accounts.Origin(), nil)
	}
	if len(paymentServices) > 0 {
		payments = paymentServices[0]
	}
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
	accountMethods := map[string]string{
		"/api/v1/auth/register": "POST", "/api/v1/auth/login": "POST", "/api/v1/auth/me": "GET", "/api/v1/auth/verify": "POST",
		"/api/v1/credits": "GET", "/api/v1/dashboard": "GET", "/api/v1/onboarding": "GET",
		"/api/v1/auth/resend-verification": "POST", "/api/v1/auth/logout": "POST",
		"/api/v1/auth/forgot-password": "POST", "/api/v1/auth/reset-password": "POST",
		"/api/v1/auth/google/start": "POST", identity.GoogleCallbackPath: "GET",
		"/api/v1/dashboard/merchants": "GET", "/api/v1/dashboard/merchants/{id}": "GET", "/api/v1/provider-connections": "GET", "/api/v1/provider-connections/{id}": "GET",
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := rand.Text()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Request-ID", requestID)
		fail := func(status int, code, message string) {
			if r.URL.Path == "/api/v1/transactions" || strings.HasPrefix(r.URL.Path, "/api/v1/transactions/") || strings.HasPrefix(r.URL.Path, "/api/v1/orders/") {
				integrationError(w, status, code, message, requestID, nil)
				return
			}
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{Code: code, Message: message, RequestID: requestID}})
		}
		if mode == "api" && serveProviderAuth(w, r, accounts, administrator, merchants, requestID, fail) {
			return
		}
		if mode == "api" && administrator != nil && serveAdmin(w, r, administrator, merchants, requestID, fail) {
			return
		}
		if mode == "api" && accounts != nil && serveAPIKeys(w, r, accounts, requestID, fail) {
			return
		}
		if mode == "api" && accounts != nil && serveNotifications(w, r, pool, accounts, requestID, fail) {
			return
		}
		if mode == "api" && accounts != nil && serveCreditPurchases(w, r, accounts, payments, requestID, fail) {
			return
		}
		if mode == "api" && accounts != nil && serveIntegration(w, r, accounts, merchants, payments, requestID, fail) {
			return
		}
		if mode == "api" && accounts != nil && servePayments(w, r, accounts, payments, requestID, fail) {
			return
		}
		if mode == "api" && accounts != nil && serveMerchantMutations(w, r, accounts, merchants, requestID, fail) {
			return
		}
		path, resourceID := r.URL.Path, ""
		for _, resource := range []string{"/api/v1/dashboard/merchants/", "/api/v1/provider-connections/"} {
			if id, ok := strings.CutPrefix(path, resource); ok && id != "" && !strings.Contains(id, "/") {
				path = resource + "{id}"
				resourceID = id
				break
			}
		}
		if method, found := accountMethods[path]; mode == "api" && accounts != nil && found {
			if path == "/api/v1/onboarding" && r.Method == http.MethodPost {
				method = http.MethodPost
			}
			if r.Method != method {
				allow := method
				if path == "/api/v1/onboarding" {
					allow = "GET, POST"
				}
				if path == "/api/v1/dashboard/merchants" {
					allow = "GET, POST"
				}
				if path == "/api/v1/dashboard/merchants/{id}" {
					allow = "GET, PATCH"
				}
				w.Header().Set("Allow", allow)
				fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
				return
			}
			if method == http.MethodPost && (r.Header.Get("Origin") != accounts.Origin() || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
				fail(403, "origin_rejected", "Origin permintaan tidak diizinkan.")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			var data any
			var err error
			status := 200
			switch path {
			case "/api/v1/auth/forgot-password":
				var input struct {
					Email string `json:"email"`
				}
				if decode(w, r, &input) != nil {
					fail(400, "validation_error", "Kirim email sebagai JSON.")
					return
				}
				err = accounts.RequestPasswordReset(ctx, input.Email)
				data = map[string]bool{"reset_requested": true}
			case "/api/v1/auth/reset-password":
				var input struct {
					Token    string `json:"token"`
					Password string `json:"password"`
				}
				if decode(w, r, &input) != nil {
					fail(400, "validation_error", "Kirim token dan password baru sebagai JSON.")
					return
				}
				err = accounts.ResetPassword(ctx, input.Token, input.Password)
				data = map[string]any{"password_reset": true, "next_path": "/masuk"}
			case "/api/v1/auth/google/start":
				var authorizationURL, verifier string
				authorizationURL, verifier, err = accounts.StartGoogle(ctx)
				if err == nil {
					http.SetCookie(w, googleFlowCookie(accounts, verifier))
				}
				data = map[string]string{"authorization_url": authorizationURL}
			case identity.GoogleCallbackPath:
				w.Header().Set("Referrer-Policy", "no-referrer")
				cookie, _ := r.Cookie("atlas_google_flow")
				verifier := ""
				if cookie != nil {
					verifier = cookie.Value
				}
				http.SetCookie(w, googleFlowCookie(accounts, ""))
				var u identity.User
				var token string
				query, parseErr := url.ParseQuery(r.URL.RawQuery)
				if parseErr != nil || len(query["state"]) != 1 || len(query["code"]) > 1 || len(query["error"]) > 1 || (len(query["code"]) > 0 && len(query["error"]) > 0) {
					err = &identity.Error{Status: 400, Code: "google_callback_invalid"}
				} else {
					u, token, err = accounts.CompleteGoogle(ctx, query.Get("state"), verifier, query.Get("code"), query.Get("error"))
				}
				destination := u.NextPath
				if err != nil {
					code := "google_login_failed"
					var domain *identity.Error
					if errors.As(err, &domain) {
						code = domain.Code
					}
					destination = "/masuk?google_error=" + url.QueryEscape(code)
				} else {
					http.SetCookie(w, &http.Cookie{Name: "atlas_session", Value: token, Path: "/", MaxAge: int(identity.SessionLifetime.Seconds()), HttpOnly: true, Secure: accounts.SecureCookie(), SameSite: http.SameSiteLaxMode})
				}
				w.Header().Set("Location", accounts.Origin()+destination)
				w.WriteHeader(http.StatusSeeOther)
				return
			case "/api/v1/auth/logout":
				cookie, _ := r.Cookie("atlas_session")
				if cookie != nil {
					err = accounts.Logout(ctx, cookie.Value)
				}
				if err == nil {
					http.SetCookie(w, &http.Cookie{Name: "atlas_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: accounts.SecureCookie(), SameSite: http.SameSiteLaxMode})
				}
				data = map[string]bool{"logged_out": true}
			case "/api/v1/auth/verify":
				var input struct {
					Token string `json:"token"`
				}
				if decode(w, r, &input) != nil {
					fail(400, "validation_error", "Kirim token verifikasi sebagai JSON.")
					return
				}
				err = accounts.Verify(ctx, input.Token)
				data = map[string]any{"email_verified": true, "next_path": "/onboarding"}
			case "/api/v1/auth/me", "/api/v1/credits", "/api/v1/dashboard", "/api/v1/onboarding", "/api/v1/auth/resend-verification", "/api/v1/dashboard/merchants", "/api/v1/dashboard/merchants/{id}", "/api/v1/provider-connections", "/api/v1/provider-connections/{id}":
				cookie, _ := r.Cookie("atlas_session")
				token := ""
				if cookie != nil {
					token = cookie.Value
				}
				var u identity.User
				u, err = accounts.Authenticate(ctx, token)
				data = u
				if err == nil {
					switch path {
					case "/api/v1/dashboard/merchants", "/api/v1/dashboard/merchants/{id}":
						err = identity.RequireVerified(u)
						if err == nil {
							var items []merchant.Merchant
							items, err = merchants.ReadMerchants(ctx, u.ID, resourceID, r.URL.Query().Get("after"))
							data = items
							if err == nil && resourceID != "" {
								if len(items) == 0 {
									err = merchant.NotFound()
								} else {
									data = items[0]
								}
							}
						}
					case "/api/v1/provider-connections", "/api/v1/provider-connections/{id}":
						err = identity.RequireVerified(u)
						if err == nil {
							var items []merchant.Connection
							items, err = merchants.ReadConnections(ctx, u.ID, resourceID, r.URL.Query().Get("after"))
							data = items
							if err == nil && resourceID != "" {
								if len(items) == 0 {
									err = merchant.NotFound()
								} else {
									data = items[0]
								}
							}
						}
					case "/api/v1/auth/resend-verification":
						err = accounts.ResendVerification(ctx, u.ID)
						data = map[string]bool{"sent": true}
					case "/api/v1/credits":
						data, err = credit.Read(ctx, pool, u.ID)
					case "/api/v1/onboarding":
						err = identity.RequireVerified(u)
						if err == nil && method == "POST" {
							var input merchant.Input
							if decode(w, r, &input) != nil {
								fail(400, "validation_error", "Kirim satu objek JSON dengan rentang Kode unik berupa bilangan bulat.")
								return
							}
							data, err = merchants.CompleteOnboarding(ctx, u, input)
							status = 201
						}
					case "/api/v1/dashboard":
						err = identity.RequireDashboard(u, false)
						if err == nil {
							var items []merchant.Merchant
							var credits credit.History
							var recent []payment.Payment
							var summary dashboard.Summary
							items, err = merchants.ReadMerchants(ctx, u.ID, "", "")
							if err == nil {
								credits, err = credit.Read(ctx, pool, u.ID)
							}
							if err == nil {
								recent, err = payments.Recent(ctx, u.ID)
							}
							if err == nil {
								summary, err = dashboard.Read(ctx, pool, u.ID)
							}
							data = struct {
								User      identity.User       `json:"user"`
								Merchants []merchant.Merchant `json:"merchants"`
								Credits   credit.History      `json:"credits"`
								Payments  []payment.Payment   `json:"payments"`
								Summary   dashboard.Summary   `json:"summary"`
							}{u, items, credits, recent, summary}
						}
					}
				}
			default:
				var input struct {
					Email    string `json:"email"`
					Password string `json:"password"`
				}
				if decode(w, r, &input) != nil {
					fail(400, "validation_error", "Kirim satu objek JSON berisi email dan password.")
					return
				}
				var token string
				if r.URL.Path == "/api/v1/auth/register" {
					data, token, err = accounts.Register(ctx, input.Email, input.Password)
					status = 201
				} else {
					data, token, err = accounts.Login(ctx, input.Email, input.Password)
				}
				if token != "" {
					http.SetCookie(w, &http.Cookie{Name: "atlas_session", Value: token, Path: "/", MaxAge: int(identity.SessionLifetime.Seconds()), HttpOnly: true, Secure: accounts.SecureCookie(), SameSite: http.SameSiteLaxMode})
				}
			}
			if err != nil {
				var domain *identity.Error
				if errors.As(err, &domain) {
					w.WriteHeader(domain.Status)
					_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{domain.Code, domain.Message, requestID, domain.Fields}})
				} else {
					fail(503, "database_unavailable", "Layanan akun belum tersedia. Silakan coba lagi.")
				}
				return
			}
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
			return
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

func googleFlowCookie(accounts *identity.Service, verifier string) *http.Cookie {
	maxAge := int(identity.GoogleFlowLifetime.Seconds())
	if verifier == "" {
		maxAge = -1
	}
	return &http.Cookie{Name: "atlas_google_flow", Value: verifier, Path: identity.GoogleCallbackPath, MaxAge: maxAge, HttpOnly: true, Secure: accounts.SecureCookie(), SameSite: http.SameSiteLaxMode}
}

func decode(w http.ResponseWriter, r *http.Request, target any) error {
	return decodeLimit(w, r, target, 16384)
}

func decodeLimit(w http.ResponseWriter, r *http.Request, target any, limit int64) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return errors.New("JSON required")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return errors.New("one JSON value required")
	}
	return nil
}
