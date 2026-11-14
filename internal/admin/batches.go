package admin

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"time"

	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5"
)

type BatchInput struct {
	Audience string   `json:"audience"`
	UserIDs  []string `json:"user_ids"`
	Amount   int64    `json:"amount"`
	Reason   string   `json:"reason"`
	Title    string   `json:"title"`
	Body     string   `json:"body"`
}

type Batch struct {
	ID           string    `json:"id"`
	Audience     string    `json:"audience"`
	Amount       int64     `json:"amount"`
	Reason       string    `json:"reason"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
	SnapshotDone bool      `json:"snapshot_done"`
	Total        int64     `json:"total"`
	Succeeded    int64     `json:"succeeded"`
	Failed       int64     `json:"failed"`
	Remaining    int64     `json:"remaining"`
	Status       string    `json:"status"`
}

const batchColumns = `id,audience,amount,reason,title,body,created_at,snapshot_done,total,succeeded,failed`

func scanBatch(row pgx.Row) (Batch, error) {
	var b Batch
	err := row.Scan(&b.ID, &b.Audience, &b.Amount, &b.Reason, &b.Title, &b.Body, &b.CreatedAt, &b.SnapshotDone, &b.Total, &b.Succeeded, &b.Failed)
	b.Remaining = b.Total - b.Succeeded - b.Failed
	b.Status = "running"
	if !b.SnapshotDone {
		b.Status = "snapshotting"
	} else if b.Remaining == 0 {
		b.Status = "completed"
		if b.Failed > 0 {
			b.Status = "completed_with_errors"
		}
	}
	return b, err
}

func validateBatch(key string, input *BatchInput) error {
	content, err := validateGrantContent(key, GrantInput{Amount: input.Amount, Reason: input.Reason, Title: input.Title, Body: input.Body})
	if err != nil {
		return err
	}
	input.Reason = content.Reason
	if input.Audience == "all_verified" {
		if len(input.UserIDs) != 0 {
			return invalidField("user_ids", "Pilihan semua akun terverifikasi tidak boleh menyertakan daftar ID.")
		}
		input.UserIDs = []string{}
		return nil
	}
	if input.Audience != "selected" {
		return invalidField("audience", "Pilih daftar Pengguna atau semua akun terverifikasi.")
	}
	if len(input.UserIDs) == 0 || len(input.UserIDs) > 1000 {
		return invalidField("user_ids", "Pilih 1 hingga 1.000 ID Pengguna; daftar dideduplikasi.")
	}
	for _, id := range input.UserIDs {
		if id == "" || len(id) > 128 || !plainText(id, false) {
			return invalidField("user_ids", "ID Pengguna tidak valid.")
		}
	}
	slices.Sort(input.UserIDs)
	input.UserIDs = slices.Compact(input.UserIDs)
	return nil
}

func (s *Service) CreateBatch(ctx context.Context, opaque, key string, input BatchInput) (Batch, bool, error) {
	var b Batch
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return b, false, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return b, false, err
	}
	if err = validateBatch(key, &input); err != nil {
		return b, false, err
	}
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "admin_credit_batch/"+key); err != nil {
		return b, false, err
	}
	b, err = scanBatch(tx.QueryRow(ctx, `SELECT `+batchColumns+` FROM admin_credit_batches WHERE operation_key=$1`, key))
	if err == nil {
		var ids []string
		if err = tx.QueryRow(ctx, `SELECT input_ids FROM admin_credit_batches WHERE id=$1`, b.ID).Scan(&ids); err != nil {
			return b, false, err
		}
		if b.Audience != input.Audience || !slices.Equal(ids, input.UserIDs) || b.Amount != input.Amount || b.Reason != input.Reason || b.Title != input.Title || b.Body != input.Body {
			return Batch{}, false, &Error{409, "idempotency_conflict", "Identitas operasi sudah terikat pada batch berbeda. Pulihkan dengan input dan key yang sama."}
		}
		return b, false, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Batch{}, false, err
	}
	id := rand.Text()
	at := s.now().UTC()
	_, err = tx.Exec(ctx, `INSERT INTO admin_credit_batches(id,operation_key,audience,input_ids,amount,reason,title,body,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, id, key, input.Audience, input.UserIDs, input.Amount, input.Reason, input.Title, input.Body, at)
	if err != nil {
		return Batch{}, false, err
	}
	if input.Audience == "all_verified" {
		// One statement fixes transaction visibility and the sequence upper bound.
		// Sequence allocation alone is insufficient: earlier in-flight verifications
		// can commit later, after the batch has already fixed its audience.
		_, err = tx.Exec(ctx, `UPDATE admin_credit_batches SET snapshot_done=false,recipient_snapshot=pg_current_snapshot(),snapshot_upper=COALESCE((SELECT max(sequence) FROM verified_credit_recipients),0) WHERE id=$1`, id)
	} else {
		result, insertErr := tx.Exec(ctx, `INSERT INTO admin_credit_batch_recipients(batch_id,user_id,email,next_attempt_at) SELECT $1,id,email,now() FROM users WHERE id=ANY($2::text[])`, id, input.UserIDs)
		if insertErr != nil {
			return Batch{}, false, insertErr
		}
		if result.RowsAffected() != int64(len(input.UserIDs)) {
			return Batch{}, false, invalidField("user_ids", "Salah satu Pengguna tidak ditemukan. Batch belum dibuat.")
		}
		_, err = tx.Exec(ctx, `UPDATE admin_credit_batches SET total=$2 WHERE id=$1`, id, result.RowsAffected())
	}
	if err != nil {
		return Batch{}, false, err
	}
	if err = operations.AppendAudit(ctx, tx, operations.Audit{Actor: "admin", Action: "admin_credit_batch_created", OccurredAt: at, Target: id, Reason: input.Reason, Result: "success"}); err != nil {
		return Batch{}, false, err
	}
	b, err = scanBatch(tx.QueryRow(ctx, `SELECT `+batchColumns+` FROM admin_credit_batches WHERE id=$1`, id))
	if err != nil {
		return Batch{}, false, err
	}
	return b, true, tx.Commit(ctx)
}

func (s *Service) ReadBatch(ctx context.Context, opaque, id string) (Batch, error) {
	var b Batch
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return b, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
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
