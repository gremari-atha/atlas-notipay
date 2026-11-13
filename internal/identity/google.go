package identity

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"atlas-notipay/internal/credit"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

const GoogleFlowLifetime = 10 * time.Minute
const GoogleCallbackPath = "/api/v1/auth/google/callback"

// Google wraps the external identity boundary. All claim checks remain enabled;
// only the issuer/HTTP transport is replaced by the controlled integration tests.
type Google struct {
	provider         *oidc.Provider
	clientID, secret string
}

// OIDC uses a boolean; Google's documented payload also shows literal strings.
// Accept only those exact signed values, never arbitrary truthy strings/numbers.
type googleEmailVerification bool

func (v *googleEmailVerification) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case "true", `"true"`:
		*v = true
	case "false", `"false"`, "null":
		*v = false
	default:
		return errors.New("invalid Google email verification claim")
	}
	return nil
}

func NewGoogle(ctx context.Context, clientID, secret, issuer string) (*Google, error) {
	if clientID == "" && secret == "" && issuer == "" {
		return nil, nil
	}
	if clientID == "" || secret == "" {
		return nil, errors.New("GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET must both be configured")
	}
	if issuer == "" {
		issuer = "https://accounts.google.com"
	}
	ctx = oidc.ClientContext(ctx, &http.Client{Timeout: 5 * time.Second})
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, errors.New("Google discovery unavailable; check configured issuer and network")
	}
	return &Google{provider: provider, clientID: clientID, secret: secret}, nil
}

func (s *Service) googleOAuth() oauth2.Config {
	return oauth2.Config{ClientID: s.google.clientID, ClientSecret: s.google.secret, Endpoint: s.google.provider.Endpoint(), RedirectURL: s.origin + GoogleCallbackPath, Scopes: []string{oidc.ScopeOpenID, "email"}}
}

func nonceFor(verifier string) string { return base64.RawURLEncoding.EncodeToString(digest(verifier)) }

