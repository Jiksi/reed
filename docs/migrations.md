# Database Migrations

`reed` stores its message index, allowlist, settings, tokens, passkeys, and audit log in SQLite (`data/messages.db`). Schema evolution is managed through sequential, forward-only SQL migrations.

## How It Works

1. **Embedded SQL files (`apps/server/migrations/`):**
   All `*.sql` files in `apps/server/migrations/` are embedded into the binary via `migrations.FS` (`embed.FS` in `apps/server/migrations/embed.go`).
2. **Loader (`apps/server/internal/store/migrate.go`):**
   `LoadMigrations` validates that every SQL file matches `NNN_<description>.sql` (no duplicate version numbers) and sorts them numerically by version.
3. **Runner (`Migrate` called from `store.Open`):**
   - Ensures the tracking table `_migrations (name TEXT PRIMARY KEY, applied_at INTEGER NOT NULL)` exists.
   - Adopts legacy pre-tracking databases if `_migrations` is empty and existing `reed` tables are present.
   - Executes only pending migrations in order. Each migration runs inside a transaction and inserts its `name` (filename without `.sql`) and Unix timestamp into `_migrations` atomically.
   - Stops immediately on the first error, rolls back the failed migration's transaction, and returns an error naming the failing migration file.
4. **Schema State Inspection:**
   `GetSchemaState` / `(*Store).SchemaState` compares `_migrations` against bundled files and reports whether the database is `ok`, `behind` (pending migrations), or `newer` (applied migrations unknown to the current binary).

## Creating a New Migration

1. Add a new file in `apps/server/migrations/NNN_<short_name>.sql` using the next sequential 3-digit number (for example, `009_chat_tags.sql`).
2. Keep one logical schema change per migration file.
3. Never edit or rename an already-applied migration file.
4. Prefer additive changes (`CREATE TABLE IF NOT EXISTS`, nullable columns, or columns with `DEFAULT` values).
5. Preserve `readable_messages` and the `messages_fts` triggers (`messages_ai`, `messages_ad`, `messages_au`) whenever modifying `messages` or `allowed_chats`.
6. Because `migrations.FS` uses `//go:embed *.sql`, no changes to `embed.go` or `db.go` are needed.
7. Add tests in `apps/server/internal/store/` covering both fresh initialization and upgrading an existing database with data.

## Upgrading Existing Installations

Databases created before `_migrations` existed (such as `0.1.0` installations initialized by `001_init.sql`–`003_auth.sql` and `upgradeSchema()`) are detected automatically when `_migrations` has zero rows and core `reed` tables exist:

- **Full or v1/v2 legacy schemas:** `adoptLegacySchema` inspects `sqlite_master` and `PRAGMA table_info` inside a transaction, records already-applied migrations (`001`–`008`) without re-running `001`–`003` or touching user rows, and leaves any missing migrations to run normally.
- **Interrupted partial upgrades:** If an older database contains only a subset of columns from `004`–`006`, `adoptLegacySchema` adds only the missing columns/indexes, marks that group adopted, and forces `008_readable_messages_per_chat_retention` to recreate `readable_messages`.
- **Limitation:** Legacy adoption assumes pre-`_migrations` tables match `reed`'s historical column definitions; manually altered third-party schemas or databases modified by a newer `reed` version cannot be auto-reconciled.

## Forward-Only Policy & SQLite Limitations

- **Forward-only:** `reed` does not provide automatic down/rollback migrations. Always back up `data/messages.db` before upgrading.
- **Transaction & PRAGMA rules:** SQLite rejects `PRAGMA journal_mode` inside transactions and ignores `PRAGMA foreign_keys` inside transactions. The runner hoists leading `PRAGMA journal_mode` / `PRAGMA foreign_keys` lines onto the pinned connection right before `BeginTx`.
- **Non-transactional migrations:** If a future migration requires operations SQLite cannot run inside a transaction (such as `VACUUM` or a 12-step table rebuild with `PRAGMA foreign_keys = OFF`), put `-- migrate:no-tx` as the first line of the SQL file. Prefer `PRAGMA defer_foreign_keys = ON` inside a normal transaction whenever possible.
- **No `ADD COLUMN IF NOT EXISTS`:** SQLite's `ALTER TABLE ... ADD COLUMN` does not support `IF NOT EXISTS`, which is why every migration is gated by `_migrations` and legacy databases must go through `adoptLegacySchema`.
