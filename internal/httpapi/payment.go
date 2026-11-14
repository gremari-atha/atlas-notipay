package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"strings"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/payment"
	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

func servePayments(w http.ResponseWriter, r *http.Request, accounts *identity.Service, payments *payment.Service, requestID string, fail func(int, string, string)) bool {
	const base = "/api/v1/dashboard/transactions"
	const publicBase = "/api/v1/public/payments/"
	isPublic := strings.HasPrefix(r.URL.Path, publicBase)
	if r.URL.Path != base && !strings.HasPrefix(r.URL.Path, base+"/") && !isPublic {
		return false
	}
	method := "GET"
	replayPayment, replayEvent := "", ""
	if tail, ok := strings.CutPrefix(r.URL.Path, base+"/"); ok {
		parts := strings.Split(tail, "/")
		if len(parts) == 4 && parts[0] != "" && parts[1] == "events" && parts[2] != "" && parts[3] == "replay" {
			method, replayPayment, replayEvent = "POST", parts[0], parts[2]
		}
	}
	if r.URL.Path == base && r.Method != "GET" {
		method = "POST"
	}
	if r.Method != method {
		allow := method
		if r.URL.Path == base {
			allow = "GET, POST"
		}
		w.Header().Set("Allow", allow)
		fail(405, "method_not_allowed", "Metode HTTP tidak didukung.")
		return true
	}
	if method == "POST" && (r.Header.Get("Origin") != accounts.Origin() || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
		fail(403, "origin_rejected", "Origin permintaan tidak diizinkan.")
		return true
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	token := ""
	if cookie, err := r.Cookie("atlas_session"); err == nil {
		token = cookie.Value
	}
	var u identity.User
	var err error
	if !isPublic {
		u, err = accounts.Authenticate(ctx, token)
	}
	var data any
	status := 200
	if err == nil && !isPublic {
		err = identity.RequireDashboard(u, false)
	}
	if err == nil {
		if isPublic {
			w.Header().Set("Referrer-Policy", "no-referrer")
			publicToken := strings.TrimPrefix(r.URL.Path, publicBase)
			imageToken, isImage := strings.CutSuffix(publicToken, "/qris.png")
			if isImage {
				publicToken = imageToken
			}
			var public payment.PublicPayment
			public, err = payments.Public(ctx, publicToken)
			data = public
			if err == nil && isImage {
				if public.QRISPayload == "" {
					fail(410, "payment_deadline_passed", "QRIS tidak lagi ditampilkan setelah tenggat pembayaran.")
					return true
				}
				var content []byte
				content, err = qrisImage(public.QRISPayload)
				if err == nil {
					w.Header().Set("Content-Type", "image/png")
					w.WriteHeader(200)
					_, _ = w.Write(content)
					return true
				}
			}
		} else if r.URL.Path == base && method == "GET" {
			data, err = payments.List(ctx, u.ID, r.URL.Query())
		} else if replayEvent != "" {
			var created bool
			data, created, err = payments.ReplayWebhook(ctx, u, replayPayment, replayEvent, r.Header.Get("Idempotency-Key"))
			if created {
				status = 201
			}
		} else if method == "POST" {
			var input payment.Input
			if decode(w, r, &input) != nil {
				fail(400, "validation_error", "Kirim Merchant dan Nominal pokok sebagai JSON.")
				return true
			}
			var created bool
			data, created, err = payments.Create(ctx, u, r.Header.Get("Idempotency-Key"), input)
			if created {
				status = 201
			}
		} else {
			id := strings.TrimPrefix(r.URL.Path, base+"/")
			if eventID, ok := strings.CutSuffix(id, "/events"); ok {
				data, err = payments.Events(ctx, u.ID, eventID)
			} else {
				data, err = payments.Read(ctx, u.ID, id)
			}
		}
	}
	if err != nil {
		var domain *identity.Error
		if errors.As(err, &domain) {
			w.WriteHeader(domain.Status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": APIError{domain.Code, domain.Message, requestID, domain.Fields}})
		} else {
			fail(503, "database_unavailable", "Pembayaran belum tersedia. Coba lagi dengan key yang sama.")
		}
		return true
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	return true
}

func qrisImage(payload string) ([]byte, error) {
	code, err := qr.Encode(payload, qr.M, qr.Auto)
	if err != nil {
		return nil, err
	}
	side := code.Bounds().Dx() * 4
	code, err = barcode.Scale(code, side, side)
	if err != nil {
		return nil, err
	}
	// Four-module white quiet zone is part of the image, not theme-dependent CSS.
	canvas := image.NewRGBA(image.Rect(0, 0, side+32, side+32))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(canvas, image.Rect(16, 16, side+16, side+16), code, image.Point{}, draw.Src)
	var buf bytes.Buffer
	err = png.Encode(&buf, canvas)
	return buf.Bytes(), err
}
