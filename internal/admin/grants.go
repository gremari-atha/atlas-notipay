package admin

import (
	"atlas-notipay/internal/credit"
	"atlas-notipay/internal/notification"
	"atlas-notipay/internal/operations"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type GrantInput struct {
	UserID string `json:"user_id"`
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

type Grant struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Email        string    `json:"email"`
	Amount       int64     `json:"amount"`
	Reason       string    `json:"reason"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	Status       string    `json:"status"`
	LedgerID     string    `json:"ledger_id"`
	BalanceAfter int64     `json:"balance_after"`
	CreatedAt    time.Time `json:"created_at"`
}

func (g Grant) MarshalJSON() ([]byte, error) {
	type fields Grant
	return json.Marshal(struct {
		fields
		BalanceAfterExact string `json:"balance_after_exact"`
	}{fields(g), strconv.FormatInt(g.BalanceAfter, 10)})
}

const grantColumns = `id,user_id,email,amount,reason,title,body,status,ledger_id,balance_after,created_at`

func scanGrant(row pgx.Row) (Grant, error) {
	var g Grant
	err := row.Scan(&g.ID, &g.UserID, &g.Email, &g.Amount, &g.Reason, &g.Title, &g.Body, &g.Status, &g.LedgerID, &g.BalanceAfter, &g.CreatedAt)
	return g, err
}

func (s *Service) GrantCredit(ctx context.Context, opaque, key string, input GrantInput) (Grant, bool, error) {
	var g Grant
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return g, false, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return g, false, err
	}
	if strings.TrimSpace(key) == "" || utf8.RuneCountInString(key) > 128 || !plainText(key, false) {
		return g, false, invalidField("idempotency_key", "Idempotency-Key wajib diisi, maksimal 128 karakter tanpa karakter kontrol.")
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Amount <= 0 || input.Amount > 9007199254740991 {
		return g, false, invalidField("amount", "Jumlah Kredit harus integer positif, maksimal 9.007.199.254.740.991.")
	}
	if input.Reason == "" || len(input.Reason) > 1000 || !plainText(input.Reason, false) {
		return g, false, invalidField("reason", "Alasan internal wajib diisi, maksimal 1.000 byte tanpa karakter kontrol.")
	}
	if input.Title != "" || input.Body != "" {
		if strings.TrimSpace(input.Title) == "" || len(input.Title) > 200 || !plainText(input.Title, false) {
			return g, false, invalidField("title", "Isi judul bersama isi pesan, maksimal 200 byte teks biasa tanpa karakter kontrol.")
		}
		if strings.TrimSpace(input.Body) == "" || len(input.Body) > 4000 || !plainText(input.Body, true) {
			return g, false, invalidField("body", "Isi pesan bersama judul, maksimal 4.000 byte teks biasa.")
		}
	}
	// Serialize the absent-key case too. A unique constraint alone would roll
	// back losers rather than recover the committed result after response loss.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "admin_credit_grant/"+key); err != nil {
		return g, false, err
	}
	g, err = scanGrant(tx.QueryRow(ctx, `SELECT `+grantColumns+` FROM admin_credit_grants WHERE operation_key=$1`, key))
	if err == nil {
		if g.UserID != input.UserID || g.Amount != input.Amount || g.Reason != input.Reason || g.Title != input.Title || g.Body != input.Body {
			return Grant{}, false, &Error{409, "idempotency_conflict", "Identitas operasi sudah terikat pada pemberian berbeda. Pulihkan dengan input dan key yang sama."}
		}
		return g, false, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Grant{}, false, err
	}
	var email string
	err = tx.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, input.UserID).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return g, false, &Error{404, "not_found", "Pengguna tidak ditemukan."}
	}
	if err != nil {
		return g, false, err
	}
	at := s.now().UTC()
	id := rand.Text()
	entry, err := credit.PostAdminGrant(ctx, tx, input.UserID, id, input.Amount, at)
	if errors.Is(err, credit.ErrBalanceOverflow) {
		return Grant{}, false, &Error{409, "credit_balance_overflow", "Saldo sesudah pemberian melampaui batas integer bertanda. Kurangi jumlah Kredit."}
	}
	if err != nil {
		return g, false, err
	}
	g = Grant{ID: id, UserID: input.UserID, Email: email, Amount: input.Amount, Reason: input.Reason, Title: input.Title, Body: input.Body, Status: "success", LedgerID: entry.ID, BalanceAfter: entry.BalanceAfter, CreatedAt: at}
	if _, err = tx.Exec(ctx, `INSERT INTO admin_credit_grants(id,operation_key,user_id,email,actor,amount,reason,title,body,status,ledger_id,balance_after,created_at) VALUES($1,$2,$3,$4,'admin',$5,$6,$7,$8,'success',$9,$10,$11)`, g.ID, key, g.UserID, g.Email, g.Amount, g.Reason, g.Title, g.Body, g.LedgerID, g.BalanceAfter, at); err != nil {
		return Grant{}, false, err
	}
	if err = operations.AppendAudit(ctx, tx, operations.Audit{Actor: "admin", Action: "admin_credit_granted", OccurredAt: at, Target: input.UserID, Reason: input.Reason, Result: "success"}); err != nil {
		return Grant{}, false, err
	}
	if input.Title != "" {
		err = notification.Record(ctx, tx, input.UserID, notification.Message{Kind: "admin_grant", Source: "admin_grant/" + id, Title: input.Title, Body: input.Body, Target: notification.Target{Type: notification.TargetAccount, ID: "credit_history"}}, at)
		if err != nil {
			return Grant{}, false, err
		}
	}
	return g, true, tx.Commit(ctx)
}

func (s *Service) ReadGrant(ctx context.Context, opaque, id string) (Grant, error) {
	var g Grant
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return g, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return g, err
	}
	g, err = scanGrant(tx.QueryRow(ctx, `SELECT `+grantColumns+` FROM admin_credit_grants WHERE id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		err = &Error{404, "not_found", "Pemberian Kredit tidak ditemukan."}
	}
	if err != nil {
		return g, err
	}
	return g, tx.Commit(ctx)
}
