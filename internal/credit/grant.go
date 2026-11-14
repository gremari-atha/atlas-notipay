package credit

import (
	"context"
	"crypto/rand"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrBalanceOverflow = errors.New("credit balance exceeds signed integer range")

// PostAdminGrant participates in the authenticated action's transaction. UPDATE
// takes the same account row lock as fees, purchases and registration bonuses.
func PostAdminGrant(ctx context.Context, tx pgx.Tx, userID, grantID string, amount int64, at time.Time) (Entry, error) {
	entry := Entry{ID: rand.Text(), Kind: "admin_grant", SourceID: "admin_grant/" + grantID, Delta: amount, CreatedAt: at}
	if err := tx.QueryRow(ctx, `UPDATE credit_accounts SET balance=balance+$2 WHERE user_id=$1 AND balance<=$3 RETURNING balance`, userID, amount, int64(math.MaxInt64)-amount).Scan(&entry.BalanceAfter); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrBalanceOverflow
		}
		return Entry{}, err
	}
	_, err := tx.Exec(ctx, `INSERT INTO credit_ledger(id,user_id,kind,source_id,delta,balance_after,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, entry.ID, userID, entry.Kind, entry.SourceID, entry.Delta, entry.BalanceAfter, at)
	return entry, err
}
