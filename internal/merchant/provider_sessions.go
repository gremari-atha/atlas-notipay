package merchant

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/providersession"
	"github.com/jackc/pgx/v5"
)

type AuthView struct {
	ID            string                         `json:"id"`
	Provider      string                         `json:"provider"`
	State         string                         `json:"state"`
	Failure       string                         `json:"failure"`
	ConnectionID  string                         `json:"connection_id,omitempty"`
	ExpiresAt     time.Time                      `json:"expires_at"`
	Merchants     []providersession.Choice       `json:"merchants"`
	Stores        []providersession.Choice       `json:"stores"`
	FailureDetail *providersession.FailureDetail `json:"failure_detail,omitempty"`
}

// AuthGuard revalidates the caller at the final persistence boundary after
// potentially slow provider I/O. The HTTP layer supplies the actual session.
type AuthGuard func(context.Context, pgx.Tx) error

// SetProviderHTTP injects a controlled transport for tests. Production never
// reads endpoint overrides from an account, environment, or request body.
func (s *Service) SetProviderHTTP(h providersession.HTTP) { s.authHTTP = h }
func actor(userID string) string {
	if userID == "" {
		return "atlas"
	}
	return "user:" + userID
}
func authError(code string) error {
	status := 409
	if code == "temporary_failure" {
		status = 503
	}
	if code == "rate_limited" {
		status = 429
	}
	if strings.HasPrefix(code, "invalid") || code == "scope_invalid" || code == "password_required" {
		status = 400
	}
	messages := map[string]string{"temporary_failure": "Provider sementara tidak dapat diakses. Jangan menganggap sesi logged out.", "reauth_required": "Sesi akun provider tidak berlaku. Hubungkan ulang akun yang sama.", "captcha_required": "Provider meminta CAPTCHA. Selesaikan autentikasi di portal resmi; jangan mengulang otomatis.", "device_context_required": "Konteks perangkat belum tersedia, kedaluwarsa, atau belum diterima provider. Siapkan perangkat melalui browser milikmu; jangan mengulang permintaan OTP.", "password_required": "Akun meminta password sebagai langkah autentikasi sementara. Password tidak disimpan.", "rate_limited": "Tunggu sebelum memulai atau melanjutkan autentikasi lagi."}
	message := messages[code]
	if message == "" {
		message = "Autentikasi provider belum selesai. Periksa tahap, data dan pilihan akun/outlet."
	}
	return &identity.Error{Status: status, Code: "provider_" + code, Message: message}
}
func (s *Service) open(value []byte, purpose string) (string, error) {
	if s.secrets == nil || len(value) < 2 || value[0] != 1 {
		return "", secretsUnavailable()
	}
	plain, err := s.secrets.Open(nil, nil, value[1:], []byte(purpose))
	if err != nil {
		return "", secretsUnavailable()
	}
	return string(plain), nil
}

