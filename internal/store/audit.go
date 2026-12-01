package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// RecordAudit writes an API access entry to audit_log without any message content.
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

// PurgeChat deletes all messages and chat metadata for a given chat JID or label.
// The messages_ad trigger automatically cleans up messages_fts.
func (s *Store) PurgeChat(ctx context.Context, chatRef string) (int64, error) {
	ref := strings.TrimSpace(chatRef)
	if ref == "" {
		return 0, ErrNotFound
	}

	var chatJID string
	err := s.db.QueryRowContext(ctx,
		`SELECT jid FROM allowed_chats WHERE jid = ? OR LOWER(label) = LOWER(?)
		 UNION
		 SELECT jid FROM chats WHERE jid = ? OR LOWER(name) = LOWER(?)
		 LIMIT 1`,
		ref, ref, ref, ref,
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

	res, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE chat_jid = ?`, chatJID)
	if err != nil {
		return 0, fmt.Errorf("delete chat messages: %w", err)
	}
	deleted, _ := res.RowsAffected()

	if _, err := tx.ExecContext(ctx, `DELETE FROM chats WHERE jid = ?`, chatJID); err != nil {
		return 0, fmt.Errorf("delete chat metadata: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit purge tx: %w", err)
	}
	return deleted, nil
}

// SetPaused updates the persistent kill-switch flag in settings.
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

// IsPaused reports whether ingestion and API access are currently paused.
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

// RunRetention deletes messages older than maxAgeDays and audit logs older than auditRetentionDays.
func (s *Store) RunRetention(ctx context.Context, maxAgeDays, auditRetentionDays int) error {
	now := time.Now()
	if maxAgeDays > 0 {
		cutoff := now.Add(-time.Duration(maxAgeDays) * 24 * time.Hour).Unix()
		if _, err := s.db.ExecContext(ctx, `DELETE FROM messages WHERE ts < ?`, cutoff); err != nil {
			return fmt.Errorf("retention messages: %w", err)
		}
	}
	if auditRetentionDays > 0 {
		cutoff := now.Add(-time.Duration(auditRetentionDays) * 24 * time.Hour).Unix()
		if _, err := s.db.ExecContext(ctx, `DELETE FROM audit_log WHERE ts < ?`, cutoff); err != nil {
			return fmt.Errorf("retention audit_log: %w", err)
		}
	}
	return nil
}

// Stats holds summary counts for the CLI status command.
type Stats struct {
	AllowedChats     int
	ReadableMessages int
	AuditEntries     int
	Paused           bool
}

// GetStats returns high-level counts from the database without exposing message content.
func (s *Store) GetStats(ctx context.Context) (Stats, error) {
	var st Stats
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM allowed_chats`).Scan(&st.AllowedChats); err != nil {
		return st, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM readable_messages`).Scan(&st.ReadableMessages); err != nil {
		return st, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log`).Scan(&st.AuditEntries); err != nil {
		return st, err
	}
	paused, err := s.IsPaused(ctx)
	if err != nil {
		return st, err
	}
	st.Paused = paused
	return st, nil
}
