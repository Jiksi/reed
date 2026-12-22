package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound = errors.New("not found")
)

type Scope struct {
	AllowedChats  []string
	AllowedGroups []string
	MaxAgeDays    int
	EnforceScope  bool
}

type ChatSummary struct {
	Label         string   `json:"label"`
	JID           string   `json:"jid,omitempty"`
	IsGroup       bool     `json:"is_group"`
	Groups        []string `json:"groups,omitempty"`
	LastMessageAt int64    `json:"last_message_at,omitempty"`
	MessageCount  int64    `json:"message_count,omitempty"`
}

type ListChatsOptions struct {
	Query string
	Group string
	Limit int
	Scope Scope
}

type MessageView struct {
	ID              string            `json:"id"`
	Chat            string            `json:"chat"`
	ChatJID         string            `json:"chat_jid,omitempty"`
	Groups          []string          `json:"groups,omitempty"`
	Sender          string            `json:"sender"`
	FromMe          bool              `json:"from_me"`
	Timestamp       int64             `json:"timestamp"`
	Type            string            `json:"type"`
	Text            string            `json:"text"`
	ReplyToID       string            `json:"reply_to_id,omitempty"`
	MediaFilename   string            `json:"media_filename,omitempty"`
	MediaMimetype   string            `json:"media_mimetype,omitempty"`
	MediaSize       int64             `json:"media_size,omitempty"`
	MediaLocalPath  string            `json:"media_local_path,omitempty"`
	URLs            []string          `json:"urls,omitempty"`
	EditedAt        int64             `json:"edited_at,omitempty"`
	IsEdited        bool              `json:"edited,omitempty"`
	IsPinned        bool              `json:"pinned,omitempty"`
	Reactions       []MessageReaction `json:"reactions,omitempty"`
	IsForwarded     bool              `json:"forwarded,omitempty"`
	ForwardingScore int               `json:"forwarding_score,omitempty"`
}

type SearchResult struct {
	MessageView
	Snippet string `json:"snippet"`
}

type GetMessagesOptions struct {
	Chat    string
	MsgType string
	Limit   int
	Before  *int64
	After   *int64
	Scope   Scope
}

type SearchOptions struct {
	Query   string
	Chat    string
	Group   string
	From    string
	MsgType string
	Since   *int64
	Until   *int64
	Limit   int
	Scope   Scope
}

type GetContextOptions struct {
	Chat      string
	MessageID string
	Before    int
	After     int
	Scope     Scope
}

type ListLinksOptions struct {
	Chat  string
	Group string
	Query string
	Since *int64
	Until *int64
	Limit int
	Scope Scope
}

type SharedLink struct {
	MessageID string   `json:"message_id"`
	Chat      string   `json:"chat"`
	Groups    []string `json:"groups,omitempty"`
	Sender    string   `json:"sender"`
	Timestamp int64    `json:"timestamp"`
	URL       string   `json:"url"`
	Context   string   `json:"context"`
}

type ChatStats struct {
	Chat          string           `json:"chat"`
	Groups        []string         `json:"groups,omitempty"`
	TotalMessages int64            `json:"total_messages"`
	OldestTS      int64            `json:"oldest_ts,omitempty"`
	NewestTS      int64            `json:"newest_ts,omitempty"`
	ByType        map[string]int64 `json:"by_type"`
	TopSenders    []SenderStat     `json:"top_senders"`
	DailyCounts   []DailyStat      `json:"daily_counts"`
}

type SenderStat struct {
	Sender string `json:"sender"`
	Count  int64  `json:"count"`
}

type DailyStat struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

func clampLimit(limit, def, max int) int {
	if limit <= 0 {
		return def
	}
	if limit > max {
		return max
	}
	return limit
}

func (s Scope) isUnrestricted() bool {
	for _, c := range s.AllowedChats {
		if strings.TrimSpace(c) == "*" {
			return true
		}
	}
	if !s.EnforceScope && len(s.AllowedChats) == 0 && len(s.AllowedGroups) == 0 {
		return true
	}
	return false
}

func (s Scope) isEmpty() bool {
	return s.EnforceScope && !s.isUnrestricted() && len(s.AllowedChats) == 0 && len(s.AllowedGroups) == 0
}

