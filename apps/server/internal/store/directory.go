package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var reNumericMention = regexp.MustCompile(`@(\d{6,20})`)

type DirectoryEntry struct {
	AccountID        string `json:"account_id"`
	AccountName      string `json:"account_name,omitempty"`
	AccountColor     string `json:"account_color,omitempty"`
	JID              string `json:"jid"`
	Name             string `json:"name"`
	Phone            string `json:"phone,omitempty"`
	IsGroup          bool   `json:"is_group"`
	ParticipantCount int    `json:"participant_count"`
	LastMessageAt    int64  `json:"last_message_at,omitempty"`
	AnchorMsgID      string `json:"anchor_msg_id,omitempty"`
	AnchorSenderJID  string `json:"anchor_sender_jid,omitempty"`
	AnchorTS         int64  `json:"anchor_ts,omitempty"`
	AnchorFromMe     bool   `json:"anchor_from_me,omitempty"`
	Source           string `json:"source"`
	UpdatedAt        int64  `json:"updated_at"`

	Whitelisted          bool           `json:"whitelisted"`
	Label                string         `json:"label"`
	MaxAgeDays           int            `json:"max_age_days"`
	DownloadMedia        bool           `json:"download_media"`
	AutoWhitelistMembers bool           `json:"auto_whitelist_members"`
	AddedAt              int64          `json:"added_at,omitempty"`
	MessageCount         int64          `json:"message_count"`
	OldestMessageAt      int64          `json:"oldest_message_at,omitempty"`
	NewestMessageAt      int64          `json:"newest_message_at,omitempty"`
	GapCursorMsgID       string         `json:"-"`
	GapCursorSenderJID   string         `json:"-"`
	GapCursorTS          int64          `json:"-"`
	GapCursorFromMe      bool           `json:"-"`
	GapTargetTS          int64          `json:"-"`
	GapSyncedAnchorID    string         `json:"-"`
	HasRecentGap         bool           `json:"has_recent_gap"`
	Groups               []ChatGroupRef `json:"groups,omitempty"`
	LastMessageText      string         `json:"last_message_text,omitempty"`
	LastMessageRedacted  string         `json:"last_message_redacted,omitempty"`
	LastMessageType      string         `json:"last_message_type,omitempty"`
	LastMessageFromMe    bool           `json:"last_message_from_me,omitempty"`
	LastMessageSender    string         `json:"last_message_sender,omitempty"`
}

type AllowedChatEntry struct {
	AccountID            string `json:"account_id"`
	JID                  string `json:"jid"`
	Label                string `json:"label"`
	MaxAgeDays           int    `json:"max_age_days"`
	DownloadMedia        bool   `json:"download_media"`
	AutoWhitelistMembers bool   `json:"auto_whitelist_members"`
	AddedAt              int64  `json:"added_at"`
}

type WhitelistUpdate struct {
	AccountID            string `json:"account_id,omitempty"`
	JID                  string `json:"jid"`
	Whitelisted          bool   `json:"whitelisted"`
	Label                string `json:"label"`
	MaxAgeDays           int    `json:"max_age_days"`
	DownloadMedia        bool   `json:"download_media"`
	AutoWhitelistMembers bool   `json:"auto_whitelist_members"`
}

func IsPlaceholderName(name, jid, phone string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return true
	}
	if strings.ContainsRune(trimmed, '∙') {
		return true
	}
	if jid != "" && strings.EqualFold(trimmed, strings.TrimSpace(jid)) {
		return true
	}
	if phone != "" && strings.EqualFold(trimmed, strings.TrimSpace(phone)) {
		return true
	}
	hasDigit := false
	for _, r := range trimmed {
		if r >= '0' && r <= '9' {
			hasDigit = true
			continue
		}
		switch r {
		case '+', '-', ' ', '(', ')':
			continue
		default:
			return false
		}
	}
	return hasDigit
}

