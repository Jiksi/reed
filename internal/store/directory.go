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

// DirectoryEntry represents a discovered WhatsApp chat combined with its whitelist status and stats.
type DirectoryEntry struct {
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

	Whitelisted          bool   `json:"whitelisted"`
	Label                string `json:"label"`
	MaxAgeDays           int    `json:"max_age_days"`
	DownloadMedia        bool   `json:"download_media"`
	AutoWhitelistMembers bool   `json:"auto_whitelist_members"`
	AddedAt              int64  `json:"added_at,omitempty"`
	MessageCount         int64  `json:"message_count"`
	OldestMessageAt      int64  `json:"oldest_message_at,omitempty"`
	NewestMessageAt      int64  `json:"newest_message_at,omitempty"`
	GapCursorMsgID       string `json:"-"`
	GapCursorSenderJID   string `json:"-"`
	GapCursorTS          int64  `json:"-"`
	GapCursorFromMe      bool   `json:"-"`
	GapTargetTS          int64  `json:"-"`
	GapSyncedAnchorID    string `json:"-"`
	HasRecentGap         bool   `json:"has_recent_gap"`
}

// AllowedChatEntry represents a single whitelisted chat rule.
type AllowedChatEntry struct {
	JID                  string `json:"jid"`
	Label                string `json:"label"`
	MaxAgeDays           int    `json:"max_age_days"`
	DownloadMedia        bool   `json:"download_media"`
	AutoWhitelistMembers bool   `json:"auto_whitelist_members"`
	AddedAt              int64  `json:"added_at"`
}

// WhitelistUpdate describes an update item for batch whitelist updates.
type WhitelistUpdate struct {
	JID                  string `json:"jid"`
	Whitelisted          bool   `json:"whitelisted"`
	Label                string `json:"label"`
	MaxAgeDays           int    `json:"max_age_days"`
	DownloadMedia        bool   `json:"download_media"`
	AutoWhitelistMembers bool   `json:"auto_whitelist_members"`
}

// IsPlaceholderName reports whether name is empty, a raw JID/phone, or a masked WhatsApp phone like "+62∙∙∙∙∙∙∙∙09".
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

// UpsertDirectoryChat inserts or updates chat metadata without storing message content.
func (s *Store) UpsertDirectoryChat(ctx context.Context, e DirectoryEntry) error {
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
			jid, name, phone, is_group, participant_count, last_message_at,
			anchor_msg_id, anchor_sender_jid, anchor_ts, anchor_from_me, source, updated_at
		) VALUES (
			?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?,
			NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?
		)
		ON CONFLICT(jid) DO UPDATE SET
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
	`, jid, cleanName, cleanPhone, isGroup, e.ParticipantCount, e.LastMessageAt,
		e.AnchorMsgID, e.AnchorSenderJID, e.AnchorTS, anchorFromMe, e.Source, e.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert directory chat %q: %w", jid, err)
	}
	return nil
}

// BackfillSenderNames cleans placeholder directory names and updates stored messages/chats
// whose sender_name or chat name is empty or a placeholder using the resolved nameByJID map.
func (s *Store) BackfillSenderNames(ctx context.Context, nameByJID map[string]string) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin backfill tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE chat_directory
		SET name = NULL
		WHERE name = jid OR name = phone OR name LIKE '%∙%'
	`); err != nil {
		return 0, fmt.Errorf("clean placeholder directory names: %w", err)
	}

	var totalUpdated int64
	if len(nameByJID) > 0 {
		msgStmt, err := tx.PrepareContext(ctx, `
			UPDATE messages
			SET sender_name = ?
			WHERE sender_jid = ?
			  AND (sender_name IS NULL OR sender_name = '' OR sender_name = sender_jid OR sender_name LIKE '%∙%')
		`)
		if err != nil {
			return 0, fmt.Errorf("prepare backfill messages: %w", err)
		}
		defer msgStmt.Close()

		chatStmt, err := tx.PrepareContext(ctx, `
			UPDATE chats
			SET name = ?
			WHERE jid = ?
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
			res, err := msgStmt.ExecContext(ctx, name, jid)
			if err != nil {
				return 0, fmt.Errorf("backfill message sender %q: %w", jid, err)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				totalUpdated += n
			}
			_, _ = chatStmt.ExecContext(ctx, name, jid)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit backfill tx: %w", err)
	}
	return totalUpdated, nil
}

// UpdateDirectoryContactName enriches an existing chat_directory row with a real contact/push name
// without inserting unchatted phonebook contacts into chat_directory.
func (s *Store) UpdateDirectoryContactName(ctx context.Context, jid, name, phone, source string) error {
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
		WHERE jid = ?
	`, cleanName, source, cleanName, cleanPhone, source, source, now, jid)
	if err != nil {
		return fmt.Errorf("update directory contact name %q: %w", jid, err)
	}
	return nil
}