func appendScopeFilter(where []string, args []any, scope Scope) ([]string, []any, bool) {
	if scope.isUnrestricted() {
		return where, args, true
	}
	if scope.isEmpty() {
		return where, args, false
	}

	var clauses []string
	for _, c := range scope.AllowedChats {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		clauses = append(clauses, `(LOWER(a.label) = LOWER(?) OR a.jid = ?)`)
		args = append(args, c, c)
	}
	if len(scope.AllowedGroups) > 0 {
		var grpClauses []string
		for _, g := range scope.AllowedGroups {
			g = strings.TrimSpace(g)
			if g == "" {
				continue
			}
			grpClauses = append(grpClauses, `(cg.id = ? OR LOWER(cg.name) = LOWER(?))`)
			args = append(args, g, g)
		}
		if len(grpClauses) > 0 {
			clauses = append(clauses, `EXISTS (
				SELECT 1 FROM chat_group_members cgm
				JOIN chat_groups cg ON cg.id = cgm.group_id
				WHERE cgm.chat_jid = a.jid AND (`+strings.Join(grpClauses, " OR ")+`)
			)`)
		}
	}
	if len(clauses) == 0 {
		return where, args, false
	}
	where = append(where, "("+strings.Join(clauses, " OR ")+")")
	return where, args, true
}

func (s Scope) minTimestamp(now time.Time) *int64 {
	if s.MaxAgeDays <= 0 {
		return nil
	}
	ts := now.Add(-time.Duration(s.MaxAgeDays) * 24 * time.Hour).Unix()
	return &ts
}

func parseURLsJSON(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

func parseReactionsJSON(raw string) []MessageReaction {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var out []MessageReaction
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func appendMsgTypeFilter(where []string, args []any, msgType string) ([]string, []any) {
	mt := strings.ToLower(strings.TrimSpace(msgType))
	if mt == "" || mt == "all" {
		return where, args
	}
	if mt == "link" {
		where = append(where, `COALESCE(r.urls, '') != ''`)
		return where, args
	}
	where = append(where, `r.msg_type = ?`)
	args = append(args, mt)
	return where, args
}

func (s *Store) ResolveChat(ctx context.Context, chatRef string, scope Scope) (jid string, label string, err error) {
	ref := strings.TrimSpace(chatRef)
	if ref == "" {
		return "", "", ErrNotFound
	}
	where := []string{`(a.jid = ? OR LOWER(a.label) = LOWER(?))`}
	args := []any{ref, ref}
	where, args, ok := appendScopeFilter(where, args, scope)
	if !ok {
		return "", "", ErrNotFound
	}
	err = s.db.QueryRowContext(ctx,
		`SELECT a.jid, a.label FROM allowed_chats a WHERE `+strings.Join(where, " AND ")+` LIMIT 1`,
		args...,
	).Scan(&jid, &label)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", fmt.Errorf("resolve chat: %w", err)
	}
	return jid, label, nil
}

func (s *Store) ListChats(ctx context.Context, query string, limit int, scope Scope) ([]ChatSummary, error) {
	return s.ListChatsFiltered(ctx, ListChatsOptions{
		Query: query,
		Limit: limit,
		Scope: scope,
	})
}

func (s *Store) ListChatsFiltered(ctx context.Context, opts ListChatsOptions) ([]ChatSummary, error) {
	limit := clampLimit(opts.Limit, 20, 100)

	var args []any
	var where []string

	if q := strings.TrimSpace(opts.Query); q != "" {
		where = append(where, `LOWER(a.label) LIKE '%' || LOWER(?) || '%'`)
		args = append(args, q)
	}

	var ok bool
	where, args, ok = appendScopeFilter(where, args, opts.Scope)
	if !ok {
		return nil, nil
	}

	if grp := strings.TrimSpace(opts.Group); grp != "" {
		groupID, allowed, err := s.resolveAuthorizedGroupID(ctx, grp, opts.Scope)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, nil
		}
		where = append(where, `EXISTS (SELECT 1 FROM chat_group_members cgm WHERE cgm.chat_jid = a.jid AND cgm.group_id = ?)`)
		args = append(args, groupID)
	}

	sqlStr := `
		SELECT a.label, a.jid, COALESCE(c.is_group, CASE WHEN a.jid LIKE '%@g.us' THEN 1 ELSE 0 END),
		       COALESCE(c.last_message_at, 0),
		       (SELECT COUNT(*) FROM readable_messages r WHERE r.chat_jid = a.jid)
		FROM allowed_chats a
		LEFT JOIN chats c ON c.jid = a.jid`
	if len(where) > 0 {
		sqlStr += " WHERE " + strings.Join(where, " AND ")
	}
	sqlStr += " ORDER BY COALESCE(c.last_message_at, 0) DESC, a.label ASC LIMIT ?"
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("list chats: %w", err)
	}
	defer rows.Close()

	var out []ChatSummary
	var jids []string
	for rows.Next() {
		var item ChatSummary
		var isGroup int
		if err := rows.Scan(&item.Label, &item.JID, &isGroup, &item.LastMessageAt, &item.MessageCount); err != nil {
			return nil, fmt.Errorf("scan chat: %w", err)
		}
		item.IsGroup = isGroup != 0
		out = append(out, item)
		jids = append(jids, item.JID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		if grpMap, err := s.authorizedGroupNamesByChat(ctx, jids, opts.Scope); err == nil && len(grpMap) > 0 {
			for i := range out {
				if names := grpMap[out[i].JID]; len(names) > 0 {
					out[i].Groups = names
				}
			}
		}
	}
	return out, nil
}