func (s *Service) StartGoogle(ctx context.Context) (authorizationURL, verifier string, err error) {
	if s.google == nil {
		return "", "", failure(503, "google_unconfigured", "Login Google belum dikonfigurasi. Gunakan metode akun Anda atau hubungi Atlas.")
	}
	state, verifier := rand.Text(), oauth2.GenerateVerifier()
	now := s.now().UTC()
	if _, err := s.pool.Exec(ctx, `DELETE FROM google_login_flows WHERE expires_at<=$1`, now); err != nil {
		return "", "", err
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO google_login_flows(state_hash,browser_hash,expires_at) VALUES($1,$2,$3)`, digest(state), digest(verifier), now.Add(GoogleFlowLifetime)); err != nil {
		return "", "", err
	}
	config := s.googleOAuth()
	return config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oidc.Nonce(nonceFor(verifier))), verifier, nil
}

func invalidGoogle() error {
	return failure(400, "google_callback_invalid", "Login Google tidak valid atau kedaluwarsa. Mulai kembali dari tombol Google.")
}

func (s *Service) CompleteGoogle(ctx context.Context, state, verifier, code, providerError string) (User, string, error) {
	var u User
	if s.google == nil {
		return u, "", failure(503, "google_unconfigured", "Login Google belum dikonfigurasi.")
	}
	if state == "" || len(state) > 256 || len(verifier) < 43 || len(verifier) > 128 {
		return u, "", invalidGoogle()
	}
	// Atomic consumption binds the callback to the initiating browser and prevents
	// replay across concurrent callbacks or processes. No DB lock spans network I/O.
	var consumed bool
	err := s.pool.QueryRow(ctx, `DELETE FROM google_login_flows WHERE state_hash=$1 AND browser_hash=$2 AND expires_at>$3 RETURNING true`, digest(state), digest(verifier), s.now().UTC()).Scan(&consumed)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, "", invalidGoogle()
	}
	if err != nil {
		return u, "", err
	}
	if providerError != "" {
		return u, "", failure(400, "google_cancelled", "Login Google dibatalkan atau ditolak. Anda dapat mencoba lagi.")
	}
	if code == "" || len(code) > 4096 {
		return u, "", invalidGoogle()
	}
	config := s.googleOAuth()
	token, err := config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return u, "", failure(502, "google_login_failed", "Google belum berhasil mengautentikasi akun. Silakan coba lagi.")
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return u, "", invalidGoogle()
	}
	id, err := s.google.provider.Verifier(&oidc.Config{ClientID: s.google.clientID, SupportedSigningAlgs: []string{oidc.RS256}, Now: s.now}).Verify(ctx, raw)
	if err != nil || !s.now().Before(id.Expiry) || id.IssuedAt.IsZero() || id.IssuedAt.After(s.now().Add(time.Minute)) || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(nonceFor(verifier))) != 1 {
		return u, "", invalidGoogle()
	}
	var claims struct {
		Email           string                  `json:"email"`
		Verified        googleEmailVerification `json:"email_verified"`
		AuthorizedParty string                  `json:"azp"`
	}
	if id.Claims(&claims) != nil || id.Subject == "" || len(id.Subject) > 255 || (claims.AuthorizedParty != "" && claims.AuthorizedParty != s.google.clientID) || (len(id.Audience) > 1 && claims.AuthorizedParty != s.google.clientID) {
		return u, "", invalidGoogle()
	}
	email, err := normalizeEmail(claims.Email)
	if err != nil {
		return u, "", invalidGoogle()
	}
	if !claims.Verified {
		return u, "", failure(403, "google_email_unverified", "Email Google belum terverifikasi. Verifikasi email di Google sebelum mencoba lagi.")
	}
	return s.loginGoogleIdentity(ctx, id.Subject, email)
}

func (s *Service) loginGoogleIdentity(ctx context.Context, subject, email string) (User, string, error) {
	var u User
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return u, "", err
	}
	defer tx.Rollback(context.Background())
	now := s.now().UTC()
	// Both email and provider subject have database uniqueness. A conflicting
	// concurrent insert waits, then reads the winner; never links identities.
	_, err = tx.Exec(ctx, `INSERT INTO users(id,email,login_method,google_subject,email_verified_at,created_at) VALUES($1,$2,'google',$3,$4,$4) ON CONFLICT DO NOTHING`, rand.Text(), email, subject, now)
	if err != nil {
		return u, "", err
	}
	var storedSubject *string
	var frozen bool
	err = tx.QueryRow(ctx, `SELECT id,email,login_method,google_subject,email_verified_at IS NOT NULL,onboarding_completed_at IS NOT NULL,payments_blocked,access_frozen FROM users WHERE email=$1 FOR UPDATE`, email).Scan(&u.ID, &u.Email, &u.LoginMethod, &storedSubject, &u.EmailVerified, &u.OnboardingComplete, &u.PaymentsBlocked, &frozen)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, "", failure(409, "google_identity_conflict", "Identitas Google tidak cocok dengan email akun yang tersimpan. Hubungi Atlas.")
	}
	if err != nil {
		return u, "", err
	}
	if u.LoginMethod != "google" {
		return u, "", failure(409, "login_method_mismatch", "Email ini menggunakan metode login email dan password.")
	}
	if storedSubject == nil || *storedSubject != subject {
		return u, "", failure(409, "google_identity_conflict", "Identitas Google tidak cocok dengan email akun yang tersimpan. Hubungi Atlas.")
	}
	if frozen {
		return u, "", failure(403, "account_frozen", "Akses akun dibekukan. Hubungi Atlas.")
	}
	if _, err = tx.Exec(ctx, `INSERT INTO credit_accounts(user_id) VALUES($1) ON CONFLICT DO NOTHING`, u.ID); err != nil {
		return u, "", err
	}
	if _, err = tx.Exec(ctx, `UPDATE users SET email_verified_at=COALESCE(email_verified_at,$2) WHERE id=$1`, u.ID, now); err != nil {
		return u, "", err
	}
	if err = credit.PostRegistrationBonus(ctx, tx, u.ID, now); err != nil {
		return u, "", err
	}
	if err = tx.QueryRow(ctx, `SELECT balance FROM credit_accounts WHERE user_id=$1`, u.ID).Scan(&u.CreditBalance); err != nil {
		return u, "", err
	}
	session, err := s.createSession(ctx, tx, u.ID)
	if err != nil {
		return u, "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return u, "", err
	}
	u.EmailVerified = true
	u.route()
	return u, session, nil
}
