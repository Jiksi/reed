package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Jiksi/reed/apps/server/migrations"
	_ "modernc.org/sqlite"
)

func readEmbeddedMigration(t *testing.T, filename string) string {
	t.Helper()
	b, err := migrations.FS.ReadFile(filename)
	if err != nil {
		t.Fatalf("read embedded migration %s: %v", filename, err)
	}
	return string(b)
}

func openRawTestDB(t *testing.T, dbPath string) *sql.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", filepath.ToSlash(dbPath))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open raw sqlite %q: %v", dbPath, err)
	}
	return db
}

type columnSnapshot struct {
	Name      string
	Type      string
	NotNull   int
	DfltValue string
	PK        int
}

type schemaSnapshot struct {
	Tables   map[string][]columnSnapshot
	Indexes  []string
	Triggers []string
	Views    map[string]string
}

func captureSchemaSnapshot(t *testing.T, ctx context.Context, db *sql.DB) schemaSnapshot {
	t.Helper()
	snap := schemaSnapshot{
		Tables: make(map[string][]columnSnapshot),
		Views:  make(map[string]string),
	}

	rows, err := db.QueryContext(ctx, `
		SELECT type, name, COALESCE(sql, '')
		FROM sqlite_master
		WHERE name NOT LIKE 'sqlite_%'
		ORDER BY type, name
	`)
	if err != nil {
		t.Fatalf("query sqlite_master: %v", err)
	}
	defer rows.Close()

	var tableNames []string
	for rows.Next() {
		var objType, name, sqlText string
		if err := rows.Scan(&objType, &name, &sqlText); err != nil {
			t.Fatalf("scan sqlite_master: %v", err)
		}
		switch objType {
		case "table":
			tableNames = append(tableNames, name)
		case "index":
			snap.Indexes = append(snap.Indexes, name)
		case "trigger":
			snap.Triggers = append(snap.Triggers, name)
		case "view":
			snap.Views[name] = strings.Join(strings.Fields(sqlText), " ")
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate sqlite_master: %v", err)
	}

	for _, tbl := range tableNames {
		colRows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", tbl))
		if err != nil {
			t.Fatalf("pragma table_info(%s): %v", tbl, err)
		}
		var cols []columnSnapshot
		for colRows.Next() {
			var cid int
			var c columnSnapshot
			var dflt sql.NullString
			if err := colRows.Scan(&cid, &c.Name, &c.Type, &c.NotNull, &dflt, &c.PK); err != nil {
				colRows.Close()
				t.Fatalf("scan table_info(%s): %v", tbl, err)
			}
			c.DfltValue = dflt.String
			cols = append(cols, c)
		}
		if err := colRows.Err(); err != nil {
			colRows.Close()
			t.Fatalf("iterate table_info(%s): %v", tbl, err)
		}
		colRows.Close()
		sort.Slice(cols, func(i, j int) bool { return cols[i].Name < cols[j].Name })
		snap.Tables[tbl] = cols
	}

	sort.Strings(snap.Indexes)
	sort.Strings(snap.Triggers)
	return snap
}

func buildLegacyFullV010(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	for _, file := range []string{"001_init.sql", "002_v2.sql", "003_auth.sql"} {
		if _, err := db.ExecContext(ctx, readEmbeddedMigration(t, file)); err != nil {
			t.Fatalf("exec %s: %v", file, err)
		}
	}
	legacyUpgradeDDL := `
		ALTER TABLE allowed_chats ADD COLUMN max_age_days INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE allowed_chats ADD COLUMN download_media INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE allowed_chats ADD COLUMN auto_whitelist_members INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE allowed_chats ADD COLUMN added_at INTEGER NOT NULL DEFAULT 0;

		ALTER TABLE messages ADD COLUMN media_filename TEXT;
		ALTER TABLE messages ADD COLUMN media_mimetype TEXT;
		ALTER TABLE messages ADD COLUMN media_size INTEGER;
		ALTER TABLE messages ADD COLUMN media_local_path TEXT;
		ALTER TABLE messages ADD COLUMN urls TEXT;
		ALTER TABLE messages ADD COLUMN edited_at INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE messages ADD COLUMN is_pinned INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE messages ADD COLUMN reactions TEXT;
		ALTER TABLE messages ADD COLUMN is_forwarded INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE messages ADD COLUMN forwarding_score INTEGER NOT NULL DEFAULT 0;

		ALTER TABLE chat_directory ADD COLUMN gap_cursor_msg_id TEXT;
		ALTER TABLE chat_directory ADD COLUMN gap_cursor_sender_jid TEXT;
		ALTER TABLE chat_directory ADD COLUMN gap_cursor_ts INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE chat_directory ADD COLUMN gap_cursor_from_me INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE chat_directory ADD COLUMN gap_target_ts INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE chat_directory ADD COLUMN gap_synced_anchor_id TEXT;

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
	`
	if _, err := db.ExecContext(ctx, legacyUpgradeDDL); err != nil {
		t.Fatalf("exec legacy upgrade DDL: %v", err)
	}
}

func TestMigrateFreshDatabase(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "fresh.db")

	st, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open(fresh) failed: %v", err)
	}
	defer st.Close()

	applied, err := AppliedMigrations(ctx, st.DB())
	if err != nil {
		t.Fatalf("AppliedMigrations failed: %v", err)
	}
	wantNames := []string{
		"001_init",
		"002_v2",
		"003_auth",
		"004_allowed_chats_options",
		"005_message_metadata",
		"006_chat_directory_gap_sync",
		"007_chat_msg_stats",
		"008_readable_messages_per_chat_retention",
		"009_chat_groups_and_token_scopes",
		"010_multi_account",
		"011_message_media_meta",
	}
	if len(applied) != len(wantNames) {
		t.Fatalf("applied migration count = %d, want %d (%+v)", len(applied), len(wantNames), applied)
	}
	for i, want := range wantNames {
		if applied[i].Name != want {
			t.Fatalf("applied[%d].Name = %q, want %q", i, applied[i].Name, want)
		}
		if applied[i].AppliedAt <= 0 {
			t.Fatalf("applied[%d].AppliedAt = %d, want > 0", i, applied[i].AppliedAt)
		}
	}

	state, err := st.SchemaState(ctx)
	if err != nil {
		t.Fatalf("SchemaState failed: %v", err)
	}
	if !state.OK || state.Version != wantNames[len(wantNames)-1] {
		t.Fatalf("unexpected SchemaState: %+v", state)
	}

	snap := captureSchemaSnapshot(t, ctx, st.DB())
	for _, tbl := range []string{
		"_migrations", "accounts", "chats", "messages", "messages_fts", "allowed_chats", "settings", "audit_log",
		"chat_directory", "api_tokens", "sync_jobs", "group_members",
		"admin_passkeys", "admin_sessions", "admin_invites", "chat_msg_stats",
		"chat_groups", "chat_group_members",
	} {
		if _, ok := snap.Tables[tbl]; !ok {
			t.Fatalf("missing expected table %q", tbl)
		}
	}
	for _, idx := range []string{
		"idx_msg_chat_ts", "idx_msg_ts", "idx_msg_chat_type_ts",
		"idx_sync_jobs_chat", "idx_audit_ts", "idx_group_members_member",
		"idx_admin_sessions_expires", "idx_chat_dir_phone", "idx_chat_group_members_chat",
	} {
		found := false
		for _, got := range snap.Indexes {
			if got == idx {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing expected index %q (got %v)", idx, snap.Indexes)
		}
	}
	for _, trg := range []string{
		"messages_ai", "messages_ad", "messages_au",
		"messages_stats_ai", "messages_stats_ad",
	} {
		found := false
		for _, got := range snap.Triggers {
			if got == trg {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing expected trigger %q (got %v)", trg, snap.Triggers)
		}
	}
	viewSQL, ok := snap.Views["readable_messages"]
	if !ok || !strings.Contains(strings.ToLower(viewSQL), "a.max_age_days") {
		t.Fatalf("readable_messages view missing per-chat retention: %q", viewSQL)
	}
}

func TestMigrateLegacyAdoption(t *testing.T) {
	ctx := context.Background()
	now := time.Now().Unix()

	t.Run("legacy_v1", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "legacy_v1.db")
		raw := openRawTestDB(t, dbPath)
		if _, err := raw.ExecContext(ctx, readEmbeddedMigration(t, "001_init.sql")); err != nil {
			t.Fatalf("exec 001_init.sql: %v", err)
		}

		jid := "628111111111@s.whatsapp.net"
		if _, err := raw.ExecContext(ctx, `INSERT INTO chats (jid, name, is_group, last_message_at) VALUES (?, 'Client One', 0, ?)`, jid, now); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO allowed_chats (jid, label) VALUES (?, 'Client One')`, jid); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `
			INSERT INTO messages (id, chat_jid, sender_jid, sender_name, ts, text, msg_type, is_from_me)
			VALUES ('msg-1', ?, ?, 'Client One', ?, 'Invoice reference Alpha99', 'text', 0)
		`, jid, jid, now-60); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO audit_log (ts, token, endpoint, params, n_results, status) VALUES (?, 'tok', '/search', '{}', 1, 200)`, now); err != nil {
			t.Fatal(err)
		}
		_ = raw.Close()

		st, err := Open(ctx, dbPath)
		if err != nil {
			t.Fatalf("Open(legacy_v1) failed: %v", err)
		}
		defer st.Close()

		var text string
		if err := st.DB().QueryRowContext(ctx, `SELECT text FROM readable_messages WHERE id = 'msg-1'`).Scan(&text); err != nil {
			t.Fatalf("readable_messages after upgrade failed: %v", err)
		}
		if text != "Invoice reference Alpha99" {
			t.Fatalf("preserved text = %q, want Invoice reference Alpha99", text)
		}

		var msgCount int64
		if err := st.DB().QueryRowContext(ctx, `SELECT msg_count FROM chat_msg_stats WHERE chat_jid = ?`, jid).Scan(&msgCount); err != nil {
			t.Fatalf("chat_msg_stats missing row after upgrade: %v", err)
		}
		if msgCount != 1 {
			t.Fatalf("chat_msg_stats msg_count = %d, want 1", msgCount)
		}

		var ftsHits int
		if err := st.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM messages_fts WHERE messages_fts MATCH 'Alpha99'`).Scan(&ftsHits); err != nil {
			t.Fatalf("FTS5 query failed: %v", err)
		}
		if ftsHits != 1 {
			t.Fatalf("FTS5 hits = %d, want 1", ftsHits)
		}

		var auditCount int
		if err := st.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log`).Scan(&auditCount); err != nil || auditCount != 1 {
			t.Fatalf("audit_log count = %d (err=%v), want 1", auditCount, err)
		}

		state, err := st.SchemaState(ctx)
		if err != nil || !state.OK {
			t.Fatalf("SchemaState = (%+v, %v), want OK", state, err)
		}
	})

	t.Run("legacy_v0_1_0_full", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "legacy_full.db")
		raw := openRawTestDB(t, dbPath)
		buildLegacyFullV010(t, ctx, raw)

		jid := "628222222222@s.whatsapp.net"
		if _, err := raw.ExecContext(ctx, `INSERT INTO chats (jid, name, is_group, last_message_at) VALUES (?, 'Client Two', 0, ?)`, jid, now); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO allowed_chats (jid, label, max_age_days, download_media, auto_whitelist_members, added_at) VALUES (?, 'Client Two', -1, 1, 0, ?)`, jid, now); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `
			INSERT INTO messages (id, chat_jid, sender_jid, sender_name, ts, text, msg_type, is_from_me, media_filename, urls, reactions, is_forwarded, forwarding_score)
			VALUES ('msg-2', ?, ?, 'Client Two', ?, 'Spec pdf https://example.com', 'document', 0, 'spec.pdf', '["https://example.com"]', '[{"sender":"Client Two","emoji":"👍"}]', 1, 2)
		`, jid, jid, now-120); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `
			INSERT INTO chat_directory (jid, name, phone, source, updated_at, gap_cursor_msg_id, gap_target_ts, gap_synced_anchor_id)
			VALUES (?, 'Client Two', '628222222222', 'contacts', ?, 'CUR-1', 1000, 'ANC-1')
		`, jid, now); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO api_tokens (name, sha256, chats_json, max_age_days, created_at) VALUES ('agent', 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '["*"]', 90, ?)`, now); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO admin_passkeys (id, label, credential_json, created_at) VALUES ('pk-1', 'Laptop', '{}', ?)`, now); err != nil {
			t.Fatal(err)
		}
		_ = raw.Close()

		st, err := Open(ctx, dbPath)
		if err != nil {
			t.Fatalf("Open(legacy_v0_1_0_full) failed: %v", err)
		}
		defer st.Close()

		applied, err := AppliedMigrations(ctx, st.DB())
		if err != nil {
			t.Fatalf("AppliedMigrations failed: %v", err)
		}
		if len(applied) != 11 {
			t.Fatalf("applied count = %d, want 11", len(applied))
		}

		var mediaFile, urls, cursor, tokName, pkLabel string
		var maxAge, fwdScore int
		if err := st.DB().QueryRowContext(ctx, `SELECT media_filename, urls, forwarding_score FROM messages WHERE id = 'msg-2'`).Scan(&mediaFile, &urls, &fwdScore); err != nil {
			t.Fatal(err)
		}
		if err := st.DB().QueryRowContext(ctx, `SELECT max_age_days FROM allowed_chats WHERE jid = ?`, jid).Scan(&maxAge); err != nil {
			t.Fatal(err)
		}
		if err := st.DB().QueryRowContext(ctx, `SELECT gap_cursor_msg_id FROM chat_directory WHERE jid = ?`, jid).Scan(&cursor); err != nil {
			t.Fatal(err)
		}
		if err := st.DB().QueryRowContext(ctx, `SELECT name FROM api_tokens WHERE name = 'agent'`).Scan(&tokName); err != nil {
			t.Fatal(err)
		}
		if err := st.DB().QueryRowContext(ctx, `SELECT label FROM admin_passkeys WHERE id = 'pk-1'`).Scan(&pkLabel); err != nil {
			t.Fatal(err)
		}
		if mediaFile != "spec.pdf" || urls != `["https://example.com"]` || fwdScore != 2 || maxAge != -1 || cursor != "CUR-1" || tokName != "agent" || pkLabel != "Laptop" {
			t.Fatalf("unexpected preserved values: media=%q urls=%q fwd=%d maxAge=%d cursor=%q tok=%q pk=%q", mediaFile, urls, fwdScore, maxAge, cursor, tokName, pkLabel)
		}
	})

	t.Run("legacy_partial", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "legacy_partial.db")
		raw := openRawTestDB(t, dbPath)
		for _, file := range []string{"001_init.sql", "002_v2.sql"} {
			if _, err := raw.ExecContext(ctx, readEmbeddedMigration(t, file)); err != nil {
				t.Fatalf("exec %s: %v", file, err)
			}
		}
		// Simulate an interrupted old upgradeSchema() where only a subset of
		// columns in each table was added and 003/007/008 never ran.
		partialStmts := []string{
			`ALTER TABLE allowed_chats ADD COLUMN max_age_days INTEGER NOT NULL DEFAULT 0`,
			`ALTER TABLE messages ADD COLUMN media_filename TEXT`,
			`ALTER TABLE chat_directory ADD COLUMN gap_cursor_msg_id TEXT`,
		}
		for _, stmt := range partialStmts {
			if _, err := raw.ExecContext(ctx, stmt); err != nil {
				t.Fatalf("exec partial %q: %v", stmt, err)
			}
		}
		jid := "628333333333@s.whatsapp.net"
		if _, err := raw.ExecContext(ctx, `INSERT INTO allowed_chats (jid, label, max_age_days) VALUES (?, 'Partial', 15)`, jid); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO messages (id, chat_jid, ts, text, msg_type, media_filename) VALUES ('m-part', ?, ?, 'kept text', 'document', 'keep.pdf')`, jid, now); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO chat_directory (jid, name, source, updated_at, gap_cursor_msg_id) VALUES (?, 'Partial', 'contacts', ?, 'PART-CUR')`, jid, now); err != nil {
			t.Fatal(err)
		}
		_ = raw.Close()

		st, err := Open(ctx, dbPath)
		if err != nil {
			t.Fatalf("Open(legacy_partial) failed: %v", err)
		}
		defer st.Close()

		state, err := st.SchemaState(ctx)
		if err != nil || !state.OK {
			t.Fatalf("SchemaState = (%+v, %v), want OK", state, err)
		}

		var gotMedia, gotCursor string
		var gotMaxAge int
		if err := st.DB().QueryRowContext(ctx, `SELECT media_filename FROM readable_messages WHERE id = 'm-part'`).Scan(&gotMedia); err != nil {
			t.Fatalf("query readable_messages after partial upgrade: %v", err)
		}
		if err := st.DB().QueryRowContext(ctx, `SELECT max_age_days FROM allowed_chats WHERE jid = ?`, jid).Scan(&gotMaxAge); err != nil {
			t.Fatal(err)
		}
		if err := st.DB().QueryRowContext(ctx, `SELECT gap_cursor_msg_id FROM chat_directory WHERE jid = ?`, jid).Scan(&gotCursor); err != nil {
			t.Fatal(err)
		}
		if gotMedia != "keep.pdf" || gotMaxAge != 15 || gotCursor != "PART-CUR" {
			t.Fatalf("unexpected preserved data: media=%q maxAge=%d cursor=%q", gotMedia, gotMaxAge, gotCursor)
		}
	})

	t.Run("legacy_empty_migrations_table", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "legacy_empty_table.db")
		raw := openRawTestDB(t, dbPath)
		buildLegacyFullV010(t, ctx, raw)
		if _, err := raw.ExecContext(ctx, createMigrationsTableSQL); err != nil {
			t.Fatal(err)
		}
		jid := "628444444444@s.whatsapp.net"
		if _, err := raw.ExecContext(ctx, `INSERT INTO allowed_chats (jid, label) VALUES (?, 'EmptyTrack')`, jid); err != nil {
			t.Fatal(err)
		}
		_ = raw.Close()

		st, err := Open(ctx, dbPath)
		if err != nil {
			t.Fatalf("Open(legacy_empty_migrations_table) failed: %v", err)
		}
		defer st.Close()

		applied, err := AppliedMigrations(ctx, st.DB())
		if err != nil || len(applied) != 11 {
			t.Fatalf("AppliedMigrations = (%d, %v), want 11", len(applied), err)
		}
		var label string
		if err := st.DB().QueryRowContext(ctx, `SELECT label FROM allowed_chats WHERE jid = ?`, jid).Scan(&label); err != nil || label != "EmptyTrack" {
			t.Fatalf("preserved allowed_chat = (%q, %v)", label, err)
		}
	})
}

func TestMigratePendingMigrations(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "pending.db")
	db := openRawTestDB(t, dbPath)
	defer db.Close()

	all, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db, all[:3]); err != nil {
		t.Fatalf("Migrate(all[:3]) failed: %v", err)
	}

	jid := "628555555555@s.whatsapp.net"
	if _, err := db.ExecContext(ctx, `INSERT INTO allowed_chats (jid, label) VALUES (?, 'Pending Test')`, jid); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO messages (id, chat_jid, ts, text, msg_type) VALUES ('m-pend', ?, ?, 'hello', 'text')`, jid, time.Now().Unix()); err != nil {
		t.Fatal(err)
	}

	state, err := GetSchemaState(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if state.OK || state.Reason != "behind" || len(state.Pending) != 8 {
		t.Fatalf("expected behind with 8 pending migrations, got %+v", state)
	}

	if err := Migrate(ctx, db, all); err != nil {
		t.Fatalf("Migrate(all) failed: %v", err)
	}
	state, err = GetSchemaState(ctx, db)
	if err != nil || !state.OK {
		t.Fatalf("expected OK after catching up, got %+v (err=%v)", state, err)
	}

	// Simulate adding a future 012 migration on top of an already migrated DB.
	withExtra := append(append([]Migration(nil), all...), Migration{
		Version:  12,
		Name:     "012_test_tags",
		Filename: "012_test_tags.sql",
		SQL:      `CREATE TABLE chat_tags (chat_jid TEXT NOT NULL, tag TEXT NOT NULL, PRIMARY KEY (chat_jid, tag));`,
	})
	if err := Migrate(ctx, db, withExtra); err != nil {
		t.Fatalf("Migrate(withExtra) failed: %v", err)
	}

	applied, err := AppliedMigrations(ctx, db)
	if err != nil || len(applied) != 12 || applied[11].Name != "012_test_tags" {
		t.Fatalf("unexpected applied migrations: %+v (err=%v)", applied, err)
	}
	var text string
	if err := db.QueryRowContext(ctx, `SELECT text FROM readable_messages WHERE id = 'm-pend'`).Scan(&text); err != nil || text != "hello" {
		t.Fatalf("existing row lost or unreadable: (%q, %v)", text, err)
	}
}