func (s *Store) resolveChatWithRetention(ctx context.Context, chatRef string, scope Scope) (jid string, label string, minTS *int64, err error) {
	ref := strings.TrimSpace(chatRef)
	if ref == "" {
		return "", "", nil, ErrNotFound
	}
	where := []string{`(a.jid = ? OR LOWER(a.label) = LOWER(?))`}
	args := []any{ref, ref}
	where, args, ok := appendScopeFilter(where, args, scope)
	if !ok {
		return "", "", nil, ErrNotFound
	}
	var chatMaxAge int
	err = s.db.QueryRowContext(ctx,
		`SELECT a.jid, a.label, COALESCE(a.max_age_days, 0) FROM allowed_chats a WHERE `+strings.Join(where, " AND ")+` LIMIT 1`,
		args...,
	).Scan(&jid, &label, &chatMaxAge)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil, ErrNotFound
	}
	if err != nil {
		return "", "", nil, fmt.Errorf("resolve chat: %w", err)
	}

	now := time.Now()
	var effectiveMin *int64
	if chatMaxAge > 0 {
		cutoff := now.Unix() - int64(chatMaxAge)*86400
		effectiveMin = &cutoff
	} else if chatMaxAge == 0 {
		globalMaxAge := 90
		var rawGlobal int
		if qErr := s.db.QueryRowContext(ctx, `SELECT CAST(value AS INTEGER) FROM settings WHERE key = 'max_age_days'`).Scan(&rawGlobal); qErr == nil {
			globalMaxAge = rawGlobal
		}
		if globalMaxAge > 0 {
			cutoff := now.Unix() - int64(globalMaxAge)*86400
			effectiveMin = &cutoff
		}
	}

	if scopeMin := scope.minTimestamp(now); scopeMin != nil {
		if effectiveMin == nil || *scopeMin > *effectiveMin {
			effectiveMin = scopeMin
		}
	}
	return jid, label, effectiveMin, nil
}

func (s *Store) GetMessages(ctx context.Context, opts GetMessagesOptions) ([]MessageView, error) {
	chatJID, chatLabel, minTS, err := s.resolveChatWithRetention(ctx, opts.Chat, opts.Scope)
	if err != nil {
		return nil, err
	}
	limit := clampLimit(opts.Limit, 20, 100)

	where := []string{`r.chat_jid = ?`}
	args := []any{chatJID}

	where, args = appendMsgTypeFilter(where, args, opts.MsgType)

	if minTS != nil {
		where = append(where, `r.ts >= ?`)
		args = append(args, *minTS)
	}
	if opts.Before != nil {
		where = append(where, `r.ts < ?`)
		args = append(args, *opts.Before)
	}
	if opts.After != nil {
		where = append(where, `r.ts > ?`)
		args = append(args, *opts.After)
	}

	sqlStr := `
		SELECT r.id, COALESCE(NULLIF(r.sender_name, ''), ?), r.is_from_me, r.ts, r.msg_type,
		       COALESCE(r.text, ''), COALESCE(r.reply_to_id, ''),
		       COALESCE(r.media_filename, ''), COALESCE(r.media_mimetype, ''), COALESCE(r.media_size, 0),
		       COALESCE(r.media_local_path, ''), COALESCE(r.urls, ''),
		       COALESCE(r.edited_at, 0), COALESCE(r.is_pinned, 0), COALESCE(r.reactions, ''),
		       COALESCE(r.is_forwarded, 0), COALESCE(r.forwarding_score, 0)
		FROM messages r
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY r.ts DESC
		LIMIT ?`
	args = append([]any{chatLabel}, args...)
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}
	defer rows.Close()

	var out []MessageView
	for rows.Next() {
		var m MessageView
		var fromMe, isPinned, isForwarded int
		var urlsJSON, reactionsJSON string
		if err := rows.Scan(
			&m.ID, &m.Sender, &fromMe, &m.Timestamp, &m.Type, &m.Text, &m.ReplyToID,
			&m.MediaFilename, &m.MediaMimetype, &m.MediaSize, &m.MediaLocalPath, &urlsJSON,
			&m.EditedAt, &isPinned, &reactionsJSON,
			&isForwarded, &m.ForwardingScore,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		m.Chat = chatLabel
		m.ChatJID = chatJID
		m.FromMe = fromMe != 0
		m.URLs = parseURLsJSON(urlsJSON)
		m.IsEdited = m.EditedAt > 0
		m.IsPinned = isPinned != 0
		m.Reactions = parseReactionsJSON(reactionsJSON)
		m.IsForwarded = isForwarded != 0 || m.ForwardingScore > 0
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		if grpMap, err := s.authorizedGroupNamesByChat(ctx, []string{chatJID}, opts.Scope); err == nil {
			if names := grpMap[chatJID]; len(names) > 0 {
				for i := range out {
					out[i].Groups = names
				}
			}
		}
	}
	return out, nil
}

