package notification

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type TargetType string

const (
	TargetPayment    TargetType = "payment"
	TargetConnection TargetType = "connection"
	TargetMerchant   TargetType = "merchant"
	TargetAccount    TargetType = "account"
)

type Target struct {
	Type TargetType
	ID   string
}

type Message struct {
	Kind, Source, Title, Body string
	Target                    Target
}

// Record joins the producer's transaction. Source is a stable operation identity,
// not a tick or request ID, so future feature triggers can safely retry too.
// Producers supply object identity; only the inbox projection knows its URL.
func Record(ctx context.Context, tx pgx.Tx, userID string, message Message, at time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,created_at,object_type,object_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(user_id,source_id) DO NOTHING`, rand.Text(), userID, message.Kind, message.Source, message.Title, message.Body, at, message.Target.Type, message.Target.ID)
	return err
}

// ConnectionResult is called only after the worker fences and locks the
// connection. It shares the status/settlement commit, never a browser guess.
// A temporary error or saving a replacement token cannot close an incident.
func ConnectionResult(ctx context.Context, tx pgx.Tx, userID, connection, status string, at time.Time) error {
	if userID == "" { // Platform-owned connections do not have a user inbox.
		return nil
	}
	target := Target{Type: TargetConnection, ID: connection}
	var id string
	if status == "credentials_rejected" {
		err := tx.QueryRow(ctx, `INSERT INTO provider_credential_incidents(id,user_id,connection_id,opened_at)
			VALUES($1,$2,$3,$4) ON CONFLICT(connection_id) WHERE recovered_at IS NULL DO NOTHING RETURNING id`, rand.Text(), userID, connection, at).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return Record(ctx, tx, userID, Message{Kind: "credential_rejected", Source: "credential_rejected/" + id, Title: "Kredensial provider ditolak", Body: "Perbarui token untuk akun provider yang sama. Pemulihan menunggu akses provider yang benar-benar berhasil.", Target: target}, at)
	}
	if status == "healthy" {
		err := tx.QueryRow(ctx, `UPDATE provider_credential_incidents SET recovered_at=$2 WHERE connection_id=$1 AND recovered_at IS NULL RETURNING id`, connection, at).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return Record(ctx, tx, userID, Message{Kind: "connection_recovered", Source: "connection_recovered/" + id, Title: "Koneksi provider pulih", Body: "Akses provider berhasil. Insiden kredensial telah ditutup; status ini bukan sekadar token tersimpan.", Target: target}, at)
	}
	return nil
}
