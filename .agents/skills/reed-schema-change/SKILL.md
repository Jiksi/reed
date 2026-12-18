---
name: reed-schema-change
description: Evolve the reed SQLite schema safely. Adds numbered SQL migrations in apps/server/migrations/, updates embed.go and internal/store/db.go, preserves readable_messages and FTS5 triggers, and verifies upgrades on existing databases. Use when adding or modifying tables, columns, or indexes in apps/server.
---

# reed Schema Change

The SQLite schema lives in `apps/server/migrations/*.sql` (embedded via `apps/server/migrations/embed.go`) and `apps/server/internal/store/db.go` (`Open()` and `upgradeSchema()`).

## Rules

1. **Never edit shipped migrations:** `001_init.sql`, `002_v2.sql`, and `003_auth.sql` are already shipped. Never modify or rename them; always add a new migration or safe `ensureColumn` / `CREATE INDEX IF NOT EXISTS` upgrade.
2. **Prefer additive changes:**
   - New columns must be nullable or have a safe `DEFAULT` so existing rows and queries continue to work.
   - New tables and indexes must use `CREATE TABLE IF NOT EXISTS` / `CREATE INDEX IF NOT EXISTS` because `Open()` runs embedded migration scripts idempotently on startup.
   - Never rename or drop a column in a single release if older rows or queries depend on it; add the new column first, migrate readers/writers, and drop later if needed.
3. **Numbering:** Name new files `apps/server/migrations/NNN_<short_name>.sql` (for example `004_chat_tags.sql`), one past the highest number on `origin/main`. If `main` gained a migration while your branch was open, rebase and renumber yours so there are no duplicate numbers.
4. **Embed and wire it:**
   - Add a `//go:embed NNN_<short_name>.sql` variable in `apps/server/migrations/embed.go`.
   - Execute it in `store.Open()` in `apps/server/internal/store/db.go` (or add columns via `ensureColumn` in `upgradeSchema()`).
   - Keep `readable_messages` view (`001_init.sql`) and `messages_fts` triggers (`messages_ai`, `messages_ad`, `messages_au`) intact whenever touching `messages` or `allowed_chats`.
5. **Preserve privacy & read-only guarantees:**
   - All AI-facing queries must continue reading from `readable_messages` or joining `allowed_chats` with retention enforcement.
   - Never store raw bearer tokens or unredacted sensitive credentials in plain columns; store SHA-256 hashes where auth tokens are persisted.

## Verification

1. Add or update unit tests in `apps/server/internal/store/` covering both a fresh `:memory:` database and upgrading from existing rows.
2. Run the Go gate in `apps/server`:
   ```bash
   gofmt -l .
   go vet ./...
   go test -race ./...      # Windows without CGO: go test -count=1 ./...
   go build ./...
   ```
3. Add a user-visible changelog entry (`reed-changelog`) noting the schema migration and reminding self-hosters to back up `data/` before upgrading.