func (s *Store) Search(ctx context.Context, opts SearchOptions) ([]SearchResult, error) {
	ftsQuery := SanitizeFTSQuery(opts.Query)
	if ftsQuery == "" {
		return nil, nil
	}
	limit := clampLimit(opts.Limit, 20, 100)

	where := []string{`messages_fts MATCH ?`}
	args := []any{ftsQuery}

	if strings.TrimSpace(opts.Chat) != "" {
		chatJID, _, err := s.ResolveChat(ctx, opts.Chat, opts.Scope)
		if err != nil {
			return nil, err
		}
		where = append(where, `r.chat_jid = ?`)
		args = append(args, chatJID)
	} else {
		var ok bool
		where, args, ok = appendScopeFilter(where, args, opts.Scope)
		if !ok {
			return nil, nil
		}
	}

	if grp := strings.TrimSpace(opts.Group); grp != "" {
		groupID, allowed, err := s.resolveAuthorizedGroupID(ctx, grp, opts.Scope)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, nil
		}
		where = append(where, `EXISTS (SELECT 1 FROM chat_group_members cgm WHERE cgm.chat_jid = a.jid AND cgm.group_id = ?)`)
		args = append(args, groupID)
	}

	if from := strings.TrimSpace(opts.From); from != "" {
		where = append(where, `LOWER(COALESCE(r.sender_name, '')) LIKE '%' || LOWER(?) || '%'`)
		args = append(args, from)
	}
	where, args = appendMsgTypeFilter(where, args, opts.MsgType)
	if opts.Since != nil {
		where = append(where, `r.ts >= ?`)
		args = append(args, *opts.Since)
	}
	if minTS := opts.Scope.minTimestamp(time.Now()); minTS != nil {
		where = append(where, `r.ts >= ?`)
		args = append(args, *minTS)
	}
	if opts.Until != nil {
		where = append(where, `r.ts <= ?`)
		args = append(args, *opts.Until)
	}

	sqlStr := `
		SELECT r.id, a.label, r.chat_jid, COALESCE(NULLIF(r.sender_name, ''), a.label), r.is_from_me,
		       r.ts, r.msg_type, COALESCE(r.text, ''), COALESCE(r.reply_to_id, ''),
		       COALESCE(r.media_filename, ''), COALESCE(r.media_mimetype, ''), COALESCE(r.media_size, 0),
		       COALESCE(r.media_local_path, ''), COALESCE(r.urls, ''),
		       COALESCE(r.edited_at, 0), COALESCE(r.is_pinned, 0), COALESCE(r.reactions, ''),
		       COALESCE(r.is_forwarded, 0), COALESCE(r.forwarding_score, 0),
		       snippet(messages_fts, 0, '[', ']', '…', 12)
		FROM messages_fts
		JOIN readable_messages r ON r.rid = messages_fts.rowid
		JOIN allowed_chats a ON a.jid = r.chat_jid
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY r.ts DESC, r.rid DESC
		LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("search messages: %w", err)
	}
	defer rows.Close()

	var out []SearchResult
	var jids []string
	for rows.Next() {
		var res SearchResult
		var fromMe, isPinned, isForwarded int
		var urlsJSON, reactionsJSON string
		if err := rows.Scan(
			&res.ID, &res.Chat, &res.ChatJID, &res.Sender, &fromMe,
			&res.Timestamp, &res.Type, &res.Text, &res.ReplyToID,
			&res.MediaFilename, &res.MediaMimetype, &res.MediaSize, &res.MediaLocalPath, &urlsJSON,
			&res.EditedAt, &isPinned, &reactionsJSON,
			&isForwarded, &res.ForwardingScore,
			&res.Snippet,
		); err != nil {
			return nil, fmt.Errorf("scan search result: %w", err)
		}
		res.FromMe = fromMe != 0
		res.URLs = parseURLsJSON(urlsJSON)
		res.IsEdited = res.EditedAt > 0
		res.IsPinned = isPinned != 0
		res.Reactions = parseReactionsJSON(reactionsJSON)
		res.IsForwarded = isForwarded != 0 || res.ForwardingScore > 0
		out = append(out, res)
		jids = append(jids, res.ChatJID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		if grpMap, err := s.authorizedGroupNamesByChat(ctx, jids, opts.Scope); err == nil && len(grpMap) > 0 {
			for i := range out {
				if names := grpMap[out[i].ChatJID]; len(names) > 0 {
					out[i].Groups = names
				}
			}
		}
	}
	return out, nil
}

func (s *Store) GetContext(ctx context.Context, opts GetContextOptions) ([]MessageView, error) {
	chatJID, chatLabel, err := s.ResolveChat(ctx, opts.Chat, opts.Scope)
	if err != nil {
		return nil, err
	}
	beforeN := clampLimit(opts.Before, 5, 50)
	afterN := clampLimit(opts.After, 5, 50)
	if opts.Before == 0 {
		beforeN = 0
	}
	if opts.After == 0 {
		afterN = 0
	}

	var targetRID int64
	var target MessageView
	var fromMe, isPinned, isForwarded int
	var urlsJSON, reactionsJSON string
	var minAgeClause string
	targetArgs := []any{opts.MessageID, chatJID}
	if minTS := opts.Scope.minTimestamp(time.Now()); minTS != nil {
		minAgeClause = ` AND r.ts >= ?`
		targetArgs = append(targetArgs, *minTS)
	}

	err = s.db.QueryRowContext(ctx, `
		SELECT r.rid, r.id, COALESCE(NULLIF(r.sender_name, ''), ?), r.is_from_me, r.ts, r.msg_type,
		       COALESCE(r.text, ''), COALESCE(r.reply_to_id, ''),
		       COALESCE(r.media_filename, ''), COALESCE(r.media_mimetype, ''), COALESCE(r.media_size, 0),
		       COALESCE(r.media_local_path, ''), COALESCE(r.urls, ''),
		       COALESCE(r.edited_at, 0), COALESCE(r.is_pinned, 0), COALESCE(r.reactions, ''),
		       COALESCE(r.is_forwarded, 0), COALESCE(r.forwarding_score, 0)
		FROM readable_messages r
		WHERE r.id = ? AND r.chat_jid = ?`+minAgeClause+`
		LIMIT 1`,
		append([]any{chatLabel}, targetArgs...)...,
	).Scan(
		&targetRID, &target.ID, &target.Sender, &fromMe, &target.Timestamp, &target.Type,
		&target.Text, &target.ReplyToID,
		&target.MediaFilename, &target.MediaMimetype, &target.MediaSize, &target.MediaLocalPath, &urlsJSON,
		&target.EditedAt, &isPinned, &reactionsJSON,
		&isForwarded, &target.ForwardingScore,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find target message: %w", err)
	}
	target.Chat = chatLabel
	target.ChatJID = chatJID
	target.FromMe = fromMe != 0
	target.URLs = parseURLsJSON(urlsJSON)
	target.IsEdited = target.EditedAt > 0
	target.IsPinned = isPinned != 0
	target.Reactions = parseReactionsJSON(reactionsJSON)
	target.IsForwarded = isForwarded != 0 || target.ForwardingScore > 0

	beforeMsgs, err := s.fetchAdjacent(ctx, chatJID, chatLabel, target.Timestamp, targetRID, beforeN, true, opts.Scope)
	if err != nil {
		return nil, err
	}
	afterMsgs, err := s.fetchAdjacent(ctx, chatJID, chatLabel, target.Timestamp, targetRID, afterN, false, opts.Scope)
	if err != nil {
		return nil, err
	}

	out := make([]MessageView, 0, len(beforeMsgs)+1+len(afterMsgs))
	out = append(out, beforeMsgs...)
	out = append(out, target)
	out = append(out, afterMsgs...)
	if grpMap, err := s.authorizedGroupNamesByChat(ctx, []string{chatJID}, opts.Scope); err == nil {
		if names := grpMap[chatJID]; len(names) > 0 {
			for i := range out {
				out[i].Groups = names
			}
		}
	}
	return out, nil
}

func (s *Store) fetchAdjacent(ctx context.Context, chatJID, chatLabel string, ts, rid int64, limit int, before bool, scope Scope) ([]MessageView, error) {
	if limit <= 0 {
		return nil, nil
	}
	op := ">"
	order := "ASC"
	if before {
		op = "<"
		order = "DESC"
	}

	args := []any{chatLabel, chatJID, ts, ts, rid}
	var minAgeClause string
	if minTS := scope.minTimestamp(time.Now()); minTS != nil {
		minAgeClause = ` AND r.ts >= ?`
		args = append(args, *minTS)
	}
	args = append(args, limit)

	sqlStr := fmt.Sprintf(`
		SELECT r.id, COALESCE(NULLIF(r.sender_name, ''), ?), r.is_from_me, r.ts, r.msg_type,
		       COALESCE(r.text, ''), COALESCE(r.reply_to_id, ''),
		       COALESCE(r.media_filename, ''), COALESCE(r.media_mimetype, ''), COALESCE(r.media_size, 0),
		       COALESCE(r.media_local_path, ''), COALESCE(r.urls, ''),
		       COALESCE(r.edited_at, 0), COALESCE(r.is_pinned, 0), COALESCE(r.reactions, ''),
		       COALESCE(r.is_forwarded, 0), COALESCE(r.forwarding_score, 0)
		FROM readable_messages r
		WHERE r.chat_jid = ? AND (r.ts %s ? OR (r.ts = ? AND r.rid %s ?))%s
		ORDER BY r.ts %s, r.rid %s
		LIMIT ?`, op, op, minAgeClause, order, order)

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("fetch adjacent messages: %w", err)
	}
	defer rows.Close()

	var msgs []MessageView
	for rows.Next() {
		var m MessageView
		var fromMe, isPinned, isForwarded int
		var urlsJSON, reactionsJSON string
		if err := rows.Scan(
			&m.ID, &m.Sender, &fromMe, &m.Timestamp, &m.Type, &m.Text, &m.ReplyToID,
			&m.MediaFilename, &m.MediaMimetype, &m.MediaSize, &m.MediaLocalPath, &urlsJSON,
			&m.EditedAt, &isPinned, &reactionsJSON,
			&isForwarded, &m.ForwardingScore,
		); err != nil {
			return nil, fmt.Errorf("scan adjacent message: %w", err)
		}
		m.Chat = chatLabel
		m.ChatJID = chatJID
		m.FromMe = fromMe != 0
		m.URLs = parseURLsJSON(urlsJSON)
		m.IsEdited = m.EditedAt > 0
		m.IsPinned = isPinned != 0
		m.Reactions = parseReactionsJSON(reactionsJSON)
		m.IsForwarded = isForwarded != 0 || m.ForwardingScore > 0
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if before {
		for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
			msgs[i], msgs[j] = msgs[j], msgs[i]
		}
	}
	return msgs, nil
}

func (s *Store) GetChatStats(ctx context.Context, chatRef string, scope Scope) (ChatStats, error) {
	chatJID, chatLabel, err := s.ResolveChat(ctx, chatRef, scope)
	if err != nil {
		return ChatStats{}, err
	}

	stats := ChatStats{
		Chat:        chatLabel,
		ByType:      make(map[string]int64),
		TopSenders:  []SenderStat{},
		DailyCounts: []DailyStat{},
	}

	where := `r.chat_jid = ?`
	args := []any{chatJID}
	if minTS := scope.minTimestamp(time.Now()); minTS != nil {
		where += ` AND r.ts >= ?`
		args = append(args, *minTS)
	}

	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(MIN(r.ts), 0), COALESCE(MAX(r.ts), 0)
		FROM readable_messages r
		WHERE `+where, args...,
	).Scan(&stats.TotalMessages, &stats.OldestTS, &stats.NewestTS); err != nil {
		return ChatStats{}, fmt.Errorf("chat stats summary: %w", err)
	}

	typeRows, err := s.db.QueryContext(ctx, `
		SELECT r.msg_type, COUNT(*)
		FROM readable_messages r
		WHERE `+where+`
		GROUP BY r.msg_type
	`, args...)
	if err != nil {
		return ChatStats{}, fmt.Errorf("chat stats by type: %w", err)
	}
	for typeRows.Next() {
		var t string
		var cnt int64
		if err := typeRows.Scan(&t, &cnt); err != nil {
			_ = typeRows.Close()
			return ChatStats{}, err
		}
		stats.ByType[t] = cnt
	}
	_ = typeRows.Close()

	senderRows, err := s.db.QueryContext(ctx, `
		SELECT COALESCE(NULLIF(r.sender_name, ''), CASE WHEN r.is_from_me = 1 THEN 'Me' ELSE ? END) AS sname, COUNT(*) AS cnt
		FROM readable_messages r
		WHERE `+where+`
		GROUP BY sname
		ORDER BY cnt DESC
		LIMIT 10
	`, append([]any{chatLabel}, args...)...)
	if err != nil {
		return ChatStats{}, fmt.Errorf("chat stats senders: %w", err)
	}
	for senderRows.Next() {
		var ss SenderStat
		if err := senderRows.Scan(&ss.Sender, &ss.Count); err != nil {
			_ = senderRows.Close()
			return ChatStats{}, err
		}
		stats.TopSenders = append(stats.TopSenders, ss)
	}
	_ = senderRows.Close()

	thirtyDaysAgo := time.Now().AddDate(0, 0, -30).Unix()
	dailyArgs := append([]any{}, args...)
	dailyWhere := where + ` AND r.ts >= ?`
	dailyArgs = append(dailyArgs, thirtyDaysAgo)

	dailyRows, err := s.db.QueryContext(ctx, `
		SELECT date(r.ts, 'unixepoch', 'localtime') AS d, COUNT(*)
		FROM readable_messages r
		WHERE `+dailyWhere+`
		GROUP BY d
		ORDER BY d ASC
	`, dailyArgs...)
	if err != nil {
		return ChatStats{}, fmt.Errorf("chat stats daily: %w", err)
	}
	for dailyRows.Next() {
		var ds DailyStat
		if err := dailyRows.Scan(&ds.Date, &ds.Count); err != nil {
			_ = dailyRows.Close()
			return ChatStats{}, err
		}
		stats.DailyCounts = append(stats.DailyCounts, ds)
	}
	_ = dailyRows.Close()

	if grpMap, err := s.authorizedGroupNamesByChat(ctx, []string{chatJID}, scope); err == nil {
		if names := grpMap[chatJID]; len(names) > 0 {
			stats.Groups = names
		}
	}

	return stats, nil
}

