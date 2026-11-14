package admin

import (
	"atlas-notipay/internal/credit"
	"atlas-notipay/internal/identity"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// User exposes only the identity and account state needed for Admin actions.
type User struct {
	ID                 string `json:"id"`
	Email              string `json:"email"`
	LoginMethod        string `json:"login_method"`
	EmailVerified      bool   `json:"email_verified"`
	OnboardingComplete bool   `json:"onboarding_complete"`
	PaymentsBlocked    bool   `json:"payments_blocked"`
	AccessFrozen       bool   `json:"access_frozen"`
	Balance            int64  `json:"balance"`
}

func (u User) MarshalJSON() ([]byte, error) {
	type fields User
	return json.Marshal(struct {
		fields
		BalanceExact string `json:"balance_exact"`
	}{fields(u), strconv.FormatInt(u.Balance, 10)})
}

type Users struct {
	Items      []User `json:"items"`
	NextCursor string `json:"next_cursor"`
}

func invalidField(field, message string) error {
	return &identity.Error{Status: 400, Code: "validation_error", Message: message, Fields: map[string]string{field: message}}
}

func plainText(value string, multiline bool) bool {
	return utf8.ValidString(value) && !strings.ContainsFunc(value, func(r rune) bool {
		return unicode.IsControl(r) && !(multiline && (r == '\n' || r == '\r' || r == '\t'))
	})
}

const userColumns = `u.id,u.email,u.login_method,u.email_verified_at IS NOT NULL,u.onboarding_completed_at IS NOT NULL,u.payments_blocked,u.access_frozen,c.balance`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.LoginMethod, &u.EmailVerified, &u.OnboardingComplete, &u.PaymentsBlocked, &u.AccessFrozen, &u.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		err = &Error{404, "not_found", "Pengguna tidak ditemukan."}
	}
	return u, err
}

// SearchUsers is bounded and uses an email keyset, not an unbounded account dump.
// '%' and '_' are literal search text, never SQL wildcard operators.
func (s *Service) SearchUsers(ctx context.Context, opaque, query, after string) (Users, error) {
	page := Users{Items: []User{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return page, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return page, err
	}
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 254 || !plainText(query, false) || len(after) > 254 || !plainText(after, false) {
		return page, invalidField("q", "Isi email atau ID Pengguna, maksimal 254 byte tanpa karakter kontrol.")
	}
	rows, err := tx.Query(ctx, `SELECT `+userColumns+` FROM users u JOIN credit_accounts c ON c.user_id=u.id
		WHERE (strpos(u.email,lower($1))>0 OR u.id=$1) AND u.email>$2 ORDER BY u.email LIMIT 51`, query, after)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		u, scanErr := scanUser(rows)
		if scanErr != nil {
			rows.Close()
			return page, scanErr
		}
		page.Items = append(page.Items, u)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	if len(page.Items) > 50 {
		page.Items = page.Items[:50]
		page.NextCursor = page.Items[49].Email
	}
	return page, tx.Commit(ctx)
}

type UserDetail struct {
	User         User           `json:"user"`
	Credits      credit.History `json:"credits"`
	Restrictions []Restriction  `json:"restrictions"`
}

func (s *Service) ReadUser(ctx context.Context, opaque, id string) (UserDetail, error) {
	var detail UserDetail
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return detail, err
	}
	defer tx.Rollback(context.Background())
	if err = s.authorize(ctx, tx, opaque); err != nil {
		return detail, err
	}
	detail.User, err = scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM users u JOIN credit_accounts c ON c.user_id=u.id WHERE u.id=$1`, id))
	if err != nil {
		return detail, err
	}
	if detail.Restrictions, err = readRestrictions(ctx, tx, id); err != nil {
		return detail, err
	}
	if err = tx.Commit(ctx); err != nil {
		return detail, err
	}
	detail.Credits, err = credit.Read(ctx, s.pool, id)
	// Use the ledger read's snapshot for both displayed balances.
	detail.User.Balance = detail.Credits.Balance
	return detail, err
}
