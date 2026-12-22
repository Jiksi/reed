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

var (
	ErrConflict     = errors.New("already exists")
	ErrInvalidInput = errors.New("invalid input")
)

var allowedGroupColors = map[string]bool{
	"":        true,
	"emerald": true,
	"blue":    true,
	"violet":  true,
	"amber":   true,
	"rose":    true,
	"cyan":    true,
	"slate":   true,
}

type ChatGroup struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color,omitempty"`
	ChatCount int    `json:"chat_count"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type ChatGroupRef struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

func validateGroupName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", fmt.Errorf("%w: group name is required", ErrInvalidInput)
	}
	if len([]rune(name)) > 64 {
		return "", fmt.Errorf("%w: group name must be at most 64 characters", ErrInvalidInput)
	}
	if name == "*" || strings.EqualFold(name, "ungrouped") {
		return "", fmt.Errorf("%w: group name %q is reserved", ErrInvalidInput, name)
	}
	return name, nil
}

func normalizeGroupColor(raw string) string {
	c := strings.ToLower(strings.TrimSpace(raw))
	if allowedGroupColors[c] {
		return c
	}
	return ""
}

func generateGroupID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate group id: %w", err)
	}
	return "grp_" + hex.EncodeToString(b), nil
}

func isSQLiteUniqueErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "constraint failed: unique")
}

func (s *Store) ListChatGroups(ctx context.Context) ([]ChatGroup, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT g.id, g.name, COALESCE(g.color, ''), COUNT(a.jid), g.created_at, g.updated_at
		FROM chat_groups g
		LEFT JOIN chat_group_members m ON m.group_id = g.id
		LEFT JOIN allowed_chats a ON a.account_id = m.account_id AND a.jid = m.chat_jid
		GROUP BY g.id, g.name, g.color, g.created_at, g.updated_at
		ORDER BY LOWER(g.name) ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list chat groups: %w", err)
	}
	defer rows.Close()

	var out []ChatGroup
	for rows.Next() {
		var g ChatGroup
		if err := rows.Scan(&g.ID, &g.Name, &g.Color, &g.ChatCount, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan chat group: %w", err)
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) GetChatGroup(ctx context.Context, idOrName string) (ChatGroup, error) {
	ref := strings.TrimSpace(idOrName)
	if ref == "" {
		return ChatGroup{}, ErrNotFound
	}
	var g ChatGroup
	err := s.db.QueryRowContext(ctx, `
		SELECT g.id, g.name, COALESCE(g.color, ''), COUNT(a.jid), g.created_at, g.updated_at
		FROM chat_groups g
		LEFT JOIN chat_group_members m ON m.group_id = g.id
		LEFT JOIN allowed_chats a ON a.account_id = m.account_id AND a.jid = m.chat_jid
		WHERE g.id = ? OR LOWER(g.name) = LOWER(?)
		GROUP BY g.id, g.name, g.color, g.created_at, g.updated_at
		LIMIT 1
	`, ref, ref).Scan(&g.ID, &g.Name, &g.Color, &g.ChatCount, &g.CreatedAt, &g.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ChatGroup{}, ErrNotFound
	}
	if err != nil {
		return ChatGroup{}, fmt.Errorf("get chat group %q: %w", ref, err)
	}
	return g, nil
}

func (s *Store) CreateChatGroup(ctx context.Context, name, color string) (ChatGroup, error) {
	cleanName, err := validateGroupName(name)
	if err != nil {
		return ChatGroup{}, err
	}
	cleanColor := normalizeGroupColor(color)
	id, err := generateGroupID()
	if err != nil {
		return ChatGroup{}, err
	}
	now := time.Now().Unix()

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO chat_groups (id, name, color, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, cleanName, cleanColor, now, now)
	if err != nil {
		if isSQLiteUniqueErr(err) {
			return ChatGroup{}, fmt.Errorf("%w: group %q already exists", ErrConflict, cleanName)
		}
		return ChatGroup{}, fmt.Errorf("create chat group %q: %w", cleanName, err)
	}

	return ChatGroup{
		ID:        id,
		Name:      cleanName,
		Color:     cleanColor,
		ChatCount: 0,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (s *Store) UpdateChatGroup(ctx context.Context, id, name, color string) (ChatGroup, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return ChatGroup{}, ErrNotFound
	}
	existing, err := s.GetChatGroup(ctx, id)
	if err != nil {
		return ChatGroup{}, err
	}

	cleanName := existing.Name
	if strings.TrimSpace(name) != "" {
		cleanName, err = validateGroupName(name)
		if err != nil {
			return ChatGroup{}, err
		}
	}
	cleanColor := existing.Color
	if color != "" {
		cleanColor = normalizeGroupColor(color)
	}
	now := time.Now().Unix()

	res, err := s.db.ExecContext(ctx, `
		UPDATE chat_groups
		SET name = ?, color = ?, updated_at = ?
		WHERE id = ?
	`, cleanName, cleanColor, now, existing.ID)
	if err != nil {
		if isSQLiteUniqueErr(err) {
			return ChatGroup{}, fmt.Errorf("%w: group %q already exists", ErrConflict, cleanName)
		}
		return ChatGroup{}, fmt.Errorf("update chat group %q: %w", existing.ID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ChatGroup{}, ErrNotFound
	}
	return s.GetChatGroup(ctx, existing.ID)
}

func (s *Store) DeleteChatGroup(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin delete chat group tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var groupID, groupName string
	err = tx.QueryRowContext(ctx, `SELECT id, name FROM chat_groups WHERE id = ? OR LOWER(name) = LOWER(?) LIMIT 1`, id, id).Scan(&groupID, &groupName)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lookup chat group %q: %w", id, err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM chat_groups WHERE id = ?`, groupID); err != nil {
		return false, fmt.Errorf("delete chat group %q: %w", groupID, err)
	}

	// Remove references to the deleted group from api_tokens.groups_json without
	// touching chats_json (EnforceScope keeps a token fail-closed if its last group is removed).
	rows, err := tx.QueryContext(ctx, `SELECT name, COALESCE(groups_json, '[]') FROM api_tokens`)
	if err != nil {
		return false, fmt.Errorf("scan tokens for deleted group cleanup: %w", err)
	}
	type tokUpdate struct {
		name       string
		groupsJSON string
	}
	var updates []tokUpdate
	for rows.Next() {
		var tokName, rawGroups string
		if scanErr := rows.Scan(&tokName, &rawGroups); scanErr != nil {
			_ = rows.Close()
			return false, fmt.Errorf("scan token groups: %w", scanErr)
		}
		var grpList []string
		if err := json.Unmarshal([]byte(rawGroups), &grpList); err != nil || len(grpList) == 0 {
			continue
		}
		kept := make([]string, 0, len(grpList))
		changed := false
		for _, g := range grpList {
			if g == groupID || strings.EqualFold(g, groupName) {
				changed = true
				continue
			}
			kept = append(kept, g)
		}
		if changed {
			b, _ := json.Marshal(kept)
			updates = append(updates, tokUpdate{name: tokName, groupsJSON: string(b)})
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return false, err
	}
	_ = rows.Close()

	for _, u := range updates {
		if _, err := tx.ExecContext(ctx, `UPDATE api_tokens SET groups_json = ? WHERE name = ?`, u.groupsJSON, u.name); err != nil {
			return false, fmt.Errorf("clean token %q groups: %w", u.name, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit delete chat group tx: %w", err)
	}
	return true, nil
}

func (s *Store) resolveGroupIDs(ctx context.Context, refs []string) ([]string, error) {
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
			SELECT id FROM chat_groups WHERE id = ? OR LOWER(name) = LOWER(?) LIMIT 1
		`, ref, ref).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: unknown chat group %q", ErrInvalidInput, ref)
		}
		if err != nil {
			return nil, fmt.Errorf("resolve chat group %q: %w", ref, err)
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

func (s *Store) SetChatGroups(ctx context.Context, chatJID string, groupRefs []string) ([]ChatGroupRef, error) {
	return s.SetChatGroupsForAccount(ctx, DefaultAccountID, chatJID, groupRefs)
}

func (s *Store) SetChatGroupsForAccount(ctx context.Context, accountID, chatJID string, groupRefs []string) ([]ChatGroupRef, error) {
	accountID = NormalizeAccountID(accountID)
	chatJID = strings.TrimSpace(chatJID)
	if chatJID == "" {
		return nil, ErrNotFound
	}
	if _, ok, err := s.IsChatWhitelistedForAccount(ctx, accountID, chatJID); err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrNotFound
	}

	groupIDs, err := s.resolveGroupIDs(ctx, groupRefs)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin set chat groups tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM chat_group_members WHERE account_id = ? AND chat_jid = ?`, accountID, chatJID); err != nil {
		return nil, fmt.Errorf("clear chat group members for %q: %w", chatJID, err)
	}

	now := time.Now().Unix()
	if len(groupIDs) > 0 {
		stmt, err := tx.PrepareContext(ctx, `
			INSERT OR IGNORE INTO chat_group_members (group_id, account_id, chat_jid, added_at)
			VALUES (?, ?, ?, ?)
		`)
		if err != nil {
			return nil, fmt.Errorf("prepare insert chat group member: %w", err)
		}
		defer stmt.Close()

		for _, gid := range groupIDs {
			if _, err := stmt.ExecContext(ctx, gid, accountID, chatJID, now); err != nil {
				return nil, fmt.Errorf("assign chat %q to group %q: %w", chatJID, gid, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit set chat groups tx: %w", err)
	}

	key := ChatKey{AccountID: accountID, ChatJID: chatJID}
	byChat, err := s.GetGroupsByChatKeys(ctx, []ChatKey{key})
	if err != nil {
		return nil, err
	}
	out := byChat[key]
	if out == nil {
		out = []ChatGroupRef{}
	}
	return out, nil
}

func (s *Store) AddChatToGroup(ctx context.Context, groupIDOrName, chatJID string) error {
	return s.AddChatToGroupForAccount(ctx, DefaultAccountID, groupIDOrName, chatJID)
}

func (s *Store) AddChatToGroupForAccount(ctx context.Context, accountID, groupIDOrName, chatJID string) error {
	accountID = NormalizeAccountID(accountID)
	chatJID = strings.TrimSpace(chatJID)
	if chatJID == "" {
		return ErrNotFound
	}
	if _, ok, err := s.IsChatWhitelistedForAccount(ctx, accountID, chatJID); err != nil {
		return err
	} else if !ok {
		return ErrNotFound
	}
	grp, err := s.GetChatGroup(ctx, groupIDOrName)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO chat_group_members (group_id, account_id, chat_jid, added_at)
		VALUES (?, ?, ?, ?)
	`, grp.ID, accountID, chatJID, time.Now().Unix())
	if err != nil {
		return fmt.Errorf("add chat %q to group %q: %w", chatJID, grp.Name, err)
	}
	return nil
}

func (s *Store) RemoveChatFromGroup(ctx context.Context, groupIDOrName, chatJID string) error {
	return s.RemoveChatFromGroupForAccount(ctx, DefaultAccountID, groupIDOrName, chatJID)
}

func (s *Store) RemoveChatFromGroupForAccount(ctx context.Context, accountID, groupIDOrName, chatJID string) error {
	accountID = NormalizeAccountID(accountID)
	grp, err := s.GetChatGroup(ctx, groupIDOrName)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		DELETE FROM chat_group_members WHERE group_id = ? AND account_id = ? AND chat_jid = ?
	`, grp.ID, accountID, strings.TrimSpace(chatJID))
	if err != nil {
		return fmt.Errorf("remove chat %q from group %q: %w", chatJID, grp.Name, err)
	}
	return nil
}

func (s *Store) GetGroupsByChatJIDs(ctx context.Context, jids []string) (map[string][]ChatGroupRef, error) {
	keys := make([]ChatKey, 0, len(jids))
	for _, j := range jids {
		keys = append(keys, ChatKey{AccountID: DefaultAccountID, ChatJID: j})
	}
	byKey, err := s.GetGroupsByChatKeys(ctx, keys)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]ChatGroupRef, len(byKey))
	for k, v := range byKey {
		out[k.ChatJID] = v
	}
	return out, nil
}

func (s *Store) GetGroupsByChatKeys(ctx context.Context, keys []ChatKey) (map[ChatKey][]ChatGroupRef, error) {
	result := make(map[ChatKey][]ChatGroupRef)
	if len(keys) == 0 {
		return result, nil
	}
	seen := make(map[ChatKey]bool, len(keys))
	var clauses []string
	var args []any
	for _, k := range keys {
		ck := ChatKey{
			AccountID: NormalizeAccountID(k.AccountID),
			ChatJID:   strings.TrimSpace(k.ChatJID),
		}
		if ck.ChatJID == "" || seen[ck] {
			continue
		}
		seen[ck] = true
		clauses = append(clauses, `(m.account_id = ? AND m.chat_jid = ?)`)
		args = append(args, ck.AccountID, ck.ChatJID)
	}
	if len(clauses) == 0 {
		return result, nil
	}

	query := `
		SELECT m.account_id, m.chat_jid, g.id, g.name, COALESCE(g.color, '')
		FROM chat_group_members m
		JOIN chat_groups g ON g.id = m.group_id
		WHERE ` + strings.Join(clauses, " OR ") + `
		ORDER BY LOWER(g.name) ASC
	`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get groups by chat keys: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ck ChatKey
		var ref ChatGroupRef
		if err := rows.Scan(&ck.AccountID, &ck.ChatJID, &ref.ID, &ref.Name, &ref.Color); err != nil {
			return nil, fmt.Errorf("scan chat group ref: %w", err)
		}
		result[ck] = append(result[ck], ref)
	}
	return result, rows.Err()
}

