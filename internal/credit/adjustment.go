package credit

import (
	"atlas-notipay/internal/notification"
	"context"
	"crypto/rand"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

// PostAdjustment shares the account lock with every other ledger producer.
// Corrections append signed postings; they never rewrite the original source.
func PostAdjustment(ctx context.Context, tx pgx.Tx, userID, id string, delta int64, at time.Time) (Entry, error) {
	e := Entry{ID: rand.Text(), Kind: "credit_adjustment", SourceID: "credit_adjustment/" + id, Delta: delta, CreatedAt: at}
	var before int64
	if err := tx.QueryRow(ctx, `SELECT balance FROM credit_accounts WHERE user_id=$1 FOR UPDATE`, userID).Scan(&before); err != nil {
		return e, err
	}
	if delta > 0 && before > math.MaxInt64-delta || delta < 0 && before < math.MinInt64-delta {
		return e, ErrBalanceOverflow
	}
	if err := tx.QueryRow(ctx, `UPDATE credit_accounts SET balance=balance+$2 WHERE user_id=$1 RETURNING balance`, userID, delta).Scan(&e.BalanceAfter); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return e, ErrBalanceOverflow
		}
		return e, err
	}
	_, err := tx.Exec(ctx, `INSERT INTO credit_ledger(id,user_id,kind,source_id,delta,balance_after,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, e.ID, userID, e.Kind, e.SourceID, e.Delta, e.BalanceAfter, at)
	if err == nil && before >= 0 && e.BalanceAfter < 0 {
		err = notification.Record(ctx, tx, userID, notification.Message{Kind: "negative_balance", Source: "negative_balance/adjustment/" + id, Title: "Saldo Kredit menjadi negatif", Body: "Penyesuaian kredit dicatat terpisah dalam riwayat. Tambahkan Kredit sebelum membuat pembayaran baru.", Target: notification.Target{Type: notification.TargetAccount, ID: "credit_history"}}, at)
	}
	return e, err
}
