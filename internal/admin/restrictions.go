package admin

import (
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/notification"
	"atlas-notipay/internal/operations"
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type RestrictionInput struct {
	Action string `json:"action"`
	Reason string `json:"reason"`
}

// Restriction is the durable result of an Admin intent, not current account state.
type Restriction struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	Action          string    `json:"action"`
	Reason          string    `json:"reason"`
	Changed         bool      `json:"changed"`
	PaymentsBlocked bool      `json:"payments_blocked"`
	AccessFrozen    bool      `json:"access_frozen"`
	CreatedAt       time.Time `json:"created_at"`
}

const restrictionColumns = `id,user_id,action,reason,changed,payments_blocked,access_frozen,created_at`

func scanRestriction(row pgx.Row) (Restriction, error) {
	var r Restriction
	err := row.Scan(&r.ID, &r.UserID, &r.Action, &r.Reason, &r.Changed, &r.PaymentsBlocked, &r.AccessFrozen, &r.CreatedAt)
	return r, err
}

func (s *Service) RestrictAccount(ctx context.Context, opaque, userID, key string, input RestrictionInput) (Restriction, bool, error) {
	var r Restriction
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return r, false, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return r, false, err
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if err = validateCreditOperation(key, input.Reason); err != nil {
		return r, false, err
	}
	if input.Action != "block" && input.Action != "unblock" && input.Action != "freeze" && input.Action != "unfreeze" {
		return r, false, invalidField("action", "Pilih block, unblock, freeze, atau unfreeze.")
	}
	// Lock the absent key as well: concurrent lost-response retries recover the
	// original result, even after another action has changed the account again.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "admin_account_restriction/"+key); err != nil {
		return r, false, err
	}
	r, err = scanRestriction(tx.QueryRow(ctx, `SELECT `+restrictionColumns+` FROM admin_account_restrictions WHERE operation_key=$1`, key))
	if err == nil {
		if r.UserID != userID || r.Action != input.Action || r.Reason != input.Reason {
			return Restriction{}, false, &Error{409, "idempotency_conflict", "Identitas operasi sudah terikat pada pembatasan berbeda. Ulangi dengan input dan key yang sama."}
		}
		return r, false, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Restriction{}, false, err
	}
	// Payment creation and both login methods lock this same row. A committed
	// creation remains active; a restriction that commits first guards creation.
	if err = merchant.LockAtlasSource(ctx, tx, true); err != nil {
		return r, false, err
	}
	err = tx.QueryRow(ctx, `SELECT payments_blocked,access_frozen FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&r.PaymentsBlocked, &r.AccessFrozen)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, false, &Error{404, "not_found", "Pengguna tidak ditemukan."}
	}
	if err != nil {
		return r, false, err
	}
	r.ID, r.UserID, r.Action, r.Reason, r.CreatedAt = rand.Text(), userID, input.Action, input.Reason, s.now().UTC()
	var title, body string
	switch input.Action {
	case "block":
		r.Changed, r.PaymentsBlocked = !r.PaymentsBlocked, true
		title, body = "Transaksi baru diblokir", "Pembuatan pembayaran baru diblokir. Login, riwayat, dan pembelian Kredit tetap tersedia. Transaksi aktif tetap diproses."
	case "unblock":
		r.Changed, r.PaymentsBlocked = r.PaymentsBlocked, false
		title, body = "Blokir transaksi dibuka", "Blokir pembuatan pembayaran telah dibuka. Pembekuan akses akun, bila ada, tetap berlaku."
	case "freeze":
		r.Changed, r.AccessFrozen = !r.AccessFrozen, true
		title, body = "Akses akun dibekukan", "Sesi dicabut dan API key tidak dapat digunakan selama pembekuan. Pembayaran dan pembelian Kredit baru dihentikan. Saldo, riwayat, dan pemrosesan transaksi aktif tetap dipertahankan."
	case "unfreeze":
		r.Changed, r.AccessFrozen = r.AccessFrozen, false
		title, body = "Pembekuan akses akun dibuka", "Anda dapat masuk dengan sesi baru dan menggunakan API key yang belum dicabut. Sesi lama tidak dipulihkan. Blokir transaksi, bila ada, tetap berlaku."
	}
	if _, err = tx.Exec(ctx, `UPDATE users SET payments_blocked=$2,access_frozen=$3 WHERE id=$1`, userID, r.PaymentsBlocked, r.AccessFrozen); err != nil {
		return r, false, err
	}
	if input.Action == "freeze" {
		if _, err = tx.Exec(ctx, `UPDATE user_sessions SET revoked_at=$2 WHERE user_id=$1 AND revoked_at IS NULL`, userID, r.CreatedAt); err != nil {
			return r, false, err
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO admin_account_restrictions(id,operation_key,user_id,actor,action,reason,changed,payments_blocked,access_frozen,created_at) VALUES($1,$2,$3,'admin',$4,$5,$6,$7,$8,$9)`, r.ID, key, r.UserID, r.Action, r.Reason, r.Changed, r.PaymentsBlocked, r.AccessFrozen, r.CreatedAt); err != nil {
		return r, false, err
	}
	outcome := "unchanged"
	if r.Changed {
		outcome = "success"
	}
	if err = operations.AppendAudit(ctx, tx, operations.Audit{Actor: "admin", Action: "account_" + r.Action, OccurredAt: r.CreatedAt, Target: userID, Reason: input.Reason, Result: outcome}); err != nil {
		return r, false, err
	}
	if r.Changed {
		err = notification.Record(ctx, tx, userID, notification.Message{Kind: "account_" + r.Action, Source: "account_restriction/" + r.ID, Title: title, Body: body, Target: notification.Target{Type: notification.TargetAccount, ID: "restrictions"}}, r.CreatedAt)
		if err != nil {
			return r, false, err
		}
	}
	return r, true, tx.Commit(ctx)
}

func readRestrictions(ctx context.Context, tx pgx.Tx, userID string) ([]Restriction, error) {
	items := []Restriction{}
	rows, err := tx.Query(ctx, `SELECT `+restrictionColumns+` FROM admin_account_restrictions WHERE user_id=$1 ORDER BY created_at DESC,id DESC LIMIT 100`, userID)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scanRestriction(rows)
		if err != nil {
			return items, err
		}
		items = append(items, r)
	}
	return items, rows.Err()
}