func (s *Service) StartProviderAuth(ctx context.Context, userID, key string, in providersession.Input, guards ...AuthGuard) (AuthView, error) {
	var view AuthView
	if s.secrets == nil {
		return view, secretsUnavailable()
	}
	if key == "" || len(key) > 128 || hasControl(key) || len(in.Phone) > 32 || hasControl(in.Phone) || len(in.Password) > 1024 || len(in.AccessToken) > 8192 || len(in.RefreshToken) > 8192 || len(in.DeviceReport) > 256*1024 || len(in.DeviceUserAgent) > 512 || hasControl(in.DeviceUserAgent) || len(in.DeviceID) > 128 || hasControl(in.DeviceID) || len(in.MerchantID) > 255 || hasControl(in.MerchantID) || len(in.StoreID) > 255 || hasControl(in.StoreID) || (in.Provider != "shopeepay" && in.Provider != "gopay") {
		return view, authError("invalid_request")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return view, err
	}
	defer tx.Rollback(context.Background())
	// Account advisory locking bounds start/retry side effects across processes.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,2701))`, actor(userID)); err != nil {
		return view, err
	}
	var existing string
	err = tx.QueryRow(ctx, `SELECT id FROM provider_auth_attempts WHERE actor=$1 AND start_key=$2`, actor(userID), key).Scan(&existing)
	if err == nil {
		_ = tx.Rollback(ctx)
		return s.ReadProviderAuth(ctx, userID, existing)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return view, err
	}
	var recent bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM provider_auth_attempts WHERE actor=$1 AND created_at>now()-interval '1 minute')`, actor(userID)).Scan(&recent); err != nil {
		return view, err
	}
	if recent {
		return view, authError("rate_limited")
	}
	var connection any
	var connectionVersion any
	if in.ConnectionID != "" {
		var actual string
		var version int
		err = tx.QueryRow(ctx, `SELECT provider,credential_version FROM provider_connections WHERE id=$1 AND user_id IS NOT DISTINCT FROM NULLIF($2,'') AND owner_kind=CASE WHEN $2='' THEN 'atlas' ELSE 'user' END`, in.ConnectionID, userID).Scan(&actual, &version)
		if errors.Is(err, pgx.ErrNoRows) {
			return view, NotFound()
		}
		if err != nil {
			return view, err
		}
		if actual != in.Provider || !in.SameAccountConfirmed {
			return view, authError("scope_invalid")
		}
		connection = in.ConnectionID
		connectionVersion = version
	}
	view.ID = rand.Text()
	_, err = tx.Exec(ctx, `INSERT INTO provider_auth_attempts(id,actor,start_key,provider,connection_id,state,encrypted,expires_at,lease_until,same_account_confirmed,connection_version) VALUES($1,$2,$3,$4,$5,'starting',$6,now()+interval '15 minutes',now()+interval '90 seconds',$7,$8)`, view.ID, actor(userID), key, in.Provider, connection, s.seal("{}", "provider_auth/"+actor(userID)+"/"+view.ID), in.SameAccountConfirmed, connectionVersion)
	if err != nil {
		return view, err
	}
	if err = tx.Commit(ctx); err != nil {
		return view, err
	}
	work, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	session, authErr := s.authHTTP.Start(work, in)
	state := session.Stage
	failure := providersession.Code(authErr)
	if authErr != nil {
		state = "failed"
	}
	_, err = s.pool.Exec(ctx, `UPDATE provider_auth_attempts SET state=$2,failure=$3,encrypted=$4,lease_until=CASE WHEN $2='ready' THEN lease_until ELSE NULL END WHERE id=$1 AND generation=1`, view.ID, state, failure, s.seal(providersession.Encode(session), "provider_auth/"+actor(userID)+"/"+view.ID))
	if err != nil {
		return view, err
	}
	if authErr != nil {
		return s.ReadProviderAuth(ctx, userID, view.ID)
	}
	if session.Stage == "ready" {
		if err = s.finishProviderAuth(ctx, userID, view.ID, 1, session, guards...); err != nil {
			s.failProviderAuth(ctx, view.ID, 1, err)
			return view, err
		}
	}
	return s.ReadProviderAuth(ctx, userID, view.ID)
}

func (s *Service) ReadProviderAuth(ctx context.Context, userID, id string) (AuthView, error) {
	var v AuthView
	var encrypted []byte
	var verifying bool
	err := s.pool.QueryRow(ctx, `SELECT id,provider,CASE WHEN state='verifying_challenge' AND lease_until<=now() THEN 'failed' ELSE state END,CASE WHEN state='verifying_challenge' AND lease_until<=now() THEN 'recovery_required' ELSE failure END,COALESCE(connection_id,''),expires_at,encrypted,state='verifying_challenge' FROM provider_auth_attempts WHERE id=$1 AND actor=$2`, id, actor(userID)).Scan(&v.ID, &v.Provider, &v.State, &v.Failure, &v.ConnectionID, &v.ExpiresAt, &encrypted, &verifying)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, NotFound()
	}
	if err != nil {
		return v, err
	}
	if time.Now().After(v.ExpiresAt) && v.State != "complete" {
		v.State = "expired"
		return v, nil
	}
	plain, err := s.open(encrypted, "provider_auth/"+actor(userID)+"/"+id)
	if err != nil {
		return v, err
	}
	var session providersession.Session
	_ = json.Unmarshal([]byte(plain), &session)
	v.Merchants, v.Stores = session.Merchants, session.Stores
	if v.State == "failed" && !verifying {
		v.FailureDetail = providersession.SafeFailureDetail(session.FailureDetail)
	}
	return v, nil
}

// Expired challenge material is not permanent payment evidence. Retain only its
// idempotency/status row; clear cookies/nonces once no operation can own its lease.
func (s *Service) PurgeExpiredProviderAuth(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `UPDATE provider_auth_attempts SET encrypted=''::bytea,state='expired',lease_until=NULL WHERE id IN (SELECT id FROM provider_auth_attempts WHERE expires_at<=now() AND state NOT IN ('complete','expired') AND (lease_until IS NULL OR lease_until<=now()) LIMIT 100)`)
	return err
}

func (s *Service) StepProviderAuth(ctx context.Context, userID, id, action string, in providersession.Input, guards ...AuthGuard) (AuthView, error) {
	var v AuthView
	var encrypted []byte
	var generation int64
	var state string
	// Persist the verify-in-flight marker before any potentially consuming HTTP.
	// A process crash cannot make the old challenge claimable after lease expiry.
	err := s.pool.QueryRow(ctx, `UPDATE provider_auth_attempts SET lease_until=now()+interval '90 seconds',generation=generation+1,attempts=attempts+1,state=CASE WHEN $3='verify' AND state='awaiting_challenge' THEN 'verifying_challenge' ELSE state END WHERE id=$1 AND actor=$2 AND expires_at>now() AND (lease_until IS NULL OR lease_until<=now()) AND attempts<10 AND state IN ('awaiting_challenge','selecting_merchant','selecting_store') RETURNING encrypted,generation,state`, id, actor(userID), action).Scan(&encrypted, &generation, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, readErr := s.ReadProviderAuth(ctx, userID, id); readErr != nil {
			return v, readErr
		}
		return v, authError("rate_limited")
	}
	if err != nil {
		return v, err
	}
	plain, err := s.open(encrypted, "provider_auth/"+actor(userID)+"/"+id)
	if err != nil {
		return v, err
	}
	var session providersession.Session
	if json.Unmarshal([]byte(plain), &session) != nil {
		return v, secretsUnavailable()
	}
	state = session.Stage
	work, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	next, authErr := s.authHTTP.Step(work, session, action, in)
	if authErr != nil {
		failure := providersession.Code(authErr)
		if failure == "reauth_required" || failure == "captcha_required" || failure == "recovery_required" {
			state = "failed"
		}
		// Persist only safe terminal diagnostics alongside the OLD session. Never
		// save partial post-OTP credentials or make a consumed challenge retryable.
		session.FailureDetail = nil
		if state == "failed" {
			session.FailureDetail = providersession.FailureDetailOf(authErr)
		}
		_, err = s.pool.Exec(ctx, `UPDATE provider_auth_attempts SET state=$3,failure=$4,lease_until=NULL,encrypted=$5 WHERE id=$1 AND generation=$2`, id, generation, state, failure, s.seal(providersession.Encode(session), "provider_auth/"+actor(userID)+"/"+id))
		if err != nil {
			return v, err
		}
		return s.ReadProviderAuth(ctx, userID, id)
	}
	if next.Stage == "ready" {
		if err = s.finishProviderAuth(ctx, userID, id, generation, next, guards...); err != nil {
			s.failProviderAuth(ctx, id, generation, err)
			return v, err
		}
	} else {
		_, err = s.pool.Exec(ctx, `UPDATE provider_auth_attempts SET state=$3,failure='',encrypted=$4,lease_until=NULL WHERE id=$1 AND generation=$2 AND lease_until>now()`, id, generation, next.Stage, s.seal(providersession.Encode(next), "provider_auth/"+actor(userID)+"/"+id))
		if err != nil {
			return v, err
		}
	}
	return s.ReadProviderAuth(ctx, userID, id)
}

// Completion can fail after the provider succeeded (e.g. a newer reconnect won).
// Do not leave a ready-but-unsaved attempt with no actionable recovery state.
// An ambiguous successful commit must never be overwritten with failure.
func (s *Service) failProviderAuth(ctx context.Context, id string, generation int64, cause error) {
	code := "temporary_failure"
	var domain *identity.Error
	if errors.As(cause, &domain) && strings.HasPrefix(domain.Code, "provider_") {
		code = strings.TrimPrefix(domain.Code, "provider_")
	}
	_, _ = s.pool.Exec(ctx, `UPDATE provider_auth_attempts SET state='failed',failure=$3,lease_until=NULL WHERE id=$1 AND generation=$2 AND state<>'complete'`, id, generation, code)
}

func (s *Service) finishProviderAuth(ctx context.Context, userID, id string, generation int64, session providersession.Session, guards ...AuthGuard) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if userID != "" {
		var verified, frozen bool
		if err = tx.QueryRow(ctx, `SELECT email_verified_at IS NOT NULL,access_frozen FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&verified, &frozen); err != nil {
			return err
		}
		if !verified || frozen {
			return authError("scope_invalid")
		}
	}
	for _, guard := range guards {
		if err = guard(ctx, tx); err != nil {
			return err
		}
	}
	var connection string
	var expectedVersion *int
	err = tx.QueryRow(ctx, `SELECT COALESCE(connection_id,''),connection_version FROM provider_auth_attempts WHERE id=$1 AND actor=$2 AND generation=$3 AND lease_until>now() AND expires_at>now() FOR UPDATE`, id, actor(userID), generation).Scan(&connection, &expectedVersion)
	if err != nil {
		return authError("temporary_failure")
	}
	if connection == "" {
		connection = rand.Text()
		_, err = tx.Exec(ctx, `INSERT INTO provider_connections(id,user_id,owner_kind,provider,token_encrypted,auth_state,provider_account_id,provider_merchant_id,provider_store_id) VALUES($1,NULLIF($2,''),CASE WHEN $2='' THEN 'atlas' ELSE 'user' END,$3,$4,'ready',$5,$6,$7)`, connection, userID, session.Provider, s.seal(providersession.Encode(session), "provider_token/"+userID+"/"+connection), session.AccountID, session.MerchantID, session.StoreID)
	} else {
		var oldAccount, oldMerchant, oldStore string
		var actualVersion int
		if err = tx.QueryRow(ctx, `SELECT provider_account_id,provider_merchant_id,provider_store_id,credential_version FROM provider_connections WHERE id=$1 FOR UPDATE`, connection).Scan(&oldAccount, &oldMerchant, &oldStore, &actualVersion); err != nil {
			return err
		}
		if expectedVersion == nil || actualVersion != *expectedVersion {
			return authError("scope_invalid")
		}
		if (oldAccount != "" && oldAccount != session.AccountID) || (oldMerchant != "" && oldMerchant != session.MerchantID) || (oldStore != "" && oldStore != session.StoreID) {
			return authError("scope_invalid")
		}
		_, err = tx.Exec(ctx, `UPDATE provider_connections SET token_encrypted=$2,credential_version=credential_version+1,status='untested',auth_state='ready',provider_account_id=$3,provider_merchant_id=$4,provider_store_id=$5,refresh_lease_until=NULL,refresh_pending_validation=false WHERE id=$1`, connection, s.seal(providersession.Encode(session), "provider_token/"+userID+"/"+connection), session.AccountID, session.MerchantID, session.StoreID)
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE connection_jobs SET due_at=now(),lease_until=NULL,generation=generation+1,attempts=0 WHERE connection_id=$1`, connection); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE provider_auth_attempts SET connection_id=$2,state='complete',failure='',encrypted=$3,lease_until=NULL WHERE id=$1`, id, connection, s.seal("{}", "provider_auth/"+actor(userID)+"/"+id))
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) ConnectionAuth(ctx context.Context, c *Connection) error {
	return s.pool.QueryRow(ctx, `SELECT auth_state,provider_merchant_id,provider_store_id FROM provider_connections WHERE id=$1`, c.ID).Scan(&c.AuthState, &c.SourceMerchantID, &c.SourceStoreID)
}

