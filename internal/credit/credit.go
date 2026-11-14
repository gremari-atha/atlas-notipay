// Package credit owns ledger postings and their atomic balance changes.
package credit

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostRegistrationBonus participates in the caller's verification transaction.
// The account lock serializes all postings; the source key prevents duplicate
// effects even when a caller retries after losing the commit response.
func PostRegistrationBonus(ctx context.Context, tx pgx.Tx, userID string, now time.Time) error {
	var balance int64
	if err := tx.QueryRow(ctx, `SELECT balance FROM credit_accounts WHERE user_id=$1 FOR UPDATE`, userID).Scan(&balance); err != nil {
		return err
	}
	posted, err := tx.Exec(ctx, `INSERT INTO credit_ledger(id,user_id,kind,source_id,delta,balance_after,created_at) VALUES($1,$2,'registration_bonus',$3,1000,$4,$5) ON CONFLICT(source_id) DO NOTHING`, rand.Text(), userID, "registration_bonus/"+userID, balance+1000, now)
	if err != nil || posted.RowsAffected() == 0 {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE credit_accounts SET balance=balance+1000 WHERE user_id=$1`, userID)
	return err
}

type Entry struct {
	ID              string    `json:"id"`
	Kind            string    `json:"kind"`
	SourceID        string    `json:"source_id"`
	Delta           int64     `json:"delta"`
	BalanceAfter    int64     `json:"balance_after"`
	CreatedAt       time.Time `json:"created_at"`
	AdjustmentID    string    `json:"adjustment_id,omitempty"`
	SourceReference string    `json:"source_reference,omitempty"`
	PaymentID       string    `json:"payment_id,omitempty"`
}

type History struct {
	Balance int64   `json:"balance"`
	Entries []Entry `json:"entries"`
}

// Numeric API fields remain compatible; exact decimal companions let browsers
// display the full signed int64 range without rounding through Number.
func (e Entry) MarshalJSON() ([]byte, error) {
	type fields Entry
	return json.Marshal(struct {
		fields
		BalanceAfterExact string `json:"balance_after_exact"`
	}{fields(e), strconv.FormatInt(e.BalanceAfter, 10)})
}

func (h History) MarshalJSON() ([]byte, error) {
	type fields History
	return json.Marshal(struct {
		fields
		BalanceExact string `json:"balance_exact"`
	}{fields(h), strconv.FormatInt(h.Balance, 10)})
}

func Read(ctx context.Context, pool *pgxpool.Pool, userID string) (History, error) {
	history := History{Entries: []Entry{}}
	// One snapshot keeps the displayed balance and ledger consistent during a
	// concurrent verification. The initial history is bounded to 100 postings.
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return history, err
	}
	defer tx.Rollback(context.Background())
	if err := tx.QueryRow(ctx, `SELECT balance FROM credit_accounts WHERE user_id=$1`, userID).Scan(&history.Balance); err != nil {
		return history, err
	}
	rows, err := tx.Query(ctx, `SELECT l.id,l.kind,l.source_id,l.delta,l.balance_after,l.created_at,coalesce(a.id,''),coalesce(a.source_reference,''),coalesce(a.payment_id,'') FROM credit_ledger l LEFT JOIN credit_adjustments a ON a.ledger_id=l.id WHERE l.user_id=$1 ORDER BY l.created_at DESC,l.id DESC LIMIT 100`, userID)
	if err != nil {
		return history, err
	}
	defer rows.Close()
	for rows.Next() {
		var entry Entry
		if err := rows.Scan(&entry.ID, &entry.Kind, &entry.SourceID, &entry.Delta, &entry.BalanceAfter, &entry.CreatedAt, &entry.AdjustmentID, &entry.SourceReference, &entry.PaymentID); err != nil {
			return history, err
		}
		history.Entries = append(history.Entries, entry)
	}
	if err := rows.Err(); err != nil {
		return history, err
	}
	return history, tx.Commit(ctx)
}
