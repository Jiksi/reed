package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type AuditEntry struct {
	ID       int64  `json:"id"`
	TS       int64  `json:"ts"`
	Token    string `json:"token"`
	Endpoint string `json:"endpoint"`
	Params   string `json:"params"`
	NResults int    `json:"n_results"`
	Status   int    `json:"status"`
}

type AuditDailyBucket struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type AuditEndpointStat struct {
	Endpoint string `json:"endpoint"`
	Count    int64  `json:"count"`
}

type AuditSummary struct {
	Last24h      int64               `json:"last_24h"`
	Daily        []AuditDailyBucket  `json:"daily"`
	TopEndpoints []AuditEndpointStat `json:"top_endpoints"`
}

func (s *Store) RecordAudit(ctx context.Context, tokenName, endpoint, params string, nResults, status int) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO audit_log (ts, token, endpoint, params, n_results, status)
		VALUES (?, ?, ?, ?, ?, ?)
	`, time.Now().Unix(), tokenName, endpoint, params, nResults, status)
	if err != nil {
		return fmt.Errorf("record audit: %w", err)
	}
	return nil
}

func (s *Store) ListAuditLogs(ctx context.Context, tokenFilter, endpointFilter string, limit, offset int) ([]AuditEntry, int64, error) {
	limit = clampLimit(limit, 50, 200)
	if offset < 0 {
		offset = 0
	}

	where := []string{"1=1"}
	var args []any
	if t := strings.TrimSpace(tokenFilter); t != "" {
		where = append(where, `LOWER(token) = LOWER(?)`)
		args = append(args, t)
	}
	if ep := strings.TrimSpace(endpointFilter); ep != "" {
		where = append(where, `LOWER(endpoint) LIKE '%' || LOWER(?) || '%'`)
		args = append(args, ep)
	}

	var total int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log WHERE `+strings.Join(where, " AND "), args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count audit logs: %w", err)
	}

	queryArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ts, token, endpoint, COALESCE(params, ''), COALESCE(n_results, 0), COALESCE(status, 0)
		FROM audit_log
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY id DESC
		LIMIT ? OFFSET ?
	`, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()

	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.TS, &e.Token, &e.Endpoint, &e.Params, &e.NResults, &e.Status); err != nil {
			return nil, 0, fmt.Errorf("scan audit log: %w", err)
		}
		out = append(out, e)
	}
	return out, total, rows.Err()
}

func (s *Store) GetAuditSummary(ctx context.Context, days int) (AuditSummary, error) {
	if days <= 0 {
		days = 14
	}
	sum := AuditSummary{
		Daily:        []AuditDailyBucket{},
		TopEndpoints: []AuditEndpointStat{},
	}

	cutoff24h := time.Now().Add(-24 * time.Hour).Unix()
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log WHERE ts >= ?`, cutoff24h).Scan(&sum.Last24h); err != nil {
		return sum, err
	}

	cutoffDays := time.Now().AddDate(0, 0, -days).Unix()
	dailyRows, err := s.db.QueryContext(ctx, `
		SELECT date(ts, 'unixepoch', 'localtime') AS d, COUNT(*)
		FROM audit_log
		WHERE ts >= ?
		GROUP BY d
		ORDER BY d ASC
	`, cutoffDays)
	if err != nil {
		return sum, err
	}
	for dailyRows.Next() {
		var b AuditDailyBucket
		if err := dailyRows.Scan(&b.Date, &b.Count); err != nil {
			_ = dailyRows.Close()
			return sum, err
		}
		sum.Daily = append(sum.Daily, b)
	}
	_ = dailyRows.Close()

	epRows, err := s.db.QueryContext(ctx, `
		SELECT endpoint, COUNT(*) AS cnt
		FROM audit_log
		WHERE ts >= ?
		GROUP BY endpoint
		ORDER BY cnt DESC
		LIMIT 10
	`, cutoffDays)
	if err != nil {
		return sum, err
	}
	for epRows.Next() {
		var st AuditEndpointStat
		if err := epRows.Scan(&st.Endpoint, &st.Count); err != nil {
			_ = epRows.Close()
			return sum, err
		}
		sum.TopEndpoints = append(sum.TopEndpoints, st)
	}
	_ = epRows.Close()

	return sum, nil
}

func (s *Store) PurgeChat(ctx context.Context, chatRef string) (int64, error) {
	return s.PurgeChatForAccount(ctx, DefaultAccountID, chatRef)
}