// PruneUnchattedContacts deletes phonebook-only directory rows that have no chat history and are not whitelisted.
func (s *Store) PruneUnchattedContacts(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		DELETE FROM chat_directory
		WHERE is_group = 0
		  AND COALESCE(last_message_at, 0) = 0
		  AND source IN ('contacts', 'pushname')
		  AND jid NOT IN (SELECT jid FROM allowed_chats)
		  AND jid NOT IN (SELECT chat_jid FROM messages)
	`)
	if err != nil {
		return 0, fmt.Errorf("prune unchatted contacts: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// ReplaceGroupMembers replaces the stored member JIDs for a WhatsApp group.
func (s *Store) ReplaceGroupMembers(ctx context.Context, groupJID string, memberJIDs []string) error {
	groupJID = strings.TrimSpace(groupJID)
	if groupJID == "" {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin replace group members tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM group_members WHERE group_jid = ?`, groupJID); err != nil {
		return fmt.Errorf("clear group members: %w", err)
	}
	if len(memberJIDs) > 0 {
		stmt, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO group_members (group_jid, member_jid) VALUES (?, ?)`)
		if err != nil {
			return fmt.Errorf("prepare insert group member: %w", err)
		}
		defer stmt.Close()
		for _, m := range memberJIDs {
			m = strings.TrimSpace(m)
			if m == "" {
				continue
			}
			if _, err := stmt.ExecContext(ctx, groupJID, m); err != nil {
				return fmt.Errorf("insert group member %q: %w", m, err)
			}
		}
	}
	return tx.Commit()
}

// GetGroupMembers returns the stored member JIDs for a WhatsApp group.
func (s *Store) GetGroupMembers(ctx context.Context, groupJID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT member_jid FROM group_members WHERE group_jid = ? ORDER BY member_jid ASC
	`, strings.TrimSpace(groupJID))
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

