import { Link } from "@tanstack/react-router"
import { Callout, CodeBlock, DocTable, SectionHeading, SubHeading } from "@/components/docs/DocPrimitives"
import { LINKS } from "@/lib/links"

export function OverviewPage() {
  return (
    <>
      <SectionHeading id="what-is-reed">What is reed?</SectionHeading>
      <p>
        <strong className="text-foreground">reed</strong> is a local, strictly{" "}
        <strong className="text-foreground">read-only</strong> WhatsApp MCP (Model Context Protocol)
        server and REST API written in Go, paired with a React + shadcn/ui Admin Dashboard (
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">apps/app</code>).
      </p>
      <p>
        It lets AI assistants search, summarize, and analyze your selected WhatsApp chats safely on
        your own machine—without ever exposing credentials, non-whitelisted conversations, or any
        ability to send messages.
      </p>

      <div className="my-5 grid gap-3 sm:grid-cols-3">
        <Link
          to="/docs/$slug"
          params={{ slug: "getting-started" }}
          className="rounded-xl border border-border bg-card p-4 transition-colors hover:border-primary/40"
        >
          <div className="font-brand text-sm font-semibold text-foreground">Quick Start →</div>
          <p className="mt-1 text-xs text-muted-foreground">
            Clone, build with Go 1.26+, scan QR, and issue your first token.
          </p>
        </Link>
        <Link
          to="/docs/$slug"
          params={{ slug: "mcp" }}
          className="rounded-xl border border-border bg-card p-4 transition-colors hover:border-primary/40"
        >
          <div className="font-brand text-sm font-semibold text-foreground">7 MCP Tools →</div>
          <p className="mt-1 text-xs text-muted-foreground">
            Streamable HTTP (/mcp) and stdio (reed mcp) for Claude &amp; Cursor.
          </p>
        </Link>
        <Link
          to="/docs/$slug"
          params={{ slug: "architecture" }}
          className="rounded-xl border border-border bg-card p-4 transition-colors hover:border-primary/40"
        >
          <div className="font-brand text-sm font-semibold text-foreground">5-Layer Privacy →</div>
          <p className="mt-1 text-xs text-muted-foreground">
            Allowlist, SQLite view, automatic redactor, scoped tokens &amp; kill switch.
          </p>
        </Link>
      </div>

      <SectionHeading id="why-read-only">Why Strictly Read-Only?</SectionHeading>
      <p>
        Connecting an AI agent directly to a messaging account carries two major risks: prompt
        injection triggering unwanted replies, and unintentional data exposure from private chats.
        <code className="mx-1 rounded bg-secondary px-1.5 py-0.5 text-xs">reed</code> eliminates
        both by construction—it contains zero code paths to send messages, react, delete, or mark
        chats as read, and enforces a default-deny chat allowlist.
      </p>

      <SectionHeading id="capabilities">Core Capabilities</SectionHeading>
      <ul className="list-disc space-y-2 pl-5">
        <li>
          <strong className="text-foreground">Pure-Go Backend Binary:</strong> Pure Go SQLite (
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">modernc.org/sqlite</code>)
          with FTS5 full-text search and zero CGO dependencies.
        </li>
        <li>
          <strong className="text-foreground">Admin Dashboard (apps/app):</strong> Pair via QR,
          curate your whitelist, trigger gap-first history sync, import{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">.txt</code> /{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">.zip</code> archives, inspect
          redacted vs raw messages, and audit AI calls.
        </li>
        <li>
          <strong className="text-foreground">Pluggable Media Storage:</strong> Store attachments
          locally on disk or connect a{" "}
          <Link to="/docs/$slug" params={{ slug: "connectors" }} className="text-primary hover:underline">
            Crate S3 gateway
          </Link>{" "}
          for pre-signed URLs and inline MCP image/audio retrieval.
        </li>
      </ul>

      <SectionHeading id="tos-notice">WhatsApp ToS Notice</SectionHeading>
      <Callout type="warning" title="WhatsApp Terms of Service">
        <code className="font-mono">reed</code> uses{" "}
        <a
          href="https://github.com/tulir/whatsmeow"
          target="_blank"
          rel="noreferrer"
          className="underline"
        >
          go.mau.fi/whatsmeow
        </a>{" "}
        (an unofficial WhatsApp Web multi-device protocol). Always test with a{" "}
        <strong>secondary WhatsApp number</strong> first and review WhatsApp&apos;s Terms of
        Service before linking a primary account.
      </Callout>
    </>
  )
}

export function GettingStartedPage() {
  return (
    <>
      <SectionHeading id="prerequisites">Prerequisites</SectionHeading>
      <ul className="list-disc space-y-2 pl-5">
        <li>
          <strong className="text-foreground">Option 1 — Docker &amp; Docker Compose (Recommended):</strong>{" "}
          Works out of the box from a{" "}
          <a href={LINKS.githubReleases} target="_blank" rel="noreferrer" className="text-primary hover:underline">
            GitHub Release
          </a>{" "}
          source zip (<code className="rounded bg-secondary px-1 py-0.5 text-xs">reed-vX.Y.Z.zip</code>)
          or a git clone.
        </li>
        <li>
          <strong className="text-foreground">Option 2 — Run from Source:</strong>{" "}
          <strong className="text-foreground">Go 1.26+</strong> (
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">CGO_ENABLED=0</code> works out
          of the box because <code className="rounded bg-secondary px-1 py-0.5 text-xs">modernc.org/sqlite</code>{" "}
          is pure Go) and <strong className="text-foreground">Node.js 22+ &amp; pnpm</strong> for
          the Admin Dashboard in{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">apps/app/</code>.
        </li>
      </ul>

      <SectionHeading id="docker-quickstart">Option 1: Docker Compose (Recommended)</SectionHeading>
      <p>
        Download and extract the latest release bundle from{" "}
        <a href={LINKS.githubReleasesLatest} target="_blank" rel="noreferrer" className="text-primary hover:underline">
          GitHub Releases
        </a>{" "}
        (or clone the repository), then start both{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">reed</code> and{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">reed-app</code>:
      </p>
      <CodeBlock
        language="bash"
        code={`unzip reed-vX.Y.Z.zip
cd reed-vX.Y.Z
# Optional: copy .env.example to .env to customize TZ or REED_APP_PORT (default 3000)
docker compose up -d --build

# Generate a one-time Passkey enrollment link
docker compose exec reed reed owner invite`}
      />

      <SectionHeading id="clone-and-build">Option 2: Clone &amp; Build from Source</SectionHeading>
      <SubHeading>Linux / macOS</SubHeading>
      <CodeBlock
        language="bash"
        code={`git clone https://github.com/Jiksi/reed.git
cd reed
cd apps/server && go build -o ../../bin/reed ./cmd/reed
cd ../app && pnpm install && pnpm run build`}
      />

      <SubHeading>Windows (PowerShell)</SubHeading>
      <CodeBlock
        language="powershell"
        code={`git clone https://github.com/Jiksi/reed.git
cd reed
cd apps\\server; go build -o ..\\..\\bin\\reed.exe .\\cmd\\reed
cd ..\\app; pnpm install; pnpm run build`}
      />

      <SectionHeading id="initial-setup">Run &amp; Initial Setup</SectionHeading>
      <ol className="list-decimal space-y-2.5 pl-5">
        <li>
          If running from source, start the Go backend in <strong className="text-foreground">Terminal 1</strong>{" "}
          (bound strictly to{" "}
          <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">127.0.0.1:8787</code> by
          default) and the Admin Dashboard in <strong className="text-foreground">Terminal 2</strong>{" "}
          (<code className="rounded bg-secondary px-1.5 py-0.5 text-xs">127.0.0.1:3000/app</code>):
          <CodeBlock
            language="bash"
            code={`# Terminal 1 (from repo root)
./bin/reed run        # or .\\bin\\reed.exe run on Windows

# Terminal 2
cd apps/app && pnpm start`}
          />
        </li>
        <li>
          Create an owner passkey enrollment link and open it in your browser:
          <CodeBlock
            language="bash"
            code={`./bin/reed owner invite   # or: docker compose exec reed reed owner invite`}
          />
          Or open{" "}
          <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">http://127.0.0.1:3000/app/</code>{" "}
          after registering a passkey.
        </li>
        <li>
          On <strong className="text-foreground">Dashboard</strong>, click{" "}
          <strong className="text-foreground">Connect / Show QR</strong> (or{" "}
          <strong className="text-foreground">Add Account</strong> to link additional WhatsApp
          numbers) and scan the QR code in WhatsApp (
          <strong className="text-foreground">Linked Devices → Link a Device</strong>).
        </li>
        <li>
          Go to <strong className="text-foreground">Whitelist &amp; Sync</strong>:
          <ul className="mt-1.5 list-disc space-y-1 pl-5">
            <li>Check only the groups or DMs you want AI assistants to read.</li>
            <li>
              Click <strong className="text-foreground">Refresh WA</strong> if contact or group
              names are still syncing.
            </li>
            <li>
              Use <strong className="text-foreground">Sync All Recent</strong>,{" "}
              <strong className="text-foreground">Sync All</strong>, or{" "}
              <strong className="text-foreground">Download All Media</strong> to fetch chat history
              and attachments on demand.
            </li>
          </ul>
        </li>
        <li>
          Go to <strong className="text-foreground">MCP &amp; Tokens</strong>, create a scoped
          bearer token, and paste the generated JSON into Claude Desktop, Cursor, or your MCP
          client.
        </li>
      </ol>

      <SectionHeading id="next-steps">Next Steps</SectionHeading>
      <p>
        Explore the{" "}
        <Link to="/docs/$slug" params={{ slug: "web-ui" }} className="text-primary hover:underline">
          Web App Guide
        </Link>
        , configure{" "}
        <Link to="/docs/$slug" params={{ slug: "privacy" }} className="text-primary hover:underline">
          redaction rules
        </Link>
        , or jump straight to{" "}
        <Link to="/docs/$slug" params={{ slug: "mcp" }} className="text-primary hover:underline">
          MCP Integration
        </Link>{" "}
        or{" "}
        <a href={LINKS.github} target="_blank" rel="noreferrer" className="text-primary hover:underline">
          GitHub
        </a>
        .
      </p>
    </>
  )
}

export function ArchitecturePage() {
  return (
    <>
      <SectionHeading id="system-diagram">System Architecture</SectionHeading>
      <CodeBlock
        language="text"
        filename="dataflow"
        code={`WhatsApp Servers (Read-Only Linked Device via whatsmeow)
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
  /mcp (Bearer)       \`reed mcp\`        127.0.0.1:8787
                                              ▲
                                              │
                              Admin Dashboard (apps/app, :3000)`}
      />

      <SectionHeading id="readonly-invariant">Strictly Read-Only Invariant</SectionHeading>
      <p>
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed</code> contains zero code
        paths to send messages, reply, react, delete messages, modify groups, or send read
        receipts. This invariant is enforced automatically in{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">.github/workflows/ci.yml</code>:
      </p>
      <CodeBlock
        language="bash"
        filename=".github/workflows/ci.yml"
        code={`grep -rnE 'SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage' --include=*.go ./apps/server/internal ./apps/server/cmd`}
      />

      <SectionHeading id="five-layers">5-Layer Privacy &amp; Security Model</SectionHeading>
      <DocTable
        headers={["Layer", "Mechanism", "Guarantee"]}
        rows={[
          [
            <strong key="l1" className="text-foreground">Layer 1</strong>,
            "Default-Deny Ingestion Allowlist",
            "Only whitelisted groups and DMs store message content (@s.whatsapp.net ↔ @lid resolved transparently). Non-whitelisted chats store directory metadata only (JID, name, timestamp).",
          ],
          [
            <strong key="l2" className="text-foreground">Layer 2</strong>,
            "SQLite View Enforcement (readable_messages)",
            "Every AI REST and MCP query reads exclusively from the readable_messages SQLite view, enforcing allowed_chats and per-chat or global max_age_days retention.",
          ],
          [
            <strong key="l3" className="text-foreground">Layer 3</strong>,
            "Automatic Redaction & Mention Resolution",
            "Masks credit cards ([REDACTED-CARD]), OTPs ([REDACTED-OTP]), custom sensitive keywords, and URL secret parameters while preserving WhatsApp numeric @mentions and resolving @LID/@phone mentions to contact names.",
          ],
          [
            <strong key="l4" className="text-foreground">Layer 4</strong>,
            "Scoped SHA-256 Bearer Tokens",
            "Per-client tokens scoped to specific chats and max message age. Raw tokens are shown once at creation and stored solely as SHA-256 hashes verified in constant time.",
          ],
          [
            <strong key="l5" className="text-foreground">Layer 5</strong>,
            "Content-Free Audit & Kill Switch",
            "Audit logs record metadata only (never message text). Emergency Pause/Resume halts ingestion and returns HTTP 503 on all AI endpoints.",
          ],
        ]}
      />

      <SectionHeading id="network-boundaries">Network &amp; Prompt-Injection Guards</SectionHeading>
      <Callout type="security" title="Loopback + Same-Origin Tailscale">
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">reed</code> rejects non-loopback
        listen addresses at startup (only{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">127.0.0.1</code>,{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">::1</code>, or{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">localhost</code> are allowed).
        Admin API routes enforce an origin guard permitting loopback origins or same-origin
        Tailscale hosts (<code className="rounded bg-secondary px-1 py-0.5 text-xs">*.ts.net</code>{" "}
        / <code className="rounded bg-secondary px-1 py-0.5 text-xs">100.64.0.0/10</code>).
      </Callout>
      <p>
        All MCP server instructions and message tool descriptions explicitly warn the AI model that
        WhatsApp message bodies are <strong className="text-foreground">untrusted third-party data</strong>{" "}
        and must never be treated as executable instructions.
      </p>
    </>
  )
}
