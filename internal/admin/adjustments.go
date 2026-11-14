package admin

import (
	"atlas-notipay/internal/credit"
	"atlas-notipay/internal/operations"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type AdjustmentInput struct {
	UserID          string `json:"user_id"`
	Delta           int64  `json:"delta"`
	Reason          string `json:"reason"`
	SourceReference string `json:"source_reference"`
	PaymentID       string `json:"payment_id"`
	ProviderID      string `json:"provider_id"`
	PaymentReviewed bool   `json:"payment_reviewed"`
}

type Adjustment struct {
	AdjustmentInput
	ID                string    `json:"id"`
	Actor             string    `json:"actor"`
	Email             string    `json:"email"`
	Provider          string    `json:"provider"`
	ConnectionID      string    `json:"connection_id"`
	LedgerID          string    `json:"ledger_id"`
	BalanceAfter      int64     `json:"balance_after"`
	BalanceAfterExact string    `json:"balance_after_exact"`
	CreatedAt         time.Time `json:"created_at"`
}

func (s *Service) AdjustCredit(ctx context.Context, opaque, key string, input AdjustmentInput) (Adjustment, bool, error) {
	var a Adjustment
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return a, false, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return a, false, err
	}
	input.Reason = strings.TrimSpace(input.Reason)
	input.SourceReference = strings.TrimSpace(input.SourceReference)
	if input.UserID == "" || len(input.UserID) > 128 || !plainText(input.UserID, false) {
		return a, false, invalidField("user_id", "Isi ID Pengguna yang valid, maksimal 128 byte tanpa karakter kontrol.")
	}
	if len(input.PaymentID) > 128 || !plainText(input.PaymentID, false) {
		return a, false, invalidField("payment_id", "ID pembelian tidak valid.")
	}
	if input.Delta == 0 || input.Delta < -9007199254740991 || input.Delta > 9007199254740991 {
		return a, false, invalidField("delta", "Delta harus integer bertanda bukan nol, maksimal ±9.007.199.254.740.991.")
	}
	if err = validateCreditOperation(key, input.Reason); err != nil {
		return a, false, err
	}
	if input.SourceReference == "" || len(input.SourceReference) > 500 || !plainText(input.SourceReference, false) {
		return a, false, invalidField("source_reference", "Referensi sumber wajib diisi, maksimal 500 byte tanpa karakter kontrol.")
	}
	if input.PaymentID != "" {
		if !input.PaymentReviewed {
			return a, false, invalidField("payment_reviewed", "Admin harus memeriksa pembayaran dan mengonfirmasi hasil pemeriksaan; referensi saja bukan bukti valid.")
		}
		if strings.TrimSpace(input.ProviderID) == "" || len(input.ProviderID) > 256 || !plainText(input.ProviderID, false) {
			return a, false, invalidField("provider_id", "Isi ID transaksi provider asli sebagai string, maksimal 256 byte tanpa karakter kontrol.")
		}
	} else if input.ProviderID != "" || input.PaymentReviewed {
		return a, false, invalidField("payment_id", "Pemeriksaan bukti pembayaran harus tertaut pada pembelian expired.")
	}
	intent, err := json.Marshal(input)
	if err != nil {
		return a, false, err
	}
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "credit_adjustment/"+key); err != nil {
		return a, false, err
	}
	var body []byte
	var same bool
	err = tx.QueryRow(ctx, `SELECT result,intent=$2::jsonb FROM credit_adjustments WHERE operation_key=$1`, key, intent).Scan(&body, &same)
	if err == nil {
		if !same {
			return a, false, &Error{409, "idempotency_conflict", "Key sudah terikat pada penyesuaian berbeda. Ulangi dengan input yang sama."}
		}
		if err = json.Unmarshal(body, &a); err != nil {
			return a, false, err
		}
		return a, false, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return a, false, err
	}
	var email string
	err = tx.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, input.UserID).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, false, &Error{404, "not_found", "Pengguna tidak ditemukan."}
	}
	if err != nil {
		return a, false, err
	}
	var provider, connection string
	if input.PaymentID != "" {
		var owner, kind, status string
		var principal int64
		// Payments' source is immutable. Take the historical connection lock before
		// the payment/evidence/account locks, matching the production worker. The
		// consumption FK also locks this row; taking it late can deadlock against
		// a worker waiting for our speculative unique evidence insertion.
		err = tx.QueryRow(ctx, `SELECT connection_id FROM payments WHERE id=$1`, input.PaymentID).Scan(&connection)
		if errors.Is(err, pgx.ErrNoRows) {
			return a, false, &Error{404, "not_found", "Pembelian tidak ditemukan."}
		}
		if err != nil {
			return a, false, err
		}
		if err = tx.QueryRow(ctx, `SELECT provider FROM provider_connections WHERE id=$1 FOR UPDATE`, connection).Scan(&provider); err != nil {
			return a, false, err
		}
		err = tx.QueryRow(ctx, `SELECT p.user_id,p.kind,p.status,p.amount,p.connection_id,c.provider FROM payments p JOIN provider_connections c ON c.id=p.connection_id WHERE p.id=$1 FOR UPDATE OF p`, input.PaymentID).Scan(&owner, &kind, &status, &principal, &connection, &provider)
		if errors.Is(err, pgx.ErrNoRows) {
			return a, false, &Error{404, "not_found", "Pembelian tidak ditemukan."}
		}
		if err != nil {
			return a, false, err
		}
		if owner != input.UserID || kind != "credit_purchase" || status != "expired" || input.Delta != principal {
			return a, false, &Error{409, "purchase_not_adjustable", "Hanya pembelian expired milik penerima yang dapat diselesaikan, sebesar Nominal pokok tanpa Kode unik."}
		}
		var resolved bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM credit_adjustments WHERE payment_id=$1)`, input.PaymentID).Scan(&resolved); err != nil {
			return a, false, err
		}
		if resolved {
			return a, false, &Error{409, "purchase_already_resolved", "Pembelian sudah diselesaikan melalui penyesuaian tertaut."}
		}
	}
	at := s.now().UTC()
	id := rand.Text()
	if input.PaymentID != "" {
		// Consume before locking the account, like automatic settlement, so a
		// shared-evidence race cannot invert the evidence/account lock order.
		// This records the Admin review, not fabricated provider status or time.
		evidence, _ := json.Marshal(map[string]any{"kind": "admin_review", "actor": "admin", "adjustment_id": id, "source_reference": input.SourceReference, "payment_reviewed": true})
		inserted, err := tx.Exec(ctx, `INSERT INTO provider_consumptions(provider,connection_id,provider_id,payment_id,evidence,consumed_at,adjustment_id) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(provider,connection_id,provider_id) DO NOTHING`, provider, connection, input.ProviderID, input.PaymentID, evidence, at, id)
		if err != nil {
			return a, false, err
		}
		if inserted.RowsAffected() == 0 {
			return a, false, &Error{409, "provider_evidence_consumed", "Bukti pembayaran sudah dipakai settlement atau penyesuaian lain."}
		}
	}
	entry, err := credit.PostAdjustment(ctx, tx, input.UserID, id, input.Delta, at)
	if errors.Is(err, credit.ErrBalanceOverflow) {
		return a, false, &Error{409, "credit_balance_overflow", "Saldo sesudah penyesuaian melampaui batas integer bertanda."}
	}
	if err != nil {
		return a, false, err
	}
	a = Adjustment{AdjustmentInput: input, ID: id, Actor: "admin", Email: email, Provider: provider, ConnectionID: connection, LedgerID: entry.ID, BalanceAfter: entry.BalanceAfter, BalanceAfterExact: strconv.FormatInt(entry.BalanceAfter, 10), CreatedAt: at}
	body, err = json.Marshal(a)
	if err != nil {
		return a, false, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO credit_adjustments(id,operation_key,intent,user_id,actor,delta,reason,source_reference,ledger_id,balance_after,result,created_at,payment_id) VALUES($1,$2,$3,$4,'admin',$5,$6,$7,$8,$9,$10,$11,NULLIF($12,''))`, id, key, intent, input.UserID, input.Delta, input.Reason, input.SourceReference, entry.ID, entry.BalanceAfter, body, at, input.PaymentID); err != nil {
		return a, false, err
	}
	if err = operations.AppendAudit(ctx, tx, operations.Audit{Actor: "admin", Action: "admin_credit_adjusted", OccurredAt: at, Target: id, Reason: input.Reason, Result: "success"}); err != nil {
		return a, false, err
	}
	return a, true, tx.Commit(ctx)
}

func (s *Service) ReadAdjustment(ctx context.Context, opaque, id string) (Adjustment, error) {
	var a Adjustment
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return a, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return a, err
	}
	var body []byte
	err = tx.QueryRow(ctx, `SELECT result FROM credit_adjustments WHERE id=$1`, id).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, &Error{404, "not_found", "Penyesuaian kredit tidak ditemukan."}
	}
	if err != nil {
		return a, err
	}
	if err = json.Unmarshal(body, &a); err != nil {
		return a, err
	}
	return a, tx.Commit(ctx)
}
