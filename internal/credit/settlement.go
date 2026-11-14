package credit

import (
	"atlas-notipay/internal/notification"
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// PostServiceFee joins the payment commit. Existing accepted payments are never
// rejected for insufficient balance: serialize all postings and allow debt.
func PostServiceFee(ctx context.Context, tx pgx.Tx, userID, paymentID string, fee int64, now time.Time) error {
	var before, after int64
	if err := tx.QueryRow(ctx, `SELECT balance FROM credit_accounts WHERE user_id=$1 FOR UPDATE`, userID).Scan(&before); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `UPDATE credit_accounts SET balance=balance-$2 WHERE user_id=$1 RETURNING balance`, userID, fee).Scan(&after); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO credit_ledger(id,user_id,kind,source_id,delta,balance_after,created_at) VALUES($1,$2,'service_fee',$3,$4,$5,$6)`, rand.Text(), userID, "service_fee/"+paymentID, -fee, after, now); err != nil {
		return err
	}
	if before >= 0 && after < 0 {
		return notification.Record(ctx, tx, userID, notification.Message{
			Kind: "negative_balance", Source: "negative_balance/" + paymentID,
			Title: "Saldo Kredit menjadi negatif", Body: "Pembayaran yang sudah diterima tetap dicatat. Tambahkan Kredit sebelum membuat pembayaran baru.",
			Target: notification.Target{Type: notification.TargetPayment, ID: paymentID},
		}, now)
	}
	return nil
}

// PostPurchase adds principal only, never the unique code, in the same commit
// that consumes provider evidence and finalizes the payment. Negative balances
// are just signed arithmetic, not a second debt wallet.
func PostPurchase(ctx context.Context, tx pgx.Tx, userID, paymentID string, principal int64, now time.Time) error {
	var after int64
	if err := tx.QueryRow(ctx, `UPDATE credit_accounts SET balance=balance+$2 WHERE user_id=$1 RETURNING balance`, userID, principal).Scan(&after); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO credit_ledger(id,user_id,kind,source_id,delta,balance_after,created_at) VALUES($1,$2,'credit_purchase',$3,$4,$5,$6)`, rand.Text(), userID, "credit_purchase/"+paymentID, principal, after, now); err != nil {
		return err
	}
	return notification.Record(ctx, tx, userID, notification.Message{Kind: "credit_purchase", Source: "credit_purchase/" + paymentID, Title: "Pembelian Kredit berhasil", Body: fmt.Sprintf("%d Kredit ditambahkan. Kode unik tidak dikreditkan. Saldo sesudah: %d Kredit.", principal, after), Target: notification.Target{Type: notification.TargetPayment, ID: paymentID}}, now)
}
