package store

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Jiksi/reed/apps/server/migrations"
)

const createMigrationsTableSQL = `
CREATE TABLE IF NOT EXISTS _migrations (
  name       TEXT PRIMARY KEY,
  applied_at INTEGER NOT NULL
)`

const (
	statementBreakpoint = "--> statement-breakpoint"
	noTxDirective       = "-- migrate:no-tx"
)

var migrationFilenameRe = regexp.MustCompile(`^(\d+)_[a-zA-Z0-9][a-zA-Z0-9_-]*\.sql$`)

// Migration represents a single versioned forward-only SQL migration file.
type Migration struct {
	Version  int
	Name     string
	Filename string
	SQL      string
}

// AppliedMigration records one row from the _migrations tracking table.
type AppliedMigration struct {
	Name      string
	AppliedAt int64
}

// SchemaState describes how the database's _migrations table compares with
// the migrations bundled in this build.
type SchemaState struct {
	OK      bool     `json:"ok"`
	Version string   `json:"version,omitempty"`
	Reason  string   `json:"reason,omitempty"`
	Pending []string `json:"pending,omitempty"`
	Unknown []string `json:"unknown,omitempty"`
}

// Migrations loads and validates the embedded SQL migration files in order.
func Migrations() ([]Migration, error) {
	return LoadMigrations(migrations.FS)
}

// LoadMigrations loads, validates, and deterministically sorts *.sql files
// from the root of fsys.
func LoadMigrations(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations directory: %w", err)
	}

	seenVersions := make(map[int]string)
	var out []Migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		filename := e.Name()
		matches := migrationFilenameRe.FindStringSubmatch(filename)
		if matches == nil {
			return nil, fmt.Errorf("invalid migration filename %q: expected NNN_description.sql", filename)
		}
		version, err := strconv.Atoi(matches[1])
		if err != nil {
			return nil, fmt.Errorf("parse version in migration %q: %w", filename, err)
		}
		if prev, dup := seenVersions[version]; dup {
			return nil, fmt.Errorf("duplicate migration version %d: %q and %q", version, prev, filename)
		}
		seenVersions[version] = filename

		raw, err := fs.ReadFile(fsys, filename)
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", filename, err)
		}
		out = append(out, Migration{
			Version:  version,
			Name:     strings.TrimSuffix(filename, ".sql"),
			Filename: filename,
			SQL:      string(raw),
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Version != out[j].Version {
			return out[i].Version < out[j].Version
		}
		return out[i].Filename < out[j].Filename
	})
	return out, nil
}

// Migrate ensures _migrations exists, adopts legacy pre-tracking databases if
// needed, and runs all pending migrations in deterministic order.
func Migrate(ctx context.Context, db *sql.DB, list []Migration) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, createMigrationsTableSQL); err != nil {
		return fmt.Errorf("create _migrations table: %w", err)
	}

	applied, err := appliedMigrationSet(ctx, conn)
	if err != nil {
		return err
	}

	if len(applied) == 0 {
		legacy, err := hasLegacyTables(ctx, conn)
		if err != nil {
			return err
		}
		if legacy {
			if err := adoptLegacySchema(ctx, conn, list); err != nil {
				return fmt.Errorf("adopt legacy schema: %w", err)
			}
			applied, err = appliedMigrationSet(ctx, conn)
			if err != nil {
				return err
			}
		}
	}

	for _, m := range list {
		if applied[m.Name] {
			continue
		}
		if err := applyMigration(ctx, conn, m); err != nil {
			return err
		}
		applied[m.Name] = true
	}
	return nil
}