func (s *Store) ListSharedLinks(ctx context.Context, opts ListLinksOptions) ([]SharedLink, error) {
	limit := clampLimit(opts.Limit, 20, 100)

	where := []string{`COALESCE(r.urls, '') != ''`}
	var args []any

	if strings.TrimSpace(opts.Chat) != "" {
		chatJID, _, err := s.ResolveChat(ctx, opts.Chat, opts.Scope)
		if err != nil {
			return nil, err
		}
		where = append(where, `r.chat_jid = ?`)
		args = append(args, chatJID)
	} else {
		var ok bool
		where, args, ok = appendScopeFilter(where, args, opts.Scope)
		if !ok {
			return nil, nil
		}
	}

	if grp := strings.TrimSpace(opts.Group); grp != "" {
		groupID, allowed, err := s.resolveAuthorizedGroupID(ctx, grp, opts.Scope)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, nil
		}
		where = append(where, `EXISTS (SELECT 1 FROM chat_group_members cgm WHERE cgm.chat_jid = a.jid AND cgm.group_id = ?)`)
		args = append(args, groupID)
	}

	if q := strings.TrimSpace(opts.Query); q != "" {
		where = append(where, `(LOWER(r.urls) LIKE '%' || LOWER(?) || '%' OR LOWER(COALESCE(r.text, '')) LIKE '%' || LOWER(?) || '%')`)
		args = append(args, q, q)
	}
	if opts.Since != nil {
		where = append(where, `r.ts >= ?`)
		args = append(args, *opts.Since)
	}
	if minTS := opts.Scope.minTimestamp(time.Now()); minTS != nil {
		where = append(where, `r.ts >= ?`)
		args = append(args, *minTS)
	}
	if opts.Until != nil {
		where = append(where, `r.ts <= ?`)
		args = append(args, *opts.Until)
	}

	sqlStr := `
		SELECT r.id, a.label, r.chat_jid, COALESCE(NULLIF(r.sender_name, ''), a.label), r.ts, r.urls, COALESCE(r.text, '')
		FROM readable_messages r
		JOIN allowed_chats a ON a.jid = r.chat_jid
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY r.ts DESC, r.rid DESC
		LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("list shared links: %w", err)
	}
	defer rows.Close()

	var out []SharedLink
	var linkJIDs []string
	for rows.Next() {
		var msgID, chatLabel, chatJID, sender, urlsJSON, text string
		var ts int64
		if err := rows.Scan(&msgID, &chatLabel, &chatJID, &sender, &ts, &urlsJSON, &text); err != nil {
			return nil, fmt.Errorf("scan shared link: %w", err)
		}
		for _, u := range parseURLsJSON(urlsJSON) {
			out = append(out, SharedLink{
				MessageID: msgID,
				Chat:      chatLabel,
				Sender:    sender,
				Timestamp: ts,
				URL:       u,
				Context:   text,
			})
			linkJIDs = append(linkJIDs, chatJID)
			if len(out) >= limit {
				break
			}
		}
		if len(out) >= limit {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		if grpMap, err := s.authorizedGroupNamesByChat(ctx, linkJIDs, opts.Scope); err == nil && len(grpMap) > 0 {
			for i := range out {
				if names := grpMap[linkJIDs[i]]; len(names) > 0 {
					out[i].Groups = names
				}
			}
		}
	}
	return out, nil
}

func (s *Store) ExportMessages(ctx context.Context, chatRef string, since, until *int64) ([]MessageView, string, error) {
	where := []string{"1=1"}
	var args []any
	exportLabel := "all-whitelisted-chats"

	ref := strings.TrimSpace(chatRef)
	if ref != "" && ref != "*" {
		chatJID, chatLabel, err := s.ResolveChat(ctx, ref, Scope{})
		if err != nil {
			return nil, "", err
		}
		exportLabel = chatLabel
		where = append(where, `r.chat_jid = ?`)
		args = append(args, chatJID)
	}
	if since != nil {
		where = append(where, `r.ts >= ?`)
		args = append(args, *since)
	}
	if until != nil {
		where = append(where, `r.ts <= ?`)
		args = append(args, *until)
	}

	sqlStr := `
		SELECT r.id, a.label, r.chat_jid, COALESCE(NULLIF(r.sender_name, ''), a.label), r.is_from_me,
		       r.ts, r.msg_type, COALESCE(r.text, ''), COALESCE(r.reply_to_id, ''),
		       COALESCE(r.media_filename, ''), COALESCE(r.media_mimetype, ''), COALESCE(r.media_size, 0),
		       COALESCE(r.media_local_path, ''), COALESCE(r.urls, ''),
		       COALESCE(r.edited_at, 0), COALESCE(r.is_pinned, 0), COALESCE(r.reactions, ''),
		       COALESCE(r.is_forwarded, 0), COALESCE(r.forwarding_score, 0)
		FROM readable_messages r
		JOIN allowed_chats a ON a.jid = r.chat_jid
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY a.label ASC, r.ts ASC, r.rid ASC`

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, "", fmt.Errorf("export messages: %w", err)
	}
	defer rows.Close()

	var out []MessageView
	for rows.Next() {
		var m MessageView
		var fromMe, isPinned, isForwarded int
		var urlsJSON, reactionsJSON string
		if err := rows.Scan(
			&m.ID, &m.Chat, &m.ChatJID, &m.Sender, &fromMe,
			&m.Timestamp, &m.Type, &m.Text, &m.ReplyToID,
			&m.MediaFilename, &m.MediaMimetype, &m.MediaSize, &m.MediaLocalPath, &urlsJSON,
			&m.EditedAt, &isPinned, &reactionsJSON,
			&isForwarded, &m.ForwardingScore,
		); err != nil {
			return nil, "", fmt.Errorf("scan export message: %w", err)
		}
		m.FromMe = fromMe != 0
		m.URLs = parseURLsJSON(urlsJSON)
		m.IsEdited = m.EditedAt > 0
		m.IsPinned = isPinned != 0
		m.Reactions = parseReactionsJSON(reactionsJSON)
		m.IsForwarded = isForwarded != 0 || m.ForwardingScore > 0
		out = append(out, m)
	}
	return out, exportLabel, rows.Err()
}
