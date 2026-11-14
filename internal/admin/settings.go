package admin

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/operations"
	"github.com/jackc/pgx/v5"
)

type SettingsInput struct {
	RatePercent          string `json:"rate_percent"`
	PaymentExpirySeconds int    `json:"payment_expiry_seconds"`
	Version              int64  `json:"version"`
	Reason               string `json:"reason"`
}

var settingsRate = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

func (input *SettingsInput) validate() error {
	fields := map[string]string{}
	whole, fraction, _ := strings.Cut(input.RatePercent, ".")
	// numeric(9,6): reject lossy casts before PostgreSQL can silently round.
	// The maximum fee at Rp10.000.000 fits int64. No floating-point arithmetic.
	if len(input.RatePercent) > 128 || !settingsRate.MatchString(input.RatePercent) || len(strings.TrimLeft(whole, "0")) > 3 || len(strings.TrimRight(fraction, "0")) > 6 {
		fields["rate_percent"] = "Isi tarif 0–999.999999 sebagai decimal dengan titik, maksimal 6 angka pecahan tanpa pembulatan."
	}
	// PostgreSQL integer seconds fit time.Duration, including the fixed 2m window.
	if input.PaymentExpirySeconds <= 0 || input.PaymentExpirySeconds > 2147483647 {
		fields["payment_expiry_seconds"] = "Isi durasi bulat 1–2147483647 detik."
	}
	if input.Version <= 0 {
		fields["version"] = "Muat ulang untuk memperoleh versi pengaturan yang valid."
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Reason == "" || !utf8.ValidString(input.Reason) || strings.ContainsRune(input.Reason, 0) || utf8.RuneCountInString(input.Reason) > 500 {
		fields["reason"] = "Isi alasan internal 1–500 karakter tanpa NUL."
	}
	if len(fields) != 0 {
		return &identity.Error{Status: 400, Code: "validation_error", Message: "Periksa isian pengaturan.", Fields: fields}
	}
	return nil
}

func (s *Service) ReadSettings(ctx context.Context, opaque string) (operations.Settings, error) {
	if _, err := s.ReadDashboard(ctx, opaque); err != nil {
		return operations.Settings{}, err
	}
	return operations.ReadSettings(ctx, s.pool)
}

func (s *Service) SaveSettings(ctx context.Context, opaque string, input SettingsInput) (operations.Settings, error) {
	var result operations.Settings
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return result, err
	}
	if err = input.validate(); err != nil {
		return result, err
	}
	err = tx.QueryRow(ctx, `UPDATE global_settings SET rate_percent=$1,payment_expiry_seconds=$2,version=version+1,updated_at=$3,updated_by='admin' WHERE singleton AND version=$4 RETURNING rate_percent::text,payment_expiry_seconds,version,updated_at,updated_by`, input.RatePercent, input.PaymentExpirySeconds, s.now().UTC(), input.Version).Scan(&result.RatePercent, &result.PaymentExpirySeconds, &result.Version, &result.UpdatedAt, &result.UpdatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, &Error{409, "settings_conflict", "Pengaturan sudah berubah. Muat ulang untuk membaca versi terbaru sebelum menyimpan kembali."}
	}
	if err != nil {
		return result, err
	}
	result.UpdatedAt = result.UpdatedAt.UTC()
	if _, err = tx.Exec(ctx, `INSERT INTO global_settings_versions(version,rate_percent,payment_expiry_seconds,updated_at,updated_by,reason) VALUES($1,$2,$3,$4,$5,$6)`, result.Version, result.RatePercent, result.PaymentExpirySeconds, result.UpdatedAt, result.UpdatedBy, input.Reason); err != nil {
		return result, err
	}
	if err = operations.AppendAudit(ctx, tx, operations.Audit{Actor: "admin", Action: "global_settings_updated", OccurredAt: result.UpdatedAt, Target: fmt.Sprintf("global_settings/%d", result.Version), Reason: input.Reason, Result: "success"}); err != nil {
		return result, err
	}
	return result, tx.Commit(ctx)
}
