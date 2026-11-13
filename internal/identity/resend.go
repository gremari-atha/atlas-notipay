package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

// Resend is the production email transport. Endpoint is injectable only by the
// operator/harness; never by an HTTP caller. Empty credentials never fake success.
type Resend struct {
	APIKey, From, Endpoint string
}

func (s Resend) SendVerification(ctx context.Context, email, link, operation string) error {
	if s.APIKey == "" || s.From == "" {
		return errors.New("email is not configured")
	}
	endpoint := s.Endpoint
	if endpoint == "" {
		endpoint = "https://api.resend.com/emails"
	}
	body, err := json.Marshal(map[string]any{"from": s.From, "to": []string{email}, "subject": "Verifikasi email Atlas Notipay", "text": "Verifikasi email Anda melalui tautan berikut (berlaku 24 jam):\n" + link + "\n\nBonus 1.000 Kredit diberikan satu kali setelah verifikasi. Jika Anda tidak mendaftar, abaikan pesan ini."})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Idempotency-Key", operation)
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("email transport failed")
	}
	defer res.Body.Close()
	var result struct {
		ID string `json:"id"`
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 || json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&result) != nil || result.ID == "" {
		return errors.New("email delivery was not accepted")
	}
	return nil
}
