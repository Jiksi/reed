package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const DefaultAccountID = "default"

var ErrAmbiguousChat = errors.New("ambiguous chat reference across multiple accounts")

type Account struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Color        string `json:"color,omitempty"`
	Phone        string `json:"phone,omitempty"`
	PushName     string `json:"push_name,omitempty"`
	SessionPath  string `json:"session_path,omitempty"`
	Paused       bool   `json:"paused"`
	ChatCount    int    `json:"chat_count"`
	MessageCount int64  `json:"message_count"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
}

type AccountRef struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// ChatKey uniquely identifies a chat within a specific WhatsApp account.
type ChatKey struct {
	AccountID string
	ChatJID   string
}

func NormalizeAccountID(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return DefaultAccountID
	}
	return trimmed
}

func validateAccountName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", fmt.Errorf("%w: account name is required", ErrInvalidInput)
	}
	if len([]rune(name)) > 64 {
		return "", fmt.Errorf("%w: account name must be at most 64 characters", ErrInvalidInput)
	}
	if name == "*" || strings.EqualFold(name, "all") {
		return "", fmt.Errorf("%w: account name %q is reserved", ErrInvalidInput, name)
	}
	return name, nil
}

func generateAccountID() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate account id: %w", err)
	}
	return "acc_" + hex.EncodeToString(b), nil
}

func (s *Store) EnsureDefaultAccount(ctx context.Context) error {
	now := time.Now().Unix()
	_, err := s.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO accounts (id, name, color, phone, push_name, session_path, paused, created_at, updated_at)
		VALUES (?, 'Default', 'emerald', '', '', '', 0, ?, ?)
	`, DefaultAccountID, now, now)
	if err != nil {
		return fmt.Errorf("ensure default account: %w", err)
	}
	return nil
}

func (s *Store) ListAccounts(ctx context.Context) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			a.id, a.name, COALESCE(a.color, ''), COALESCE(a.phone, ''), COALESCE(a.push_name, ''),
			COALESCE(a.session_path, ''), COALESCE(a.paused, 0),
			(SELECT COUNT(*) FROM allowed_chats ac WHERE ac.account_id = a.id) AS chat_count,
			(SELECT COALESCE(SUM(ms.msg_count), 0) FROM chat_msg_stats ms WHERE ms.account_id = a.id) AS message_count,
			a.created_at, a.updated_at
		FROM accounts a
		ORDER BY CASE WHEN a.id = 'default' THEN 0 ELSE 1 END, a.created_at ASC, LOWER(a.name) ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()

	var out []Account
	for rows.Next() {
		var acc Account
		var paused int
		if err := rows.Scan(
			&acc.ID, &acc.Name, &acc.Color, &acc.Phone, &acc.PushName,
			&acc.SessionPath, &paused, &acc.ChatCount, &acc.MessageCount,
			&acc.CreatedAt, &acc.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		acc.Paused = paused != 0
		out = append(out, acc)
	}
	return out, rows.Err()
}

func (s *Store) GetAccount(ctx context.Context, idOrName string) (Account, error) {
	ref := strings.TrimSpace(idOrName)
	if ref == "" {
		ref = DefaultAccountID
	}
	var acc Account
	var paused int
	err := s.db.QueryRowContext(ctx, `
		SELECT
			a.id, a.name, COALESCE(a.color, ''), COALESCE(a.phone, ''), COALESCE(a.push_name, ''),
			COALESCE(a.session_path, ''), COALESCE(a.paused, 0),
			(SELECT COUNT(*) FROM allowed_chats ac WHERE ac.account_id = a.id) AS chat_count,
			(SELECT COALESCE(SUM(ms.msg_count), 0) FROM chat_msg_stats ms WHERE ms.account_id = a.id) AS message_count,
			a.created_at, a.updated_at
		FROM accounts a
		WHERE a.id = ? OR LOWER(a.name) = LOWER(?)
		LIMIT 1
	`, ref, ref).Scan(
		&acc.ID, &acc.Name, &acc.Color, &acc.Phone, &acc.PushName,
		&acc.SessionPath, &paused, &acc.ChatCount, &acc.MessageCount,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get account %q: %w", ref, err)
	}
	acc.Paused = paused != 0
	return acc, nil
}

