package store

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/config"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/migrations"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(ctx context.Context, path string) (*Store, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("create db dir %q: %w", dir, err)
		}
	}

	dsn := path
	if path != ":memory:" {
		dsn = fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=cache_size(-16000)&_pragma=temp_store(MEMORY)", filepath.ToSlash(path))
	} else {
		dsn = "file::memory:?cache=shared&_pragma=foreign_keys(1)"
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}
	if path == ":memory:" {
		db.SetMaxOpenConns(1)
	}

	if path != ":memory:" {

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
		return nil, fmt.Errorf("run init migrations: %w", err)
	}
	if _, err := db.ExecContext(ctx, migrations.V2SQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("run v2 migrations: %w", err)
	}
	if _, err := db.ExecContext(ctx, migrations.AuthSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("run auth migrations: %w", err)
	}

	if err := upgradeSchema(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("upgrade schema: %w", err)
	}

	return &Store{db: db}, nil
}

func upgradeSchema(ctx context.Context, db *sql.DB) error {
	cols := []struct {
		table string
		col   string
		def   string
	}{
		{"allowed_chats", "max_age_days", "INTEGER NOT NULL DEFAULT 0"},
		{"allowed_chats", "download_media", "INTEGER NOT NULL DEFAULT 0"},
		{"allowed_chats", "auto_whitelist_members", "INTEGER NOT NULL DEFAULT 0"},
		{"allowed_chats", "added_at", "INTEGER NOT NULL DEFAULT 0"},
		{"messages", "media_filename", "TEXT"},
		{"messages", "media_mimetype", "TEXT"},
		{"messages", "media_size", "INTEGER"},
		{"messages", "media_local_path", "TEXT"},
		{"messages", "urls", "TEXT"},
		{"messages", "edited_at", "INTEGER NOT NULL DEFAULT 0"},
		{"messages", "is_pinned", "INTEGER NOT NULL DEFAULT 0"},
		{"messages", "reactions", "TEXT"},
		{"messages", "is_forwarded", "INTEGER NOT NULL DEFAULT 0"},
		{"messages", "forwarding_score", "INTEGER NOT NULL DEFAULT 0"},
		{"chat_directory", "gap_cursor_msg_id", "TEXT"},
		{"chat_directory", "gap_cursor_sender_jid", "TEXT"},
		{"chat_directory", "gap_cursor_ts", "INTEGER NOT NULL DEFAULT 0"},
		{"chat_directory", "gap_cursor_from_me", "INTEGER NOT NULL DEFAULT 0"},
		{"chat_directory", "gap_target_ts", "INTEGER NOT NULL DEFAULT 0"},
		{"chat_directory", "gap_synced_anchor_id", "TEXT"},
	}
	for _, c := range cols {
		if err := ensureColumn(ctx, db, c.table, c.col, c.def); err != nil {
			return err
		}
	}

	if _, err := db.ExecContext(ctx, `
		CREATE INDEX IF NOT EXISTS idx_msg_chat_type_ts ON messages(chat_jid, msg_type, ts DESC);
		CREATE INDEX IF NOT EXISTS idx_chat_dir_phone ON chat_directory(phone);

		CREATE TABLE IF NOT EXISTS chat_msg_stats (
			chat_jid  TEXT PRIMARY KEY,
			msg_count INTEGER NOT NULL DEFAULT 0,
			min_ts    INTEGER NOT NULL DEFAULT 0,
			max_ts    INTEGER NOT NULL DEFAULT 0
		);

		CREATE TRIGGER IF NOT EXISTS messages_stats_ai AFTER INSERT ON messages BEGIN
			INSERT INTO chat_msg_stats (chat_jid, msg_count, min_ts, max_ts)
			VALUES (new.chat_jid, 1, new.ts, new.ts)
			ON CONFLICT(chat_jid) DO UPDATE SET
				msg_count = chat_msg_stats.msg_count + 1,
				min_ts = CASE WHEN chat_msg_stats.min_ts = 0 OR new.ts < chat_msg_stats.min_ts THEN new.ts ELSE chat_msg_stats.min_ts END,
				max_ts = CASE WHEN new.ts > chat_msg_stats.max_ts THEN new.ts ELSE chat_msg_stats.max_ts END;
		END;

		CREATE TRIGGER IF NOT EXISTS messages_stats_ad AFTER DELETE ON messages BEGIN
			UPDATE chat_msg_stats
			SET msg_count = MAX(0, msg_count - 1)
			WHERE chat_jid = old.chat_jid;
		END;
	`); err != nil {
		return fmt.Errorf("create indexes and chat_msg_stats: %w", err)
	}

	var totalMsgs, statsMsgs int64
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages`).Scan(&totalMsgs); err == nil {
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(msg_count), 0) FROM chat_msg_stats`).Scan(&statsMsgs); err == nil && totalMsgs != statsMsgs {
			if err := rebuildChatMsgStatsExec(ctx, db); err != nil {
				return err
			}
		}
	}

	if _, err := db.ExecContext(ctx, `
		DROP VIEW IF EXISTS readable_messages;
		CREATE VIEW readable_messages AS
		SELECT m.rowid AS rid, m.*
		FROM messages m
		JOIN allowed_chats a ON a.jid = m.chat_jid
		WHERE (
			CASE
				WHEN a.max_age_days < 0 THEN 1
				WHEN a.max_age_days > 0 THEN m.ts >= CAST(strftime('%s','now') AS INTEGER) - a.max_age_days * 86400
				ELSE (
					CASE
						WHEN COALESCE((SELECT CAST(value AS INTEGER) FROM settings WHERE key = 'max_age_days'), 90) <= 0 THEN 1
						ELSE m.ts >= CAST(strftime('%s','now') AS INTEGER) - COALESCE((SELECT CAST(value AS INTEGER) FROM settings WHERE key = 'max_age_days'), 90) * 86400
					END
				)
			END
		);
	`); err != nil {
		return fmt.Errorf("recreate readable_messages view: %w", err)
	}
	return nil
}