// ListDirectory returns discovered and whitelisted chats with optional filters.
// chatType: "", "all", "group", "dm". whitelistedFilter: "", "all", "true", "false".
func (s *Store) ListDirectory(ctx context.Context, query, chatType, whitelistedFilter string) ([]DirectoryEntry, error) {
	where := []string{
		`(COALESCE(d.is_group, c.is_group, CASE WHEN all_jids.jid LIKE '%@g.us' THEN 1 ELSE 0 END) = 1 OR a.jid IS NOT NULL OR MAX(COALESCE(d.last_message_at, 0), COALESCE(c.last_message_at, 0), COALESCE(ms.max_ts, 0)) > 0 OR COALESCE(ms.cnt, 0) > 0 OR COALESCE(d.source, '') IN ('history_sync', 'message', 'config', 'import', 'group_member'))`,
	}
	var args []any

	if q := strings.TrimSpace(query); q != "" {
		where = append(where, `(LOWER(COALESCE(d.name, '')) LIKE '%' || LOWER(?) || '%' OR LOWER(COALESCE(a.label, '')) LIKE '%' || LOWER(?) || '%' OR LOWER(all_jids.jid) LIKE '%' || LOWER(?) || '%' OR LOWER(COALESCE(d.phone, '')) LIKE '%' || LOWER(?) || '%')`)
		args = append(args, q, q, q, q)
	}

	switch strings.ToLower(strings.TrimSpace(chatType)) {
	case "group":
		where = append(where, `(COALESCE(d.is_group, c.is_group, CASE WHEN all_jids.jid LIKE '%@g.us' THEN 1 ELSE 0 END) = 1)`)
	case "dm":
		where = append(where, `(COALESCE(d.is_group, c.is_group, CASE WHEN all_jids.jid LIKE '%@g.us' THEN 1 ELSE 0 END) = 0)`)
	}

	switch strings.ToLower(strings.TrimSpace(whitelistedFilter)) {
	case "true", "1", "whitelisted":
		where = append(where, `a.jid IS NOT NULL`)
	case "false", "0", "unlisted":
		where = append(where, `a.jid IS NULL`)
	}

	sqlStr := `
		WITH all_jids AS (
			SELECT jid FROM chat_directory
			UNION
			SELECT jid FROM allowed_chats
			UNION
			SELECT jid FROM chats
		),
		msg_stats AS (
			SELECT chat_jid, COUNT(*) AS cnt, MIN(ts) AS min_ts, MAX(ts) AS max_ts
			FROM messages
			GROUP BY chat_jid
		)
		SELECT
			all_jids.jid,
			COALESCE(NULLIF(d.name, ''), NULLIF(c.name, ''), NULLIF(a.label, ''), CASE WHEN NULLIF(d.phone, '') IS NOT NULL THEN '+' || d.phone ELSE all_jids.jid END) AS display_name,
			COALESCE(d.phone, ''),
			COALESCE(d.is_group, c.is_group, CASE WHEN all_jids.jid LIKE '%@g.us' THEN 1 ELSE 0 END) AS is_group,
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
			COALESCE(ms.cnt, 0),
			COALESCE(ms.min_ts, 0),
			COALESCE(ms.max_ts, 0),
			COALESCE(d.gap_cursor_msg_id, ''),
			COALESCE(d.gap_cursor_sender_jid, ''),
			COALESCE(d.gap_cursor_ts, 0),
			COALESCE(d.gap_cursor_from_me, 0),
			COALESCE(d.gap_target_ts, 0),
			COALESCE(d.gap_synced_anchor_id, '')
		FROM all_jids
		LEFT JOIN chat_directory d ON d.jid = all_jids.jid
		LEFT JOIN allowed_chats a ON a.jid = all_jids.jid
		LEFT JOIN chats c ON c.jid = all_jids.jid
		LEFT JOIN msg_stats ms ON ms.chat_jid = all_jids.jid
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY whitelisted DESC, last_msg_at DESC, LOWER(display_name) ASC`

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("list directory: %w", err)
	}
	defer rows.Close()

	var out []DirectoryEntry
	for rows.Next() {
		var e DirectoryEntry
		var isGroup, anchorFromMe, whitelisted, dlMedia, autoMembers, gapFromMe int
		if err := rows.Scan(
			&e.JID, &e.Name, &e.Phone, &isGroup, &e.ParticipantCount, &e.LastMessageAt,
			&e.AnchorMsgID, &e.AnchorSenderJID, &e.AnchorTS, &anchorFromMe, &e.Source, &e.UpdatedAt,
			&whitelisted, &e.Label, &e.MaxAgeDays, &dlMedia, &autoMembers, &e.AddedAt,
			&e.MessageCount, &e.OldestMessageAt, &e.NewestMessageAt,
			&e.GapCursorMsgID, &e.GapCursorSenderJID, &e.GapCursorTS, &gapFromMe,
			&e.GapTargetTS, &e.GapSyncedAnchorID,
		); err != nil {
			return nil, fmt.Errorf("scan directory entry: %w", err)
		}
		e.IsGroup = isGroup != 0
		e.AnchorFromMe = anchorFromMe != 0
		e.Whitelisted = whitelisted != 0
		e.DownloadMedia = dlMedia != 0
		e.AutoWhitelistMembers = autoMembers != 0
		e.GapCursorFromMe = gapFromMe != 0
		e.HasRecentGap = ComputeHasRecentGap(e)
		out = append(out, e)
	}
	return out, rows.Err()
}

// ComputeHasRecentGap reports whether chat_directory indicates newer messages exist
// beyond newest_message_at (either mid-gap cursor or unsynced anchor ahead of newest_message_at).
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