func (s *Store) ResolveAccountID(ctx context.Context, ref string) (string, error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return DefaultAccountID, nil
	}
	acc, err := s.GetAccount(ctx, trimmed)
	if err != nil {
		return "", err
	}
	return acc.ID, nil
}

func (s *Store) CreateAccount(ctx context.Context, name, color string) (Account, error) {
	cleanName, err := validateAccountName(name)
	if err != nil {
		return Account{}, err
	}
	cleanColor := normalizeGroupColor(color)
	if cleanColor == "" {
		cleanColor = "blue"
	}
	id, err := generateAccountID()
	if err != nil {
		return Account{}, err
	}
	now := time.Now().Unix()

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO accounts (id, name, color, phone, push_name, session_path, paused, created_at, updated_at)
		VALUES (?, ?, ?, '', '', '', 0, ?, ?)
	`, id, cleanName, cleanColor, now, now)
	if err != nil {
		if isSQLiteUniqueErr(err) {
			return Account{}, fmt.Errorf("%w: account %q already exists", ErrConflict, cleanName)
		}
		return Account{}, fmt.Errorf("create account %q: %w", cleanName, err)
	}

	return Account{
		ID:        id,
		Name:      cleanName,
		Color:     cleanColor,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (s *Store) UpdateAccount(ctx context.Context, id, name, color string) (Account, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Account{}, ErrNotFound
	}
	existing, err := s.GetAccount(ctx, id)
	if err != nil {
		return Account{}, err
	}

	cleanName := existing.Name
	if strings.TrimSpace(name) != "" {
		cleanName, err = validateAccountName(name)
		if err != nil {
			return Account{}, err
		}
	}
	cleanColor := existing.Color
	if color != "" {
		cleanColor = normalizeGroupColor(color)
	}
	now := time.Now().Unix()

	res, err := s.db.ExecContext(ctx, `
		UPDATE accounts
		SET name = ?, color = ?, updated_at = ?
		WHERE id = ?
	`, cleanName, cleanColor, now, existing.ID)
	if err != nil {
		if isSQLiteUniqueErr(err) {
			return Account{}, fmt.Errorf("%w: account %q already exists", ErrConflict, cleanName)
		}
		return Account{}, fmt.Errorf("update account %q: %w", existing.ID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Account{}, ErrNotFound
	}
	return s.GetAccount(ctx, existing.ID)
}

func (s *Store) UpdateAccountIdentity(ctx context.Context, id, phone, pushName string) error {
	id = NormalizeAccountID(id)
	_, err := s.db.ExecContext(ctx, `
		UPDATE accounts
		SET phone = ?, push_name = ?, updated_at = ?
		WHERE id = ?
	`, strings.TrimSpace(phone), strings.TrimSpace(pushName), time.Now().Unix(), id)
	if err != nil {
		return fmt.Errorf("update account identity %q: %w", id, err)
	}
	return nil
}

func (s *Store) SetAccountPaused(ctx context.Context, id string, paused bool) error {
	acc, err := s.GetAccount(ctx, id)
	if err != nil {
		return err
	}
	val := 0
	if paused {
		val = 1
	}
	_, err = s.db.ExecContext(ctx, `
		UPDATE accounts SET paused = ?, updated_at = ? WHERE id = ?
	`, val, time.Now().Unix(), acc.ID)
	if err != nil {
		return fmt.Errorf("set account paused %q: %w", acc.ID, err)
	}
	return nil
}

func (s *Store) IsAccountPaused(ctx context.Context, id string) (bool, error) {
	id = NormalizeAccountID(id)
	var paused int
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(paused, 0) FROM accounts WHERE id = ?`, id).Scan(&paused)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check account paused %q: %w", id, err)
	}
	return paused != 0, nil
}

