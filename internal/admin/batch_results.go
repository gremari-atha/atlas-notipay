package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

type BatchRecipient struct {
	UserID        string     `json:"user_id"`
	Email         string     `json:"email"`
	Status        string     `json:"status"`
	LedgerID      *string    `json:"ledger_id"`
	BalanceAfter  *int64     `json:"balance_after"`
	Attempts      int        `json:"attempts"`
	ErrorCode     string     `json:"error_code"`
	NextAttemptAt *time.Time `json:"next_attempt_at"`
	ProcessedAt   *time.Time `json:"processed_at"`
}

func (r BatchRecipient) MarshalJSON() ([]byte, error) {
	type fields BatchRecipient
	var exact *string
	if r.BalanceAfter != nil {
		value := strconv.FormatInt(*r.BalanceAfter, 10)
		exact = &value
	}
	return json.Marshal(struct {
		fields
		BalanceAfterExact *string `json:"balance_after_exact"`
	}{fields(r), exact})
}

type BatchResults struct {
	Items      []BatchRecipient `json:"items"`
	NextCursor string           `json:"next_cursor"`
}

type Batches struct {
	Items      []Batch `json:"items"`
	NextCursor string  `json:"next_cursor"`
}

func (s *Service) ListBatches(ctx context.Context, opaque, after string) (Batches, error) {
	page := Batches{Items: []Batch{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return page, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return page, err
	}
	if len(after) > 128 || !plainText(after, false) {
		return page, invalidField("cursor", "Cursor batch tidak valid.")
	}
	if after != "" {
		var exists bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM admin_credit_batches WHERE id=$1)`, after).Scan(&exists); err != nil {
			return page, err
		}
		if !exists {
			return page, invalidField("cursor", "Cursor batch tidak ditemukan.")
		}
	}
	rows, err := tx.Query(ctx, `SELECT `+batchColumns+` FROM admin_credit_batches WHERE $1='' OR (created_at,id)<(SELECT created_at,id FROM admin_credit_batches WHERE id=$1) ORDER BY created_at DESC,id DESC LIMIT 51`, after)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		b, scanErr := scanBatch(rows)
		if scanErr != nil {
			rows.Close()
			return page, scanErr
		}
		page.Items = append(page.Items, b)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	if len(page.Items) > 50 {
		page.Items = page.Items[:50]
		page.NextCursor = page.Items[49].ID
	}
	return page, tx.Commit(ctx)
}

func (s *Service) BatchResults(ctx context.Context, opaque, id, after string) (BatchResults, error) {
	page := BatchResults{Items: []BatchRecipient{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return page, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return page, err
	}
	if len(after) > 128 || !plainText(after, false) {
		return page, invalidField("cursor", "Cursor penerima tidak valid.")
	}
	var exists string
	if err = tx.QueryRow(ctx, `SELECT id FROM admin_credit_batches WHERE id=$1`, id).Scan(&exists); errors.Is(err, pgx.ErrNoRows) {
		return page, &Error{404, "not_found", "Batch pemberian Kredit tidak ditemukan."}
	}
	if err != nil {
		return page, err
	}
	rows, err := tx.Query(ctx, `SELECT user_id,email,status,ledger_id,balance_after,attempts,error_code,next_attempt_at,processed_at FROM admin_credit_batch_recipients WHERE batch_id=$1 AND user_id>$2 ORDER BY user_id LIMIT 51`, id, after)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		var r BatchRecipient
		if err = rows.Scan(&r.UserID, &r.Email, &r.Status, &r.LedgerID, &r.BalanceAfter, &r.Attempts, &r.ErrorCode, &r.NextAttemptAt, &r.ProcessedAt); err != nil {
			rows.Close()
			return page, err
		}
		page.Items = append(page.Items, r)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	if len(page.Items) > 50 {
		page.Items = page.Items[:50]
		page.NextCursor = page.Items[49].UserID
	}
	return page, tx.Commit(ctx)
}

// Resume makes failed recipients eligible immediately. Successful recipients are
// never reset; repeated calls and concurrent workers cannot duplicate a posting.
func (s *Service) ResumeBatch(ctx context.Context, opaque, id string) (Batch, error) {
	var b Batch
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return b, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return b, err
	}
	if _, err = tx.Exec(ctx, `UPDATE admin_credit_batch_recipients SET next_attempt_at=LEAST(next_attempt_at,now()) WHERE batch_id=$1 AND status='failed'`, id); err != nil {
		return b, err
	}
	b, err = scanBatch(tx.QueryRow(ctx, `SELECT `+batchColumns+` FROM admin_credit_batches WHERE id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return b, &Error{404, "not_found", "Batch pemberian Kredit tidak ditemukan."}
	}
	if err != nil {
		return b, err
	}
	return b, tx.Commit(ctx)
}