func (s *Store) UpsertDirectoryChat(ctx context.Context, e DirectoryEntry) error {
	accountID := NormalizeAccountID(e.AccountID)
	jid := strings.TrimSpace(e.JID)
	if jid == "" {
		return nil
	}
	now := time.Now().Unix()
	if e.UpdatedAt == 0 {
		e.UpdatedAt = now
	}
	if e.Source == "" {
		e.Source = "unknown"
	}
	isGroup := 0
	if e.IsGroup {
		isGroup = 1
	}
	anchorFromMe := 0
	if e.AnchorFromMe {
		anchorFromMe = 1
	}
	cleanPhone := strings.TrimSpace(e.Phone)
	cleanName := strings.TrimSpace(e.Name)
	if IsPlaceholderName(cleanName, jid, cleanPhone) {
		cleanName = ""
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO chat_directory (
			account_id, jid, name, phone, is_group, participant_count, last_message_at,
			anchor_msg_id, anchor_sender_jid, anchor_ts, anchor_from_me, source, updated_at
		) VALUES (
			?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?,
			NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?
		)
		ON CONFLICT(account_id, jid) DO UPDATE SET
			name = CASE
				WHEN NULLIF(excluded.name, '') IS NOT NULL AND (
					excluded.source IN ('contacts', 'groups') OR
					chat_directory.name IS NULL OR
					chat_directory.name = '' OR
					chat_directory.name = chat_directory.jid OR
					chat_directory.name = chat_directory.phone OR
					chat_directory.name LIKE '%∙%'
				) THEN excluded.name
				ELSE chat_directory.name
			END,
			phone = COALESCE(NULLIF(excluded.phone, ''), chat_directory.phone),
			is_group = CASE WHEN excluded.is_group = 1 THEN 1 ELSE chat_directory.is_group END,
			participant_count = CASE WHEN excluded.participant_count > 0 THEN excluded.participant_count ELSE chat_directory.participant_count END,
			last_message_at = MAX(COALESCE(chat_directory.last_message_at, 0), COALESCE(excluded.last_message_at, 0)),
			anchor_msg_id = CASE
				WHEN NULLIF(excluded.anchor_msg_id, '') IS NOT NULL AND COALESCE(excluded.anchor_ts, 0) >= COALESCE(chat_directory.anchor_ts, 0) THEN excluded.anchor_msg_id
				ELSE chat_directory.anchor_msg_id
			END,
			anchor_sender_jid = CASE
				WHEN NULLIF(excluded.anchor_msg_id, '') IS NOT NULL AND COALESCE(excluded.anchor_ts, 0) >= COALESCE(chat_directory.anchor_ts, 0) THEN COALESCE(NULLIF(excluded.anchor_sender_jid, ''), chat_directory.anchor_sender_jid)
				ELSE chat_directory.anchor_sender_jid
			END,
			anchor_ts = CASE
				WHEN NULLIF(excluded.anchor_msg_id, '') IS NOT NULL AND COALESCE(excluded.anchor_ts, 0) >= COALESCE(chat_directory.anchor_ts, 0) THEN excluded.anchor_ts
				ELSE chat_directory.anchor_ts
			END,
			anchor_from_me = CASE
				WHEN NULLIF(excluded.anchor_msg_id, '') IS NOT NULL AND COALESCE(excluded.anchor_ts, 0) >= COALESCE(chat_directory.anchor_ts, 0) THEN excluded.anchor_from_me
				ELSE chat_directory.anchor_from_me
			END,
			source = CASE
				WHEN chat_directory.source IN ('contacts', 'groups') AND excluded.source NOT IN ('contacts', 'groups') THEN chat_directory.source
				ELSE excluded.source
			END,
			updated_at = excluded.updated_at
	`, accountID, jid, cleanName, cleanPhone, isGroup, e.ParticipantCount, e.LastMessageAt,
		e.AnchorMsgID, e.AnchorSenderJID, e.AnchorTS, anchorFromMe, e.Source, e.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert directory chat %q: %w", jid, err)
	}
	return nil
}

func (s *Store) BackfillSenderNames(ctx context.Context, nameByJID map[string]string) (int64, error) {
	return s.BackfillSenderNamesForAccount(ctx, DefaultAccountID, nameByJID)
}

func (s *Store) BackfillSenderNamesForAccount(ctx context.Context, accountID string, nameByJID map[string]string) (int64, error) {
	accountID = NormalizeAccountID(accountID)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin backfill tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE chat_directory
		SET name = NULL
		WHERE account_id = ? AND (name = jid OR name = phone OR name LIKE '%∙%')
	`, accountID); err != nil {
		return 0, fmt.Errorf("clean placeholder directory names: %w", err)
	}

	var totalUpdated int64
	if len(nameByJID) > 0 {
		msgStmt, err := tx.PrepareContext(ctx, `
			UPDATE messages
			SET sender_name = ?
			WHERE account_id = ? AND sender_jid = ?
			  AND (sender_name IS NULL OR sender_name = '' OR sender_name = sender_jid OR sender_name LIKE '%∙%')
		`)
		if err != nil {
			return 0, fmt.Errorf("prepare backfill messages: %w", err)
		}
		defer msgStmt.Close()

		chatStmt, err := tx.PrepareContext(ctx, `
			UPDATE chats
			SET name = ?
			WHERE account_id = ? AND jid = ?
			  AND (name IS NULL OR name = '' OR name = jid OR name LIKE '%∙%')
		`)
		if err != nil {
			return 0, fmt.Errorf("prepare backfill chats: %w", err)
		}
		defer chatStmt.Close()

		for jid, name := range nameByJID {
			if strings.TrimSpace(jid) == "" || IsPlaceholderName(name, jid, "") {
				continue
			}
			res, err := msgStmt.ExecContext(ctx, name, accountID, jid)
			if err != nil {
				return 0, fmt.Errorf("backfill message sender %q: %w", jid, err)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				totalUpdated += n
			}
			_, _ = chatStmt.ExecContext(ctx, name, accountID, jid)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit backfill tx: %w", err)
	}
	return totalUpdated, nil
}

func (s *Store) UpdateDirectoryContactName(ctx context.Context, jid, name, phone, source string) error {
	return s.UpdateDirectoryContactNameForAccount(ctx, DefaultAccountID, jid, name, phone, source)
}

func (s *Store) UpdateDirectoryContactNameForAccount(ctx context.Context, accountID, jid, name, phone, source string) error {
	accountID = NormalizeAccountID(accountID)
	jid = strings.TrimSpace(jid)
	if jid == "" {
		return nil
	}
	cleanPhone := strings.TrimSpace(phone)
	cleanName := strings.TrimSpace(name)
	if IsPlaceholderName(cleanName, jid, cleanPhone) {
		cleanName = ""
	}
	if cleanName == "" && cleanPhone == "" {
		return nil
	}
	if source == "" {
		source = "contacts"
	}
	now := time.Now().Unix()

	_, err := s.db.ExecContext(ctx, `
		UPDATE chat_directory
		SET
			name = CASE
				WHEN NULLIF(?, '') IS NOT NULL AND (
					? IN ('contacts', 'groups') OR
					name IS NULL OR
					name = '' OR
					name = jid OR
					name = phone OR
					name LIKE '%∙%'
				) THEN ?
				ELSE name
			END,
			phone = COALESCE(NULLIF(?, ''), phone),
			source = CASE
				WHEN source IN ('contacts', 'groups') AND ? NOT IN ('contacts', 'groups') THEN source
				ELSE ?
			END,
			updated_at = ?
		WHERE account_id = ? AND jid = ?
	`, cleanName, source, cleanName, cleanPhone, source, source, now, accountID, jid)
	if err != nil {
		return fmt.Errorf("update directory contact name %q: %w", jid, err)
	}
	return nil
}

func (s *Store) PruneUnchattedContacts(ctx context.Context) (int64, error) {
	return s.PruneUnchattedContactsForAccount(ctx, DefaultAccountID)
}

func (s *Store) PruneUnchattedContactsForAccount(ctx context.Context, accountID string) (int64, error) {
	accountID = NormalizeAccountID(accountID)
	res, err := s.db.ExecContext(ctx, `
		DELETE FROM chat_directory
		WHERE account_id = ?
		  AND is_group = 0
		  AND COALESCE(last_message_at, 0) = 0
		  AND source IN ('contacts', 'pushname', 'group_member', 'history_sync')
		  AND jid NOT IN (SELECT jid FROM allowed_chats WHERE account_id = ?)
		  AND jid NOT IN (SELECT chat_jid FROM messages WHERE account_id = ?)
		  AND jid NOT IN (SELECT jid FROM chats WHERE account_id = ? AND COALESCE(last_message_at, 0) > 0)
	`, accountID, accountID, accountID, accountID)
	if err != nil {
		return 0, fmt.Errorf("prune unchatted contacts: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func (s *Store) ReplaceGroupMembers(ctx context.Context, groupJID string, memberJIDs []string) error {
	return s.ReplaceGroupMembersForAccount(ctx, DefaultAccountID, groupJID, memberJIDs)
}

func (s *Store) ReplaceGroupMembersForAccount(ctx context.Context, accountID, groupJID string, memberJIDs []string) error {
	accountID = NormalizeAccountID(accountID)
	groupJID = strings.TrimSpace(groupJID)
	if groupJID == "" {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin replace group members tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM group_members WHERE account_id = ? AND group_jid = ?`, accountID, groupJID); err != nil {
		return fmt.Errorf("clear group members: %w", err)
	}
	if len(memberJIDs) > 0 {
		stmt, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO group_members (account_id, group_jid, member_jid) VALUES (?, ?, ?)`)
		if err != nil {
			return fmt.Errorf("prepare insert group member: %w", err)
		}
		defer stmt.Close()
		for _, m := range memberJIDs {
			m = strings.TrimSpace(m)
			if m == "" {
				continue
			}
			if _, err := stmt.ExecContext(ctx, accountID, groupJID, m); err != nil {
				return fmt.Errorf("insert group member %q: %w", m, err)
			}
		}
	}
	return tx.Commit()
}

func (s *Store) GetGroupMembers(ctx context.Context, groupJID string) ([]string, error) {
	return s.GetGroupMembersForAccount(ctx, DefaultAccountID, groupJID)
}

func (s *Store) GetGroupMembersForAccount(ctx context.Context, accountID, groupJID string) ([]string, error) {
	accountID = NormalizeAccountID(accountID)
	rows, err := s.db.QueryContext(ctx, `
		SELECT member_jid FROM group_members WHERE account_id = ? AND group_jid = ? ORDER BY member_jid ASC
	`, accountID, strings.TrimSpace(groupJID))
	if err != nil {
		return nil, fmt.Errorf("get group members: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanDirectoryEntry(s rowScanner) (DirectoryEntry, error) {
	var e DirectoryEntry
	var isGroup, anchorFromMe, whitelisted, dlMedia, autoMembers, gapFromMe int
	if err := s.Scan(
		&e.AccountID, &e.AccountName, &e.AccountColor,
		&e.JID, &e.Name, &e.Phone, &isGroup, &e.ParticipantCount, &e.LastMessageAt,
		&e.AnchorMsgID, &e.AnchorSenderJID, &e.AnchorTS, &anchorFromMe, &e.Source, &e.UpdatedAt,
		&whitelisted, &e.Label, &e.MaxAgeDays, &dlMedia, &autoMembers, &e.AddedAt,
		&e.MessageCount, &e.OldestMessageAt, &e.NewestMessageAt,
		&e.GapCursorMsgID, &e.GapCursorSenderJID, &e.GapCursorTS, &gapFromMe,
		&e.GapTargetTS, &e.GapSyncedAnchorID,
	); err != nil {
		return DirectoryEntry{}, err
	}
	e.IsGroup = isGroup != 0
	e.AnchorFromMe = anchorFromMe != 0
	e.Whitelisted = whitelisted != 0
	e.DownloadMedia = dlMedia != 0
	e.AutoWhitelistMembers = autoMembers != 0
	e.GapCursorFromMe = gapFromMe != 0
	e.HasRecentGap = ComputeHasRecentGap(e)
	return e, nil
}

const directorySelectCols = `
			COALESCE(acc.name, %s),
			COALESCE(acc.color, ''),
			%s,
			COALESCE(NULLIF(d.name, ''), NULLIF(c.name, ''), NULLIF(a.label, ''), CASE WHEN NULLIF(d.phone, '') IS NOT NULL THEN '+' || d.phone ELSE %s END) AS display_name,
			COALESCE(d.phone, ''),
			COALESCE(d.is_group, c.is_group, CASE WHEN %s LIKE '%%@g.us' THEN 1 ELSE 0 END) AS is_group,
			COALESCE(d.participant_count, 0),
			MAX(COALESCE(d.last_message_at, 0), COALESCE(c.last_message_at, 0), COALESCE(ms.max_ts, 0)) AS last_msg_at,
			COALESCE(d.anchor_msg_id, ''),
			COALESCE(d.anchor_sender_jid, ''),
			COALESCE(d.anchor_ts, 0),
			COALESCE(d.anchor_from_me, 0),
			COALESCE(d.source, CASE WHEN a.jid IS NOT NULL THEN 'config' ELSE 'unknown' END),
			COALESCE(d.updated_at, 0),
			CASE WHEN a.jid IS NOT NULL THEN 1 ELSE 0 END AS whitelisted,
			COALESCE(a.label, ''),
			COALESCE(a.max_age_days, 0),
			COALESCE(a.download_media, 0),
			COALESCE(a.auto_whitelist_members, 0),
			COALESCE(a.added_at, 0),
			COALESCE(ms.msg_count, 0),
			COALESCE(ms.min_ts, 0),
			COALESCE(ms.max_ts, 0),
			COALESCE(d.gap_cursor_msg_id, ''),
			COALESCE(d.gap_cursor_sender_jid, ''),
			COALESCE(d.gap_cursor_ts, 0),
			COALESCE(d.gap_cursor_from_me, 0),
			COALESCE(d.gap_target_ts, 0),
			COALESCE(d.gap_synced_anchor_id, '')`

type DirectoryCounts struct {
	All         int `json:"all"`
	Whitelisted int `json:"whitelisted"`
	Group       int `json:"group"`
	DM          int `json:"dm"`
	Gap         int `json:"gap"`
	Syncable    int `json:"syncable"`
}

type DirectoryPage struct {
	Entries []DirectoryEntry
	Total   int
	Counts  DirectoryCounts
}

const directoryVisibleExpr = `(COALESCE(d.is_group, c.is_group, CASE WHEN all_chats.jid LIKE '%@g.us' THEN 1 ELSE 0 END) = 1 OR a.jid IS NOT NULL OR MAX(COALESCE(d.last_message_at, 0), COALESCE(c.last_message_at, 0), COALESCE(ms.max_ts, 0)) > 0 OR COALESCE(ms.msg_count, 0) > 0)`

const directoryAllCTE = `
		WITH all_chats AS (
			SELECT account_id, jid FROM chat_directory
			UNION
			SELECT account_id, jid FROM allowed_chats
			UNION
			SELECT account_id, jid FROM chats
		)`

func buildDirectoryFilters(accountFilter, query, chatType, whitelistedFilter, groupFilter string) (whitelistedOnly bool, accExpr, jidExpr string, where []string, args []any) {
	wlNorm := strings.ToLower(strings.TrimSpace(whitelistedFilter))
	grpFilter := strings.TrimSpace(groupFilter)
	whitelistedOnly = wlNorm == "true" || wlNorm == "1" || wlNorm == "whitelisted" || grpFilter != ""

	accExpr = "all_chats.account_id"
	jidExpr = "all_chats.jid"
	if whitelistedOnly {
		accExpr = "a.account_id"
		jidExpr = "a.jid"
	} else {
		where = append(where, directoryVisibleExpr)
	}

	if acc := strings.TrimSpace(accountFilter); acc != "" && !strings.EqualFold(acc, "all") {
		where = append(where, fmt.Sprintf(`(%s = ? OR LOWER(COALESCE(acc.name, '')) = LOWER(?))`, accExpr))
		args = append(args, acc, acc)
	}

	if q := strings.TrimSpace(query); q != "" {
		where = append(where, fmt.Sprintf(`(LOWER(COALESCE(d.name, '')) LIKE '%%' || LOWER(?) || '%%' OR LOWER(COALESCE(a.label, '')) LIKE '%%' || LOWER(?) || '%%' OR LOWER(%s) LIKE '%%' || LOWER(?) || '%%' OR LOWER(COALESCE(d.phone, '')) LIKE '%%' || LOWER(?) || '%%')`, jidExpr))
		args = append(args, q, q, q, q)
	}

	switch strings.ToLower(strings.TrimSpace(chatType)) {
	case "group":
		where = append(where, fmt.Sprintf(`(COALESCE(d.is_group, c.is_group, CASE WHEN %s LIKE '%%@g.us' THEN 1 ELSE 0 END) = 1)`, jidExpr))
	case "dm":
		where = append(where, fmt.Sprintf(`(COALESCE(d.is_group, c.is_group, CASE WHEN %s LIKE '%%@g.us' THEN 1 ELSE 0 END) = 0)`, jidExpr))
	}

	if !whitelistedOnly {
		switch wlNorm {
		case "false", "0", "unlisted":
			where = append(where, `a.jid IS NULL`)
		}
	}

	if grpFilter != "" {
		if strings.EqualFold(grpFilter, "ungrouped") {
			where = append(where, fmt.Sprintf(`NOT EXISTS (SELECT 1 FROM chat_group_members cgm WHERE cgm.account_id = %s AND cgm.chat_jid = %s)`, accExpr, jidExpr))
		} else {
			where = append(where, fmt.Sprintf(`EXISTS (SELECT 1 FROM chat_group_members cgm JOIN chat_groups cg ON cg.id = cgm.group_id WHERE cgm.account_id = %s AND cgm.chat_jid = %s AND (cg.id = ? OR LOWER(cg.name) = LOWER(?)))`, accExpr, jidExpr))
			args = append(args, grpFilter, grpFilter)
		}
	}
	return whitelistedOnly, accExpr, jidExpr, where, args
}

func buildDirectorySelectSQL(accountFilter, query, chatType, whitelistedFilter, groupFilter string) (sqlStr string, countSQL string, args []any) {
	whitelistedOnly, accExpr, jidExpr, where, args := buildDirectoryFilters(accountFilter, query, chatType, whitelistedFilter, groupFilter)
	selectCols := fmt.Sprintf(directorySelectCols, accExpr, jidExpr, jidExpr, jidExpr)
	whereClause := ""
	if len(where) > 0 {
		whereClause = "\n\t\tWHERE " + strings.Join(where, " AND ")
	}

	if whitelistedOnly {
		fromClause := `
		FROM allowed_chats a
		LEFT JOIN accounts acc ON acc.id = a.account_id
		LEFT JOIN chat_directory d ON d.account_id = a.account_id AND d.jid = a.jid
		LEFT JOIN chats c ON c.account_id = a.account_id AND c.jid = a.jid
		LEFT JOIN chat_msg_stats ms ON ms.account_id = a.account_id AND ms.chat_jid = a.jid` + whereClause
		sqlStr = `SELECT a.account_id,` + selectCols + fromClause + "\n\t\tORDER BY last_msg_at DESC, LOWER(display_name) ASC"
		countSQL = `SELECT COUNT(*)` + fromClause
	} else {
		fromClause := `
		FROM all_chats
		LEFT JOIN accounts acc ON acc.id = all_chats.account_id
		LEFT JOIN chat_directory d ON d.account_id = all_chats.account_id AND d.jid = all_chats.jid
		LEFT JOIN allowed_chats a ON a.account_id = all_chats.account_id AND a.jid = all_chats.jid
		LEFT JOIN chats c ON c.account_id = all_chats.account_id AND c.jid = all_chats.jid
		LEFT JOIN chat_msg_stats ms ON ms.account_id = all_chats.account_id AND ms.chat_jid = all_chats.jid` + whereClause
		sqlStr = directoryAllCTE + `
		SELECT
			all_chats.account_id,` + selectCols + fromClause + `
		ORDER BY whitelisted DESC, last_msg_at DESC, LOWER(display_name) ASC`
		countSQL = directoryAllCTE + ` SELECT COUNT(*)` + fromClause
	}
	return sqlStr, countSQL, args
}

func (s *Store) attachDirectoryGroups(ctx context.Context, entries []DirectoryEntry) error {
	if len(entries) == 0 {
		return nil
	}
	keys := make([]ChatKey, 0, len(entries))
	for _, e := range entries {
		if e.Whitelisted {
			keys = append(keys, ChatKey{AccountID: e.AccountID, ChatJID: e.JID})
		}
	}
	if len(keys) == 0 {
		return nil
	}
	byChat, err := s.GetGroupsByChatKeys(ctx, keys)
	if err != nil {
		return err
	}
	for i := range entries {
		ck := ChatKey{AccountID: entries[i].AccountID, ChatJID: entries[i].JID}
		if refs := byChat[ck]; len(refs) > 0 {
			entries[i].Groups = refs
		}
	}
	return nil
}

func (s *Store) attachDirectoryLastMessages(ctx context.Context, entries []DirectoryEntry) error {
	if len(entries) == 0 {
		return nil
	}
	var pairs []string
	var args []any
	idxByKey := make(map[ChatKey]int, len(entries))
	for i, e := range entries {
		if !e.Whitelisted || e.MessageCount == 0 {
			continue
		}
		ck := ChatKey{AccountID: NormalizeAccountID(e.AccountID), ChatJID: e.JID}
		idxByKey[ck] = i
		pairs = append(pairs, `(m.account_id = ? AND m.chat_jid = ?)`)
		args = append(args, ck.AccountID, ck.ChatJID)
	}
	if len(pairs) == 0 {
		return nil
	}

	sqlStr := `
		SELECT account_id, chat_jid, COALESCE(text, ''), COALESCE(msg_type, ''), COALESCE(is_from_me, 0), COALESCE(sender_name, '')
		FROM (
			SELECT m.account_id, m.chat_jid, m.text, m.msg_type, m.is_from_me, m.sender_name,
			       ROW_NUMBER() OVER (PARTITION BY m.account_id, m.chat_jid ORDER BY m.ts DESC, m.rowid DESC) AS rn
			FROM messages m
			WHERE ` + strings.Join(pairs, " OR ") + `
		)
		WHERE rn = 1`
	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return fmt.Errorf("attach directory last messages: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var accID, chatJID, text, msgType, sender string
		var fromMe int
		if err := rows.Scan(&accID, &chatJID, &text, &msgType, &fromMe, &sender); err != nil {
			return fmt.Errorf("scan directory last message: %w", err)
		}
		if idx, ok := idxByKey[ChatKey{AccountID: accID, ChatJID: chatJID}]; ok {
			entries[idx].LastMessageText = text
			entries[idx].LastMessageType = msgType
			entries[idx].LastMessageFromMe = fromMe != 0
			entries[idx].LastMessageSender = sender
		}
	}
	return rows.Err()
}

func (s *Store) ListDirectory(ctx context.Context, query, chatType, whitelistedFilter string) ([]DirectoryEntry, error) {
	return s.ListDirectoryByAccount(ctx, "", query, chatType, whitelistedFilter, "")
}

func (s *Store) ListDirectoryFiltered(ctx context.Context, query, chatType, whitelistedFilter, groupFilter string) ([]DirectoryEntry, error) {
	return s.ListDirectoryByAccount(ctx, "", query, chatType, whitelistedFilter, groupFilter)
}

func (s *Store) ListDirectoryByAccount(ctx context.Context, accountFilter, query, chatType, whitelistedFilter, groupFilter string) ([]DirectoryEntry, error) {
	sqlStr, _, args := buildDirectorySelectSQL(accountFilter, query, chatType, whitelistedFilter, groupFilter)

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("list directory: %w", err)
	}
	defer rows.Close()

	var out []DirectoryEntry
	for rows.Next() {
		e, err := scanDirectoryEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan directory entry: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachDirectoryGroups(ctx, out); err != nil {
		return nil, err
	}
	if err := s.attachDirectoryLastMessages(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) GetDirectoryCounts(ctx context.Context) (DirectoryCounts, error) {
	return s.GetDirectoryCountsByAccount(ctx, "")
}

func (s *Store) GetDirectoryCountsByAccount(ctx context.Context, accountFilter string) (DirectoryCounts, error) {
	where := []string{directoryVisibleExpr}
	var args []any
	if acc := strings.TrimSpace(accountFilter); acc != "" && !strings.EqualFold(acc, "all") {
		where = append(where, `(all_chats.account_id = ? OR LOWER(COALESCE(acc.name, '')) = LOWER(?))`)
		args = append(args, acc, acc)
	}

	sqlStr := directoryAllCTE + `
		SELECT
			COUNT(*) AS total_all,
			COALESCE(SUM(CASE WHEN a.jid IS NOT NULL THEN 1 ELSE 0 END), 0) AS total_whitelisted,
			COALESCE(SUM(CASE WHEN COALESCE(d.is_group, c.is_group, CASE WHEN all_chats.jid LIKE '%@g.us' THEN 1 ELSE 0 END) = 1 THEN 1 ELSE 0 END), 0) AS total_group,
			COALESCE(SUM(CASE WHEN COALESCE(d.is_group, c.is_group, CASE WHEN all_chats.jid LIKE '%@g.us' THEN 1 ELSE 0 END) = 0 THEN 1 ELSE 0 END), 0) AS total_dm,
			COALESCE(SUM(CASE WHEN a.jid IS NOT NULL AND (
				(COALESCE(d.gap_cursor_msg_id, '') != '' AND COALESCE(d.gap_cursor_ts, 0) > COALESCE(d.gap_target_ts, 0))
				OR
				(COALESCE(d.anchor_msg_id, '') != '' AND COALESCE(d.anchor_ts, 0) > 0 AND COALESCE(d.anchor_msg_id, '') != COALESCE(d.gap_synced_anchor_id, '') AND (COALESCE(ms.max_ts, 0) = 0 OR COALESCE(d.anchor_ts, 0) > COALESCE(ms.max_ts, 0) + 60))
			) THEN 1 ELSE 0 END), 0) AS total_gap,
			COALESCE(SUM(CASE WHEN a.jid IS NOT NULL AND (COALESCE(d.anchor_msg_id, '') != '' OR COALESCE(ms.msg_count, 0) > 0) THEN 1 ELSE 0 END), 0) AS total_syncable
		FROM all_chats
		LEFT JOIN accounts acc ON acc.id = all_chats.account_id
		LEFT JOIN chat_directory d ON d.account_id = all_chats.account_id AND d.jid = all_chats.jid
		LEFT JOIN allowed_chats a ON a.account_id = all_chats.account_id AND a.jid = all_chats.jid
		LEFT JOIN chats c ON c.account_id = all_chats.account_id AND c.jid = all_chats.jid
		LEFT JOIN chat_msg_stats ms ON ms.account_id = all_chats.account_id AND ms.chat_jid = all_chats.jid
		WHERE ` + strings.Join(where, " AND ")

	var counts DirectoryCounts
	if err := s.db.QueryRowContext(ctx, sqlStr, args...).Scan(
		&counts.All,
		&counts.Whitelisted,
		&counts.Group,
		&counts.DM,
		&counts.Gap,
		&counts.Syncable,
	); err != nil {
		return DirectoryCounts{}, fmt.Errorf("get directory counts: %w", err)
	}
	return counts, nil
}

func (s *Store) ListDirectoryPage(ctx context.Context, query, chatType, whitelistedFilter string, limit, offset int) (DirectoryPage, error) {
	return s.ListDirectoryPageByAccount(ctx, "", query, chatType, whitelistedFilter, "", limit, offset)
}

func (s *Store) ListDirectoryPageFiltered(ctx context.Context, query, chatType, whitelistedFilter, groupFilter string, limit, offset int) (DirectoryPage, error) {
	return s.ListDirectoryPageByAccount(ctx, "", query, chatType, whitelistedFilter, groupFilter, limit, offset)
}

func (s *Store) ListDirectoryPageByAccount(ctx context.Context, accountFilter, query, chatType, whitelistedFilter, groupFilter string, limit, offset int) (DirectoryPage, error) {
	counts, err := s.GetDirectoryCountsByAccount(ctx, accountFilter)
	if err != nil {
		return DirectoryPage{}, err
	}

	sqlStr, countSQL, args := buildDirectorySelectSQL(accountFilter, query, chatType, whitelistedFilter, groupFilter)
	var total int
	if err := s.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return DirectoryPage{}, fmt.Errorf("count directory: %w", err)
	}

	pageArgs := append([]any(nil), args...)
	if limit > 0 {
		if offset < 0 {
			offset = 0
		}
		sqlStr += "\n\t\tLIMIT ? OFFSET ?"
		pageArgs = append(pageArgs, limit, offset)
	}

	rows, err := s.db.QueryContext(ctx, sqlStr, pageArgs...)
	if err != nil {
		return DirectoryPage{}, fmt.Errorf("list directory page: %w", err)
	}
	defer rows.Close()

	var out []DirectoryEntry
	for rows.Next() {
		e, err := scanDirectoryEntry(rows)
		if err != nil {
			return DirectoryPage{}, fmt.Errorf("scan directory entry: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return DirectoryPage{}, err
	}
	if err := s.attachDirectoryGroups(ctx, out); err != nil {
		return DirectoryPage{}, err
	}
	if err := s.attachDirectoryLastMessages(ctx, out); err != nil {
		return DirectoryPage{}, err
	}
	return DirectoryPage{
		Entries: out,
		Total:   total,
		Counts:  counts,
	}, nil
}

func ComputeHasRecentGap(e DirectoryEntry) bool {
	if e.GapCursorMsgID != "" && e.GapCursorTS > e.GapTargetTS {
		return true
	}
	if e.AnchorMsgID != "" && e.AnchorTS > 0 && e.AnchorMsgID != e.GapSyncedAnchorID {
		if e.NewestMessageAt == 0 || e.AnchorTS > e.NewestMessageAt+60 {
			return true
		}
	}
	return false
}

func (s *Store) SaveGapCursor(ctx context.Context, chatJID, msgID, senderJID string, ts int64, fromMe bool, targetTS int64) error {
	return s.SaveGapCursorForAccount(ctx, DefaultAccountID, chatJID, msgID, senderJID, ts, fromMe, targetTS)
}

func (s *Store) SaveGapCursorForAccount(ctx context.Context, accountID, chatJID, msgID, senderJID string, ts int64, fromMe bool, targetTS int64) error {
	accountID = NormalizeAccountID(accountID)
	fromMeInt := 0
	if fromMe {
		fromMeInt = 1
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE chat_directory
		SET gap_cursor_msg_id = NULLIF(?, ''),
		    gap_cursor_sender_jid = NULLIF(?, ''),
		    gap_cursor_ts = ?,
		    gap_cursor_from_me = ?,
		    gap_target_ts = ?
		WHERE account_id = ? AND jid = ?
	`, strings.TrimSpace(msgID), strings.TrimSpace(senderJID), ts, fromMeInt, targetTS, accountID, strings.TrimSpace(chatJID))
	if err != nil {
		return fmt.Errorf("save gap cursor %q: %w", chatJID, err)
	}
	return nil
}

func (s *Store) CompleteGapSync(ctx context.Context, chatJID, syncedAnchorID string) error {
	return s.CompleteGapSyncForAccount(ctx, DefaultAccountID, chatJID, syncedAnchorID)
}

func (s *Store) CompleteGapSyncForAccount(ctx context.Context, accountID, chatJID, syncedAnchorID string) error {
	accountID = NormalizeAccountID(accountID)
	_, err := s.db.ExecContext(ctx, `
		UPDATE chat_directory
		SET gap_cursor_msg_id = NULL,
		    gap_cursor_sender_jid = NULL,
		    gap_cursor_ts = 0,
		    gap_cursor_from_me = 0,
		    gap_target_ts = 0,
		    gap_synced_anchor_id = COALESCE(NULLIF(?, ''), gap_synced_anchor_id)
		WHERE account_id = ? AND jid = ?
	`, strings.TrimSpace(syncedAnchorID), accountID, strings.TrimSpace(chatJID))
	if err != nil {
		return fmt.Errorf("complete gap sync %q: %w", chatJID, err)
	}
	return nil
}

func (s *Store) ClearGapState(ctx context.Context, chatJID string) error {
	return s.ClearGapStateForAccount(ctx, DefaultAccountID, chatJID)
}

func (s *Store) ClearGapStateForAccount(ctx context.Context, accountID, chatJID string) error {
	accountID = NormalizeAccountID(accountID)
	_, err := s.db.ExecContext(ctx, `
		UPDATE chat_directory
		SET gap_cursor_msg_id = NULL,
		    gap_cursor_sender_jid = NULL,
		    gap_cursor_ts = 0,
		    gap_cursor_from_me = 0,
		    gap_target_ts = 0,
		    gap_synced_anchor_id = NULL
		WHERE account_id = ? AND jid = ?
	`, accountID, strings.TrimSpace(chatJID))
	if err != nil {
		return fmt.Errorf("clear gap state %q: %w", chatJID, err)
	}
	return nil
}

func (s *Store) GetDirectoryEntry(ctx context.Context, jid string) (DirectoryEntry, bool, error) {
	return s.GetDirectoryEntryForAccount(ctx, DefaultAccountID, jid)
}

func (s *Store) GetDirectoryEntryForAccount(ctx context.Context, accountID, jid string) (DirectoryEntry, bool, error) {
	accountID = NormalizeAccountID(accountID)
	jid = strings.TrimSpace(jid)
	if jid == "" {
		return DirectoryEntry{}, false, nil
	}
	selectCols := fmt.Sprintf(directorySelectCols, "target.account_id", "target.jid", "target.jid", "target.jid")
	sqlStr := `
		WITH target AS (SELECT ? AS account_id, ? AS jid)
		SELECT
			target.account_id,` + selectCols + `
		FROM target
		LEFT JOIN accounts acc ON acc.id = target.account_id
		LEFT JOIN chat_directory d ON d.account_id = target.account_id AND d.jid = target.jid
		LEFT JOIN allowed_chats a ON a.account_id = target.account_id AND a.jid = target.jid
		LEFT JOIN chats c ON c.account_id = target.account_id AND c.jid = target.jid
		LEFT JOIN chat_msg_stats ms ON ms.account_id = target.account_id AND ms.chat_jid = target.jid
		WHERE d.jid IS NOT NULL OR a.jid IS NOT NULL OR c.jid IS NOT NULL
		LIMIT 1`

	row := s.db.QueryRowContext(ctx, sqlStr, accountID, jid)
	e, err := scanDirectoryEntry(row)
	if errors.Is(err, sql.ErrNoRows) {
		return DirectoryEntry{}, false, nil
	}
	if err != nil {
		return DirectoryEntry{}, false, fmt.Errorf("get directory entry %q: %w", jid, err)
	}
	if e.Whitelisted {
		ck := ChatKey{AccountID: e.AccountID, ChatJID: e.JID}
		if byChat, gErr := s.GetGroupsByChatKeys(ctx, []ChatKey{ck}); gErr == nil {
			if refs := byChat[ck]; len(refs) > 0 {
				e.Groups = refs
			}
		}
	}
	return e, true, nil
}

func (s *Store) GetAllowedChats(ctx context.Context) ([]AllowedChatEntry, error) {
	return s.GetAllowedChatsForAccount(ctx, "")
}

func (s *Store) GetAllowedChatsForAccount(ctx context.Context, accountID string) ([]AllowedChatEntry, error) {
	query := `
		SELECT account_id, jid, label, COALESCE(max_age_days, 0), COALESCE(download_media, 0), COALESCE(auto_whitelist_members, 0), COALESCE(added_at, 0)
		FROM allowed_chats`
	var args []any
	if acc := strings.TrimSpace(accountID); acc != "" && !strings.EqualFold(acc, "all") {
		query += ` WHERE account_id = ?`
		args = append(args, acc)
	}
	query += ` ORDER BY LOWER(label) ASC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get allowed chats: %w", err)
	}
	defer rows.Close()

	var out []AllowedChatEntry
	for rows.Next() {
		var e AllowedChatEntry
		var dl, autoMembers int
		if err := rows.Scan(&e.AccountID, &e.JID, &e.Label, &e.MaxAgeDays, &dl, &autoMembers, &e.AddedAt); err != nil {
			return nil, fmt.Errorf("scan allowed chat: %w", err)
		}
		e.DownloadMedia = dl != 0
		e.AutoWhitelistMembers = autoMembers != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) UpsertAllowedChat(ctx context.Context, e AllowedChatEntry) error {
	accountID := NormalizeAccountID(e.AccountID)
	jid := strings.TrimSpace(e.JID)
	if jid == "" {
		return fmt.Errorf("jid is required")
	}
	label := strings.TrimSpace(e.Label)
	if label == "" {
		label = jid
	}
	now := time.Now().Unix()
	if e.AddedAt == 0 {
		e.AddedAt = now
	}
	dl := 0
	if e.DownloadMedia {
		dl = 1
	}
	autoMembers := 0
	if e.AutoWhitelistMembers {
		autoMembers = 1
	}

	finalLabel, err := s.uniqueLabel(ctx, accountID, jid, label)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO allowed_chats (account_id, jid, label, max_age_days, download_media, auto_whitelist_members, added_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(account_id, jid) DO UPDATE SET
			label = excluded.label,
			max_age_days = excluded.max_age_days,
			download_media = excluded.download_media,
			auto_whitelist_members = excluded.auto_whitelist_members
	`, accountID, jid, finalLabel, e.MaxAgeDays, dl, autoMembers, e.AddedAt)
	if err != nil {
		return fmt.Errorf("upsert allowed chat: %w", err)
	}
	return nil
}

func (s *Store) uniqueLabel(ctx context.Context, accountID, jid, base string) (string, error) {
	candidate := base
	for i := 0; i < 20; i++ {
		var existingJID string
		err := s.db.QueryRowContext(ctx,
			`SELECT jid FROM allowed_chats WHERE account_id = ? AND LOWER(label) = LOWER(?) LIMIT 1`,
			accountID, candidate,
		).Scan(&existingJID)
		if errors.Is(err, sql.ErrNoRows) || existingJID == jid {
			return candidate, nil
		}
		if err != nil {
			return "", fmt.Errorf("check label uniqueness: %w", err)
		}
		suffix := jid
		if idx := strings.Index(suffix, "@"); idx > 0 {
			suffix = suffix[:idx]
		}
		if len(suffix) > 6 {
			suffix = suffix[len(suffix)-6:]
		}
		if i == 0 {
			candidate = fmt.Sprintf("%s (%s)", base, suffix)
		} else {
			candidate = fmt.Sprintf("%s (%s-%d)", base, suffix, i)
		}
	}
	return fmt.Sprintf("%s (%d)", base, time.Now().UnixNano()), nil
}

func (s *Store) DeleteAllowedChat(ctx context.Context, jid string) error {
	return s.DeleteAllowedChatForAccount(ctx, DefaultAccountID, jid)
}

func (s *Store) DeleteAllowedChatForAccount(ctx context.Context, accountID, jid string) error {
	accountID = NormalizeAccountID(accountID)
	_, err := s.db.ExecContext(ctx, `DELETE FROM allowed_chats WHERE account_id = ? AND jid = ?`, accountID, strings.TrimSpace(jid))
	if err != nil {
		return fmt.Errorf("delete allowed chat: %w", err)
	}
	return nil
}

func (s *Store) BatchUpdateWhitelist(ctx context.Context, updates []WhitelistUpdate) error {
	now := time.Now().Unix()
	for _, u := range updates {
		accountID := NormalizeAccountID(u.AccountID)
		jid := strings.TrimSpace(u.JID)
		if jid == "" {
			continue
		}
		if !u.Whitelisted {
			if err := s.DeleteAllowedChatForAccount(ctx, accountID, jid); err != nil {
				return err
			}
			continue
		}
		label := strings.TrimSpace(u.Label)
		if label == "" {
			var dirName sql.NullString
			_ = s.db.QueryRowContext(ctx, `SELECT name FROM chat_directory WHERE account_id = ? AND jid = ?`, accountID, jid).Scan(&dirName)
			if strings.TrimSpace(dirName.String) != "" {
				label = dirName.String
			} else {
				label = jid
			}
		}
		if err := s.UpsertAllowedChat(ctx, AllowedChatEntry{
			AccountID:            accountID,
			JID:                  jid,
			Label:                label,
			MaxAgeDays:           u.MaxAgeDays,
			DownloadMedia:        u.DownloadMedia,
			AutoWhitelistMembers: u.AutoWhitelistMembers,
			AddedAt:              now,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) IsChatWhitelisted(ctx context.Context, chatJID string) (string, bool, error) {
	return s.IsChatWhitelistedForAccount(ctx, DefaultAccountID, chatJID)
}

func (s *Store) IsChatWhitelistedForAccount(ctx context.Context, accountID, chatJID string) (string, bool, error) {
	accountID = NormalizeAccountID(accountID)
	var label string
	err := s.db.QueryRowContext(ctx, `SELECT label FROM allowed_chats WHERE account_id = ? AND jid = ?`, accountID, chatJID).Scan(&label)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return label, true, nil
}

func (s *Store) ShouldDownloadMedia(ctx context.Context, chatJID string) bool {
	return s.ShouldDownloadMediaForAccount(ctx, DefaultAccountID, chatJID)
}

func (s *Store) ShouldDownloadMediaForAccount(ctx context.Context, accountID, chatJID string) bool {
	accountID = NormalizeAccountID(accountID)
	var perChat int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(download_media, 0) FROM allowed_chats WHERE account_id = ? AND jid = ?`, accountID, chatJID).Scan(&perChat); err == nil && perChat != 0 {
		return true
	}
	var globalVal string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'download_media_global'`).Scan(&globalVal); err == nil && globalVal == "true" {
		return true
	}
	return false
}

func ReplaceMentionsInText(text string, nameByUserID map[string]string) (string, bool) {
	if len(nameByUserID) == 0 || !strings.Contains(text, "@") {
		return text, false
	}
	idxs := reNumericMention.FindAllStringSubmatchIndex(text, -1)
	if len(idxs) == 0 {
		return text, false
	}
	var b strings.Builder
	b.Grow(len(text))
	prev := 0
	changed := false
	for _, m := range idxs {
		start, end := m[0], m[1]
		if start > 0 {
			c := text[start-1]
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '.' {
				continue
			}
		}
		digits := text[m[2]:m[3]]
		name := strings.TrimSpace(nameByUserID[digits])
		if name == "" || IsPlaceholderName(name, "", digits) {
			continue
		}
		b.WriteString(text[prev:start])
		b.WriteByte('@')
		b.WriteString(name)
		prev = end
		changed = true
	}
	if !changed {
		return text, false
	}
	b.WriteString(text[prev:])
	return b.String(), true
}

type mentionUpdate struct {
	accountID string
	id        string
	chatJID   string
	newText   string
}

func (s *Store) BackfillMentions(ctx context.Context, nameByUserID map[string]string) (int64, error) {
	return s.BackfillMentionsForAccount(ctx, DefaultAccountID, nameByUserID)
}

func (s *Store) BackfillMentionsForAccount(ctx context.Context, accountID string, nameByUserID map[string]string) (int64, error) {
	accountID = NormalizeAccountID(accountID)
	if len(nameByUserID) == 0 {
		return 0, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, chat_jid, text FROM messages WHERE account_id = ? AND text LIKE '%@%'`, accountID)
	if err != nil {
		return 0, fmt.Errorf("query messages for mention backfill: %w", err)
	}
	var updates []mentionUpdate
	for rows.Next() {
		var id, chatJID, text string
		if scanErr := rows.Scan(&id, &chatJID, &text); scanErr != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("scan message for mention backfill: %w", scanErr)
		}
		if nextText, changed := ReplaceMentionsInText(text, nameByUserID); changed {
			updates = append(updates, mentionUpdate{accountID: accountID, id: id, chatJID: chatJID, newText: nextText})
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()

	if len(updates) == 0 {
		return 0, nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin mention backfill tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `UPDATE messages SET text = ? WHERE account_id = ? AND id = ? AND chat_jid = ?`)
	if err != nil {
		return 0, fmt.Errorf("prepare mention update: %w", err)
	}
	defer stmt.Close()

	var totalUpdated int64
	for _, u := range updates {
		res, execErr := stmt.ExecContext(ctx, u.newText, u.accountID, u.id, u.chatJID)
		if execErr != nil {
			return 0, fmt.Errorf("update mention message %q: %w", u.id, execErr)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			totalUpdated += n
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit mention backfill tx: %w", err)
	}
	return totalUpdated, nil
}

func (s *Store) LookupNameByUserID(ctx context.Context, userID string) string {
	return s.LookupNameByUserIDForAccount(ctx, DefaultAccountID, userID)
}

func (s *Store) LookupNameByUserIDForAccount(ctx context.Context, accountID, userID string) string {
	accountID = NormalizeAccountID(accountID)
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return ""
	}
	pnJID := userID + "@s.whatsapp.net"
	lidJID := userID + "@lid"

	var candidate string
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(name, '')
		FROM chat_directory
		WHERE account_id = ? AND (phone = ? OR jid = ? OR jid = ?)
		LIMIT 1
	`, accountID, userID, pnJID, lidJID).Scan(&candidate); err == nil {
		candidate = strings.TrimSpace(candidate)
		if !IsPlaceholderName(candidate, "", userID) {
			return candidate
		}
	}

	candidate = ""
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(label, '')
		FROM allowed_chats
		WHERE account_id = ? AND (jid = ? OR jid = ?)
		LIMIT 1
	`, accountID, pnJID, lidJID).Scan(&candidate); err == nil {
		candidate = strings.TrimSpace(candidate)
		if !IsPlaceholderName(candidate, "", userID) {
			return candidate
		}
	}

	candidate = ""
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(sender_name, '')
		FROM messages
		WHERE account_id = ? AND (sender_jid = ? OR sender_jid = ?) AND sender_name IS NOT NULL AND sender_name != ''
		LIMIT 1
	`, accountID, pnJID, lidJID).Scan(&candidate); err == nil {
		candidate = strings.TrimSpace(candidate)
		if !IsPlaceholderName(candidate, "", userID) {
			return candidate
		}
	}
	return ""
}