func rebuildChatMsgStatsExec(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin rebuild chat_msg_stats: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM chat_msg_stats`); err != nil {
		return fmt.Errorf("clear chat_msg_stats: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO chat_msg_stats (chat_jid, msg_count, min_ts, max_ts)
		SELECT chat_jid, COUNT(*), COALESCE(MIN(ts), 0), COALESCE(MAX(ts), 0)
		FROM messages
		GROUP BY chat_jid
	`); err != nil {
		return fmt.Errorf("populate chat_msg_stats: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rebuild chat_msg_stats: %w", err)
	}
	return nil
}

func (s *Store) rebuildChatMsgStats(ctx context.Context) error {
	return rebuildChatMsgStatsExec(ctx, s.db)
}

func ensureColumn(ctx context.Context, db *sql.DB, table, col, def string) error {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return fmt.Errorf("pragma table_info(%s): %w", table, err)
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return fmt.Errorf("scan table_info(%s): %w", table, err)
		}
		if strings.EqualFold(name, col) {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, col, def)); err != nil {
		return fmt.Errorf("add column %s.%s: %w", table, col, err)
	}
	return nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) DB() *sql.DB {
	return s.db
}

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

func (s *Store) SeedFromConfigIfNeeded(ctx context.Context, cfg *config.Config) error {
	if cfg == nil {
		return nil
	}

	var seeded string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'v2_seeded'`).Scan(&seeded)
	if err == nil && seeded == "true" {
		return s.SeedConnectorsFromConfigIfUnset(ctx, cfg)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check v2_seeded: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().Unix()
	for _, c := range cfg.Privacy.Chats {
		jid := strings.TrimSpace(c.JID)
		label := strings.TrimSpace(c.Label)
		if jid == "" || label == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO allowed_chats (jid, label, max_age_days, download_media, added_at)
			VALUES (?, ?, 0, 0, ?)
		`, jid, label, now); err != nil {
			return fmt.Errorf("seed allowed_chat %q: %w", label, err)
		}
		isGroup := 0
		if strings.HasSuffix(jid, "@g.us") {
			isGroup = 1
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO chat_directory (jid, name, is_group, source, updated_at)
			VALUES (?, ?, ?, 'config', ?)
		`, jid, label, isGroup, now); err != nil {
			return fmt.Errorf("seed chat_directory %q: %w", label, err)
		}
	}

	for _, tok := range cfg.Tokens {
		hashHex := strings.TrimSpace(strings.ToLower(tok.SHA256))
		decoded, decErr := hex.DecodeString(hashHex)
		if tok.Name == "" || decErr != nil || len(decoded) != 32 {
			continue
		}
		chats := tok.Chats
		if len(chats) == 0 {
			chats = []string{"*"}
		}
		chatsJSON, _ := json.Marshal(chats)
		maxAge := tok.MaxAgeDays
		if maxAge <= 0 {
			maxAge = cfg.Privacy.MaxAgeDays
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO api_tokens (name, sha256, chats_json, max_age_days, created_at)
			VALUES (?, ?, ?, ?, ?)
		`, tok.Name, hashHex, string(chatsJSON), maxAge, now); err != nil {
			return fmt.Errorf("seed token %q: %w", tok.Name, err)
		}
	}

	kwJSON, _ := json.Marshal(cfg.Privacy.Redact.Keywords)
	seedSettings := map[string]string{
		"max_age_days":          strconv.Itoa(cfg.Privacy.MaxAgeDays),
		"max_text_len":          strconv.Itoa(cfg.Privacy.MaxTextLen),
		"redact_card_numbers":   strconv.FormatBool(cfg.Privacy.Redact.CardNumbers),
		"redact_otp":            strconv.FormatBool(cfg.Privacy.Redact.OTP),
		"redact_keywords":       string(kwJSON),
		"audit_enabled":         strconv.FormatBool(cfg.Audit.Enabled),
		"audit_retention_days":  strconv.Itoa(cfg.Audit.RetentionDays),
		"download_media_global": "false",
		"media_max_mb":          "20",
	}
	for k, v := range seedSettings {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO settings (key, value) VALUES (?, ?)
		`, k, v); err != nil {
			return fmt.Errorf("seed setting %q: %w", k, err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO settings (key, value) VALUES ('v2_seeded', 'true')
		ON CONFLICT(key) DO UPDATE SET value = 'true'
	`); err != nil {
		return fmt.Errorf("mark v2_seeded: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}
	return s.SeedConnectorsFromConfigIfUnset(ctx, cfg)
}
