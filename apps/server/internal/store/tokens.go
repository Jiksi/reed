package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type TokenRecord struct {
	Name        string         `json:"name"`
	SHA256      string         `json:"sha256,omitempty"`
	Chats       []string       `json:"chats"`
	Groups      []string       `json:"groups"`
	GroupRefs   []ChatGroupRef `json:"group_refs,omitempty"`
	Accounts    []string       `json:"accounts"`
	AccountRefs []AccountRef   `json:"account_refs,omitempty"`
	MaxAgeDays  int            `json:"max_age_days"`
	CreatedAt   int64          `json:"created_at"`
	LastUsedAt  int64          `json:"last_used_at,omitempty"`
}

func (s *Store) normalizeTokenScope(ctx context.Context, chats, groups, accounts []string, defaultWildcardIfEmpty bool) ([]string, []string, []string, error) {
	seenChats := make(map[string]bool, len(chats))
	cleanChats := make([]string, 0, len(chats))
	hasWildcard := false
	for _, raw := range chats {
		c := strings.TrimSpace(raw)
		if c == "" {
			continue
		}
		if c == "*" {
			hasWildcard = true
			break
		}
		key := strings.ToLower(c)
		if !seenChats[key] {
			seenChats[key] = true
			cleanChats = append(cleanChats, c)
		}
	}
	if hasWildcard {
		return []string{"*"}, []string{}, []string{}, nil
	}

	cleanGroups, err := s.resolveGroupIDs(ctx, groups)
	if err != nil {
		return nil, nil, nil, err
	}

	cleanAccounts, err := s.resolveAccountIDs(ctx, accounts)
	if err != nil {
		return nil, nil, nil, err
	}

	if len(cleanChats) == 0 && len(cleanGroups) == 0 && len(cleanAccounts) == 0 {
		if defaultWildcardIfEmpty {
			return []string{"*"}, []string{}, []string{}, nil
		}
		return nil, nil, nil, fmt.Errorf("%w: at least one account, chat group, chat, or '*' scope is required", ErrInvalidInput)
	}
	return cleanChats, cleanGroups, cleanAccounts, nil
}

func (s *Store) hydrateTokenRefs(ctx context.Context, tokens []TokenRecord) error {
	if len(tokens) == 0 {
		return nil
	}
	allGroups, err := s.ListChatGroups(ctx)
	if err != nil {
		return err
	}
	grpByID := make(map[string]ChatGroupRef, len(allGroups))
	grpByName := make(map[string]ChatGroupRef, len(allGroups))
	for _, g := range allGroups {
		ref := ChatGroupRef{ID: g.ID, Name: g.Name, Color: g.Color}
		grpByID[g.ID] = ref
		grpByName[strings.ToLower(g.Name)] = ref
	}

	allAccounts, err := s.ListAccounts(ctx)
	if err != nil {
		return err
	}
	accByID := make(map[string]AccountRef, len(allAccounts))
	accByName := make(map[string]AccountRef, len(allAccounts))
	for _, a := range allAccounts {
		ref := AccountRef{ID: a.ID, Name: a.Name, Color: a.Color, Phone: a.Phone}
		accByID[a.ID] = ref
		accByName[strings.ToLower(a.Name)] = ref
	}

	for i := range tokens {
		if len(tokens[i].Groups) > 0 {
			refs := make([]ChatGroupRef, 0, len(tokens[i].Groups))
			seen := make(map[string]bool, len(tokens[i].Groups))
			for _, g := range tokens[i].Groups {
				ref, ok := grpByID[g]
				if !ok {
					ref, ok = grpByName[strings.ToLower(g)]
				}
				if ok && !seen[ref.ID] {
					seen[ref.ID] = true
					refs = append(refs, ref)
				}
			}
			if len(refs) > 0 {
				tokens[i].GroupRefs = refs
			}
		}
		if len(tokens[i].Accounts) > 0 {
			refs := make([]AccountRef, 0, len(tokens[i].Accounts))
			seen := make(map[string]bool, len(tokens[i].Accounts))
			for _, a := range tokens[i].Accounts {
				ref, ok := accByID[a]
				if !ok {
					ref, ok = accByName[strings.ToLower(a)]
				}
				if ok && !seen[ref.ID] {
					seen[ref.ID] = true
					refs = append(refs, ref)
				}
			}
			if len(refs) > 0 {
				tokens[i].AccountRefs = refs
			}
		}
	}
	return nil
}

