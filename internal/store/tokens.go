package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// TokenRecord represents a scoped bearer token stored in SQLite (hash only).
type TokenRecord struct {
	Name       string   `json:"name"`
	SHA256     string   `json:"sha256,omitempty"`
	Chats      []string `json:"chats"`
	MaxAgeDays int      `json:"max_age_days"`
	CreatedAt  int64    `json:"created_at"`
	LastUsedAt int64    `json:"last_used_at,omitempty"`
}

// ListTokens returns all API tokens (without exposing hashes when masked if needed; hashes are one-way).
func (s *Store) ListTokens(ctx context.Context) ([]TokenRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT name, sha256, chats_json, max_age_days, created_at, COALESCE(last_used_at, 0)
		FROM api_tokens
		ORDER BY created_at DESC, LOWER(name) ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list tokens: %w", err)
	}
	defer rows.Close()

	var out []TokenRecord
	for rows.Next() {
		var t TokenRecord
		var chatsJSON string
		if err := rows.Scan(&t.Name, &t.SHA256, &chatsJSON, &t.MaxAgeDays, &t.CreatedAt, &t.LastUsedAt); err != nil {
			return nil, fmt.Errorf("scan token: %w", err)
		}
		if err := json.Unmarshal([]byte(chatsJSON), &t.Chats); err != nil || len(t.Chats) == 0 {
			t.Chats = []string{"*"}
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CreateToken persists a new API token hash and scope into api_tokens.
func (s *Store) CreateToken(ctx context.Context, name, sha256Hex string, chats []string, maxAgeDays int) (TokenRecord, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return TokenRecord{}, fmt.Errorf("token name is required")
	}
	if len(chats) == 0 {
		chats = []string{"*"}
	}
	if maxAgeDays < 0 {
		maxAgeDays = 0
	}
	chatsJSON, err := json.Marshal(chats)
	if err != nil {
		return TokenRecord{}, err
	}
	now := time.Now().Unix()

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO api_tokens (name, sha256, chats_json, max_age_days, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, name, strings.ToLower(strings.TrimSpace(sha256Hex)), string(chatsJSON), maxAgeDays, now)
	if err != nil {
		return TokenRecord{}, fmt.Errorf("create token %q: %w", name, err)
	}

	return TokenRecord{
		Name:       name,
		Chats:      chats,
		MaxAgeDays: maxAgeDays,
		CreatedAt:  now,
	}, nil
}

// RevokeToken deletes an API token by name.
func (s *Store) RevokeToken(ctx context.Context, name string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM api_tokens WHERE name = ?`, strings.TrimSpace(name))
	if err != nil {
		return false, fmt.Errorf("revoke token %q: %w", name, err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// TouchTokenLastUsed updates last_used_at asynchronously or inline when a token authenticates.
func (s *Store) TouchTokenLastUsed(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE name = ?`, time.Now().Unix(), name)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("touch token last_used_at: %w", err)
	}
	return nil
}
