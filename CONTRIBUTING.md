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

Pull requests that introduce any WhatsApp write, send, reply, react, delete, read-receipt, presence, or group-mutation functionality will not be accepted. Every PR is automatically checked in CI via `make check-readonly`, which fails if any forbidden `whatsmeow` mutation symbols (`SendMessage`, `SendChatPresence`, `SendPresence`, `MarkRead`, `SetStatusMessage`, `RevokeMessage`, `BuildReaction`, `UpdateGroup`, `SendFBMessage`) appear anywhere in `./internal` or `./cmd`.

All AI REST endpoints must remain strictly `GET`-only and read exclusively from the `readable_messages` SQLite view through the redaction layer.

---

## Repository Structure

| Path | Purpose |
|---|---|
| `cmd/reed/` | Go CLI entrypoint (`run`, `mcp`, `tokens`, `groups`, `purge`, `pause`, `resume`, `status`) |
| `internal/api/` | Localhost-bound REST API, admin handlers, SSE events, Bearer auth, and SPA server |
| `internal/mcp/` | Streamable HTTP (`/mcp`) and `stdio` MCP server exposing 7 read-only tools |
| `internal/privacy/` | Default-deny allowlist filter, `@lid` ↔ PN resolution, and automatic redactor |
| `internal/store/` | Pure-Go SQLite + FTS5 store, audit logs, token hashes, and retention logic |
| `internal/wa/` | Read-only `whatsmeow` client, history sync manager, and event hub |
| `internal/importer/` | WhatsApp `.txt` / `.zip` export archive parser (Android & iOS) |
| `internal/mediastore/` | Local disk media store and optional Crate S3 connector |
| `migrations/` | Embedded SQLite schema migrations |
| `apps/web/` | Embedded React + TypeScript + shadcn/ui admin dashboard (`go:embed all:dist`) |
| `apps/landing/` | Project landing page deployed to `https://reed.jiksi.xyz` |
| `apps/docs/` | Documentation site deployed to `https://reed.jiksi.xyz/docs` |
| `assets/` | Brand logo and Web App screenshots |
| `deploy/` | Systemd unit and Windows backup script |

---

## Development Prerequisites

- **Go 1.26+** (`CGO_ENABLED=0` works out of the box thanks to `modernc.org/sqlite`)
- **Node.js 20+** (required if modifying `apps/web`, `apps/landing`, or `apps/docs`)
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
go vet ./...
go test -race ./...      # On Windows without CGO/gcc: go test -count=1 ./...
go build -o bin/reed ./cmd/reed

# Start the local server (http://127.0.0.1:8787)
./bin/reed run
```

### 3. Embedded Web App (`apps/web`)

Because `apps/web/dist/` is embedded into the Go binary via `go:embed`, remember to rebuild `apps/web` whenever you edit files under `apps/web/src/`:

```bash
cd apps/web
npm install
npm run dev     # Vite dev server with /api and /mcp proxied to 127.0.0.1:8787
npm run build   # Updates apps/web/dist/ for go build
```

### 4. Landing Page & Docs (`apps/landing`, `apps/docs`)

```bash
# Landing page (https://reed.jiksi.xyz)
cd apps/landing && npm install && npm run dev

# Documentation site (https://reed.jiksi.xyz/docs)
cd apps/docs && npm install && npm run dev
```

---

## Pre-PR Verification Checklist

Before submitting a pull request, run all checks from the repository root:

```bash
# 1. Verify strictly read-only invariant
make check-readonly

# 2. Go static checks, tests, and build
go vet ./...
go test -race ./...
go build ./...

# 3. Rebuild any modified frontend apps
cd apps/web && npm run build && cd ../..
cd apps/landing && npm run build && cd ../..
cd apps/docs && npm run build && cd ../..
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
