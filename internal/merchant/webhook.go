package merchant

import (
	"context"
	"crypto/rand"
	"errors"

	"atlas-notipay/internal/identity"
	"github.com/jackc/pgx/v5"
)

// RotateWebhookSecret reveals only the newly generated secret in this response.
// Configuration reads remain masked; a lost response is recovered by rotating again.
func (s *Service) RotateWebhookSecret(ctx context.Context, user identity.User, id string) (map[string]any, error) {
	if s.secrets == nil {
		return nil, secretsUnavailable()
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	if err := lockOwner(ctx, tx, user); err != nil {
		return nil, err
	}
	secret := rand.Text() + rand.Text()
	var version int64
	err = tx.QueryRow(ctx, `UPDATE merchants SET webhook_secret_encrypted=$3 WHERE id=$1 AND user_id=$2 AND owner_kind='user' RETURNING webhook_config_version`, id, user.ID, s.seal(secret, "webhook_secret/"+user.ID+"/"+id)).Scan(&version)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, NotFound()
		}
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return map[string]any{"secret": secret, "configuration_version": version}, nil
}

// OpenWebhookSecret is exclusively for delivery workers, never configuration reads.
func (s *Service) OpenWebhookSecret(userID, merchantID string, envelope []byte) (string, error) {
	if s.secrets == nil || len(envelope) < 2 || envelope[0] != 1 {
		return "", errors.New("webhook credential unavailable")
	}
	plain, err := s.secrets.Open(nil, nil, envelope[1:], []byte("webhook_secret/"+userID+"/"+merchantID))
	if err != nil {
		return "", errors.New("webhook credential unavailable")
	}
	return string(plain), nil
}