// SaveGapCursor persists the intermediate backfill cursor while filling a recent-message gap.
func (s *Store) SaveGapCursor(ctx context.Context, chatJID, msgID, senderJID string, ts int64, fromMe bool, targetTS int64) error {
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
		WHERE jid = ?
	`, strings.TrimSpace(msgID), strings.TrimSpace(senderJID), ts, fromMeInt, targetTS, strings.TrimSpace(chatJID))
	if err != nil {
		return fmt.Errorf("save gap cursor %q: %w", chatJID, err)
	}
	return nil
}

// CompleteGapSync clears the active gap cursor and records syncedAnchorID so the same anchor
// does not re-trigger gap mode when the chat is quiet around the newest stored timestamp.
func (s *Store) CompleteGapSync(ctx context.Context, chatJID, syncedAnchorID string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE chat_directory
		SET gap_cursor_msg_id = NULL,
		    gap_cursor_sender_jid = NULL,
		    gap_cursor_ts = 0,
		    gap_cursor_from_me = 0,
		    gap_target_ts = 0,
		    gap_synced_anchor_id = COALESCE(NULLIF(?, ''), gap_synced_anchor_id)
		WHERE jid = ?
	`, strings.TrimSpace(syncedAnchorID), strings.TrimSpace(chatJID))
	if err != nil {
		return fmt.Errorf("complete gap sync %q: %w", chatJID, err)
	}
	return nil
}

// ClearGapState resets all gap-fill cursor and synced-anchor tracking for chatJID.
func (s *Store) ClearGapState(ctx context.Context, chatJID string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE chat_directory
		SET gap_cursor_msg_id = NULL,
		    gap_cursor_sender_jid = NULL,
		    gap_cursor_ts = 0,
		    gap_cursor_from_me = 0,
		    gap_target_ts = 0,
		    gap_synced_anchor_id = NULL
		WHERE jid = ?
	`, strings.TrimSpace(chatJID))
	if err != nil {
		return fmt.Errorf("clear gap state %q: %w", chatJID, err)
	}
	return nil
}

// GetDirectoryEntry returns a single directory entry by JID.
func (s *Store) GetDirectoryEntry(ctx context.Context, jid string) (DirectoryEntry, bool, error) {
	entries, err := s.ListDirectory(ctx, "", "", "")
	if err != nil {
		return DirectoryEntry{}, false, err
	}
	for _, e := range entries {
		if e.JID == jid {
			return e, true, nil
		}
	}
	return DirectoryEntry{}, false, nil
}

// GetAllowedChats returns all whitelisted chats from allowed_chats.
func (s *Store) GetAllowedChats(ctx context.Context) ([]AllowedChatEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT jid, label, COALESCE(max_age_days, 0), COALESCE(download_media, 0), COALESCE(auto_whitelist_members, 0), COALESCE(added_at, 0)
		FROM allowed_chats
		ORDER BY LOWER(label) ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("get allowed chats: %w", err)
	}
	defer rows.Close()

	var out []AllowedChatEntry
	for rows.Next() {
		var e AllowedChatEntry
		var dl, autoMembers int
		if err := rows.Scan(&e.JID, &e.Label, &e.MaxAgeDays, &dl, &autoMembers, &e.AddedAt); err != nil {
			return nil, fmt.Errorf("scan allowed chat: %w", err)
		}
		e.DownloadMedia = dl != 0
		e.AutoWhitelistMembers = autoMembers != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

// UpsertAllowedChat adds or updates a whitelisted chat, guaranteeing a unique label.
func (s *Store) UpsertAllowedChat(ctx context.Context, e AllowedChatEntry) error {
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

	// Ensure label uniqueness if another JID already uses the same label.
	finalLabel, err := s.uniqueLabel(ctx, jid, label)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO allowed_chats (jid, label, max_age_days, download_media, auto_whitelist_members, added_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(jid) DO UPDATE SET
			label = excluded.label,
			max_age_days = excluded.max_age_days,
			download_media = excluded.download_media,
			auto_whitelist_members = excluded.auto_whitelist_members
	`, jid, finalLabel, e.MaxAgeDays, dl, autoMembers, e.AddedAt)
	if err != nil {
		return fmt.Errorf("upsert allowed chat: %w", err)
	}
	return nil
}

