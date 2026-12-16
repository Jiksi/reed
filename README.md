# reed

A local, strictly **read-only** WhatsApp MCP server and REST API written in Go, bundled with an embedded **React + shadcn/ui Web App** in a single binary.

`reed` lets AI assistants read, search, summarize, and analyze your selected WhatsApp chats safely on your own machine — without ever exposing credentials, non-whitelisted conversations, or any ability to send messages.

> **WhatsApp ToS Notice:** `reed` uses [`go.mau.fi/whatsmeow`](https://github.com/tulir/whatsmeow) (unofficial WhatsApp Web multi-device protocol). Use a **secondary WhatsApp number** for testing first, and review WhatsApp's Terms of Service before linking a primary account.

---

## Key Features

### Strictly Read-Only by Construction
- Zero code paths to send messages, reply, react, delete messages, modify groups, or send read receipts.
- Enforced automatically by `make check-readonly` and GitHub Actions CI across `./internal` and `./cmd`.

### 5-Layer Privacy & Security Model
1. **Default-Deny Ingestion Allowlist:** Only whitelisted groups and DMs store message content (`@s.whatsapp.net` ↔ `@lid` resolved transparently). Non-whitelisted chats only record metadata (`JID`, display name, timestamp) in `chat_directory` for the Web UI checklist.
2. **SQLite View Enforcement (`readable_messages`):** Every AI REST and MCP query reads exclusively from the `readable_messages` SQLite view, enforcing `allowed_chats` and per-chat or global retention (`max_age_days`).
3. **Automatic Redaction & Smart Mention Resolution:**
   - Masks credit cards (`[REDACTED-CARD]`), OTP codes (`[REDACTED-OTP]`), configurable sensitive keywords (`[REDACTED-SENSITIVE]`), and URL secret query parameters.
   - Preserves WhatsApp numeric `@mentions` from false card-number redaction and resolves `@LID` / `@phone` mentions to real contact names (`@Name`), updating SQLite FTS5 indexes so AI can search by mentioned person.
4. **Scoped SHA-256 Bearer Tokens:** Create per-client tokens restricted to specific chats and message age limits. Raw tokens are shown once at creation and stored as SHA-256 hashes verified in constant time.
5. **Auditability & Emergency Controls:** Content-free audit log (metadata only, never message text), per-chat message purge, and an instant **Pause / Resume** kill switch that halts ingestion and returns `503` on AI endpoints.

### Embedded shadcn/ui Web App (`http://127.0.0.1:8787`)
Compiled into the single Go binary via `go:embed`:
- **Dashboard:** Live QR pairing, real-time SSE connection status, server health metrics, quick pause toggle, and live diagnostic logs.
- **Whitelist & Sync:**
  - Dynamic searchable checklist of groups and chatted DMs (hot-reloads without restarting).
  - Option to **auto-whitelist group members** globally or per group.
  - Per-chat retention (`Follow Global`, `30d`, `90d`, `180d`, `365d`, or `Permanent`) and optional local media downloads.
  - **Gap-First On-Demand History Sync:** Automatically detects if recent messages are missing (e.g. chats whitelisted after initial pairing) and pulls missing recent history first (`Sync Recent` / `Sync All Recent`), then backfills older chunks (`Sync Old` / `Sync All`).
  - **WhatsApp `.txt` / `.zip` Export Importer:** Fallback importer for years-old archives (Android & iOS formats) beyond WhatsApp's linked-device window.
- **Chat Explorer & Global Search (FTS5):** Interactive timeline with **AI View (Redacted) vs Raw View** toggle, media/link filters, activity charts & top-sender stats, and export to `JSON`, `Markdown`, `CSV`, or `TXT`.
- **MCP & Tokens:** Create/revoke scoped tokens, copy ready-to-paste configs for Streamable HTTP (`/mcp`) and `stdio`, and inspect audit activity.
- **Connectors & Storage:** Optional pluggable storage connector (**Crate** S3 gateway) configurable live in the UI or `config.yaml`. By default, `reed` stores media locally on disk with zero external dependencies; enabling Crate routes photos, videos, documents, and audio to your S3 bucket while keeping them readable by AI via MCP.
- **Privacy & Reset:** Live redaction rule editor + tester, plus 3-tier reset (`Reset WA Session Only`, `Switch WhatsApp Account`, `Factory Reset`).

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
                              Embedded Web App (React + shadcn/ui)
```

---

## Quick Start

### Prerequisites
- **Go 1.26+** (`CGO_ENABLED=0` works out of the box — `modernc.org/sqlite` is pure Go).
- **Node.js 20+** *(optional)* — prebuilt frontend assets in `web/dist/` are already included in the repo, so `go build` works without Node unless you modify files under `web/`.

### 1. Clone & Build

**Linux / macOS:**
```bash
git clone https://github.com/Jiksi/reed.git
cd reed
go build -o bin/reed ./cmd/reed
```

**Windows (PowerShell):**
```powershell
git clone https://github.com/Jiksi/reed.git
cd reed
go build -o bin\reed.exe .\cmd\reed
```

*(Optional) If you want to rebuild the frontend yourself:*
```bash
cd web && npm install && npm run build && cd ..
```

### 2. Run & Initial Setup
1. Start the server (bound strictly to `127.0.0.1:8787` by default):
   ```bash
   ./bin/reed run        # or .\bin\reed.exe run on Windows
   ```
2. Open **`http://127.0.0.1:8787`** in your browser.
3. On **Dashboard**, scan the QR code in WhatsApp (**Linked Devices → Link a Device**).
4. Go to **Whitelist & Sync**:
   - Check the groups or DMs you want AI to read.
   - Click **Refresh WA** if contact/group names haven't finished syncing yet.
   - Use **Sync All Recent** (or **Sync All**) to fetch recent/older chat history on demand.
5. Go to **MCP & Tokens**, create a scoped token, and copy the generated config into your AI client.

---

## MCP Integration

`reed` exposes **7 read-only MCP tools**:

| Tool | Required Args | Optional Args | Description |
|---|---|---|---|
| `list_chats` | — | `query`, `limit` | List whitelisted chats accessible to your token |
| `search_messages` | `query` | `chat`, `from`, `msg_type`, `since`, `until`, `limit` | Full-text FTS5 search across allowed messages (`since`/`until` accept `24h`, `7d`, `30d`, unix seconds, RFC3339, or `YYYY-MM-DD`) |
| `get_chat_messages` | `chat` | `msg_type`, `limit`, `before` | Fetch latest messages from a chat (with pagination via `before`) |
| `get_message_context` | `chat`, `message_id` | `before`, `after` | Read surrounding messages before/after a specific message ID |
| `get_chat_stats` | `chat` | — | Message counts, type breakdown, top senders, and 30-day activity summary |
| `list_shared_links` | — | `chat`, `query`, `since`, `until`, `limit` | List HTTP/HTTPS URLs shared in allowed chats |
| `get_message_media` | `chat`, `message_id` | — | Retrieve inline photos/audio (≤ 4 MB) or metadata + pre-signed URLs for videos/files (Local Disk or Crate) |

*(All MCP message responses include prompt-injection boundary instructions marking WhatsApp content as untrusted third-party data.)*

### Option A: Streamable HTTP (`/mcp`) — Recommended
Works directly when `reed run` is active:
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

### Option B: Stdio Transport (`reed mcp`)
Wraps the local REST API over `stdin`/`stdout` (also requires `reed run` running in the background):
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

---

## REST API (Read-Only `GET`)

All AI endpoints accept **only `GET`** requests and require `Authorization: Bearer <token>` (except `/health`). Non-loopback bindings are rejected at startup.

| Endpoint | Description |
|---|---|
| `GET /health` | Server & WhatsApp connection health check |
| `GET /chats` | List whitelisted chats in token scope |
| `GET /chats/{chat}/messages` | Paginated redacted messages (`msg_type`, `limit`, `before`, `after`) |
| `GET /chats/{chat}/messages/{id}/media` | Download/stream stored attachment (`?meta=1` returns JSON metadata & pre-signed URL) |
| `GET /chats/{chat}/stats` | Chat activity statistics |
| `GET /search` | Full-text search (`q`, `chat`, `from`, `msg_type`, `since`, `until`, `limit`) |
| `GET /messages/{id}/context` | Messages before/after a target message (`chat`, `before`, `after`) |
| `GET /links` | Shared URLs extracted from messages |

---

## CLI Reference

| Command | Description |
|---|---|
| `reed run [-config config.yaml]` | Start WhatsApp reader, Web UI, REST API, and MCP HTTP server (`127.0.0.1:8787`) |
| `reed mcp` | Start MCP stdio server (uses `REED_URL` and `REED_TOKEN` env vars) |
| `reed tokens new --name <name> [--chats "*"] [--max-age-days 90]` | Create a new bearer token (prints raw token once) |
| `reed tokens list` | List configured tokens |
| `reed tokens revoke --name <name>` | Revoke a token |
| `reed groups` | List joined WhatsApp groups and their JIDs |
| `reed purge --chat "<label or JID>"` | Permanently delete all stored messages for a chat |
| `reed pause` / `reed resume` | Emergency kill switch (pauses ingestion & AI API with `503`) |
| `reed status` | Print pause status, chat/message/token/audit counts |

---

## Configuration & Storage

- **`config.yaml`**: Used as the initial one-time seed into SQLite (`v2_seeded`) on first run. Subsequent changes to whitelist, tokens, retention, and redaction rules are stored dynamically in SQLite via the Web UI or CLI. Copy `config.yaml` to `config.local.yaml` (gitignored) if you keep local custom defaults.
- **Local Data (`data/`, gitignored)**:
  - `data/messages.db` — SQLite database containing messages, FTS5 index, whitelist, settings, tokens, and audit logs (`0600` permissions).
  - `data/session.db` — WhatsApp linked-device keys (`whatsmeow` session).
  - `data/media/` — Optional locally downloaded attachments (only stored if enabled globally or per chat).

---

## Development & Verification

```bash
# Verify strictly read-only invariant (0 WhatsApp send/mutation calls)
make check-readonly

# Run vet, unit tests, and build
go vet ./...
go test -race ./...
go build ./...
```

*(On Windows without `gcc`/CGO, run `go test -count=1 ./...` instead of `-race`.)*

---

## FAQ

- **What does "Sync depth / chunks" mean?**
  Each WhatsApp On-Demand history request fetches up to ~50 messages (`1 chunk`). `10 chunks` requests up to ~500 messages per chat.
- **What is the difference between `Sync All Recent` and `Sync All`?**
  - `Sync All Recent` only runs on chats flagged with missing recent messages (`has_recent_gap`) so you can catch up quickly.
  - `Sync All` queues every syncable whitelisted chat (prioritizing chats with recent gaps first, then fetching older history).
- **How far back can WhatsApp On-Demand sync go?**
  WhatsApp limits how much history your primary phone will resend to a linked device. For multi-year archives, export the chat from WhatsApp (`.txt` or `.zip`) and upload it via **Import .txt / .zip** on the **Whitelist & Sync** page.
- **What is the difference between the 3 reset options?**
  1. **Reset WA Session:** Deletes `data/session.db` so you can re-pair QR while keeping all messages, whitelist, and MCP tokens.
  2. **Switch WhatsApp Account:** Deletes `session.db`, messages, directory, media, and whitelist while preserving MCP tokens & privacy settings.
  3. **Full Factory Reset:** Wipes everything (requires typing `RESET`).
