export interface TocItem {
  id: string
  title: string
}

export interface DocPageMeta {
  slug: string
  title: string
  group: "Introduction" | "Guides" | "Reference"
  summary: string
  keywords: string[]
  toc: TocItem[]
}

export const DOC_GROUPS: DocPageMeta["group"][] = ["Introduction", "Guides", "Reference"]

export const DOC_PAGES: DocPageMeta[] = [
  {
    slug: "/docs",
    title: "Overview",
    group: "Introduction",
    summary:
      "Meet reed: a local, strictly read-only WhatsApp MCP server and GET-only REST API written in Go, paired with a self-hosted React + shadcn/ui dashboard.",
    keywords: ["overview", "whatsapp", "mcp", "read-only", "go", "sqlite", "fts5"],
    toc: [
      { id: "what-is-reed", title: "What is reed?" },
      { id: "why-read-only", title: "Why Strictly Read-Only?" },
      { id: "capabilities", title: "Core Capabilities" },
      { id: "tos-notice", title: "WhatsApp ToS Notice" },
    ],
  },
  {
    slug: "/docs/getting-started",
    title: "Getting Started",
    group: "Introduction",
    summary:
      "Build reed from source with zero CGO, link your WhatsApp device via QR, whitelist chats, and issue your first scoped MCP token.",
    keywords: ["install", "build", "quickstart", "go", "windows", "linux", "qr", "setup"],
    toc: [
      { id: "prerequisites", title: "Prerequisites" },
      { id: "clone-and-build", title: "Clone & Build" },
      { id: "initial-setup", title: "Run & Initial Setup" },
      { id: "next-steps", title: "Next Steps" },
    ],
  },
  {
    slug: "/docs/architecture",
    title: "Architecture & Security",
    group: "Introduction",
    summary:
      "Explore reed's read-only enforcement, 5-layer privacy model, SQLite view isolation, and prompt-injection boundaries.",
    keywords: ["architecture", "security", "layers", "readonly", "redaction", "sha256", "audit"],
    toc: [
      { id: "system-diagram", title: "System Architecture" },
      { id: "readonly-invariant", title: "Strictly Read-Only Invariant" },
      { id: "five-layers", title: "5-Layer Privacy & Security Model" },
      { id: "network-boundaries", title: "Network & Prompt-Injection Guards" },
    ],
  },
  {
    slug: "/docs/web-ui",
    title: "Web App Guide",
    group: "Guides",
    summary:
      "Walk through every screen of the React + shadcn/ui admin dashboard in apps/app (http://127.0.0.1:3000/app).",
    keywords: ["web app", "ui", "dashboard", "whitelist", "chat explorer", "screenshots"],
    toc: [
      { id: "dashboard", title: "Dashboard" },
      { id: "whitelist-sync", title: "Whitelist & Sync" },
      { id: "chat-explorer", title: "Chat Explorer & Search" },
      { id: "mcp-tokens", title: "MCP & Tokens" },
      { id: "other-pages", title: "Connectors, Privacy & Audit" },
    ],
  },
  {
    slug: "/docs/sync-and-import",
    title: "Whitelist, Sync & Import",
    group: "Guides",
    summary:
      "Manage default-deny chat allowlists, @lid↔PN resolution, gap-first On-Demand history sync, and .txt/.zip archive imports.",
    keywords: ["whitelist", "allowlist", "lid", "sync", "chunks", "gap", "import", "zip", "txt"],
    toc: [
      { id: "allowlist", title: "Default-Deny Allowlist" },
      { id: "gap-first-sync", title: "Gap-First On-Demand Sync" },
      { id: "archive-importer", title: "WhatsApp .txt / .zip Importer" },
    ],
  },
  {
    slug: "/docs/privacy",
    title: "Privacy, Redaction & Reset",
    group: "Guides",
    summary:
      "Configure automatic card/OTP/keyword redaction, mention resolution, emergency pause kill-switch, and 3-tier account reset.",
    keywords: ["privacy", "redact", "otp", "card", "mentions", "pause", "kill switch", "reset"],
    toc: [
      { id: "redaction-rules", title: "Automatic Redaction Rules" },
      { id: "mention-resolution", title: "Smart Mention Resolution" },
      { id: "kill-switch", title: "Audit Log & Emergency Kill Switch" },
      { id: "three-tier-reset", title: "3-Tier Reset Controls" },
    ],
  },
  {
    slug: "/docs/connectors",
    title: "Storage Connectors (Crate S3)",
    group: "Guides",
    summary:
      "Keep attachments locally on disk or route media to a Crate S3 bucket with pre-signed URLs and inline MCP retrieval.",
    keywords: ["storage", "media", "crate", "s3", "bucket", "attachments", "presigned"],
    toc: [
      { id: "local-storage", title: "Default Local Disk Storage" },
      { id: "crate-connector", title: "Optional Crate S3 Gateway" },
      { id: "mcp-media", title: "How MCP Serves Media" },
    ],
  },
  {
    slug: "/docs/deployment",
    title: "Deployment & Tailscale",
    group: "Guides",
    summary:
      "Run reed reliably as a systemd service, automate SQLite backups on Windows, and access it securely over Tailscale.",
    keywords: ["deploy", "systemd", "backup", "powershell", "tailscale", "ts.net", "caddy", "nginx", "docker", "homeserver"],
    toc: [
      { id: "systemd", title: "Linux systemd Service" },
      { id: "windows-backup", title: "Windows SQLite Backup" },
      { id: "tailscale", title: "Tailscale Access & Origin Guard" },
      { id: "hosting-site", title: "Hosting the Landing Page & Docs" },
      { id: "docker", title: "Docker & Docker Compose" },
    ],
  },
  {
    slug: "/docs/mcp",
    title: "MCP Integration",
    group: "Reference",
    summary:
      "Connect Claude Desktop, Cursor, or custom MCP clients via Streamable HTTP (/mcp) or stdio (reed mcp) using 7 read-only tools.",
    keywords: ["mcp", "claude", "cursor", "stdio", "http", "tools", "search_messages"],
    toc: [
      { id: "transports", title: "Streamable HTTP vs Stdio" },
      { id: "tools-catalog", title: "7 Read-Only MCP Tools" },
      { id: "boundary-instructions", title: "Prompt-Injection Boundary" },
    ],
  },
  {
    slug: "/docs/rest-api",
    title: "REST API Reference",
    group: "Reference",
    summary:
      "Complete reference for reed's strictly GET-only Bearer-authenticated HTTP endpoints and rate limits.",
    keywords: ["rest", "api", "http", "get", "endpoints", "bearer", "health", "search"],
    toc: [
      { id: "auth-and-guards", title: "Auth, GET-Only & Rate Limits" },
      { id: "endpoints", title: "Endpoints Reference" },
      { id: "examples", title: "cURL Examples" },
    ],
  },
  {
    slug: "/docs/cli",
    title: "CLI Reference",
    group: "Reference",
    summary:
      "All reed CLI subcommands and flags for running the server, managing tokens, pausing ingestion, and purging chats.",
    keywords: ["cli", "commands", "tokens", "purge", "pause", "resume", "status", "groups"],
    toc: [
      { id: "commands", title: "Subcommands Overview" },
      { id: "token-management", title: "Token Management Examples" },
      { id: "operations", title: "Operational Commands" },
    ],
  },
  {
    slug: "/docs/configuration",
    title: "Configuration (config.yaml)",
    group: "Reference",
    summary:
      "Understand one-time SQLite seeding from config.yaml, local storage files under data/, and environment variables.",
    keywords: ["config", "yaml", "sqlite", "messages.db", "session.db", "env", "REED_TOKEN"],
    toc: [
      { id: "seeding", title: "How config.yaml Seeding Works" },
      { id: "annotated-config", title: "Annotated config.yaml" },
      { id: "data-files", title: "Data Directory & Env Vars" },
    ],
  },
  {
    slug: "/docs/faq",
    title: "FAQ & Troubleshooting",
    group: "Reference",
    summary:
      "Answers to common questions about sync chunks, archive limits, reset tiers, Windows builds, and rebuilding the dashboard.",
    keywords: ["faq", "troubleshooting", "chunks", "sync all", "windows", "cgo", "reset"],
    toc: [
      { id: "sync-questions", title: "Sync & History Limits" },
      { id: "reset-questions", title: "Reset Options" },
      { id: "build-questions", title: "Build & Development" },
    ],
  },
  {
    slug: "/docs/changelog",
    title: "Changelog",
    group: "Reference",
    summary:
      "Release history, upgrade notes, and downloadable source bundles for reed.",
    keywords: ["changelog", "releases", "versions", "upgrade", "github releases"],
    toc: [
      { id: "v0.1.0", title: "v0.1.0" },
    ],
  },
]
