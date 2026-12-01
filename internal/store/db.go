package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/migrations"
	_ "modernc.org/sqlite"
)

// Store wraps the SQLite messages database.
type Store struct {
	db *sql.DB
}

// Open initializes the SQLite database at path, runs migrations, and enforces file permissions.
func Open(ctx context.Context, path string) (*Store, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("create db dir %q: %w", dir, err)
		}
	}

	dsn := path
	if path != ":memory:" {
		dsn = fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", filepath.ToSlash(path))
	} else {
		dsn = "file::memory:?cache=shared&_pragma=foreign_keys(1)"
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}

	if path != ":memory:" {
		// Force file creation so we can chmod 0600 immediately.
		if err := db.PingContext(ctx); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("ping sqlite %q: %w", path, err)
		}
		if err := os.Chmod(path, 0o600); err != nil && !os.IsNotExist(err) {
			_ = db.Close()
			return nil, fmt.Errorf("chmod db %q: %w", path, err)
		}
	}

	if _, err := db.ExecContext(ctx, migrations.InitSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return &Store{db: db}, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DB exposes the underlying *sql.DB for internal queries and tests.
func (s *Store) DB() *sql.DB {
	return s.db
}

// SyncConfig synchronizes allowed_chats and max_age_days from config into SQLite.
func (s *Store) SyncConfig(ctx context.Context, chats []privacy.ChatEntry, maxAgeDays int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin sync tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM allowed_chats`); err != nil {
		return fmt.Errorf("clear allowed_chats: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO allowed_chats (jid, label) VALUES (?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare allowed_chats insert: %w", err)
	}
	defer stmt.Close()

	for _, c := range chats {
		if c.JID == "" || c.Label == "" {
			continue
		}
		if _, err := stmt.ExecContext(ctx, c.JID, c.Label); err != nil {
			return fmt.Errorf("insert allowed_chat %q: %w", c.Label, err)
		}
	}

	if maxAgeDays > 0 {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO settings (key, value) VALUES ('max_age_days', ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
			strconv.Itoa(maxAgeDays),
		); err != nil {
			return fmt.Errorf("update max_age_days: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit sync tx: %w", err)
	}
	return nil
}
