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
| `apps/app/` | Self-hosted Admin Dashboard (`/app/*`) and `/api`, `/mcp`, `/health` proxy |
| `apps/site/` | Public landing page (`/`), documentation (`/docs/*`), and changelog (`changelog.md`) |
| `scripts/release.ts` | Release and changelog helper (`check`, `suggest`, `open`, `tag-merged`) |

---

## Development Prerequisites

- **Go 1.26+** (`CGO_ENABLED=0` works out of the box thanks to `modernc.org/sqlite`)
- **Node.js 22+ & pnpm** (Node 24+ recommended if modifying `apps/app`, `apps/site`, or `scripts/release.ts`)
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

### 3. Admin Dashboard (`apps/app`) & Website (`apps/site`)

```bash
# Admin Dashboard on http://127.0.0.1:3000/app (proxies /api, /mcp, /health to 127.0.0.1:8787)
cd apps/app
pnpm install
pnpm dev

# Landing page & documentation on http://127.0.0.1:3001
cd ../site
pnpm install
pnpm dev
```

---

## Pre-PR Verification Checklist

Run the full cross-platform gate from the repository root (requires Go, Node 22+, and pnpm):

```bash
pnpm run check
```

Or run individual steps from the repository root:

```bash
# 1. Verify strictly read-only invariant
! grep -rnE 'SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage' --include='*.go' ./apps/server/internal ./apps/server/cmd

# 2. Go static checks, tests, and build
cd apps/server && go vet ./... && go test -race ./... && go build ./... && cd ../..

# 3. Typecheck and build the Admin Dashboard
cd apps/app && pnpm run typecheck && pnpm run build && cd ../..

# 4. Typecheck, test, and build the Docs & Landing site
cd apps/site && pnpm run typecheck && pnpm test && pnpm run build && cd ../..

# 5. Verify changelog & package.json version consistency
node scripts/release.ts check
```

---

## Commit & Pull Request Guidelines

- Follow [AGENTS.md](AGENTS.md) and the style guides in [docs/style/git.md](docs/style/git.md), [docs/style/code.md](docs/style/code.md), and [docs/style/writing.md](docs/style/writing.md).
- Use clear, focused commits following [Conventional Commits](https://www.conventionalcommits.org/) (e.g., `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`).
- Open changes as a **draft PR** against `main` using `.github/pull_request_template.md`, and include unit tests for any new backend, privacy, or store behavior.
- Never commit personal WhatsApp databases (`data/`), raw bearer tokens, `.env`, or `config.local.yaml`.
- If your PR changes user-visible or self-hoster behavior, add a short bullet under `## Unreleased` in `apps/site/src/content/changelog.md` and link the PR right after opening it (see `.agents/skills/reed-changelog/SKILL.md` and `.agents/skills/reed-pr/SKILL.md`). Never bump the root `package.json` version in a feature or fix PR.
- Do not include real personal chat screenshots or phone numbers in documentation or test fixtures; use synthetic data only.

---

## Reporting Bugs & Suggesting Features

- **Security vulnerabilities:** Please do **not** open a public issue. Follow [SECURITY.md](SECURITY.md).
- **Bugs:** Open an issue on [GitHub Issues](https://github.com/Jiksi/reed/issues) with your OS, Go version, steps to reproduce, and redacted logs.
- **Feature ideas:** Check that the idea aligns with `reed`'s strictly read-only, privacy-first design and open a GitHub Issue or Discussion to propose it.
