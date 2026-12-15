package store

import (
	"context"
	"fmt"
)

// ResetAccountData wipes messages, chats, chat_directory, allowed_chats, and sync_jobs
// so the user can switch WhatsApp accounts while preserving MCP tokens, audit logs, and privacy settings.
func (s *Store) ResetAccountData(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin account reset tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmts := []string{
		`DELETE FROM messages`,
		`DELETE FROM chats`,
		`DELETE FROM chat_directory`,
		`DELETE FROM allowed_chats`,
		`DELETE FROM group_members`,
		`DELETE FROM sync_jobs`,
		`INSERT INTO messages_fts(messages_fts) VALUES ('rebuild')`,
	}
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("reset account (%s): %w", stmt, err)
		}
	}
	return tx.Commit()
}

// ResetAllData wipes all messages, chats, directory, whitelist, sync jobs, audit logs, and API tokens,
// and restores default settings (keeping v2_seeded='true' so config.yaml doesn't re-populate wiped data).
func (s *Store) ResetAllData(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin full reset tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmts := []string{
		`DELETE FROM messages`,
		`DELETE FROM chats`,
		`DELETE FROM chat_directory`,
		`DELETE FROM allowed_chats`,
		`DELETE FROM group_members`,
		`DELETE FROM sync_jobs`,
		`DELETE FROM audit_log`,
		`DELETE FROM api_tokens`,
		`DELETE FROM settings`,
		`INSERT INTO settings(key, value) VALUES ('v2_seeded', 'true')`,
		`INSERT INTO settings(key, value) VALUES ('paused', 'false')`,
		`INSERT INTO messages_fts(messages_fts) VALUES ('rebuild')`,
	}
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("reset all (%s): %w", stmt, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit full reset tx: %w", err)
	}

	return s.SaveAppSettings(ctx, DefaultAppSettings())
}