func (s *Store) PurgeChatForAccount(ctx context.Context, accountID, chatRef string) (int64, error) {
	accountID = NormalizeAccountID(accountID)
	ref := strings.TrimSpace(chatRef)
	if ref == "" {
		return 0, ErrNotFound
	}

	var chatJID string
	err := s.db.QueryRowContext(ctx,
		`SELECT jid FROM allowed_chats WHERE account_id = ? AND (jid = ? OR LOWER(label) = LOWER(?))
		 UNION
		 SELECT jid FROM chats WHERE account_id = ? AND (jid = ? OR LOWER(name) = LOWER(?))
		 UNION
		 SELECT jid FROM chat_directory WHERE account_id = ? AND (jid = ? OR LOWER(name) = LOWER(?))
		 LIMIT 1`,
		accountID, ref, ref, accountID, ref, ref, accountID, ref, ref,
	).Scan(&chatJID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("resolve chat for purge: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin purge tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE account_id = ? AND chat_jid = ?`, accountID, chatJID)
	if err != nil {
		return 0, fmt.Errorf("delete chat messages: %w", err)
	}
	deleted, _ := res.RowsAffected()

	if _, err := tx.ExecContext(ctx, `DELETE FROM chat_msg_stats WHERE account_id = ? AND chat_jid = ?`, accountID, chatJID); err != nil {
		return 0, fmt.Errorf("delete chat stats: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM chats WHERE account_id = ? AND jid = ?`, accountID, chatJID); err != nil {
		return 0, fmt.Errorf("delete chat metadata: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE chat_directory
		SET gap_cursor_msg_id = NULL,
		    gap_cursor_sender_jid = NULL,
		    gap_cursor_ts = 0,
		    gap_cursor_from_me = 0,
		    gap_target_ts = 0,
		    gap_synced_anchor_id = NULL
		WHERE account_id = ? AND jid = ?
	`, accountID, chatJID); err != nil {
		return 0, fmt.Errorf("reset chat gap state: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit purge tx: %w", err)
	}
	return deleted, nil
}

func (s *Store) SetPaused(ctx context.Context, paused bool) error {
	val := "false"
	if paused {
		val = "true"
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value) VALUES ('paused', ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		val,
	)
	if err != nil {
		return fmt.Errorf("set paused: %w", err)
	}
	return nil
}

func (s *Store) IsPaused(ctx context.Context) (bool, error) {
	var val string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'paused'`).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check paused: %w", err)
	}
	return val == "true", nil
}

func (s *Store) RunRetention(ctx context.Context, maxAgeDays, auditRetentionDays int) error {
	now := time.Now()

	if _, err := s.db.ExecContext(ctx, `
		DELETE FROM messages
		WHERE EXISTS (
			SELECT 1 FROM allowed_chats a
			WHERE a.account_id = messages.account_id
			  AND a.jid = messages.chat_jid
			  AND a.max_age_days > 0
			  AND messages.ts < ? - a.max_age_days * 86400
		)
	`, now.Unix()); err != nil {
		return fmt.Errorf("retention per-chat messages: %w", err)
	}

	if maxAgeDays > 0 {
		cutoff := now.Add(-time.Duration(maxAgeDays) * 24 * time.Hour).Unix()
		if _, err := s.db.ExecContext(ctx, `
			DELETE FROM messages
			WHERE ts < ?
			  AND NOT EXISTS (
				SELECT 1 FROM allowed_chats a
				WHERE a.account_id = messages.account_id
				  AND a.jid = messages.chat_jid
				  AND a.max_age_days != 0
			  )
		`, cutoff); err != nil {
			return fmt.Errorf("retention global messages: %w", err)
		}
	}

	if auditRetentionDays > 0 {
		cutoff := now.Add(-time.Duration(auditRetentionDays) * 24 * time.Hour).Unix()
		if _, err := s.db.ExecContext(ctx, `DELETE FROM audit_log WHERE ts < ?`, cutoff); err != nil {
			return fmt.Errorf("retention audit_log: %w", err)
		}
	}
	if err := s.rebuildChatMsgStats(ctx); err != nil {
		return fmt.Errorf("retention rebuild chat_msg_stats: %w", err)
	}
	return nil
}

type Stats struct {
	AllowedChats     int   `json:"allowed_chats"`
	DiscoveredChats  int   `json:"discovered_chats"`
	ReadableMessages int   `json:"readable_messages"`
	TotalMessages    int   `json:"total_messages"`
	AuditEntries     int   `json:"audit_entries"`
	ActiveTokens     int   `json:"active_tokens"`
	Paused           bool  `json:"paused"`
	OldestMessageTS  int64 `json:"oldest_message_ts,omitempty"`
	NewestMessageTS  int64 `json:"newest_message_ts,omitempty"`
}

func (s *Store) GetStats(ctx context.Context) (Stats, error) {
	return s.GetStatsByAccount(ctx, "")
}

func (s *Store) GetStatsByAccount(ctx context.Context, accountID string) (Stats, error) {
	var st Stats
	acc := strings.TrimSpace(accountID)
	if strings.EqualFold(acc, "all") {
		acc = ""
	}
	if acc != "" {
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM allowed_chats WHERE account_id = ?`, acc).Scan(&st.AllowedChats); err != nil {
			return st, err
		}
		dirCounts, err := s.GetDirectoryCountsByAccount(ctx, acc)
		if err != nil {
			return st, err
		}
		st.DiscoveredChats = dirCounts.All
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM readable_messages WHERE account_id = ?`, acc).Scan(&st.ReadableMessages); err != nil {
			return st, err
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE account_id = ?`, acc).Scan(&st.TotalMessages); err != nil {
			return st, err
		}
		_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(MIN(ts), 0), COALESCE(MAX(ts), 0) FROM readable_messages WHERE account_id = ?`, acc).Scan(&st.OldestMessageTS, &st.NewestMessageTS)
	} else {
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM allowed_chats`).Scan(&st.AllowedChats); err != nil {
			return st, err
		}
		dirCounts, err := s.GetDirectoryCounts(ctx)
		if err != nil {
			return st, err
		}
		st.DiscoveredChats = dirCounts.All
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM readable_messages`).Scan(&st.ReadableMessages); err != nil {
			return st, err
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages`).Scan(&st.TotalMessages); err != nil {
			return st, err
		}
		_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(MIN(ts), 0), COALESCE(MAX(ts), 0) FROM readable_messages`).Scan(&st.OldestMessageTS, &st.NewestMessageTS)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log`).Scan(&st.AuditEntries); err != nil {
		return st, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM api_tokens`).Scan(&st.ActiveTokens); err != nil {
		return st, err
	}
	paused, err := s.IsPaused(ctx)
	if err != nil {
		return st, err
	}
	st.Paused = paused
	return st, nil
}