// AppliedMigrations returns all rows in _migrations ordered by name.
func AppliedMigrations(ctx context.Context, db *sql.DB) ([]AppliedMigration, error) {
	if _, err := db.ExecContext(ctx, createMigrationsTableSQL); err != nil {
		return nil, fmt.Errorf("create _migrations table: %w", err)
	}
	rows, err := db.QueryContext(ctx, `SELECT name, applied_at FROM _migrations ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("query _migrations: %w", err)
	}
	defer rows.Close()

	var out []AppliedMigration
	for rows.Next() {
		var row AppliedMigration
		if err := rows.Scan(&row.Name, &row.AppliedAt); err != nil {
			return nil, fmt.Errorf("scan _migrations: %w", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate _migrations: %w", err)
	}
	return out, nil
}

// GetSchemaState compares the _migrations table against the bundled migrations.
func GetSchemaState(ctx context.Context, db *sql.DB) (SchemaState, error) {
	list, err := Migrations()
	if err != nil {
		return SchemaState{}, err
	}
	return compareSchemaState(ctx, db, list)
}

// SchemaState compares the store's _migrations table against bundled migrations.
func (s *Store) SchemaState(ctx context.Context) (SchemaState, error) {
	return GetSchemaState(ctx, s.db)
}

func compareSchemaState(ctx context.Context, db *sql.DB, list []Migration) (SchemaState, error) {
	rows, err := AppliedMigrations(ctx, db)
	if err != nil {
		return SchemaState{}, err
	}

	known := make(map[string]bool, len(list))
	for _, m := range list {
		known[m.Name] = true
	}

	applied := make(map[string]bool, len(rows))
	var unknown []string
	for _, r := range rows {
		applied[r.Name] = true
		if !known[r.Name] {
			unknown = append(unknown, r.Name)
		}
	}
	if len(unknown) > 0 {
		return SchemaState{
			Reason:  "newer",
			Unknown: unknown,
		}, nil
	}

	var pending []string
	for _, m := range list {
		if !applied[m.Name] {
			pending = append(pending, m.Name)
		}
	}
	if len(pending) > 0 {
		return SchemaState{
			Reason:  "behind",
			Pending: pending,
		}, nil
	}

	version := "none"
	if len(list) > 0 {
		version = list[len(list)-1].Name
	}
	return SchemaState{
		OK:      true,
		Version: version,
	}, nil
}

func appliedMigrationSet(ctx context.Context, conn *sql.Conn) (map[string]bool, error) {
	rows, err := conn.QueryContext(ctx, `SELECT name FROM _migrations`)
	if err != nil {
		return nil, fmt.Errorf("query _migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan _migrations name: %w", err)
		}
		applied[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate _migrations: %w", err)
	}
	return applied, nil
}

func migrationLabel(m Migration) string {
	if m.Filename != "" {
		return m.Filename
	}
	return m.Name
}

func applyMigration(ctx context.Context, conn *sql.Conn, m Migration) error {
	label := migrationLabel(m)
	if hasNoTxDirective(m.SQL) {
		return applyMigrationNoTx(ctx, conn, m, label)
	}
	return applyMigrationTx(ctx, conn, m, label)
}

func applyMigrationTx(ctx context.Context, conn *sql.Conn, m Migration, label string) error {
	// SQLite rejects PRAGMA journal_mode changes inside a transaction and
	// ignores PRAGMA foreign_keys inside one, so hoist leading connection
	// PRAGMAs onto the pinned connection before BeginTx.
	pragmas, body := splitLeadingPragmas(m.SQL)
	for _, p := range pragmas {
		if _, err := conn.ExecContext(ctx, p); err != nil {
			return fmt.Errorf("apply migration %s (%s): %w", label, p, err)
		}
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", label, err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, chunk := range splitStatements(body) {
		if _, err := tx.ExecContext(ctx, chunk); err != nil {
			return fmt.Errorf("apply migration %s: %w", label, err)
		}
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO _migrations (name, applied_at) VALUES (?, ?)`, m.Name, time.Now().Unix()); err != nil {
		return fmt.Errorf("record migration %s: %w", label, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %s: %w", label, err)
	}
	return nil
}

func applyMigrationNoTx(ctx context.Context, conn *sql.Conn, m Migration, label string) error {
	for _, chunk := range splitStatements(m.SQL) {
		if _, err := conn.ExecContext(ctx, chunk); err != nil {
			return fmt.Errorf("apply migration %s: %w", label, err)
		}
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO _migrations (name, applied_at) VALUES (?, ?)`, m.Name, time.Now().Unix()); err != nil {
		return fmt.Errorf("record migration %s: %w", label, err)
	}
	return nil
}

func hasNoTxDirective(sqlText string) bool {
	for _, line := range strings.Split(strings.ReplaceAll(sqlText, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		return strings.EqualFold(trimmed, noTxDirective)
	}
	return false
}

func splitLeadingPragmas(sqlText string) (pragmas []string, body string) {
	normalized := strings.ReplaceAll(sqlText, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	idx := 0
	for idx < len(lines) {
		trimmed := strings.TrimSpace(lines[idx])
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			idx++
			continue
		}
		upper := strings.ToUpper(trimmed)
		if (strings.HasPrefix(upper, "PRAGMA JOURNAL_MODE") || strings.HasPrefix(upper, "PRAGMA FOREIGN_KEYS")) && strings.HasSuffix(trimmed, ";") {
			pragmas = append(pragmas, trimmed)
			idx++
			continue
		}
		break
	}
	if len(pragmas) == 0 {
		return nil, sqlText
	}
	return pragmas, strings.Join(lines[idx:], "\n")
}

func splitStatements(sqlText string) []string {
	parts := strings.Split(sqlText, statementBreakpoint)
	var out []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

type legacyColumnSpec struct {
	name string
	def  string
}

var legacyCoreTables = []string{
	"chats",
	"messages",
	"allowed_chats",
	"settings",
	"audit_log",
	"chat_directory",
	"api_tokens",
	"sync_jobs",
	"group_members",
	"admin_passkeys",
	"admin_sessions",
	"admin_invites",
}

func hasLegacyTables(ctx context.Context, conn *sql.Conn) (bool, error) {
	placeholders := strings.Repeat("?,", len(legacyCoreTables))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, len(legacyCoreTables))
	for i, name := range legacyCoreTables {
		args[i] = name
	}

	var count int
	query := fmt.Sprintf(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN (%s)`, placeholders)
	if err := conn.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return false, fmt.Errorf("check legacy tables: %w", err)
	}
	return count > 0, nil
}

