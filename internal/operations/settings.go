// Package operations owns persistent platform settings and their migrations.
package operations

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Settings struct {
	RatePercent          string    `json:"rate_percent"`
	PaymentExpirySeconds int       `json:"payment_expiry_seconds"`
	Version              int64     `json:"version"`
	UpdatedAt            time.Time `json:"updated_at"`
	UpdatedBy            string    `json:"updated_by"`
}

func ReadSettings(ctx context.Context, pool *pgxpool.Pool) (Settings, error) {
	var settings Settings
	err := pool.QueryRow(ctx, `SELECT rate_percent::text, payment_expiry_seconds,version,updated_at,updated_by FROM global_settings WHERE singleton`).Scan(&settings.RatePercent, &settings.PaymentExpirySeconds, &settings.Version, &settings.UpdatedAt, &settings.UpdatedBy)
	settings.UpdatedAt = settings.UpdatedAt.UTC()
	return settings, err
}

// Migrate serializes concurrent starters and applies each embedded migration
// exactly once, with schema changes and migration record in the same commit.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(4781091201)`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		var applied bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version=$1)`, name).Scan(&applied); err != nil {
			return err
		}
		if applied {
			continue
		}
		body, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, name); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
