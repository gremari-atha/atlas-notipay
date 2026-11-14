package webhook

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Run struct {
	ID            string    `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	Deadline      time.Time `json:"deadline"`
	NextAttemptAt time.Time `json:"next_attempt_at"`
	Attempts      int       `json:"attempts"`
	Status        string    `json:"status"`
	Kind          string    `json:"kind"`
	Active        bool      `json:"active"`
	History       []Attempt `json:"history"`
}
type Attempt struct {
	Number               int        `json:"number"`
	StartedAt            time.Time  `json:"started_at"`
	FinishedAt           *time.Time `json:"finished_at"`
	Destination          string     `json:"destination"`
	ConfigurationVersion int64      `json:"configuration_version"`
	HTTPStatus           *int       `json:"http_status"`
	Outcome              string     `json:"outcome"`
}

// History is called only after the payment boundary has authorized its owner.
func History(ctx context.Context, pool *pgxpool.Pool, eventID string, now time.Time) ([]Run, error) {
	rows, err := pool.Query(ctx, `SELECT id,created_at,deadline,next_attempt_at,attempts,status,kind,status='pending' AND deadline>$2 FROM webhook_runs WHERE event_id=$1 ORDER BY created_at,id`, eventID, now)
	if err != nil {
		return nil, err
	}
	runs := []Run{}
	for rows.Next() {
		var run Run
		if err = rows.Scan(&run.ID, &run.CreatedAt, &run.Deadline, &run.NextAttemptAt, &run.Attempts, &run.Status, &run.Kind, &run.Active); err != nil {
			rows.Close()
			return nil, err
		}
		run.History = []Attempt{}
		runs = append(runs, run)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range runs {
		rows, err := pool.Query(ctx, `SELECT number,started_at,finished_at,destination,configuration_version,http_status,outcome FROM webhook_attempts WHERE run_id=$1 ORDER BY number`, runs[i].ID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var a Attempt
			if err = rows.Scan(&a.Number, &a.StartedAt, &a.FinishedAt, &a.Destination, &a.ConfigurationVersion, &a.HTTPStatus, &a.Outcome); err != nil {
				rows.Close()
				return nil, err
			}
			runs[i].History = append(runs[i].History, a)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	return runs, nil
}
