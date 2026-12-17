# Contributing to reed

Thank you for your interest in contributing to **reed**!

- **Website:** [https://reed.jiksi.xyz](https://reed.jiksi.xyz)
- **Documentation:** [https://reed.jiksi.xyz/docs](https://reed.jiksi.xyz/docs)
- **GitHub:** [https://github.com/Jiksi/reed](https://github.com/Jiksi/reed)
- **Code of Conduct:** [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
- **Security Policy:** [SECURITY.md](SECURITY.md)

Please read our [Code of Conduct](CODE_OF_CONDUCT.md) before participating in discussions, issues, or pull requests.

---

## Core Design Invariant: Strictly Read-Only

`reed` is **strictly read-only by construction**.

Pull requests that introduce any WhatsApp write, send, reply, react, delete, read-receipt, presence, or group-mutation functionality will not be accepted. Every PR is automatically checked in [GitHub Actions CI](.github/workflows/ci.yml), which fails if any forbidden `whatsmeow` mutation symbols (`SendMessage`, `SendChatPresence`, `SendPresence`, `MarkRead`, `SetStatusMessage`, `RevokeMessage`, `BuildReaction`, `UpdateGroup`, `SendFBMessage`) appear anywhere in `apps/server/internal` or `apps/server/cmd`.

All AI REST endpoints must remain strictly `GET`-only and read exclusively from the `readable_messages` SQLite view through the redaction layer.

---

## Repository Structure

| Path | Purpose |
|---|---|
| `apps/server/cmd/reed/` | Go CLI entrypoint (`run`, `mcp`, `tokens`, `groups`, `purge`, `pause`, `resume`, `status`) |
| `apps/server/internal/api/` | Localhost-bound REST API, admin handlers, SSE events, and Bearer auth |
| `apps/server/internal/mcp/` | Streamable HTTP (`/mcp`) and `stdio` MCP server exposing 7 read-only tools |
| `apps/server/internal/privacy/` | Default-deny allowlist filter, `@lid` ↔ PN resolution, and automatic redactor |
| `apps/server/internal/store/` | Pure-Go SQLite + FTS5 store, audit logs, token hashes, and retention logic |
| `apps/server/internal/wa/` | Read-only `whatsmeow` client, history sync manager, and event hub |
| `apps/server/internal/importer/` | WhatsApp `.txt` / `.zip` export archive parser (Android & iOS) |
| `apps/server/internal/mediastore/` | Local disk media store and optional Crate S3 connector |
| `apps/server/migrations/` | Embedded SQLite schema migrations |
| `apps/web/` | Unified TanStack Start frontend: Landing (`/`), Docs (`/docs/*`), Admin Dashboard (`/app/*`), and `/api`/`/mcp` proxy |

---

## Development Prerequisites

- **Go 1.26+** (`CGO_ENABLED=0` works out of the box thanks to `modernc.org/sqlite`)
- **Node.js 22+ & pnpm** (required if modifying `apps/web`)
- **Git**

---

## Local Development

### 1. Clone the repository

```bash
git clone https://github.com/Jiksi/reed.git
cd reed
```

### 2. Backend (Go)

```bash
# Run tests and build
cd apps/server
go vet ./...
go test -race ./...      # On Windows without CGO/gcc: go test -count=1 ./...
go build -o ../../bin/reed ./cmd/reed
cd ../..

# Start the local server (http://127.0.0.1:8787)
./bin/reed run
```

### 3. Unified Web App (`apps/web`)

```bash
cd apps/web
pnpm install
pnpm dev        # TanStack Start dev server on http://127.0.0.1:3000 (proxies /api, /mcp, /health to 127.0.0.1:8787)
pnpm build      # Production SSR/CSR build
```

---

## Pre-PR Verification Checklist

Before submitting a pull request, run all checks from the repository root:

```bash
# 1. Verify strictly read-only invariant
! grep -rnE 'SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage' --include='*.go' ./apps/server/internal ./apps/server/cmd

# 2. Go static checks, tests, and build
cd apps/server && go vet ./... && go test -race ./... && go build ./... && cd ../..

# 3. Typecheck and build the unified frontend
cd apps/web && pnpm run typecheck && pnpm run build && cd ../..
```

---

## Commit & Pull Request Guidelines

- Use clear, focused commits following [Conventional Commits](https://www.conventionalcommits.org/) (e.g., `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`).
- Keep PRs scoped to a single concern and include unit tests for any new backend, privacy, or store behavior.
- Never commit personal WhatsApp databases (`data/`), raw bearer tokens, `.env`, or `config.local.yaml`.
- Do not include real personal chat screenshots or phone numbers in documentation or test fixtures; use synthetic data only.

---

## Reporting Bugs & Suggesting Features

- **Security vulnerabilities:** Please do **not** open a public issue. Follow [SECURITY.md](SECURITY.md).
- **Bugs:** Open an issue on [GitHub Issues](https://github.com/Jiksi/reed/issues) with your OS, Go version, steps to reproduce, and redacted logs.
- **Feature ideas:** Check that the idea aligns with `reed`'s strictly read-only, privacy-first design and open a GitHub Issue or Discussion to propose it.