// AuthorizedGroups returns the sorted list of group names visible to scope.
// Restricted tokens only see groups explicitly included in scope.AllowedGroups;
// unrestricted scopes see all defined groups.
func (s *Store) AuthorizedGroups(ctx context.Context, scope Scope) ([]string, error) {
	if scope.isUnrestricted() {
		rows, err := s.db.QueryContext(ctx, `SELECT name FROM chat_groups ORDER BY LOWER(name) ASC`)
		if err != nil {
			return nil, fmt.Errorf("list authorized groups: %w", err)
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

	if len(scope.AllowedGroups) == 0 {
		return nil, nil
	}

	var clauses []string
	var args []any
	for _, g := range scope.AllowedGroups {
		g = strings.TrimSpace(g)
		if g == "" {
			continue
		}
		clauses = append(clauses, `(id = ? OR LOWER(name) = LOWER(?))`)
		args = append(args, g, g)
	}
	if len(clauses) == 0 {
		return nil, nil
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT name FROM chat_groups
		WHERE `+strings.Join(clauses, " OR ")+`
		ORDER BY LOWER(name) ASC
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("list scoped authorized groups: %w", err)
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

// resolveAuthorizedGroupID resolves a requested group filter (by ID or case-insensitive name)
// strictly within the caller's authorized group scope. Returns ok=false if the group does not
// exist or is outside the token's authorized groups so out-of-scope group names are never leaked.
func (s *Store) resolveAuthorizedGroupID(ctx context.Context, groupRef string, scope Scope) (string, bool, error) {
	ref := strings.TrimSpace(groupRef)
	if ref == "" {
		return "", false, nil
	}
	if scope.isUnrestricted() {
		var id string
		err := s.db.QueryRowContext(ctx, `
			SELECT id FROM chat_groups WHERE id = ? OR LOWER(name) = LOWER(?) LIMIT 1
		`, ref, ref).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		if err != nil {
			return "", false, fmt.Errorf("resolve authorized group %q: %w", ref, err)
		}
		return id, true, nil
	}

	if len(scope.AllowedGroups) == 0 {
		return "", false, nil
	}

	var authClauses []string
	args := []any{ref, ref}
	for _, g := range scope.AllowedGroups {
		g = strings.TrimSpace(g)
		if g == "" {
			continue
		}
		authClauses = append(authClauses, `(id = ? OR LOWER(name) = LOWER(?))`)
		args = append(args, g, g)
	}
	if len(authClauses) == 0 {
		return "", false, nil
	}

	var id string
	err := s.db.QueryRowContext(ctx, `
		SELECT id FROM chat_groups
		WHERE (id = ? OR LOWER(name) = LOWER(?))
		  AND (`+strings.Join(authClauses, " OR ")+`)
		LIMIT 1
	`, args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("resolve scoped authorized group %q: %w", ref, err)
	}
	return id, true, nil
}

// authorizedGroupNamesByChatKeys returns sorted authorized group names for each (account_id, chat_jid).
// A token bound only to individual chats/accounts receives no group names; a token bound to specific
// groups receives only those groups (never out-of-scope groups a shared chat also belongs to).
func (s *Store) authorizedGroupNamesByChatKeys(ctx context.Context, keys []ChatKey, scope Scope) (map[ChatKey][]string, error) {
	result := make(map[ChatKey][]string)
	if len(keys) == 0 {
		return result, nil
	}
	if !scope.isUnrestricted() && len(scope.AllowedGroups) == 0 {
		return result, nil
	}

	seen := make(map[ChatKey]bool, len(keys))
	var args []any
	var keyClauses []string
	for _, k := range keys {
		ck := ChatKey{
			AccountID: NormalizeAccountID(k.AccountID),
			ChatJID:   strings.TrimSpace(k.ChatJID),
		}
		if ck.ChatJID == "" || seen[ck] {
			continue
		}
		seen[ck] = true
		keyClauses = append(keyClauses, `(m.account_id = ? AND m.chat_jid = ?)`)
		args = append(args, ck.AccountID, ck.ChatJID)
	}
	if len(keyClauses) == 0 {
		return result, nil
	}

	where := []string{"(" + strings.Join(keyClauses, " OR ") + ")"}
	if !scope.isUnrestricted() {
		var authClauses []string
		for _, g := range scope.AllowedGroups {
			g = strings.TrimSpace(g)
			if g == "" {
				continue
			}
			authClauses = append(authClauses, `(g.id = ? OR LOWER(g.name) = LOWER(?))`)
			args = append(args, g, g)
		}
		if len(authClauses) == 0 {
			return result, nil
		}
		where = append(where, "("+strings.Join(authClauses, " OR ")+")")
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT m.account_id, m.chat_jid, g.name
		FROM chat_group_members m
		JOIN chat_groups g ON g.id = m.group_id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY LOWER(g.name) ASC
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("authorized group names by chat: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ck ChatKey
		var name string
		if err := rows.Scan(&ck.AccountID, &ck.ChatJID, &name); err != nil {
			return nil, fmt.Errorf("scan authorized group name: %w", err)
		}
		result[ck] = append(result[ck], name)
	}
	return result, rows.Err()
}
