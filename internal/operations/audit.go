package operations

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Audit records administrative changes in the same transaction as the change.
// Callers supply domain descriptions, never credentials or raw request bodies.
type Audit struct {
	ID         int64     `json:"id"`
	Actor      string    `json:"actor"`
	Action     string    `json:"action"`
	OccurredAt time.Time `json:"occurred_at"`
	Target     string    `json:"target"`
	Reason     string    `json:"reason"`
	Result     string    `json:"result"`
}

func AppendAudit(ctx context.Context, tx pgx.Tx, event Audit) error {
	_, err := tx.Exec(ctx, `INSERT INTO admin_audit(actor,action,occurred_at,target,reason,result) VALUES($1,$2,$3,$4,$5,$6)`, event.Actor, event.Action, event.OccurredAt, event.Target, event.Reason, event.Result)
	return err
}

func ReadAudit(ctx context.Context, tx pgx.Tx) ([]Audit, error) {
	rows, err := tx.Query(ctx, `SELECT id,actor,action,occurred_at,target,reason,result FROM admin_audit ORDER BY id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []Audit{}
	for rows.Next() {
		var event Audit
		if err := rows.Scan(&event.ID, &event.Actor, &event.Action, &event.OccurredAt, &event.Target, &event.Reason, &event.Result); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}