// adoptLegacySchema inspects an existing database that predates _migrations
// and records already-applied migrations without overwriting user data. When
// an installation stopped midway through the old upgradeSchema() column loop,
// missing columns in that migration group are added safely before recording it.
func adoptLegacySchema(ctx context.Context, conn *sql.Conn, list []Migration) error {
	known := make(map[string]bool, len(list))
	for _, m := range list {
		known[m.Name] = true
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin legacy adoption tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().Unix()
	markAdopted := func(name string) error {
		if !known[name] {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO _migrations (name, applied_at) VALUES (?, ?)`, name, now); err != nil {
			return fmt.Errorf("record legacy migration %s: %w", name, err)
		}
		return nil
	}

	// 001_init
	if known["001_init"] {
		ok, err := allObjectsExist(ctx, tx, map[string][]string{
			"table":   {"chats", "messages", "messages_fts", "allowed_chats", "settings", "audit_log"},
			"index":   {"idx_msg_chat_ts", "idx_msg_ts"},
			"trigger": {"messages_ai", "messages_ad", "messages_au"},
			"view":    {"readable_messages"},
		})
		if err != nil {
			return err
		}
		if ok {
			if err := markAdopted("001_init"); err != nil {
				return err
			}
		}
	}

	// 002_v2
	if known["002_v2"] {
		ok, err := allObjectsExist(ctx, tx, map[string][]string{
			"table": {"chat_directory", "api_tokens", "sync_jobs", "group_members"},
			"index": {"idx_sync_jobs_chat", "idx_audit_ts", "idx_group_members_member"},
		})
		if err != nil {
			return err
		}
		if ok {
			if err := markAdopted("002_v2"); err != nil {
				return err
			}
		}
	}

	// 003_auth
	if known["003_auth"] {
		ok, err := allObjectsExist(ctx, tx, map[string][]string{
			"table": {"admin_passkeys", "admin_sessions", "admin_invites"},
			"index": {"idx_admin_sessions_expires"},
		})
		if err != nil {
			return err
		}
		if ok {
			if err := markAdopted("003_auth"); err != nil {
				return err
			}
		}
	}

	repairedColumns := false

	// 004_allowed_chats_options
	if known["004_allowed_chats_options"] {
		adopted, repaired, err := adoptColumnMigration(ctx, tx, "allowed_chats", []legacyColumnSpec{
			{"max_age_days", "INTEGER NOT NULL DEFAULT 0"},
			{"download_media", "INTEGER NOT NULL DEFAULT 0"},
			{"auto_whitelist_members", "INTEGER NOT NULL DEFAULT 0"},
			{"added_at", "INTEGER NOT NULL DEFAULT 0"},
		}, "", "")
		if err != nil {
			return err
		}
		if repaired {
			repairedColumns = true
		}
		if adopted {
			if err := markAdopted("004_allowed_chats_options"); err != nil {
				return err
			}
		}
	}

	// 005_message_metadata
	if known["005_message_metadata"] {
		adopted, repaired, err := adoptColumnMigration(ctx, tx, "messages", []legacyColumnSpec{
			{"media_filename", "TEXT"},
			{"media_mimetype", "TEXT"},
			{"media_size", "INTEGER"},
			{"media_local_path", "TEXT"},
			{"urls", "TEXT"},
			{"edited_at", "INTEGER NOT NULL DEFAULT 0"},
			{"is_pinned", "INTEGER NOT NULL DEFAULT 0"},
			{"reactions", "TEXT"},
			{"is_forwarded", "INTEGER NOT NULL DEFAULT 0"},
			{"forwarding_score", "INTEGER NOT NULL DEFAULT 0"},
		}, "idx_msg_chat_type_ts", "CREATE INDEX IF NOT EXISTS idx_msg_chat_type_ts ON messages(chat_jid, msg_type, ts DESC)")
		if err != nil {
			return err
		}
		if repaired {
			repairedColumns = true
		}
		if adopted {
			if err := markAdopted("005_message_metadata"); err != nil {
				return err
			}
		}
	}

	// 006_chat_directory_gap_sync
	if known["006_chat_directory_gap_sync"] {
		adopted, repaired, err := adoptColumnMigration(ctx, tx, "chat_directory", []legacyColumnSpec{
			{"gap_cursor_msg_id", "TEXT"},
			{"gap_cursor_sender_jid", "TEXT"},
			{"gap_cursor_ts", "INTEGER NOT NULL DEFAULT 0"},
			{"gap_cursor_from_me", "INTEGER NOT NULL DEFAULT 0"},
			{"gap_target_ts", "INTEGER NOT NULL DEFAULT 0"},
			{"gap_synced_anchor_id", "TEXT"},
		}, "idx_chat_dir_phone", "CREATE INDEX IF NOT EXISTS idx_chat_dir_phone ON chat_directory(phone)")
		if err != nil {
			return err
		}
		if repaired {
			repairedColumns = true
		}
		if adopted {
			if err := markAdopted("006_chat_directory_gap_sync"); err != nil {
				return err
			}
		}
	}

	// 007_chat_msg_stats
	if known["007_chat_msg_stats"] {
		ok, err := allObjectsExist(ctx, tx, map[string][]string{
			"table":   {"chat_msg_stats"},
			"trigger": {"messages_stats_ai", "messages_stats_ad"},
		})
		if err != nil {
			return err
		}
		if ok {
			if err := markAdopted("007_chat_msg_stats"); err != nil {
				return err
			}
		}
	}

	// 008_readable_messages_per_chat_retention
	if known["008_readable_messages_per_chat_retention"] && !repairedColumns {
		viewSQL, exists, err := sqliteMasterSQL(ctx, tx, "view", "readable_messages")
		if err != nil {
			return err
		}
		if exists && strings.Contains(strings.ToLower(viewSQL), "a.max_age_days") {
			if err := markAdopted("008_readable_messages_per_chat_retention"); err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit legacy adoption tx: %w", err)
	}
	return nil
}

func adoptColumnMigration(ctx context.Context, tx *sql.Tx, table string, cols []legacyColumnSpec, indexName, indexSQL string) (adopted bool, repaired bool, err error) {
	exists, err := sqliteObjectExists(ctx, tx, "table", table)
	if err != nil {
		return false, false, err
	}
	if !exists {
		return false, false, nil
	}

	existingCols, err := tableColumns(ctx, tx, table)
	if err != nil {
		return false, false, err
	}

	var missing []legacyColumnSpec
	presentCount := 0
	for _, c := range cols {
		if existingCols[strings.ToLower(c.name)] {
			presentCount++
		} else {
			missing = append(missing, c)
		}
	}

	indexPresent := true
	if indexName != "" {
		indexPresent, err = sqliteObjectExists(ctx, tx, "index", indexName)
		if err != nil {
			return false, false, err
		}
	}

	if presentCount == 0 && (indexName == "" || !indexPresent) {
		return false, false, nil
	}

	if len(missing) == 0 && indexPresent {
		return true, false, nil
	}

	for _, c := range missing {
		stmt := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, c.name, c.def)
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return false, false, fmt.Errorf("repair column %s.%s: %w", table, c.name, err)
		}
	}
	if indexSQL != "" && !indexPresent {
		if _, err := tx.ExecContext(ctx, indexSQL); err != nil {
			return false, false, fmt.Errorf("repair index %s: %w", indexName, err)
		}
	}
	return true, true, nil
}

func allObjectsExist(ctx context.Context, tx *sql.Tx, byType map[string][]string) (bool, error) {
	for objType, names := range byType {
		for _, name := range names {
			ok, err := sqliteObjectExists(ctx, tx, objType, name)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, nil
			}
		}
	}
	return true, nil
}

func sqliteObjectExists(ctx context.Context, tx *sql.Tx, objType, name string) (bool, error) {
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = ? AND name = ?`, objType, name).Scan(&count); err != nil {
		return false, fmt.Errorf("check sqlite_master %s %q: %w", objType, name, err)
	}
	return count > 0, nil
}

func sqliteMasterSQL(ctx context.Context, tx *sql.Tx, objType, name string) (string, bool, error) {
	var sqlText sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type = ? AND name = ?`, objType, name).Scan(&sqlText)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("query sqlite_master sql for %s %q: %w", objType, name, err)
	}
	return sqlText.String, true, nil
}

func tableColumns(ctx context.Context, tx *sql.Tx, table string) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return nil, fmt.Errorf("pragma table_info(%s): %w", table, err)
	}
	defer rows.Close()

	cols := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, fmt.Errorf("scan table_info(%s): %w", table, err)
		}
		cols[strings.ToLower(name)] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate table_info(%s): %w", table, err)
	}
	return cols, nil
}
