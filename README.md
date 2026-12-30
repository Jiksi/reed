<div align="center">
  <a href="https://reed.jiksi.xyz">
    <img src="apps/site/public/reed-logo.svg" alt="reed logo" width="88" height="88" />
  </a>

  <h1>reed</h1>

  <p>
    <strong>A local, strictly read-only WhatsApp MCP server and GET-only REST API written in Go, paired with a React + shadcn/ui Admin Dashboard.</strong>
  </p>

  <p>
    <a href="#experimental-status">
      <img src="https://img.shields.io/badge/Status-Experimental-F59E0B?labelColor=103D33" alt="Status: Experimental" />
    </a>
    <a href="https://github.com/Jiksi/reed/actions/workflows/ci.yml">
      <img src="https://github.com/Jiksi/reed/actions/workflows/ci.yml/badge.svg" alt="CI" />
    </a>
    <a href="https://go.dev/">
      <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.26+" />
    </a>
    <a href="LICENSE">
      <img src="https://img.shields.io/badge/License-MIT-8CF5BE?labelColor=103D33" alt="MIT License" />
    </a>
    <a href="https://reed.jiksi.xyz/docs/architecture">
      <img src="https://img.shields.io/badge/Mode-Strictly%20Read--Only-103D33" alt="Strictly Read-Only" />
    </a>
    <a href="https://reed.jiksi.xyz/docs/mcp">
      <img src="https://img.shields.io/badge/MCP-Streamable%20HTTP%20%26%20Stdio-103D33" alt="MCP Support" />
    </a>
  </p>

  <p>
    <a href="https://reed.jiksi.xyz">Website</a>
    &nbsp;·&nbsp;
    <a href="https://reed.jiksi.xyz/docs">Documentation</a>
    &nbsp;·&nbsp;
    <a href="https://reed.jiksi.xyz/docs/getting-started">Quick Start</a>
    &nbsp;·&nbsp;
    <a href="https://reed.jiksi.xyz/docs/mcp">MCP Tools</a>
    &nbsp;·&nbsp;
    <a href="https://reed.jiksi.xyz/docs/changelog">Changelog</a>
    &nbsp;·&nbsp;
    <a href="https://github.com/Jiksi/reed/releases">Releases</a>
    &nbsp;·&nbsp;
    <a href="SECURITY.md">Security</a>
    &nbsp;·&nbsp;
    <a href="CONTRIBUTING.md">Contributing</a>
  </p>
</div>

---

<a id="experimental-status"></a>

> [!WARNING]
> **Experimental Software:** `reed` is currently **experimental** and under active development. APIs, CLI flags, configuration options, and database schema may change between updates, and WhatsApp history sync edge cases can occur. Back up `data/` before upgrading.

`reed` lets AI assistants read, search, summarize, and analyze your selected WhatsApp chats safely on your own machine — without ever exposing credentials, non-whitelisted conversations, or any ability to send messages.

