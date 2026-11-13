package credit

import (
	"context"
	"crypto/rand"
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
		_, err := tx.Exec(ctx, `INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,link,created_at) VALUES($1,$2,'negative_balance',$3,'Saldo Kredit menjadi negatif','Pembayaran yang sudah diterima tetap dicatat. Tambahkan Kredit sebelum membuat pembayaran baru.',$4,$5)`, rand.Text(), userID, "negative_balance/"+paymentID, "/transaksi/"+paymentID, now)
		return err
	}
	return nil
}
