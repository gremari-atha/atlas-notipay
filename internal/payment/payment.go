// Package payment owns payment creation, immutable snapshots, amount allocation,
// lifecycle transitions and their atomic events/work. Provider I/O is isolated
// in Worker, outside the database transaction that applies normalized results.
package payment

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/provider"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool   *pgxpool.Pool
	origin string
	now    func() time.Time
}

func New(pool *pgxpool.Pool, origin string, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{pool, strings.TrimSuffix(origin, "/"), now}
}

type Input struct {
	OrderID      string          `json:"order_id,omitempty"`
	MerchantCode string          `json:"merchant_code"`
	Amount       int64           `json:"amount"`
	Description  string          `json:"description"`
	Mode         string          `json:"mode,omitempty"`
	CallbackURL  string          `json:"callback_url,omitempty"`
	ReferenceID  string          `json:"reference_id,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
}

type Payment struct {
	ID                   string               `json:"id"`
	OrderID              string               `json:"order_id,omitempty"`
	MerchantID           string               `json:"merchant_id,omitempty"`
	Provider             string               `json:"provider,omitempty"`
	SettledAt            *time.Time           `json:"settled_at,omitempty"`
	Kind                 string               `json:"kind"`
	MerchantCode         string               `json:"merchant_code"`
	MerchantName         string               `json:"merchant_name"`
	WhatsApp             string               `json:"whatsapp"`
	OutletFilter         string               `json:"outlet_filter"`
	Mode                 string               `json:"mode"`
	Description          string               `json:"description"`
	CallbackURL          string               `json:"callback_url,omitempty"`
	ReferenceID          string               `json:"reference_id"`
	Metadata             json.RawMessage      `json:"metadata,omitempty"`
	Amount               int64                `json:"amount"`
	UniqueCode           int64                `json:"unique_code"`
	Total                int64                `json:"total"`
	RatePercent          string               `json:"rate_percent"`
	SettingsVersion      int64                `json:"settings_version,omitzero"`
	PaymentExpirySeconds int                  `json:"payment_expiry_seconds,omitzero"`
	Fee                  int64                `json:"fee"`
	QRISPayload          string               `json:"qris_payload"`
	PaymentURL           string               `json:"payment_url"`
	CreatedAt            time.Time            `json:"created_at"`
	ExpiresAt            time.Time            `json:"expires_at"`
	CheckingEndsAt       time.Time            `json:"checking_ends_at"`
	Status               string               `json:"status"`
	StatusVersion        int                  `json:"status_version"`
	ServerNow            time.Time            `json:"server_now,omitzero"`
	ProviderEvidence     *provider.Record     `json:"provider_evidence,omitempty"`
	Connection           *merchant.Connection `json:"connection,omitempty"`
	CreditAdjustment     *PurchaseResolution  `json:"credit_adjustment,omitempty"`
}

type PurchaseResolution struct {
	ID        string    `json:"id"`
	Delta     int64     `json:"delta"`
	LedgerID  string    `json:"ledger_id"`
	CreatedAt time.Time `json:"created_at"`
}

func failure(status int, code, message string) error {
	return &identity.Error{Status: status, Code: code, Message: message}
}
func notFound() error { return failure(404, "not_found", "Pembayaran tidak ditemukan.") }

func scan(row pgx.Row) (Payment, error) {
	var p Payment
	var snapshot []byte
	var status string
	var version int
	if err := row.Scan(&snapshot, &status, &version); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return p, notFound()
		}
		return p, err
	}
	if err := json.Unmarshal(snapshot, &p); err != nil {
		return p, err
	}
	if p.Kind == "" {
		p.Kind = "payment"
	}
	p.Status, p.StatusVersion = status, version
	return p, nil
}

func (s *Service) Read(ctx context.Context, userID, id string) (Payment, error) {
	p, err := scan(s.pool.QueryRow(ctx, `SELECT snapshot,status,status_version FROM payment_details WHERE id=$1 AND user_id=$2`, id, userID))
	p.ServerNow = s.now().UTC()
	return p, err
}

func (s *Service) ReadOrder(ctx context.Context, userID, orderID string) (Payment, error) {
	var id string
	err := s.pool.QueryRow(ctx, `SELECT id FROM payments WHERE user_id=$1 AND snapshot->>'order_id'=$2`, userID, orderID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, notFound()
	}
	if err != nil {
		return Payment{}, err
	}
	return s.Read(ctx, userID, id)
}

func (s *Service) Create(ctx context.Context, user identity.User, key string, input Input) (Payment, bool, error) {
	return s.create(ctx, user, key, input, "payment")
}

func (s *Service) CreatePurchase(ctx context.Context, user identity.User, key string, amount int64) (Payment, bool, error) {
	if amount < 10000 || amount > 5000000 || amount%1000 != 0 {
		return Payment{}, false, &identity.Error{Status: 400, Code: "validation_error", Message: "Nominal pokok pembelian Kredit Rp10.000–Rp5.000.000 dalam kelipatan Rp1.000.", Fields: map[string]string{"amount": "Isi Rp10.000–Rp5.000.000, kelipatan Rp1.000."}}
	}
	return s.create(ctx, user, key, Input{Amount: amount, Description: "Pembelian Kredit", Mode: "payment_page"}, "credit_purchase")
}

func (s *Service) create(ctx context.Context, user identity.User, key string, input Input, kind string) (Payment, bool, error) {
	var p Payment
	p.Kind = kind
	operation := "create_payment"
	if kind == "credit_purchase" {
		operation = "credit_purchase"
	}
	if err := identity.RequireDashboard(user, false); err != nil {
		return p, false, err
	}
	if input.Mode == "" {
		input.Mode = "payment_page"
	}
	if err := input.validateAndNormalize(); err != nil {
		return p, false, err
	}
	// An omitted dashboard mode already meant payment_page before integration
	// modes existed. Keep that canonical intent compatible with persisted keys.
	canonical := input
	if canonical.Mode == "payment_page" {
		canonical.Mode = ""
	}
	intent, err := json.Marshal(canonical)
	if err != nil {
		return p, false, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return p, false, err
	}
	defer tx.Rollback(context.Background())
	if err = merchant.LockAtlasSource(ctx, tx, false); err != nil {
		return p, false, err
	}
	// One owner/operation serializes both first creation and lost-response retry.
	// Authentication/freeze always applies; creation eligibility only after retry.
	var frozen, blocked, verified, onboarded bool
	// NO KEY UPDATE still serializes creation/restrictions but allows the worker's
	// notification FK checks while it holds the shared connection lock.
	if err := tx.QueryRow(ctx, `SELECT access_frozen,payments_blocked,email_verified_at IS NOT NULL,onboarding_completed_at IS NOT NULL FROM users WHERE id=$1 FOR NO KEY UPDATE`, user.ID).Scan(&frozen, &blocked, &verified, &onboarded); err != nil {
		return p, false, err
	}
	if frozen {
		return p, false, failure(403, "account_frozen", "Akses akun dibekukan.")
	}
	if err := identity.RevalidateCredential(ctx, tx, user, s.now().UTC()); err != nil {
		return p, false, err
	}
	if !utf8.ValidString(key) || strings.ContainsRune(key, 0) {
		return p, false, failure(400, "validation_error", "Idempotency-Key harus UTF-8 tanpa karakter NUL.")
	}
	var bound string
	var same bool
	err = tx.QueryRow(ctx, `SELECT payment_id,intent=$3::jsonb FROM payment_intents WHERE user_id=$1 AND operation=$4 AND key=$2`, user.ID, key, intent, operation).Scan(&bound, &same)
	if err == nil {
		if !same {
			return p, false, failure(409, "idempotency_conflict", "Key sudah terikat pada maksud pembayaran berbeda.")
		}
		p, err = scan(tx.QueryRow(ctx, `SELECT snapshot,status,status_version FROM payment_details WHERE id=$1`, bound))
		p.ServerNow = s.now().UTC()
		return p, false, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		var storage *pgconn.PgError
		if errors.As(err, &storage) && (storage.Code == "22P02" || storage.Code == "22003" || storage.Code == "22P05") {
			return p, false, failure(400, "validation_error", "Metadata tidak dapat direpresentasikan sebagai JSON PostgreSQL.")
		}
		return p, false, err
	}
	if input.OrderID != "" {
		var used bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM payments WHERE user_id=$1 AND snapshot->>'order_id'=$2)`, user.ID, input.OrderID).Scan(&used); err != nil {
			return p, false, err
		}
		if used {
			return p, false, failure(409, "order_id_conflict", "order_id sudah digunakan; gunakan Idempotency-Key semula untuk retry.")
		}
	}
	user.EmailVerified, user.OnboardingComplete, user.PaymentsBlocked = verified, onboarded, blocked
	if err := identity.RequireDashboard(user, kind != "credit_purchase"); err != nil {
		return p, false, err
	}
	if !utf8.ValidString(key) || strings.TrimSpace(key) == "" || utf8.RuneCountInString(key) > 128 {
		return p, false, failure(400, "validation_error", "Idempotency-Key wajib diisi, maksimal 128 karakter.")
	}
	if input.Amount < 1 || input.Amount > 10000000 || (input.MerchantCode == "" && kind != "credit_purchase") || utf8.RuneCountInString(input.MerchantCode) > 64 || utf8.RuneCountInString(input.Description) > 255 {
		return p, false, failure(400, "validation_error", "Pilih Merchant dan Nominal pokok bulat Rp1–Rp10.000.000; deskripsi maksimal 255 karakter.")
	}
	var merchantID, connectionID, payload, webhookURL, connectionStatus string
	var minCode, maxCode int64
	var archived bool
	if kind == "credit_purchase" {
		err = tx.QueryRow(ctx, `SELECT m.id,m.code,m.connection_id,m.name,m.whatsapp,m.outlet_filter,m.qris_payload,m.unique_code_min,m.unique_code_max,m.archived_at IS NOT NULL,m.webhook_url,c.status FROM merchants m JOIN provider_connections c ON c.id=m.connection_id WHERE m.owner_kind='atlas' AND m.user_id IS NULL FOR UPDATE OF m,c`).Scan(&merchantID, &input.MerchantCode, &connectionID, &p.MerchantName, &p.WhatsApp, &p.OutletFilter, &payload, &minCode, &maxCode, &archived, &webhookURL, &connectionStatus)
		if err == nil {
			var ready bool
			ready, err = atlasPurchaseReady(ctx, tx)
			if err == nil && !ready {
				return p, false, purchaseUnavailable()
			}
		}
	} else {
		err = tx.QueryRow(ctx, `SELECT m.id,m.connection_id,m.name,m.whatsapp,m.outlet_filter,m.qris_payload,m.unique_code_min,m.unique_code_max,m.archived_at IS NOT NULL,m.webhook_url,c.status FROM merchants m JOIN provider_connections c ON c.id=m.connection_id WHERE m.user_id=$1 AND m.code=$2 AND m.owner_kind='user' FOR UPDATE OF m,c`, user.ID, input.MerchantCode).Scan(&merchantID, &connectionID, &p.MerchantName, &p.WhatsApp, &p.OutletFilter, &payload, &minCode, &maxCode, &archived, &webhookURL, &connectionStatus)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		if kind == "credit_purchase" {
			return p, false, purchaseUnavailable()
		}
		return p, false, notFound()
	}
	if err != nil {
		return p, false, err
	}
	if err = tx.QueryRow(ctx, `SELECT provider FROM provider_connections WHERE id=$1`, connectionID).Scan(&p.Provider); err != nil {
		return p, false, err
	}
	p.MerchantID, p.OrderID = merchantID, input.OrderID
	if p.Provider != "gopay" || archived || connectionStatus == "credentials_rejected" {
		if kind == "credit_purchase" {
			return p, false, purchaseUnavailable()
		}
		return p, false, failure(409, "merchant_not_ready", "Merchant diarsipkan, provider tidak didukung, atau kredensial koneksinya ditolak.")
	}
	var seconds int
	var balance int64
	if kind == "credit_purchase" {
		p.RatePercent = "0.000000"
		err = tx.QueryRow(ctx, `SELECT payment_expiry_seconds,version FROM global_settings WHERE singleton`).Scan(&seconds, &p.SettingsVersion)
		if err != nil {
			return p, false, err
		}
	} else {
		// One MVCC row read captures the rate, computed fee, expiry and version
		// together even if an Admin commits a new configuration during creation.
		if err := tx.QueryRow(ctx, `SELECT rate_percent::text,round($1::numeric*rate_percent/100)::bigint,payment_expiry_seconds,version FROM global_settings WHERE singleton`, input.Amount).Scan(&p.RatePercent, &p.Fee, &seconds, &p.SettingsVersion); err != nil {
			return p, false, err
		}
		if err := tx.QueryRow(ctx, `SELECT balance FROM credit_accounts WHERE user_id=$1`, user.ID).Scan(&balance); err != nil {
			return p, false, err
		}
		if balance < p.Fee {
			return p, false, failure(409, "insufficient_credit", "Saldo Kredit tidak cukup untuk biaya layanan pembayaran ini.")
		}
	}
	p.PaymentExpirySeconds = seconds
	// Cap before addition: configured bounds may span all int64 values. Search
	// boundaries of occupied amounts, not every integer or random collisions.
	maxCode = min(maxCode, 10000000-input.Amount)
	if minCode > maxCode {
		return p, false, failure(409, "amount_unavailable", "Tidak ada Total pembayaran tersedia dalam rentang dan batas QRIS.")
	}
	low, high := input.Amount+minCode, input.Amount+maxCode
	err = tx.QueryRow(ctx, `SELECT candidate FROM (
		SELECT $2::bigint AS candidate UNION ALL
		SELECT total+1 FROM payment_allocations WHERE connection_id=$1 AND total >= $2 AND total < $3
	) candidates WHERE candidate <= $3 AND NOT EXISTS (
		SELECT 1 FROM payment_allocations WHERE connection_id=$1 AND total=candidate
	) ORDER BY candidate LIMIT 1`, connectionID, low, high).Scan(&p.Total)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, false, failure(409, "amount_unavailable", "Rentang Total pembayaran sedang digunakan transaksi aktif.")
	}
	if err != nil {
		return p, false, err
	}
	p.ID, p.MerchantCode, p.Mode, p.Description, p.Amount, p.UniqueCode = rand.Text(), input.MerchantCode, input.Mode, input.Description, input.Amount, p.Total-input.Amount
	p.CallbackURL, p.ReferenceID, p.Metadata = input.CallbackURL, input.ReferenceID, input.Metadata
	publicToken := rand.Text()
	p.PaymentURL = s.origin + "/pay/" + publicToken
	p.CreatedAt = s.now().UTC().Truncate(time.Microsecond)
	p.ExpiresAt = p.CreatedAt.Add(time.Duration(seconds) * time.Second)
	p.CheckingEndsAt = p.ExpiresAt.Add(2 * time.Minute)
	p.Status, p.StatusVersion = "pending", 1
	p.QRISPayload, err = merchant.PaymentQRIS(payload, p.Total)
	if err != nil {
		return p, false, failure(409, "merchant_not_ready", "Payload QRIS Merchant tidak valid.")
	}
	snapshot, err := json.Marshal(p)
	if err != nil {
		return p, false, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO payments(id,user_id,merchant_id,connection_id,public_token,status,status_version,amount,unique_code,total,snapshot,created_at,expires_at,checking_ends_at,kind) VALUES($1,$2,$3,$4,$5,'pending',1,$6,$7,$8,$9,$10,$11,$12,$13)`, p.ID, user.ID, merchantID, connectionID, publicToken, p.Amount, p.UniqueCode, p.Total, snapshot, p.CreatedAt, p.ExpiresAt, p.CheckingEndsAt, kind); err != nil {
		return p, false, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO payment_allocations(connection_id,total,payment_id) VALUES($1,$2,$3)`, connectionID, p.Total, p.ID); err != nil {
		return p, false, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO payment_intents(user_id,operation,key,intent,payment_id) VALUES($1,$5,$2,$3,$4)`, user.ID, key, intent, p.ID, operation); err != nil {
		return p, false, err
	}
	if err = recordEvent(ctx, tx, p, p.CreatedAt, webhookURL != ""); err != nil {
		return p, false, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO payment_deadline_jobs(payment_id,due_at) VALUES($1,$2)`, p.ID, p.ExpiresAt); err != nil {
		return p, false, err
	}
	// Stable connection phases spread initial work, not one poll per payment.
	phase := sha256.Sum256([]byte(connectionID))
	due := p.CreatedAt.Add(time.Duration(1+binary.BigEndian.Uint32(phase[:4])%9999) * time.Millisecond)
	if _, err = tx.Exec(ctx, `INSERT INTO connection_jobs(connection_id,due_at) VALUES($1,$2) ON CONFLICT(connection_id) DO NOTHING`, connectionID, due); err != nil {
		return p, false, err
	}
	p.ServerNow = s.now().UTC()
	return p, true, tx.Commit(ctx)
}

func recordEvent(ctx context.Context, tx pgx.Tx, p Payment, at time.Time, deliver bool) error {
	id := rand.Text()
	p.ServerNow = time.Time{}
	body, err := json.Marshal(struct {
		Representation
		ID              string    `json:"id"`
		Type            string    `json:"type"`
		ContractVersion int       `json:"contract_version"`
		OccurredAt      time.Time `json:"occurred_at"`
	}{Represent(p, eventCode(p.Status)), id, "payment." + p.Status, 2, at})
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO payment_events(id,payment_id,status_version,occurred_at,body) VALUES($1,$2,$3,$4,$5)`, id, p.ID, p.StatusVersion, at, string(body)); err != nil {
		return err
	}
	if deliver {
		_, err = tx.Exec(ctx, `INSERT INTO webhook_runs(id,event_id,created_at,deadline,next_attempt_at) VALUES($1,$2,$3,$4,$3)`, rand.Text(), id, at, at.Add(time.Hour))
	}
	return err
}

func eventCode(status string) int {
	if status == "success" {
		return 200
	}
	if status == "expired" {
		return 202
	}
	return 201
}
