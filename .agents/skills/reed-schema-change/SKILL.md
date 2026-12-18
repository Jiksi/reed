---
name: reed-schema-change
description: Evolve the reed SQLite schema safely. Adds numbered forward-only SQL migrations in apps/server/migrations/ (embedded via embed.FS and run by internal/store/migrate.go), preserves readable_messages and FTS5 triggers, and verifies upgrades on existing databases. Use when adding or modifying tables, columns, or indexes in apps/server.
---

# reed Schema Change

The SQLite schema lives in `apps/server/migrations/*.sql` (embedded via `migrations.FS` in `apps/server/migrations/embed.go`) and is executed incrementally by the migration runner in `apps/server/internal/store/migrate.go` (invoked from `store.Open()` in `apps/server/internal/store/db.go`).

See [docs/migrations.md](../../docs/migrations.md) for the full design, legacy adoption behavior, and SQLite limitations.

## Rules

1. **Never edit applied migrations:** Shipped migrations (`001_init.sql` through `008_readable_messages_per_chat_retention.sql` and any merged migration) are forward-only and immutable. Never modify or rename them; always add a new numbered migration.
2. **Prefer additive changes:**
   - New columns must be nullable or have a safe `DEFAULT` so existing rows and queries continue to work.
   - Use `CREATE TABLE IF NOT EXISTS` and `CREATE INDEX IF NOT EXISTS` where supported. Remember SQLite `ALTER TABLE ... ADD COLUMN` does not support `IF NOT EXISTS`.
   - Never rename or drop a column in a single release if older rows or queries depend on it; add the new column first, migrate readers/writers, and drop later if needed.
3. **Numbering & Embedding:** Name new files `apps/server/migrations/NNN_<short_name>.sql` (for example `009_chat_tags.sql`), one past the highest number on `origin/main`. `embed.go` uses `//go:embed *.sql` (`embed.FS`), so new `.sql` files are picked up automatically without editing `embed.go` or `db.go`. If `main` gained a migration while your branch was open, rebase and renumber yours so there are no duplicate numbers.
4. **Transactions & SQLite constraints:**
   - Migrations execute inside a single transaction by default and are recorded in `_migrations`.
   - Keep `readable_messages` view and `messages_fts` triggers (`messages_ai`, `messages_ad`, `messages_au`) intact whenever touching `messages` or `allowed_chats`.
   - Only add `-- migrate:no-tx` as the first line when a migration genuinely cannot run inside a transaction (such as `VACUUM` or `PRAGMA foreign_keys = OFF` table rebuilds).
5. **Preserve privacy & read-only guarantees:**
   - All AI-facing queries must continue reading from `readable_messages` or joining `allowed_chats` with retention enforcement.
   - Never store raw bearer tokens or unredacted sensitive credentials in plain columns; store SHA-256 hashes where auth tokens are persisted.

## Verification

1. Add or update unit tests in `apps/server/internal/store/` covering both a fresh database and upgrading from an existing database with rows.
2. Run the Go gate in `apps/server`:
   ```bash
   gofmt -l .
   go vet ./...
   go test -race ./...      # Windows without CGO: go test -count=1 ./...
   go build ./...
   ```
3. Add a user-visible changelog entry (`reed-changelog`) noting the schema migration and reminding self-hosters to back up `data/` before upgrading.
