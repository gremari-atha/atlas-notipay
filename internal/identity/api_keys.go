package identity

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// APIKey is safe to return on every read. The verifier never enters this projection.
type APIKey struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Prefix    string     `json:"prefix"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at"`
}

type CreatedAPIKey struct {
	APIKey
	Secret string `json:"secret"`
}

func (s *Service) AuthenticateAPIKey(ctx context.Context, token string) (User, error) {
	if !strings.HasPrefix(token, "atlas_") || len(token) != 49 {
		return User{}, failure(401, "unauthenticated", "API key tidak valid atau telah dicabut.")
	}
	u, err := authenticatedUser(s.pool.QueryRow(ctx, `SELECT u.id,u.email,u.login_method,u.email_verified_at IS NOT NULL,u.onboarding_completed_at IS NOT NULL,u.payments_blocked,u.access_frozen,c.balance FROM api_keys k JOIN users u ON u.id=k.user_id JOIN credit_accounts c ON c.user_id=u.id WHERE k.token_hash=$1 AND k.revoked_at IS NULL`, digest(token)))
	u.credentialHash, u.apiKey = digest(token), true
	return u, err
}

func (s *Service) CreateAPIKey(ctx context.Context, u User, name string) (CreatedAPIKey, error) {
	var result CreatedAPIKey
	if err := RequireDashboard(u, false); err != nil {
		return result, err
	}
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 100 || strings.ContainsFunc(name, unicode.IsControl) {
		return result, &Error{400, "validation_error", "Periksa nama API key.", map[string]string{"name": "Isi nama 1–100 karakter tanpa karakter kontrol."}}
	}
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return result, err
	}
	result.Secret = "atlas_" + base64.RawURLEncoding.EncodeToString(bytes)
	result.APIKey = APIKey{ID: rand.Text(), Name: name, Prefix: result.Secret[:14] + "…", CreatedAt: s.now().UTC()}
	_, err := s.pool.Exec(ctx, `INSERT INTO api_keys(id,user_id,name,prefix,token_hash,created_at) VALUES($1,$2,$3,$4,$5,$6)`, result.ID, u.ID, result.Name, result.Prefix, digest(result.Secret), result.CreatedAt)
	return result, err
}

func (s *Service) ReadAPIKeys(ctx context.Context, userID, id, after string) ([]APIKey, error) {
	items := []APIKey{}
	rows, err := s.pool.Query(ctx, `SELECT id,name,prefix,created_at,revoked_at FROM api_keys WHERE user_id=$1 AND ($2='' OR id=$2) AND ($3='' OR (created_at,id)>(SELECT a.created_at,a.id FROM api_keys a WHERE a.user_id=$1 AND a.id=$3)) ORDER BY created_at,id LIMIT 100`, userID, id, after)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var key APIKey
		if err := rows.Scan(&key.ID, &key.Name, &key.Prefix, &key.CreatedAt, &key.RevokedAt); err != nil {
			return items, err
		}
		items = append(items, key)
	}
	return items, rows.Err()
}

func apiKeyNotFound() error {
	return failure(404, "not_found", "API key tidak ditemukan.")
}

func (s *Service) RevokeAPIKey(ctx context.Context, userID, id string) (APIKey, error) {
	var key APIKey
	err := s.pool.QueryRow(ctx, `UPDATE api_keys SET revoked_at=COALESCE(revoked_at,$3) WHERE user_id=$1 AND id=$2 RETURNING id,name,prefix,created_at,revoked_at`, userID, id, s.now().UTC()).Scan(&key.ID, &key.Name, &key.Prefix, &key.CreatedAt, &key.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = apiKeyNotFound()
	}
	return key, err
}
