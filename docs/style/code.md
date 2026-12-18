# Code Style

Engineering conventions across `apps/server`, `apps/app`, `apps/site`, and `scripts/`.

## Go (`apps/server`)

- **Formatting & Static Checks:** Code must be formatted with `gofmt` (`gofmt -l .` prints nothing) and pass `go vet ./...` and `go test ./...`.
- **Pure-Go Builds:** Keep `CGO_ENABLED=0` compatibility (`modernc.org/sqlite`). Never introduce CGO-only dependencies.
- **Strictly Read-Only Invariant:** Never reference any of the 9 forbidden `whatsmeow` write/mutation symbols (`SendMessage`, `SendChatPresence`, `SendPresence`, `MarkRead`, `SetStatusMessage`, `RevokeMessage`, `BuildReaction`, `UpdateGroup`, `SendFBMessage`) in `apps/server/internal` or `apps/server/cmd`.
- **Privacy & Safety Boundaries:**
  - AI REST routes remain `GET`-only inside `aiGroup` (`apps/server/internal/api/server.go`).
  - Query messages exclusively through `readable_messages` or allowlist-scoped store queries (`store.Scope`).
  - Pass returned text through `privacy.Redactor` and enforce loopback-only server addresses via `ValidateListenAddr`.
- **Migrations:** Never modify applied migrations (`001_init.sql`–`008_readable_messages_per_chat_retention.sql`). Add new sequential forward-only `NNN_*.sql` files in `apps/server/migrations/` (auto-embedded via `embed.FS` and executed by `internal/store/migrate.go`). See [docs/migrations.md](../migrations.md).
- **Errors & Standard Library:** Prefer the Go standard library and wrap errors with `fmt.Errorf("...: %w", err)`. Never log raw bearer tokens, private keys, or full chat message contents.

## TypeScript (`apps/app` & `apps/site`)

- **Strict TypeScript:** Both `apps/app` and `apps/site` must pass `tsc --noEmit` and `vite build` cleanly.
- **Generated Files:** Never hand-edit generated TanStack Router files (`routeTree.gen.ts` or `.tanstack/`). Change the route files in `src/routes/` and let Vite regenerate them.
- **Match Local Conventions:** Preserve each package's import aliases (`#/*` in `apps/app` and `apps/site` `package.json`, `@/*` where configured in `tsconfig.json`), quote style, and semicolon style.

## Root Automation Scripts (`scripts/`)

- **Zero External Dependencies:** Keep `scripts/*.ts` free of third-party npm packages so they run directly with Node >= 22.18 type stripping.
- **Erasable Syntax Only:** Do not use TypeScript `enum`, `namespace`, or constructor parameter properties in `scripts/*.ts` or `apps/site/src/lib/changelog.ts`.
- **Cross-Platform:** Scripts must run identically on Windows (PowerShell/cmd) and Linux/macOS (avoid bash-only assumptions when Node `fs`/`path`/`child_process` works cleanly).

## Secrets & Test Data

- Secrets live in `.env` or encrypted storage, never in git.
- Tests and docs must use plainly synthetic names, phone numbers, JIDs, and tokens. Never commit `data/`, `config.local.yaml`, or real chat exports.