> [!IMPORTANT]
> **WhatsApp ToS Notice:** `reed` uses [`go.mau.fi/whatsmeow`](https://github.com/tulir/whatsmeow) (unofficial WhatsApp Web multi-device protocol). Test with a **secondary WhatsApp number** first and review WhatsApp's Terms of Service before linking a primary account.

---

## Admin Dashboard Preview

The React + TanStack Start dashboard (`apps/app`) serves the Admin Dashboard (`/app/`) on `http://127.0.0.1:3000` (or `https://reed.jiksi.xyz/app/` behind a reverse proxy with Passkey login), proxying `/api/*`, `/mcp`, and `/health` to the Go backend (`127.0.0.1:8787`). The public landing page and documentation live separately in `apps/site`.

<table>
  <tr>
    <td width="50%">
      <a href="https://reed.jiksi.xyz/docs/web-ui#dashboard">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="apps/site/public/screenshots/dashboard-dark.png" />
          <source media="(prefers-color-scheme: light)" srcset="apps/site/public/screenshots/dashboard-light.png" />
          <img src="apps/site/public/screenshots/dashboard-dark.png" alt="reed Dashboard" />
        </picture>
      </a>
      <p align="center"><sub><strong>Dashboard</strong> — Live WA status, indexed stats, audit activity, and backfill sync history</sub></p>
    </td>
    <td width="50%">
      <a href="https://reed.jiksi.xyz/docs/web-ui#chat-explorer">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="apps/site/public/screenshots/chats-dark.png" />
          <source media="(prefers-color-scheme: light)" srcset="apps/site/public/screenshots/chats-light.png" />
          <img src="apps/site/public/screenshots/chats-dark.png" alt="reed Chat Explorer" />
        </picture>
      </a>
      <p align="center"><sub><strong>Chat Explorer</strong> — AI Redacted vs Raw view, FTS5 search, pins, reactions, and Crate media</sub></p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <a href="https://reed.jiksi.xyz/docs/web-ui#whitelist-sync">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="apps/site/public/screenshots/whitelist-dark.png" />
          <source media="(prefers-color-scheme: light)" srcset="apps/site/public/screenshots/whitelist-light.png" />
          <img src="apps/site/public/screenshots/whitelist-dark.png" alt="reed Whitelist & Sync" />
        </picture>
      </a>
      <p align="center"><sub><strong>Whitelist &amp; Sync</strong> — Default-deny allowlist, per-chat retention, gap-first sync, and archive import</sub></p>
    </td>
    <td width="50%">
      <a href="https://reed.jiksi.xyz/docs/web-ui#mcp-tokens">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="apps/site/public/screenshots/mcp-dark.png" />
          <source media="(prefers-color-scheme: light)" srcset="apps/site/public/screenshots/mcp-light.png" />
          <img src="apps/site/public/screenshots/mcp-dark.png" alt="reed MCP & Tokens" />
        </picture>
      </a>
      <p align="center"><sub><strong>MCP &amp; Tokens</strong> — Scoped SHA-256 bearer tokens and copy-ready HTTP/stdio configs</sub></p>
    </td>
  </tr>
</table>

---

## Key Features

- **Strictly Read-Only by Construction:** Zero code paths to send messages, reply, react, delete messages, modify groups, or send read receipts. Enforced automatically in [GitHub Actions CI](.github/workflows/ci.yml) across `apps/server/internal` and `apps/server/cmd`.
- **5-Layer Privacy & Security Model** ([Architecture Docs](https://reed.jiksi.xyz/docs/architecture)):
  1. **Default-Deny Ingestion Allowlist:** Only whitelisted groups and DMs store message content (`@s.whatsapp.net` ↔ `@lid` resolved transparently). Non-whitelisted chats only record metadata (`JID`, display name, timestamp) in `chat_directory` for the Web UI checklist.
  2. **SQLite View Enforcement (`readable_messages`):** Every AI REST and MCP query reads exclusively from the `readable_messages` SQLite view, enforcing `allowed_chats` and per-chat or global retention (`max_age_days`).
  3. **Automatic Redaction & Smart Mention Resolution:** Masks credit cards (`[REDACTED-CARD]`), OTP codes (`[REDACTED-OTP]`), configurable sensitive keywords (`[REDACTED-SENSITIVE]`), and URL secret query parameters, while preserving WhatsApp numeric `@mentions` and resolving `@LID` / `@phone` mentions to contact names (`@Name`).
  4. **Scoped SHA-256 Bearer Tokens:** Per-client tokens restricted to specific chats and message age limits. Raw tokens are shown once at creation and stored solely as SHA-256 hashes verified in constant time.
  5. **Content-Free Audit & Kill Switch:** Metadata-only audit log (never message text), per-chat message purge, and an instant **Pause / Resume** kill switch (`reed pause`) that halts ingestion and returns `503` on AI endpoints.
- **Gap-First Sync & Archive Importer** ([Sync & Import Docs](https://reed.jiksi.xyz/docs/sync-and-import)): Pulls missing recent messages first (`Sync Recent` / `Sync All Recent`), backfills older chunks on demand, and imports Android/iOS WhatsApp `.txt` / `.zip` exports for multi-year archives.
- **Pluggable Storage Connectors** ([Connectors Docs](https://reed.jiksi.xyz/docs/connectors)): Store media locally on disk by default (`data/media/`), or route photos, videos, documents, and audio to an optional **Crate S3** gateway with pre-signed URLs and inline MCP retrieval.
- **Loopback & Tailscale Ready** ([Deployment Docs](https://reed.jiksi.xyz/docs/deployment)): Refuses non-loopback `server.listen` bindings at startup while supporting same-origin Tailscale (`*.ts.net` / `100.64.0.0/10`) admin access and MCP clients.

---

## Architecture

```text
WhatsApp Servers (Read-Only Linked Device via whatsmeow)
        │
        ▼
[Layer 1: Allowlist Filter + @lid↔PN Resolver + Mention Resolver]
        │  (Non-whitelisted content dropped; metadata-only directory saved)
        ▼
  SQLite + FTS5 (data/messages.db)
        │
        ▼
[Layer 2: readable_messages View (allowed_chats + retention)]
        │
        ▼
[Layer 3: Redactor (Card / OTP / Keywords / URL Tokens + Truncate)]
        │
        ├──────────────────┬──────────────────┐
        ▼                  ▼                  ▼
  Streamable HTTP     Stdio MCP         GET-Only REST API
  /mcp (Bearer)       `reed mcp`        127.0.0.1:8787
                                              ▲
                                              │
                        Admin Dashboard (`apps/app`, :3000)
```

---

## Quick Start

> Full walkthrough: **[Getting Started Guide →](https://reed.jiksi.xyz/docs/getting-started)**

### Option 1: Download a Release + Docker Compose (Recommended)

Every versioned release on [GitHub Releases](https://github.com/Jiksi/reed/releases) ships a self-hosting source bundle (`reed-vX.Y.Z.zip`) containing only the Go server (`apps/server`), Admin Dashboard (`apps/app`), and `docker-compose.yml` (without the marketing site/docs):

```bash
# Download and extract the latest release, then build & start with Docker Compose
unzip reed-vX.Y.Z.zip
cd reed-vX.Y.Z
# Optional: copy .env.example to .env to customize TZ or REED_APP_PORT (default 3000)
docker compose up -d --build

# Generate a one-time Passkey enrollment link and open it in your browser
docker compose exec reed reed owner invite
```

Then open the printed `/app/invite/<token>` link (or `http://127.0.0.1:3000/app/`) to register your first Passkey and link your WhatsApp account.

### Option 2: Run from Source

#### Prerequisites

- **Go 1.26+** (`CGO_ENABLED=0` works out of the box — `modernc.org/sqlite` is pure Go).
- **Node.js 22+ & pnpm** — required for running and building the `apps/app` dashboard (`http://127.0.0.1:3000/app`).

#### 1. Clone & Build

**Linux / macOS:**
```bash
git clone https://github.com/Jiksi/reed.git
cd reed
cd apps/server && go build -o ../../bin/reed ./cmd/reed
cd ../app && pnpm install && pnpm run build
```

**Windows (PowerShell):**
```powershell
git clone https://github.com/Jiksi/reed.git
cd reed
cd apps\server; go build -o ..\..\bin\reed.exe .\cmd\reed
cd ..\app; pnpm install; pnpm run build
```

#### Docker Compose (From Repo Checkout)

`reed` includes a `docker-compose.yml` (`network_mode: host` so the Go backend remains strictly bound to `127.0.0.1:8787` while `reed-app` proxies `/api/*`, `/mcp`, and `/health` to it):

```bash
# Optional: create .env from .env.example to override TZ or REED_APP_PORT (e.g. REED_APP_PORT=8081)
docker compose up -d --build
docker compose exec reed reed owner invite
```

#### 2. Run & Initial Setup

1. In **Terminal 1**, start the Go backend from the repo root (bound strictly to `127.0.0.1:8787` by default):
   ```bash
   ./bin/reed run        # or .\bin\reed.exe run on Windows
   ```
2. In **Terminal 2**, start the Admin Dashboard (`http://127.0.0.1:3000/app`):
   ```bash
   cd apps/app && pnpm start   # or `pnpm run dev:app` from repo root for dev mode
   ```
3. Generate a one-time owner enrollment link and register your first Passkey:
   ```bash
   ./bin/reed owner invite     # or `docker compose exec reed reed owner invite` in Docker
   ```
4. Open the printed `/app/invite/<token>` link in your browser (or visit **`http://127.0.0.1:3000/app/`** after registering).
5. On **Dashboard**, click **Connect / Show QR** (or **Add Account** to link additional WhatsApp numbers) and scan the QR code in WhatsApp (**Linked Devices → Link a Device**).
6. Go to **Whitelist & Sync**, select the groups/DMs you want AI to read, click **Refresh WA** if names are still syncing, and run **Sync All Recent** (or **Sync All** / **Download All Media**).
7. Go to **MCP & Tokens**, create a scoped token, and paste the generated config into your AI client.

---

## MCP Integration

`reed` exposes **7 read-only MCP tools** ([MCP Docs →](https://reed.jiksi.xyz/docs/mcp)):

| Tool | Required Args | Optional Args | Description |
|---|---|---|---|
| `list_chats` | — | `query`, `limit` | List whitelisted chats accessible to your token |
| `search_messages` | `query` | `chat`, `from`, `msg_type`, `since`, `until`, `limit` | Full-text FTS5 search across allowed messages (`24h`, `7d`, `30d`, unix, RFC3339, `YYYY-MM-DD`) |
| `get_chat_messages` | `chat` | `msg_type`, `limit`, `before` | Fetch latest messages from a chat (paginated via `before`) |
| `get_message_context` | `chat`, `message_id` | `before`, `after` | Read surrounding messages before/after a specific message ID |
| `get_chat_stats` | `chat` | — | Message counts, type breakdown, top senders, and daily summary |
| `list_shared_links` | — | `chat`, `query`, `since`, `until`, `limit` | List HTTP/HTTPS URLs shared in allowed chats |
| `get_message_media` | `chat`, `message_id` | `account` | Retrieve inline photos/audio (≤ 4 MB) or metadata + short-lived signed `reed` download URLs for videos/files |

*(All MCP message responses include prompt-injection boundary instructions marking WhatsApp content as untrusted third-party data.)*

<details>
<summary><strong>Option A: Streamable HTTP (<code>/mcp</code>) — Recommended</strong></summary>

```json
{
  "mcpServers": {
    "reed": {
      "url": "http://127.0.0.1:8787/mcp",
      "headers": {
        "Authorization": "Bearer <your-raw-token>"
      }
    }
  }
}
```

</details>

<details>
<summary><strong>Option B: Stdio Transport (<code>reed mcp</code>)</strong></summary>

```json
{
  "mcpServers": {
    "reed": {
      "command": "/path/to/bin/reed",
      "args": ["mcp"],
      "env": {
        "REED_URL": "http://127.0.0.1:8787",
        "REED_TOKEN": "<your-raw-token>"
      }
    }
  }
}
```

</details>

---

## REST API & CLI Overview

All AI REST endpoints accept **only `GET`** requests and require `Authorization: Bearer <token>` (except `/health`). Full specs are in the **[REST API Docs](https://reed.jiksi.xyz/docs/rest-api)** and **[CLI Docs](https://reed.jiksi.xyz/docs/cli)**.

| REST Endpoint | Description |
|---|---|
| `GET /health` | Server & WhatsApp connection health check |
| `GET /chats` | List whitelisted chats in token scope |
| `GET /chats/{chat}/messages` | Paginated redacted messages (`msg_type`, `limit`, `before`, `after`) |
| `GET /chats/{chat}/messages/{id}/media` | Stream attachment (`?meta=1` returns metadata & Crate pre-signed URL) |
| `GET /chats/{chat}/stats` | Chat activity statistics |
| `GET /search` | Full-text FTS5 search (`q`, `chat`, `from`, `msg_type`, `since`, `until`, `limit`) |
| `GET /messages/{id}/context` | Messages before/after a target message (`chat`, `before`, `after`) |
| `GET /links` | Shared URLs extracted from messages |

| CLI Command | Description |
|---|---|
| `reed run [-config config.yaml]` | Start WhatsApp reader, Admin REST API, and MCP HTTP server (`127.0.0.1:8787`) |
| `reed mcp` | Start MCP stdio server (uses `REED_URL` and `REED_TOKEN` env vars) |
| `reed owner invite [--url <public_url>]` | Create a one-time Passkey enrollment / recovery link (`/app/invite/<token>`) |
| `reed owner passkeys / revoke / logout-all` | List/revoke registered owner passkeys or clear active dashboard sessions |
| `reed tokens new --name <name> [--chats "*"] [--max-age 90]` | Create a new bearer token (prints raw token once) |
| `reed tokens list` / `revoke --name <name>` | List or revoke configured tokens |
| `reed groups` | List joined WhatsApp groups and their JIDs |
| `reed purge --chat "<label or JID>"` | Permanently delete all stored messages for a chat |
| `reed pause` / `reed resume` | Emergency kill switch (pauses ingestion & AI API with `503`) |
| `reed status` | Print pause status and chat/message/token/audit counts |
| `reed version` | Print the `reed` build version (`-v` / `--version`) |

---

## Project Structure

```text
reed/
├── apps/
│   ├── server/           # Go backend, CLI (cmd/reed), internal packages, migrations, Dockerfile
│   │   ├── cmd/reed/     # Go CLI entrypoint
│   │   ├── internal/     # API, MCP, privacy, store, importer, mediastore, version, and WA packages
│   │   ├── migrations/   # Embedded SQLite migrations
│   │   └── Dockerfile    # Multi-stage Go -> Alpine image (stamps version from package.json)
│   ├── app/              # Self-hosted Admin Dashboard (TanStack Start, /app/*) + Dockerfile
│   └── site/             # Landing page (/), Documentation (/docs/*), and Changelog + Dockerfile
├── scripts/
│   └── release.ts        # Release & changelog helper (suggest, open, tag-merged, check, notes)
├── package.json          # Single source of truth for the release version
├── docker-compose.yml    # Host-networked Compose stack (v1 & v2 compatible)
├── config.yaml           # Initial one-time SQLite seed configuration
├── CODE_OF_CONDUCT.md    # Contributor Covenant v2.1
├── CONTRIBUTING.md       # Contribution guidelines & read-only invariant
├── LICENSE               # MIT License
└── SECURITY.md           # Vulnerability reporting & security model
```

---

## Development & Verification

```bash
# Verify strictly read-only invariant (0 WhatsApp send/mutation calls)
! grep -rnE 'SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage' --include='*.go' ./apps/server/internal ./apps/server/cmd

# Run vet, unit tests, and build
cd apps/server
go vet ./...
go test -race ./...       # On Windows without gcc/CGO: go test -count=1 ./...
go build ./...

# Build Admin Dashboard (apps/app/dist/)
cd ../app
pnpm install && pnpm run typecheck && pnpm run build

# Build & test Landing + Docs site (apps/site/dist/)
cd ../site
pnpm install && pnpm run typecheck && pnpm test && pnpm run build

# Verify changelog and root package.json agree
cd ../..
node scripts/release.ts check
```

---

## Community, Security & License

- **Website:** [reed.jiksi.xyz](https://reed.jiksi.xyz)
- **Documentation:** [reed.jiksi.xyz/docs](https://reed.jiksi.xyz/docs)
- **Contributing:** See [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.
- **Code of Conduct:** Participation is governed by [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
- **Security:** Please report vulnerabilities privately via [SECURITY.md](SECURITY.md).
- **License:** Released under the [MIT License](LICENSE).