func (s *Store) DeleteAccount(ctx context.Context, id string) (bool, error) {
	ref := strings.TrimSpace(id)
	if ref == "" {
		return false, nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin delete account tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var accID, accName string
	err = tx.QueryRowContext(ctx, `SELECT id, name FROM accounts WHERE id = ? OR LOWER(name) = LOWER(?) LIMIT 1`, ref, ref).Scan(&accID, &accName)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lookup account %q: %w", ref, err)
	}

	var totalAccounts int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM accounts`).Scan(&totalAccounts); err != nil {
		return false, fmt.Errorf("count accounts: %w", err)
	}
	if totalAccounts <= 1 {
		return false, fmt.Errorf("%w: cannot remove the last remaining account", ErrInvalidInput)
	}

	// Explicitly delete messages first so FTS5 triggers stay clean, then delete account (cascades remaining tables).
	if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE account_id = ?`, accID); err != nil {
		return false, fmt.Errorf("delete messages for account %q: %w", accID, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM accounts WHERE id = ?`, accID); err != nil {
		return false, fmt.Errorf("delete account %q: %w", accID, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO messages_fts(messages_fts) VALUES ('rebuild')`); err != nil {
		return false, fmt.Errorf("rebuild fts after delete account %q: %w", accID, err)
	}

	// Clean references to the deleted account from api_tokens.accounts_json and qualified chats_json entries.
	rows, err := tx.QueryContext(ctx, `SELECT name, COALESCE(accounts_json, '[]'), COALESCE(chats_json, '[]') FROM api_tokens`)
	if err != nil {
		return false, fmt.Errorf("scan tokens for deleted account cleanup: %w", err)
	}
	type tokUpdate struct {
		name         string
		accountsJSON string
		chatsJSON    string
	}
	var updates []tokUpdate
	qualPrefix := strings.ToLower(accID) + "::"
	for rows.Next() {
		var tokName, rawAccounts, rawChats string
		if scanErr := rows.Scan(&tokName, &rawAccounts, &rawChats); scanErr != nil {
			_ = rows.Close()
			return false, fmt.Errorf("scan token accounts: %w", scanErr)
		}
		var accList []string
		_ = json.Unmarshal([]byte(rawAccounts), &accList)
		keptAccs := make([]string, 0, len(accList))
		changed := false
		for _, a := range accList {
			if a == accID || strings.EqualFold(a, accName) {
				changed = true
				continue
			}
			keptAccs = append(keptAccs, a)
		}
		var chatList []string
		_ = json.Unmarshal([]byte(rawChats), &chatList)
		keptChats := make([]string, 0, len(chatList))
		for _, c := range chatList {
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(c)), qualPrefix) {
				changed = true
				continue
			}
			keptChats = append(keptChats, c)
		}
		if changed {
			ab, _ := json.Marshal(keptAccs)
			cb, _ := json.Marshal(keptChats)
			updates = append(updates, tokUpdate{name: tokName, accountsJSON: string(ab), chatsJSON: string(cb)})
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return false, err
	}
	_ = rows.Close()

	for _, u := range updates {
		if _, err := tx.ExecContext(ctx, `UPDATE api_tokens SET accounts_json = ?, chats_json = ? WHERE name = ?`, u.accountsJSON, u.chatsJSON, u.name); err != nil {
			return false, fmt.Errorf("clean token %q accounts: %w", u.name, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit delete account tx: %w", err)
	}
	return true, nil
}

func (s *Store) resolveAccountIDs(ctx context.Context, refs []string) ([]string, error) {
	if len(refs) == 0 {
		return []string{}, nil
	}
	seen := make(map[string]bool, len(refs))
	out := make([]string, 0, len(refs))
	for _, raw := range refs {
		ref := strings.TrimSpace(raw)
		if ref == "" {
			continue
		}
		var id string
		err := s.db.QueryRowContext(ctx, `
			SELECT id FROM accounts WHERE id = ? OR LOWER(name) = LOWER(?) LIMIT 1
		`, ref, ref).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: unknown account %q", ErrInvalidInput, ref)
		}
		if err != nil {
			return nil, fmt.Errorf("resolve account %q: %w", ref, err)
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

func (s *Store) accountMap(ctx context.Context) (map[string]AccountRef, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, COALESCE(color, ''), COALESCE(phone, '') FROM accounts`)
	if err != nil {
		return nil, fmt.Errorf("load account map: %w", err)
	}
	defer rows.Close()

	out := make(map[string]AccountRef)
	for rows.Next() {
		var r AccountRef
		if err := rows.Scan(&r.ID, &r.Name, &r.Color, &r.Phone); err != nil {
			return nil, err
		}
		out[r.ID] = r
	}
	return out, rows.Err()
}

// AuthorizedAccounts returns the sorted list of account names visible to scope.
// Restricted tokens only see accounts they are explicitly bound to OR accounts
// that own at least one whitelisted chat accessible via scope. Paused accounts
// are excluded unless scope.IncludePaused is true.
func (s *Store) AuthorizedAccounts(ctx context.Context, scope Scope) ([]string, error) {
	if scope.isUnrestricted() {
		q := `SELECT name FROM accounts`
		if !scope.IncludePaused {
			q += ` WHERE COALESCE(paused, 0) = 0`
		}
		q += ` ORDER BY CASE WHEN id = 'default' THEN 0 ELSE 1 END, LOWER(name) ASC`
		rows, err := s.db.QueryContext(ctx, q)
		if err != nil {
			return nil, fmt.Errorf("list authorized accounts: %w", err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return nil, err
			}
			out = append(out, name)
		}
		return out, rows.Err()
	}

	if scope.isEmpty() {
		return nil, nil
	}

	var orClauses []string
	var args []any

	if len(scope.AllowedAccounts) > 0 {
		var accClauses []string
		for _, a := range scope.AllowedAccounts {
			a = strings.TrimSpace(a)
			if a == "" {
				continue
			}
			accClauses = append(accClauses, `(acc.id = ? OR LOWER(acc.name) = LOWER(?))`)
			args = append(args, a, a)
		}
		if len(accClauses) > 0 {
			orClauses = append(orClauses, "("+strings.Join(accClauses, " OR ")+")")
		}
	}

	// Accounts that contain at least one chat matching AllowedChats or AllowedGroups.
	var chatWhere []string
	var chatArgs []any
	chatWhere, chatArgs, hasChatScope := appendScopeFilter(chatWhere, chatArgs, scope)
	if hasChatScope && len(chatWhere) > 0 {
		orClauses = append(orClauses, `EXISTS (
			SELECT 1 FROM allowed_chats a
			WHERE a.account_id = acc.id AND `+strings.Join(chatWhere, " AND ")+`
		)`)
		args = append(args, chatArgs...)
	}

	if len(orClauses) == 0 {
		return nil, nil
	}

	where := []string{"(" + strings.Join(orClauses, " OR ") + ")"}
	if !scope.IncludePaused {
		where = append(where, `COALESCE(acc.paused, 0) = 0`)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT acc.name
		FROM accounts acc
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY CASE WHEN acc.id = 'default' THEN 0 ELSE 1 END, LOWER(acc.name) ASC
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("list scoped authorized accounts: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

// resolveAuthorizedAccountID resolves a requested account filter (by ID or case-insensitive name)
// strictly within the caller's authorized scope so out-of-scope account names are never leaked.
func (s *Store) resolveAuthorizedAccountID(ctx context.Context, accountRef string, scope Scope) (string, bool, error) {
	ref := strings.TrimSpace(accountRef)
	if ref == "" {
		return "", false, nil
	}

	where := []string{`(acc.id = ? OR LOWER(acc.name) = LOWER(?))`}
	args := []any{ref, ref}
	if !scope.IncludePaused {
		where = append(where, `COALESCE(acc.paused, 0) = 0`)
	}

	if !scope.isUnrestricted() {
		if scope.isEmpty() {
			return "", false, nil
		}
		var authClauses []string
		for _, a := range scope.AllowedAccounts {
			a = strings.TrimSpace(a)
			if a == "" {
				continue
			}
			authClauses = append(authClauses, `(acc.id = ? OR LOWER(acc.name) = LOWER(?))`)
			args = append(args, a, a)
		}
		var chatWhere []string
		var chatArgs []any
		chatWhere, chatArgs, hasChatScope := appendScopeFilter(chatWhere, chatArgs, scope)
		if hasChatScope && len(chatWhere) > 0 {
			authClauses = append(authClauses, `EXISTS (
				SELECT 1 FROM allowed_chats a
				WHERE a.account_id = acc.id AND `+strings.Join(chatWhere, " AND ")+`
			)`)
			args = append(args, chatArgs...)
		}
		if len(authClauses) == 0 {
			return "", false, nil
		}
		where = append(where, "("+strings.Join(authClauses, " OR ")+")")
	}

	var id string
	err := s.db.QueryRowContext(ctx, `
		SELECT acc.id FROM accounts acc WHERE `+strings.Join(where, " AND ")+` LIMIT 1
	`, args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("resolve authorized account %q: %w", ref, err)
	}
	return id, true, nil
}
