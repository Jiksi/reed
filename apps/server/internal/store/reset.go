package store

import (
	"context"
	"fmt"
	"time"
)

func (s *Store) ResetAccountData(ctx context.Context) error {
	return s.ResetAccountDataForAccount(ctx, DefaultAccountID)
}

func (s *Store) ResetAccountDataForAccount(ctx context.Context, accountID string) error {
	accountID = NormalizeAccountID(accountID)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin account reset tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	scopedStmts := []string{
		`DELETE FROM messages WHERE account_id = ?`,
		`DELETE FROM chat_msg_stats WHERE account_id = ?`,
		`DELETE FROM chats WHERE account_id = ?`,
		`DELETE FROM chat_directory WHERE account_id = ?`,
		`DELETE FROM chat_group_members WHERE account_id = ?`,
		`DELETE FROM allowed_chats WHERE account_id = ?`,
		`DELETE FROM group_members WHERE account_id = ?`,
		`DELETE FROM sync_jobs WHERE account_id = ?`,
	}
	for _, stmt := range scopedStmts {
		if _, err := tx.ExecContext(ctx, stmt, accountID); err != nil {
			return fmt.Errorf("reset account %q (%s): %w", accountID, stmt, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE accounts SET phone = '', push_name = '', updated_at = ? WHERE id = ?`, time.Now().Unix(), accountID); err != nil {
		return fmt.Errorf("reset account identity %q: %w", accountID, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO messages_fts(messages_fts) VALUES ('rebuild')`); err != nil {
		return fmt.Errorf("rebuild fts after account reset: %w", err)
	}
	return tx.Commit()
}

func (s *Store) ResetAllData(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin full reset tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().Unix()
	stmts := []string{
		`DELETE FROM messages`,
		`DELETE FROM chat_msg_stats`,
		`DELETE FROM chats`,
		`DELETE FROM chat_directory`,
		`DELETE FROM chat_group_members`,
		`DELETE FROM chat_groups`,
		`DELETE FROM allowed_chats`,
		`DELETE FROM group_members`,
		`DELETE FROM sync_jobs`,
		`DELETE FROM audit_log`,
		`DELETE FROM api_tokens`,
		`DELETE FROM settings`,
		`DELETE FROM accounts WHERE id != 'default'`,
		`INSERT INTO settings(key, value) VALUES ('v2_seeded', 'true')`,
		`INSERT INTO settings(key, value) VALUES ('paused', 'false')`,
		`INSERT INTO settings(key, value) VALUES ('connector_crate_configured', 'true')`,
		`INSERT INTO messages_fts(messages_fts) VALUES ('rebuild')`,
	}
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("reset all (%s): %w", stmt, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO accounts (id, name, color, phone, push_name, session_path, paused, created_at, updated_at)
		VALUES ('default', 'Default', 'emerald', '', '', '', 0, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = 'Default',
			color = 'emerald',
			phone = '',
			push_name = '',
			session_path = '',
			paused = 0,
			updated_at = excluded.updated_at
	`, now, now); err != nil {
		return fmt.Errorf("reset default account: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit full reset tx: %w", err)
	}

	return s.SaveAppSettings(ctx, DefaultAppSettings())
}