func (s *Store) ListTokens(ctx context.Context) ([]TokenRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT name, sha256, chats_json, COALESCE(groups_json, '[]'), COALESCE(accounts_json, '[]'), max_age_days, created_at, COALESCE(last_used_at, 0)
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
		var chatsJSON, groupsJSON, accountsJSON string
		if err := rows.Scan(&t.Name, &t.SHA256, &chatsJSON, &groupsJSON, &accountsJSON, &t.MaxAgeDays, &t.CreatedAt, &t.LastUsedAt); err != nil {
			return nil, fmt.Errorf("scan token: %w", err)
		}
		if err := json.Unmarshal([]byte(chatsJSON), &t.Chats); err != nil || t.Chats == nil {
			t.Chats = []string{}
		}
		if err := json.Unmarshal([]byte(groupsJSON), &t.Groups); err != nil || t.Groups == nil {
			t.Groups = []string{}
		}
		if err := json.Unmarshal([]byte(accountsJSON), &t.Accounts); err != nil || t.Accounts == nil {
			t.Accounts = []string{}
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.hydrateTokenRefs(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateToken(ctx context.Context, name, sha256Hex string, chats []string, maxAgeDays int) (TokenRecord, error) {
	return s.CreateTokenWithFullScope(ctx, name, sha256Hex, chats, nil, nil, maxAgeDays)
}

func (s *Store) CreateTokenWithScope(ctx context.Context, name, sha256Hex string, chats, groups []string, maxAgeDays int) (TokenRecord, error) {
	return s.CreateTokenWithFullScope(ctx, name, sha256Hex, chats, groups, nil, maxAgeDays)
}

func (s *Store) CreateTokenWithFullScope(ctx context.Context, name, sha256Hex string, chats, groups, accounts []string, maxAgeDays int) (TokenRecord, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return TokenRecord{}, fmt.Errorf("%w: token name is required", ErrInvalidInput)
	}
	cleanChats, cleanGroups, cleanAccounts, err := s.normalizeTokenScope(ctx, chats, groups, accounts, true)
	if err != nil {
		return TokenRecord{}, err
	}
	if maxAgeDays < 0 {
		maxAgeDays = 0
	}
	chatsJSON, err := json.Marshal(cleanChats)
	if err != nil {
		return TokenRecord{}, err
	}
	groupsJSON, err := json.Marshal(cleanGroups)
	if err != nil {
		return TokenRecord{}, err
	}
	accountsJSON, err := json.Marshal(cleanAccounts)
	if err != nil {
		return TokenRecord{}, err
	}
	now := time.Now().Unix()

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO api_tokens (name, sha256, chats_json, groups_json, accounts_json, max_age_days, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, name, strings.ToLower(strings.TrimSpace(sha256Hex)), string(chatsJSON), string(groupsJSON), string(accountsJSON), maxAgeDays, now)
	if err != nil {
		if isSQLiteUniqueErr(err) {
			return TokenRecord{}, fmt.Errorf("%w: token %q already exists", ErrConflict, name)
		}
		return TokenRecord{}, fmt.Errorf("create token %q: %w", name, err)
	}

	rec := TokenRecord{
		Name:       name,
		Chats:      cleanChats,
		Groups:     cleanGroups,
		Accounts:   cleanAccounts,
		MaxAgeDays: maxAgeDays,
		CreatedAt:  now,
	}
	recs := []TokenRecord{rec}
	_ = s.hydrateTokenRefs(ctx, recs)
	return recs[0], nil
}

func (s *Store) UpdateToken(ctx context.Context, name string, chats, groups []string, maxAgeDays int) (TokenRecord, error) {
	return s.UpdateTokenWithAccounts(ctx, name, chats, groups, nil, maxAgeDays)
}

func (s *Store) UpdateTokenWithAccounts(ctx context.Context, name string, chats, groups, accounts []string, maxAgeDays int) (TokenRecord, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return TokenRecord{}, ErrNotFound
	}
	cleanChats, cleanGroups, cleanAccounts, err := s.normalizeTokenScope(ctx, chats, groups, accounts, false)
	if err != nil {
		return TokenRecord{}, err
	}
	if maxAgeDays < 0 {
		return TokenRecord{}, fmt.Errorf("%w: max_age_days must be >= 0", ErrInvalidInput)
	}
	chatsJSON, err := json.Marshal(cleanChats)
	if err != nil {
		return TokenRecord{}, err
	}
	groupsJSON, err := json.Marshal(cleanGroups)
	if err != nil {
		return TokenRecord{}, err
	}
	accountsJSON, err := json.Marshal(cleanAccounts)
	if err != nil {
		return TokenRecord{}, err
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE api_tokens
		SET chats_json = ?, groups_json = ?, accounts_json = ?, max_age_days = ?
		WHERE name = ?
	`, string(chatsJSON), string(groupsJSON), string(accountsJSON), maxAgeDays, name)
	if err != nil {
		return TokenRecord{}, fmt.Errorf("update token %q: %w", name, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return TokenRecord{}, ErrNotFound
	}

	var rec TokenRecord
	var rawChats, rawGroups, rawAccounts string
	err = s.db.QueryRowContext(ctx, `
		SELECT name, chats_json, COALESCE(groups_json, '[]'), COALESCE(accounts_json, '[]'), max_age_days, created_at, COALESCE(last_used_at, 0)
		FROM api_tokens
		WHERE name = ?
	`, name).Scan(&rec.Name, &rawChats, &rawGroups, &rawAccounts, &rec.MaxAgeDays, &rec.CreatedAt, &rec.LastUsedAt)
	if err != nil {
		return TokenRecord{}, fmt.Errorf("reload updated token %q: %w", name, err)
	}
	_ = json.Unmarshal([]byte(rawChats), &rec.Chats)
	if rec.Chats == nil {
		rec.Chats = []string{}
	}
	_ = json.Unmarshal([]byte(rawGroups), &rec.Groups)
	if rec.Groups == nil {
		rec.Groups = []string{}
	}
	_ = json.Unmarshal([]byte(rawAccounts), &rec.Accounts)
	if rec.Accounts == nil {
		rec.Accounts = []string{}
	}
	recs := []TokenRecord{rec}
	_ = s.hydrateTokenRefs(ctx, recs)
	return recs[0], nil
}

func (s *Store) RevokeToken(ctx context.Context, name string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM api_tokens WHERE name = ?`, strings.TrimSpace(name))
	if err != nil {
		return false, fmt.Errorf("revoke token %q: %w", name, err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) TouchTokenLastUsed(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE name = ?`, time.Now().Unix(), name)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("touch token last_used_at: %w", err)
	}
	return nil
}