func TestMigrateIdempotent(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "idempotent.db")

	st, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	firstApplied, err := AppliedMigrations(ctx, st.DB())
	if err != nil {
		t.Fatal(err)
	}

	list, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, st.DB(), list); err != nil {
		t.Fatalf("second Migrate failed: %v", err)
	}
	if err := st.ResetAllData(ctx); err != nil {
		t.Fatalf("ResetAllData failed: %v", err)
	}
	_ = st.Close()

	st2, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("re-Open failed: %v", err)
	}
	defer st2.Close()

	secondApplied, err := AppliedMigrations(ctx, st2.DB())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(firstApplied, secondApplied) {
		t.Fatalf("applied migrations changed across runs:\nfirst:  %+v\nsecond: %+v", firstApplied, secondApplied)
	}
}

func TestMigrateFailureRollback(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "failure.db")
	db := openRawTestDB(t, dbPath)
	defer db.Close()

	all, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	withBroken := append(append([]Migration(nil), all...),
		Migration{
			Version:  12,
			Name:     "012_broken",
			Filename: "012_broken.sql",
			SQL:      "CREATE TABLE should_rollback (id TEXT PRIMARY KEY);\nINVALID SQL STATEMENT HERE;",
		},
		Migration{
			Version:  13,
			Name:     "013_should_not_run",
			Filename: "013_should_not_run.sql",
			SQL:      "CREATE TABLE should_not_exist (id TEXT PRIMARY KEY);",
		},
	)

	err = Migrate(ctx, db, withBroken)
	if err == nil {
		t.Fatal("expected Migrate to fail on 012_broken.sql, got nil")
	}
	if !strings.Contains(err.Error(), "012_broken.sql") {
		t.Fatalf("expected error to mention 012_broken.sql, got: %v", err)
	}

	for _, tbl := range []string{"should_rollback", "should_not_exist"} {
		var count int
		if qErr := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, tbl).Scan(&count); qErr != nil {
			t.Fatal(qErr)
		}
		if count != 0 {
			t.Fatalf("table %s should not exist after rollback/stop", tbl)
		}
	}

	applied, err := AppliedMigrations(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 11 {
		t.Fatalf("applied count = %d, want 11 (012 and 013 must not be recorded)", len(applied))
	}
}

