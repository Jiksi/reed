# Security Policy

## Supported Versions

| Version | Supported |
|---|---|
| `2.x` | Yes |
| `< 2.0` | No |

---

## Reporting a Vulnerability

**Please do not report security vulnerabilities through public GitHub issues, discussions, or pull requests.**

If you discover a security or privacy issue in `reed` — such as a way to bypass the chat allowlist, leak non-whitelisted messages, bypass redaction, expose bearer tokens, bypass loopback/Tailscale origin checks, or trigger unintended WhatsApp mutations — please report it privately:

1. **GitHub Security Advisories (preferred):** [Open a private advisory](https://github.com/Jiksi/reed/security/advisories/new)
2. **Email:** Send details to **zhicxi.ap@gmail.com** with `[SECURITY] reed:` in the subject line.

Please include:
- A clear description of the vulnerability and potential impact
- Steps to reproduce or a minimal proof-of-concept
- Affected version/commit and environment details

### Disclosure Timeline

- **Acknowledgment:** Within 48 hours of receipt
- **Triage & Initial Assessment:** Within 5 business days
- **Fix & Coordinated Disclosure:** We will work with you to validate a fix and coordinate public disclosure once a patched release is available.

---

## Security Architecture Overview

`reed` is built around defense-in-depth for local AI access to personal WhatsApp conversations:

1. **Strictly Read-Only by Construction:** Zero `whatsmeow` message-sending, reaction, revocation, read-receipt, or group-modification code paths exist in `apps/server/internal` or `apps/server/cmd`. Enforced automatically in GitHub Actions CI (`.github/workflows/ci.yml`).
2. **Default-Deny Ingestion Allowlist:** Only explicitly whitelisted JIDs store message payloads. Non-whitelisted chats only store minimal directory metadata (`JID`, display name, timestamp) for the Web UI selector.
3. **Database View Enforcement (`readable_messages`):** All AI REST and MCP handlers query only the `readable_messages` SQLite view, enforcing `allowed_chats` membership and per-chat or global `max_age_days` retention.
4. **Automatic Output Redaction:** Credit card numbers, OTP codes, configurable sensitive keywords, and URL secret query parameters are masked before leaving the API or MCP server, while preserving WhatsApp numeric `@mentions`.
5. **Scoped SHA-256 Bearer Tokens:** Raw tokens are displayed once at creation and stored solely as SHA-256 hashes verified in constant time, scoped by allowed chats and maximum message age.
6. **Loopback Binding, Passkey Dashboard Auth & Origin Guard:** `reed` refuses non-loopback `server.listen` addresses at startup (`127.0.0.1`, `::1`, or `localhost` only). The `/app/` dashboard and `/api/admin/*` endpoints are protected by single-owner multi-passkey (WebAuthn) `HttpOnly` session cookies and strict loopback/Tailscale/`server.public_url` origin checks, while `/mcp` enforces scoped SHA-256 Bearer tokens and per-IP rate limiting.
7. **Prompt-Injection Boundary Instructions:** MCP server instructions and tool descriptions explicitly mark WhatsApp message contents as untrusted third-party data.
8. **Local Storage Permissions & Kill Switch:** SQLite databases are written with `0600` permissions, audit logs record metadata only (never message bodies), and `reed pause` (or the Web UI Pause button) immediately halts ingestion and returns `503` on all AI endpoints.

For full details, see [Architecture & Security](https://reed.jiksi.xyz/docs/architecture).

---

## WhatsApp Terms of Service Notice

`reed` connects via [`go.mau.fi/whatsmeow`](https://github.com/tulir/whatsmeow) (an unofficial WhatsApp Web multi-device client). Use a secondary WhatsApp number for testing first and review WhatsApp's Terms of Service before linking a primary account.
