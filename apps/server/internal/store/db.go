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

	list, err := Migrations()
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("load migrations: %w", err)
	}
	if err := Migrate(ctx, db, list); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	if err := ensureChatMsgStatsConsistency(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("verify chat_msg_stats: %w", err)
	}

	return &Store{db: db}, nil
}

func ensureChatMsgStatsConsistency(ctx context.Context, db *sql.DB) error {
	var totalMsgs, statsMsgs int64
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages`).Scan(&totalMsgs); err == nil {
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(msg_count), 0) FROM chat_msg_stats`).Scan(&statsMsgs); err == nil && totalMsgs != statsMsgs {
			if err := rebuildChatMsgStatsExec(ctx, db); err != nil {
				return err
			}
		}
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
		INSERT INTO chat_msg_stats (account_id, chat_jid, msg_count, min_ts, max_ts)
		SELECT account_id, chat_jid, COUNT(*), COALESCE(MIN(ts), 0), COALESCE(MAX(ts), 0)
		FROM messages
		GROUP BY account_id, chat_jid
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

	if _, err := tx.ExecContext(ctx, `DELETE FROM allowed_chats WHERE account_id = ?`, DefaultAccountID); err != nil {
		return fmt.Errorf("clear allowed_chats: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO allowed_chats (account_id, jid, label) VALUES (?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare allowed_chats insert: %w", err)
	}
	defer stmt.Close()

	for _, c := range chats {
		if c.JID == "" || c.Label == "" {
			continue
		}
		if _, err := stmt.ExecContext(ctx, DefaultAccountID, c.JID, c.Label); err != nil {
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
			INSERT OR IGNORE INTO allowed_chats (account_id, jid, label, max_age_days, download_media, added_at)
			VALUES (?, ?, ?, 0, 0, ?)
		`, DefaultAccountID, jid, label, now); err != nil {
			return fmt.Errorf("seed allowed_chat %q: %w", label, err)
		}
		isGroup := 0
		if strings.HasSuffix(jid, "@g.us") {
			isGroup = 1
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO chat_directory (account_id, jid, name, is_group, source, updated_at)
			VALUES (?, ?, ?, ?, 'config', ?)
		`, DefaultAccountID, jid, label, isGroup, now); err != nil {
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
		groups := tok.Groups
		accounts := tok.Accounts
		if len(chats) == 0 && len(groups) == 0 && len(accounts) == 0 {
			chats = []string{"*"}
		}
		if chats == nil {
			chats = []string{}
		}
		if groups == nil {
			groups = []string{}
		}
		if accounts == nil {
			accounts = []string{}
		}
		chatsJSON, _ := json.Marshal(chats)
		groupsJSON, _ := json.Marshal(groups)
		accountsJSON, _ := json.Marshal(accounts)
		maxAge := tok.MaxAgeDays
		if maxAge <= 0 {
			maxAge = cfg.Privacy.MaxAgeDays
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO api_tokens (name, sha256, chats_json, groups_json, accounts_json, max_age_days, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, tok.Name, hashHex, string(chatsJSON), string(groupsJSON), string(accountsJSON), maxAge, now); err != nil {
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
