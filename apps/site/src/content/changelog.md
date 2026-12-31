# Changelog

What changed in each reed release, newest first. Download a release from [GitHub Releases](https://github.com/Jiksi/reed/releases): every release ships the source code as a zip and tarball. Back up `data/` before you upgrade, and read any **Breaking** notes first.

## Unreleased

### MCP & API

- Changed: Record signed media downloads in the audit log under `mcp:download_media` with chat-label parameters matching `mcp:get_message_media`, while keeping HTTP logs redacted. ([#61](https://github.com/Jiksi/reed/pull/61))

### Dashboard

- Added: Hover tooltips and a request details dialog on the Audit Log page to inspect and copy full REST query parameters and formatted MCP JSON arguments. ([#59](https://github.com/Jiksi/reed/pull/59))
- Fixed: Clicking a message search result in global search or Chat Explorer now jumps directly to and highlights that message, with older/newer navigation. ([#62](https://github.com/Jiksi/reed/pull/62))
- Fixed: Prevent mobile Chat Explorer viewport overscroll from shifting the top header off-screen or exposing a bottom gap. ([#60](https://github.com/Jiksi/reed/pull/60))

## 0.7.1 (2026-12-30)

### MCP & API

- Fixed: Issue signed media download URLs under `/mcp/media/dl/{token}` (keeping `/media/dl/{token}` as an alias) so existing `/mcp/*` reverse proxies work without extra rules. ([#51](https://github.com/Jiksi/reed/pull/51))

## 0.7.0 (2026-12-30)

### MCP & API

- Added: Serve non-inline MCP and REST media downloads through short-lived HMAC-signed reed URLs (`GET /media/dl/{token}`) for both local disk and Crate storage. ([#49](https://github.com/Jiksi/reed/pull/49))

### Dashboard

- Fixed: Stabilized Whitelist & Sync table column widths across tabs and improved right-edge spacing for the Actions & Sync column. ([#47](https://github.com/Jiksi/reed/pull/47))

## 0.6.0 (2026-12-28)

### Dashboard

- Changed: Standardized margins, padding, borders, focus rings, bundled offline fonts, skeleton loaders, styled confirmation dialogs, Radix selects, and page headers across the dashboard. ([#44](https://github.com/Jiksi/reed/pull/44))

### Site

- Changed: Synchronized design tokens, bundled offline fonts, added active scroll-spy TOC highlights, and added keyboard navigation to the docs search modal. ([#44](https://github.com/Jiksi/reed/pull/44))

## 0.5.0 (2026-12-28)

### Dashboard

- Added: Global `Ctrl+K`/`⌘K` search palette for pages, whitelisted chats, and messages, plus Website and Feedback links in the sidebar. ([#42](https://github.com/Jiksi/reed/pull/42))
- Changed: Consolidated the account switcher, pause toggle, account settings, and sign out into a sidebar footer profile dropdown. ([#42](https://github.com/Jiksi/reed/pull/42))

## 0.4.0 (2026-12-22)

### Dashboard

- Added: One-click Download All Media backfill for whitelisted chats, last message previews in Chat Explorer, and 2x2 image album collages with lightbox gallery. ([#34](https://github.com/Jiksi/reed/pull/34))
- Changed: Moved Pause AI Access to the sidebar footer, hid whitelisted chats from selection tabs, combined bubble badges, and centered login card text. ([#34](https://github.com/Jiksi/reed/pull/34))

### Self-hosting

- Changed: Adds SQLite migration 011 storing encrypted media pointers for bulk media backfill; back up data/ before upgrading. ([#34](https://github.com/Jiksi/reed/pull/34))

## 0.3.0 (2026-12-22)

### Sync

- Added: Support multiple WhatsApp accounts in one reed instance with isolated sessions, per-account pause controls, and account-namespaced media storage. ([#32](https://github.com/Jiksi/reed/pull/32))

### MCP & API

- Added: Optional account filtering and disambiguation across MCP tools and GET REST endpoints, plus dynamic account-scoped bearer tokens. ([#32](https://github.com/Jiksi/reed/pull/32))
- Added: Dynamic token scopes combining chat groups and individual chats, optional group filtering on list_chats, search_messages, and list_shared_links, and in-place token scope editing. ([#31](https://github.com/Jiksi/reed/pull/31))

### Dashboard

- Added: Global account switcher, Add Account QR pairing dialog, per-account connection controls, account badges in Whitelist and Chat Explorer, and account token scopes. ([#32](https://github.com/Jiksi/reed/pull/32))
- Added: Manage chat groups, assign inline group pills on Whitelist & Sync, filter by group in Whitelist and Chat Explorer, and edit token scopes without rotating secrets. ([#31](https://github.com/Jiksi/reed/pull/31))

### Self-hosting

- Changed: Adds SQLite migration 010 for multi-account storage and per-account sessions in data/sessions/; back up data/ before upgrading. ([#32](https://github.com/Jiksi/reed/pull/32))
- Changed: Adds SQLite migration 009 for chat groups and token group scopes; back up data/ before upgrading. ([#31](https://github.com/Jiksi/reed/pull/31))

### Site

- Fixed: Prevent horizontal overflow in the landing page Developer Experience section on mobile viewports. ([#30](https://github.com/Jiksi/reed/pull/30))

## 0.2.1 (2026-12-22)

### Sync

- Fixed: Exclude group-only contacts without DM history from the whitelist directory unless explicitly whitelisted. ([#26](https://github.com/Jiksi/reed/pull/26))

### Dashboard

- Fixed: Keep the sticky top navbar visible after switching languages while scrolled down. ([#27](https://github.com/Jiksi/reed/pull/27))
- Fixed: Prevent a blank area at the bottom of mobile Chat Explorer when scrolling. ([#28](https://github.com/Jiksi/reed/pull/28))

## 0.2.0 (2026-12-18)

### Self-hosting

- Changed: SQLite schema upgrades now run through versioned migrations tracked in `_migrations`, safely adopting existing databases on startup. ([#21](https://github.com/Jiksi/reed/pull/21))

## 0.1.0 (2026-12-18)

### Sync

- Added: Link WhatsApp as a linked device by QR and index only the chats you whitelist, with gap-first on-demand history sync.
- Added: Import WhatsApp `.txt` and `.zip` chat exports into whitelisted chats.

### MCP & API

- Added: Strictly read-only MCP server over Streamable HTTP (`/mcp`) and stdio (`reed mcp`), plus a GET-only REST API.
- Added: Scoped SHA-256 bearer tokens limit each MCP or API client to the chats you choose.

### Dashboard

- Added: Admin dashboard at `/app` for status, whitelist and sync, chat explorer, MCP tokens, connectors, privacy and audit.
- Added: Passkey sign-in for the dashboard, with recovery invites from `reed owner invite`.

### Privacy & Security

- Added: Automatic redaction of card numbers, OTPs and custom keywords, an audit log, and the `reed pause` kill switch.

### Self-hosting

- Added: `docker compose up -d --build` runs the server and dashboard from a release source zip.
- Added: `GET /health` and `reed version` report the running version.

### Site

- Changed: The landing page and docs moved to their own project, `apps/site`, separate from the dashboard in `apps/app`.
