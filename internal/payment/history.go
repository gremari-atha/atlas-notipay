package payment

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type Page struct {
	Items      []Payment `json:"items"`
	NextCursor string    `json:"next_cursor"`
}

type historyCursor struct {
	Version int    `json:"v"`
	ID      string `json:"id"`
	Filters string `json:"filters"`
}

// List shares validation, authorization and bounded database filtering between
// dashboard sessions and integration keys. All filters are exact and combined.
func (s *Service) List(ctx context.Context, userID string, query url.Values) (Page, error) {
	page := Page{Items: []Payment{}}
	invalid := func() error {
		return failure(400, "validation_error", "Filter tidak valid. Periksa status, waktu RFC 3339, cursor, dan batas 1–100.")
	}
	args := []any{userID}
	where := []string{"p.user_id=$1"}
	add := func(expression string, value any) {
		args = append(args, value)
		where = append(where, fmt.Sprintf(expression, len(args)))
	}
	limit := 50
	var from, before time.Time
	filterValues := url.Values{}
	// Stable clause ordering also keeps prepared statements reusable across reads.
	for _, key := range slices.Sorted(maps.Keys(query)) {
		values := query[key]
		if len(values) != 1 || !utf8.ValidString(values[0]) || strings.ContainsRune(values[0], 0) {
			return page, invalid()
		}
		value := values[0]
		if key != "cursor" && key != "limit" && value != "" {
			filterValues.Set(key, value)
		}
		switch key {
		case "kind":
			if value != "" {
				if value != "payment" && value != "credit_purchase" {
					return page, invalid()
				}
				add("p.kind=$%d", value)
			}
		case "merchant_code", "id", "reference_id":
			maxLength := 128
			if key == "merchant_code" {
				maxLength = 64
			}
			if utf8.RuneCountInString(value) > maxLength {
				return page, invalid()
			}
			if value != "" {
				expression := "p.snapshot->>'" + key + "'=$%d"
				if key == "id" {
					expression = "p.id=$%d"
				}
				add(expression, value)
			}
		case "status":
			if value == "active" {
				where = append(where, "p.status IN ('pending','verifying')")
				break
			}
			if value != "" {
				if value != "pending" && value != "verifying" && value != "success" && value != "expired" {
					return page, invalid()
				}
				add("p.status=$%d", value)
			}
		case "created_from", "created_before":
			if value != "" {
				at, err := time.Parse(time.RFC3339Nano, value)
				if err != nil {
					return page, invalid()
				}
				if key == "created_from" {
					from = at
					add("p.created_at >= $%d", at)
				} else {
					before = at
					add("p.created_at < $%d", at)
				}
			}
		case "limit":
			var err error
			limit, err = strconv.Atoi(value)
			if err != nil || limit < 1 || limit > 100 {
				return page, invalid()
			}
		case "cursor":
			if len(value) > 1024 {
				return page, invalid()
			}
		default:
			return page, invalid()
		}
	}
	if !from.IsZero() && !before.IsZero() && !from.Before(before) {
		return page, invalid()
	}
	digest := sha256.Sum256([]byte(filterValues.Encode()))
	filters := base64.RawURLEncoding.EncodeToString(digest[:])
	if value := query.Get("cursor"); value != "" {
		var cursor historyCursor
		encoded, err := base64.RawURLEncoding.DecodeString(value)
		if err != nil || json.Unmarshal(encoded, &cursor) != nil || cursor.Version != 1 || cursor.Filters != filters || cursor.ID == "" || len(cursor.ID) > 128 || strings.ContainsRune(cursor.ID, 0) {
			return page, invalid()
		}
		// Never use a cursor's claimed timestamp/owner. Resolve the immutable
		// anchor under the caller's ownership, even when filters/status changed.
		var at time.Time
		err = s.pool.QueryRow(ctx, `SELECT created_at FROM payments WHERE user_id=$1 AND id=$2`, userID, cursor.ID).Scan(&at)
		if errors.Is(err, pgx.ErrNoRows) {
			return page, invalid()
		}
		if err != nil {
			return page, err
		}
		args = append(args, at, cursor.ID)
		where = append(where, fmt.Sprintf("(p.created_at,p.id) < ($%d,$%d)", len(args)-1, len(args)))
	}
	args = append(args, limit+1)
	// Filter on the original indexed snapshot, not the JSON-enriched projection.
	// The latter includes the linked correction but must not hide history indexes.
	rows, err := s.pool.Query(ctx, `SELECT d.snapshot,p.status,p.status_version FROM payments p JOIN payment_details d ON d.id=p.id WHERE `+strings.Join(where, " AND ")+fmt.Sprintf(" ORDER BY p.created_at DESC,p.id DESC LIMIT $%d", len(args)), args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return page, err
		}
		p.ServerNow = s.now().UTC()
		page.Items = append(page.Items, p)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if len(page.Items) > limit {
		page.Items = page.Items[:limit]
		encoded, err := json.Marshal(historyCursor{1, page.Items[limit-1].ID, filters})
		if err != nil {
			return page, err
		}
		page.NextCursor = base64.RawURLEncoding.EncodeToString(encoded)
	}
	return page, nil
}