func (s *Store) uniqueLabel(ctx context.Context, jid, base string) (string, error) {
	candidate := base
	for i := 0; i < 20; i++ {
		var existingJID string
		err := s.db.QueryRowContext(ctx,
			`SELECT jid FROM allowed_chats WHERE LOWER(label) = LOWER(?) LIMIT 1`,
			candidate,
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

// DeleteAllowedChat removes a chat from allowed_chats (without purging existing messages).
func (s *Store) DeleteAllowedChat(ctx context.Context, jid string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM allowed_chats WHERE jid = ?`, strings.TrimSpace(jid))
	if err != nil {
		return fmt.Errorf("delete allowed chat: %w", err)
	}
	return nil
}

// BatchUpdateWhitelist applies a list of whitelist changes in a transaction.
func (s *Store) BatchUpdateWhitelist(ctx context.Context, updates []WhitelistUpdate) error {
	now := time.Now().Unix()
	for _, u := range updates {
		jid := strings.TrimSpace(u.JID)
		if jid == "" {
			continue
		}
		if !u.Whitelisted {
			if err := s.DeleteAllowedChat(ctx, jid); err != nil {
				return err
			}
			continue
		}
		label := strings.TrimSpace(u.Label)
		if label == "" {
			// Fall back to directory name or JID
			var dirName sql.NullString
			_ = s.db.QueryRowContext(ctx, `SELECT name FROM chat_directory WHERE jid = ?`, jid).Scan(&dirName)
			if strings.TrimSpace(dirName.String) != "" {
				label = dirName.String
			} else {
				label = jid
			}
		}
		if err := s.UpsertAllowedChat(ctx, AllowedChatEntry{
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

// IsChatWhitelisted checks whether chatJID is currently in allowed_chats.
func (s *Store) IsChatWhitelisted(ctx context.Context, chatJID string) (string, bool, error) {
	var label string
	err := s.db.QueryRowContext(ctx, `SELECT label FROM allowed_chats WHERE jid = ?`, chatJID).Scan(&label)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return label, true, nil
}

// ShouldDownloadMedia reports whether media attachments for chatJID should be saved locally.
func (s *Store) ShouldDownloadMedia(ctx context.Context, chatJID string) bool {
	var perChat int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(download_media, 0) FROM allowed_chats WHERE jid = ?`, chatJID).Scan(&perChat); err == nil && perChat != 0 {
		return true
	}
	var globalVal string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'download_media_global'`).Scan(&globalVal); err == nil && globalVal == "true" {
		return true
	}
	return false
}

// ReplaceMentionsInText replaces numeric WhatsApp @mentions (@LID or @phone) with resolved contact names.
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
	id      string
	chatJID string
	newText string
}

// BackfillMentions rewrites numeric @mentions inside stored messages using resolved userID -> name mappings.
// Updating messages triggers messages_au so FTS5 search indexes immediately reflect the resolved contact names.
func (s *Store) BackfillMentions(ctx context.Context, nameByUserID map[string]string) (int64, error) {
	if len(nameByUserID) == 0 {
		return 0, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, chat_jid, text FROM messages WHERE text LIKE '%@%'`)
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
			updates = append(updates, mentionUpdate{id: id, chatJID: chatJID, newText: nextText})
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

	stmt, err := tx.PrepareContext(ctx, `UPDATE messages SET text = ? WHERE id = ? AND chat_jid = ?`)
	if err != nil {
		return 0, fmt.Errorf("prepare mention update: %w", err)
	}
	defer stmt.Close()

	var totalUpdated int64
	for _, u := range updates {
		res, execErr := stmt.ExecContext(ctx, u.newText, u.id, u.chatJID)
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

// LookupNameByUserID resolves a WhatsApp user ID (phone or LID digits) from directory, whitelist, or stored senders.
func (s *Store) LookupNameByUserID(ctx context.Context, userID string) string {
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
		WHERE phone = ? OR jid = ? OR jid = ?
		LIMIT 1
	`, userID, pnJID, lidJID).Scan(&candidate); err == nil {
		candidate = strings.TrimSpace(candidate)
		if !IsPlaceholderName(candidate, "", userID) {
			return candidate
		}
	}

	candidate = ""
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(label, '')
		FROM allowed_chats
		WHERE jid = ? OR jid = ?
		LIMIT 1
	`, pnJID, lidJID).Scan(&candidate); err == nil {
		candidate = strings.TrimSpace(candidate)
		if !IsPlaceholderName(candidate, "", userID) {
			return candidate
		}
	}

	candidate = ""
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(sender_name, '')
		FROM messages
		WHERE (sender_jid = ? OR sender_jid = ?) AND sender_name IS NOT NULL AND sender_name != ''
		LIMIT 1
	`, pnJID, lidJID).Scan(&candidate); err == nil {
		candidate = strings.TrimSpace(candidate)
		if !IsPlaceholderName(candidate, "", userID) {
			return candidate
		}
	}
	return ""
}