// RefreshProvider claims before network I/O and CASes the entire rotated session.
// It never marks a feed healthy. A newer user reconnect always fences this result.
func (s *Service) RefreshProvider(ctx context.Context, userID, connection string, version int) error {
	var encrypted []byte
	var provider string
	var generation int64
	var pending bool
	err := s.pool.QueryRow(ctx, `UPDATE provider_connections SET refresh_lease_until=now()+interval '60 seconds',refresh_generation=refresh_generation+1,auth_state='refreshing' WHERE id=$1 AND user_id IS NOT DISTINCT FROM NULLIF($3,'') AND credential_version=$2 AND (refresh_lease_until IS NULL OR refresh_lease_until<=now()) RETURNING token_encrypted,provider,refresh_generation,refresh_pending_validation`, connection, version, userID).Scan(&encrypted, &provider, &generation, &pending)
	if errors.Is(err, pgx.ErrNoRows) {
		return authError("temporary_failure")
	}
	if err != nil {
		return err
	}
	plain, err := s.OpenProviderToken(userID, connection, encrypted)
	session, decodeErr := providersession.Decode(plain, provider)
	var next providersession.Session
	if err == nil && decodeErr == nil && !pending {
		next, err = s.authHTTP.Refresh(ctx, session)
	} else {
		err = &providersession.Error{Reason: "reauth_required"}
	}
	if err != nil {
		code := providersession.Code(err)
		state := "temporary_failure"
		if code == "reauth_required" || code == "scope_invalid" || code == "captcha_required" {
			state = "reauth_required"
		}
		_, saveErr := s.pool.Exec(ctx, `UPDATE provider_connections SET auth_state=$3,refresh_lease_until=NULL WHERE id=$1 AND credential_version=$2 AND refresh_generation=$4 AND refresh_lease_until>now()`, connection, version, state, generation)
		if saveErr != nil {
			return saveErr
		}
		return authError(state)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	updated, err := tx.Exec(ctx, `UPDATE provider_connections SET token_encrypted=$3,credential_version=credential_version+1,auth_state='ready',status='untested',refresh_lease_until=NULL,refresh_pending_validation=true WHERE id=$1 AND credential_version=$2 AND refresh_generation=$4 AND refresh_lease_until>now()`, connection, version, s.seal(providersession.Encode(next), "provider_token/"+userID+"/"+connection), generation)
	if err != nil {
		return err
	}
	if updated.RowsAffected() == 0 {
		return authError("temporary_failure")
	}
	if _, err = tx.Exec(ctx, `UPDATE connection_jobs SET due_at=now(),lease_until=NULL,generation=generation+1,attempts=0 WHERE connection_id=$1`, connection); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
