package payment

import (
	"atlas-notipay/internal/webhook"
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
)

// Recent is a bounded dashboard preview. Integration filtering/cursor pagination
// is a separate interface; this read never scans the entire payment history.
func (s *Service) Recent(ctx context.Context, userID string) ([]Payment, error) {
	rows, err := s.pool.Query(ctx, `SELECT snapshot,status,status_version FROM payment_details WHERE user_id=$1 ORDER BY created_at DESC,id DESC LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Payment{}
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return nil, err
		}
		p.ServerNow = s.now().UTC()
		items = append(items, p)
	}
	return items, rows.Err()
}

// PublicPayment is deliberately separate from the private snapshot/event DTO.
// New private fields cannot silently become public through struct embedding.
type PublicPayment struct {
	Kind           string    `json:"kind"`
	MerchantName   string    `json:"merchant_name"`
	Description    string    `json:"description"`
	WhatsApp       string    `json:"whatsapp"`
	Amount         int64     `json:"amount"`
	UniqueCode     int64     `json:"unique_code"`
	Total          int64     `json:"total"`
	QRISPayload    string    `json:"qris_payload"`
	CreatedAt      time.Time `json:"created_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	CheckingEndsAt time.Time `json:"checking_ends_at"`
	Status         string    `json:"status"`
	StatusVersion  int       `json:"status_version"`
	ServerNow      time.Time `json:"server_now"`
	ReturnURL      string    `json:"return_url,omitempty"`
}

func (s *Service) Public(ctx context.Context, token string) (PublicPayment, error) {
	p, err := scan(s.pool.QueryRow(ctx, `SELECT snapshot,status,status_version FROM payments WHERE public_token=$1`, token))
	if err != nil {
		return PublicPayment{}, err
	}
	now := s.now().UTC()
	qris := ""
	if p.Status == "pending" && now.Before(p.ExpiresAt) {
		qris = p.QRISPayload
	}
	public := PublicPayment{
		Kind:         p.Kind,
		MerchantName: p.MerchantName, Description: p.Description, WhatsApp: p.WhatsApp,
		Amount: p.Amount, UniqueCode: p.UniqueCode, Total: p.Total, QRISPayload: qris,
		CreatedAt: p.CreatedAt, ExpiresAt: p.ExpiresAt, CheckingEndsAt: p.CheckingEndsAt,
		Status: p.Status, StatusVersion: p.StatusVersion, ServerNow: now,
	}
	if p.CallbackURL != "" && (p.Status == "success" || p.Status == "expired") {
		// Only navigation hints are public. Never append private metadata, reference
		// or credentials, and replace caller-supplied hints instead of duplicating.
		u, err := url.Parse(p.CallbackURL)
		if err != nil {
			return PublicPayment{}, err
		}
		query := u.Query()
		query.Set("transaction_id", p.ID)
		query.Set("status", p.Status)
		u.RawQuery = query.Encode()
		public.ReturnURL = u.String()
	}
	return public, nil
}

type Event struct {
	ID                string        `json:"id"`
	StatusVersion     int           `json:"status_version"`
	OccurredAt        time.Time     `json:"occurred_at"`
	Body              string        `json:"body"`
	DeliveryRuns      int           `json:"delivery_runs"`
	Runs              []webhook.Run `json:"runs"`
	WebhookConfigured bool          `json:"webhook_configured"`
}

func (s *Service) Events(ctx context.Context, userID, id string) ([]Event, error) {
	var configured bool
	err := s.pool.QueryRow(ctx, `SELECT m.webhook_url<>'' AND octet_length(m.webhook_secret_encrypted)>1 FROM payments p JOIN merchants m ON m.id=p.merchant_id WHERE p.id=$1 AND p.user_id=$2`, id, userID).Scan(&configured)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT e.id,e.status_version,e.occurred_at,e.body,(SELECT count(*) FROM webhook_runs r WHERE r.event_id=e.id) FROM payment_events e WHERE e.payment_id=$1 ORDER BY e.status_version`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Event{}
	for rows.Next() {
		var e Event
		e.WebhookConfigured = configured
		if err := rows.Scan(&e.ID, &e.StatusVersion, &e.OccurredAt, &e.Body, &e.DeliveryRuns); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range items {
		items[i].Runs, err = webhook.History(ctx, s.pool, items[i].ID, s.now().UTC())
		if err != nil {
			return nil, err
		}
	}
	return items, nil
}