func TestFreshAndLegacySchemaConsistency(t *testing.T) {
	ctx := context.Background()

	freshPath := filepath.Join(t.TempDir(), "fresh.db")
	freshStore, err := Open(ctx, freshPath)
	if err != nil {
		t.Fatal(err)
	}
	freshSnap := captureSchemaSnapshot(t, ctx, freshStore.DB())
	_ = freshStore.Close()

	// 1. Upgraded from 001_init only
	v1Path := filepath.Join(t.TempDir(), "v1.db")
	v1Raw := openRawTestDB(t, v1Path)
	if _, err := v1Raw.ExecContext(ctx, readEmbeddedMigration(t, "001_init.sql")); err != nil {
		t.Fatal(err)
	}
	_ = v1Raw.Close()
	v1Store, err := Open(ctx, v1Path)
	if err != nil {
		t.Fatal(err)
	}
	v1Snap := captureSchemaSnapshot(t, ctx, v1Store.DB())
	_ = v1Store.Close()

	// 2. Upgraded from full pre-_migrations v0.1.0 schema
	fullPath := filepath.Join(t.TempDir(), "full.db")
	fullRaw := openRawTestDB(t, fullPath)
	buildLegacyFullV010(t, ctx, fullRaw)
	_ = fullRaw.Close()
	fullStore, err := Open(ctx, fullPath)
	if err != nil {
		t.Fatal(err)
	}
	fullSnap := captureSchemaSnapshot(t, ctx, fullStore.DB())
	_ = fullStore.Close()

	// 3. Upgraded from partial legacy schema
	partialPath := filepath.Join(t.TempDir(), "partial.db")
	partialRaw := openRawTestDB(t, partialPath)
	if _, err := partialRaw.ExecContext(ctx, readEmbeddedMigration(t, "001_init.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := partialRaw.ExecContext(ctx, readEmbeddedMigration(t, "002_v2.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := partialRaw.ExecContext(ctx, `ALTER TABLE allowed_chats ADD COLUMN max_age_days INTEGER NOT NULL DEFAULT 0`); err != nil {
		t.Fatal(err)
	}
	if _, err := partialRaw.ExecContext(ctx, `ALTER TABLE messages ADD COLUMN media_filename TEXT`); err != nil {
		t.Fatal(err)
	}
	_ = partialRaw.Close()
	partialStore, err := Open(ctx, partialPath)
	if err != nil {
		t.Fatal(err)
	}
	partialSnap := captureSchemaSnapshot(t, ctx, partialStore.DB())
	_ = partialStore.Close()

	for name, snap := range map[string]schemaSnapshot{
		"legacy_v1":      v1Snap,
		"legacy_full":    fullSnap,
		"legacy_partial": partialSnap,
	} {
		if !reflect.DeepEqual(freshSnap, snap) {
			t.Fatalf("schema mismatch between fresh DB and %s:\nfresh=%+v\n%s=%+v", name, freshSnap, name, snap)
		}
	}
}

func TestLoadMigrationsValidationAndSchemaStateNewer(t *testing.T) {
	// Numeric ordering (2 before 10)
	fsValid := fstest.MapFS{
		"010_ten.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
		"002_two.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
		"001_one.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
		"README.md":   &fstest.MapFile{Data: []byte("ignored")},
	}
	loaded, err := LoadMigrations(fsValid)
	if err != nil {
		t.Fatalf("LoadMigrations(valid) failed: %v", err)
	}
	if len(loaded) != 3 || loaded[0].Version != 1 || loaded[1].Version != 2 || loaded[2].Version != 10 {
		t.Fatalf("unexpected migration order: %+v", loaded)
	}

	// Duplicate version rejection
	fsDup := fstest.MapFS{
		"001_a.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
		"001_b.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
	}
	if _, err := LoadMigrations(fsDup); err == nil || !strings.Contains(err.Error(), "duplicate migration version") {
		t.Fatalf("expected duplicate version error, got: %v", err)
	}

	// Malformed filename rejection
	fsBad := fstest.MapFS{
		"init.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
	}
	if _, err := LoadMigrations(fsBad); err == nil || !strings.Contains(err.Error(), "invalid migration filename") {
		t.Fatalf("expected invalid filename error, got: %v", err)
	}

	// Newer database detection
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "newer.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.DB().ExecContext(ctx, `INSERT INTO _migrations (name, applied_at) VALUES ('999_future', 1)`); err != nil {
		t.Fatal(err)
	}
	state, err := st.SchemaState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if state.OK || state.Reason != "newer" || !reflect.DeepEqual(state.Unknown, []string{"999_future"}) {
		t.Fatalf("expected newer state with 999_future, got %+v", state)
	}
}
