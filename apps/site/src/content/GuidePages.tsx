import { Callout, CodeBlock, DocTable, ScreenshotFigure, SectionHeading } from "@/components/docs/DocPrimitives"

const shotUrl = (file: string) => `${import.meta.env.BASE_URL}screenshots/${file}`

export function WebUiPage() {
  return (
    <>
      <p>
        The React + shadcn/ui Admin Dashboard lives in{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">apps/app</code> and is served
        at{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">http://127.0.0.1:3000/app</code>
        , proxying API and MCP requests to the Go backend (
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">127.0.0.1:8787</code>). It
        supports English/Indonesian switching, light/dark themes, and live Server-Sent Events (
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">/api/admin/events</code>).
      </p>

      <SectionHeading id="dashboard">Dashboard</SectionHeading>
      <p>
        Displays live WhatsApp linked-device QR pairing or online status, indexed chat/message
        metrics, 14-day MCP/API query volume, live diagnostic logs, recent backfill sync jobs, and
        the sidebar <strong className="text-foreground">Pause AI Access</strong> control.
      </p>
      <ScreenshotFigure
        lightSrc={shotUrl("dashboard-light.png")}
        darkSrc={shotUrl("dashboard-dark.png")}
        alt="reed Dashboard"
        caption="Dashboard showing live WhatsApp connection status, indexed counters, audit activity, and backfill sync history."
      />

      <SectionHeading id="whitelist-sync">Whitelist &amp; Sync</SectionHeading>
      <p>
        Curate which groups and DMs AI assistants may read. Hot-reloads without restarting, supports
        per-chat retention overrides, media download toggles, gap-first On-Demand history sync, and
        WhatsApp <code className="rounded bg-secondary px-1 py-0.5 text-xs">.txt</code> /{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">.zip</code> archive imports.
      </p>
      <ScreenshotFigure
        lightSrc={shotUrl("whitelist-light.png")}
        darkSrc={shotUrl("whitelist-dark.png")}
        alt="reed Whitelist and Sync"
        caption="Whitelist & Sync table with per-chat retention, gap detection badges, media toggles, and batch sync actions."
      />

      <SectionHeading id="chat-explorer">Chat Explorer &amp; Search</SectionHeading>
      <p>
        Inspect conversation timelines with an{" "}
        <strong className="text-foreground">AI View (Redacted) vs Raw View</strong> toggle,
        full-text FTS5 global search, type filters, pinned/edited/reaction indicators, activity
        statistics, and export to{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">JSON</code>,{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">Markdown</code>,{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">CSV</code>, or{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">TXT</code>.
      </p>
      <ScreenshotFigure
        lightSrc={shotUrl("chats-light.png")}
        darkSrc={shotUrl("chats-dark.png")}
        alt="reed Chat Explorer"
        caption="Chat Explorer displaying AI-redacted tokens ([REDACTED-OTP], [REDACTED-CARD]), Crate attachments, pins, and reactions."
      />

      <SectionHeading id="mcp-tokens">MCP &amp; Tokens</SectionHeading>
      <p>
        Mint or revoke scoped SHA-256 bearer tokens and copy ready-to-paste client configs for
        Streamable HTTP (<code className="rounded bg-secondary px-1 py-0.5 text-xs">/mcp</code>)
        and <code className="rounded bg-secondary px-1 py-0.5 text-xs">stdio</code>.
      </p>
      <ScreenshotFigure
        lightSrc={shotUrl("mcp-light.png")}
        darkSrc={shotUrl("mcp-dark.png")}
        alt="reed MCP and Tokens"
        caption="MCP & Tokens page with scoped bearer tokens, copyable JSON client config, and the 7 read-only MCP tools catalog."
      />

      <SectionHeading id="other-pages">Connectors, Privacy &amp; Audit</SectionHeading>
      <ul className="list-disc space-y-2 pl-5">
        <li>
          <strong className="text-foreground">Connectors:</strong> Configure and connection-test
          optional Crate S3 storage live without editing YAML.
        </li>
        <li>
          <strong className="text-foreground">Privacy &amp; Redaction:</strong> Edit card/OTP/keyword
          rules, test redaction output interactively, and access the 3-tier reset zone.
        </li>
        <li>
          <strong className="text-foreground">Audit Log:</strong> Filter metadata-only API &amp; MCP
          access logs by token or endpoint.
        </li>
      </ul>
    </>
  )
}

export function SyncAndImportPage() {
  return (
    <>
      <SectionHeading id="allowlist">Default-Deny Allowlist</SectionHeading>
      <p>
        By default, <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed</code> drops
        message content from any chat not explicitly checked in{" "}
        <strong className="text-foreground">Whitelist &amp; Sync</strong>. Non-whitelisted chats only
        update minimal metadata (<code className="rounded bg-secondary px-1 py-0.5 text-xs">JID</code>,
        display name, latest timestamp) in{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">chat_directory</code> so they
        appear in the UI checklist.
      </p>
      <ul className="list-disc space-y-2 pl-5">
        <li>
          <strong className="text-foreground">Transparent @lid ↔ PN Resolution:</strong> WhatsApp
          Linked IDs (<code className="rounded bg-secondary px-1 py-0.5 text-xs">@lid</code>) and
          phone JIDs (<code className="rounded bg-secondary px-1 py-0.5 text-xs">@s.whatsapp.net</code>)
          are automatically reconciled so whitelisted DMs never split across identities.
        </li>
        <li>
          <strong className="text-foreground">Auto-Whitelist Group Members:</strong> Enable globally
          or per group to automatically allow direct messages from participants of a whitelisted
          group.
        </li>
        <li>
          <strong className="text-foreground">Per-Chat Retention:</strong> Set retention per chat
          to <code className="rounded bg-secondary px-1 py-0.5 text-xs">Follow Global</code>,{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">30d</code>,{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">90d</code>,{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">180d</code>,{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">365d</code>, or{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">Permanent</code>.
        </li>
      </ul>

      <SectionHeading id="gap-first-sync">Gap-First On-Demand Sync</SectionHeading>
      <p>
        When you whitelist a chat after initial QR pairing, its newest messages may not be stored
        yet. <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed</code> tracks each
        chat&apos;s anchor message and flags missing recent history with{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">has_recent_gap</code>:
      </p>
      <DocTable
        headers={["Action", "Behavior"]}
        rows={[
          [
            <strong key="sr" className="text-foreground">Sync Recent / Sync All Recent</strong>,
            "Runs only on chats flagged with missing recent messages so you catch up immediately.",
          ],
          [
            <strong key="so" className="text-foreground">Sync Old / Sync All</strong>,
            "Queues syncable whitelisted chats (prioritizing recent gaps first), then backfills older chunks (~50 messages per chunk).",
          ],
        ]}
      />

      <SectionHeading id="archive-importer">WhatsApp .txt / .zip Importer</SectionHeading>
      <p>
        WhatsApp limits how far back a primary phone will resend history to a linked device. For
        multi-year archives, export the chat directly from WhatsApp on Android or iOS (
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">.txt</code> or{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">.zip</code>) and upload it via{" "}
        <strong className="text-foreground">Import .txt / .zip</strong> on the Whitelist &amp; Sync
        page. Duplicate message timestamps/contents are deduplicated safely.
      </p>
    </>
  )
}

export function PrivacyPage() {
  return (
    <>
      <SectionHeading id="redaction-rules">Automatic Redaction Rules</SectionHeading>
      <p>
        Before any message is returned by the REST API, MCP server, or AI View in Chat Explorer,
        Layer 3 passes text through the live redactor:
      </p>
      <ul className="list-disc space-y-2 pl-5">
        <li>
          <strong className="text-foreground">Credit Cards:</strong> Replaced with{" "}
          <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">[REDACTED-CARD]</code>.
        </li>
        <li>
          <strong className="text-foreground">OTP Codes:</strong> Replaced with{" "}
          <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">[REDACTED-OTP]</code>.
        </li>
        <li>
          <strong className="text-foreground">Sensitive Keywords:</strong> Configurable list (e.g.{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">password</code>,{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">pin</code>,{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">cvv</code>) replaced with{" "}
          <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">[REDACTED-SENSITIVE]</code>.
        </li>
        <li>
          <strong className="text-foreground">URL Secret Parameters:</strong> Query values like{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">token=</code> or{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">secret=</code> are masked.
        </li>
        <li>
          <strong className="text-foreground">Length Cap:</strong> Truncates overly long bodies at{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">max_text_len</code> (default{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">1000</code> characters).
        </li>
      </ul>

      <SectionHeading id="mention-resolution">Smart Mention Resolution</SectionHeading>
      <p>
        WhatsApp numeric <code className="rounded bg-secondary px-1 py-0.5 text-xs">@mentions</code>{" "}
        are protected from false card-number redaction and resolved from{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">@LID</code> or phone IDs into
        human-readable contact names (<code className="rounded bg-secondary px-1 py-0.5 text-xs">@Name</code>),
        updating SQLite FTS5 indexes so AI can search by mentioned person.
      </p>

      <SectionHeading id="kill-switch">Audit Log &amp; Emergency Kill Switch</SectionHeading>
      <p>
        Every AI REST or MCP access writes a metadata-only entry (timestamp, token name, endpoint,
        query params, result count, HTTP status) without storing message content. Triggering{" "}
        <strong className="text-foreground">Pause AI Access</strong> in the Web UI sidebar or running{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed pause</code> immediately
        stops WhatsApp ingestion and returns HTTP <code className="rounded bg-secondary px-1 py-0.5 text-xs">503</code>{" "}
        on AI endpoints until resumed.
      </p>

      <SectionHeading id="three-tier-reset">3-Tier Reset Controls</SectionHeading>
      <DocTable
        headers={["Reset Tier", "What Is Deleted", "What Is Preserved"]}
        rows={[
          [
            <strong key="r1" className="text-foreground">Reset WA Session Only</strong>,
            "data/session.db (so you can scan a fresh QR)",
            "All stored messages, whitelist, privacy settings, and MCP tokens",
          ],
          [
            <strong key="r2" className="text-foreground">Switch WhatsApp Account</strong>,
            "session.db, messages, chat directory, local media, and whitelist",
            "MCP tokens & privacy/redaction settings",
          ],
          [
            <strong key="r3" className="text-foreground">Full Factory Reset</strong>,
            "Everything (requires typing RESET to confirm)",
            "Nothing",
          ],
        ]}
      />
      <CodeBlock
        language="bash"
        code={`# Permanently purge a single chat from SQLite via CLI
./bin/reed purge --chat "Engineering Core"`}
      />
    </>
  )
}

export function ConnectorsPage() {
  return (
    <>
      <SectionHeading id="local-storage">Default Local Disk Storage</SectionHeading>
      <p>
        By default, <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed</code> has
        zero external storage dependencies. When media downloads are enabled globally or per chat,
        attachments are saved under{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">data/media/</code> alongside{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">data/messages.db</code>.
      </p>

      <SectionHeading id="crate-connector">Optional Crate S3 Gateway</SectionHeading>
      <p>
        Enable the <strong className="text-foreground">Crate</strong> storage connector live in{" "}
        <strong className="text-foreground">Web UI → Connectors</strong> or seed it in{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">config.yaml</code> to route
        photos, videos, documents, and audio into your S3-compatible bucket:
      </p>
      <CodeBlock
        language="yaml"
        filename="config.yaml"
        code={`connectors:
  crate:
    enabled: true
    base_url: "http://127.0.0.1:8788"
    bucket: "reed-media"
    token: ""
    prefix: "whatsapp/"
    fallback_local: true
    media_types: ["image", "video", "document", "audio"]`}
      />
      <Callout type="tip" title="Fallback Safety">
        With <code className="rounded bg-secondary px-1 py-0.5 text-xs">fallback_local: true</code>,
        if your Crate endpoint is temporarily unreachable during ingestion, reed falls back to{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">data/media/</code> so attachments
        are not lost.
      </Callout>

      <SectionHeading id="mcp-media">How MCP Serves Media</SectionHeading>
      <p>
        The <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">get_message_media</code>{" "}
        MCP tool inspects{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">/chats/&#123;chat&#125;/messages/&#123;id&#125;/media?meta=1</code>:
      </p>
      <ul className="list-disc space-y-1.5 pl-5">
        <li>
          Non-SVG <code className="rounded bg-secondary px-1 py-0.5 text-xs">image/*</code> and{" "}
          <code className="rounded bg-secondary px-1 py-0.5 text-xs">audio/*</code> attachments up to
          4 MB are returned inline as base64 MCP image/audio content alongside metadata.
        </li>
        <li>
          Videos, PDFs, Office documents, archives, and larger files return rich JSON metadata with
          a short-lived HMAC-signed <code className="rounded bg-secondary px-1 py-0.5 text-xs">download_url</code>{" "}
          proxied directly by reed (<code className="rounded bg-secondary px-1 py-0.5 text-xs">GET /mcp/media/dl/&#123;token&#125;</code>)
          for both local disk and Crate backends, keeping Crate and S3 isolated on loopback and
          working automatically behind existing <code className="rounded bg-secondary px-1 py-0.5 text-xs">/mcp/*</code> reverse proxies.
        </li>
      </ul>
    </>
  )
}

export function DeploymentPage() {
  return (
    <>
      <SectionHeading id="systemd">Linux systemd Service</SectionHeading>
      <p>
        Create an inline unit file at{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">/etc/systemd/system/reed.service</code>:
      </p>
      <CodeBlock
        language="ini"
        filename="/etc/systemd/system/reed.service"
        code={`[Unit]
Description=reed (read-only WhatsApp local API)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=/opt/reed
ExecStart=/opt/reed/reed run -config /opt/reed/config.yaml
Restart=always
RestartSec=5
UMask=0077

[Install]
WantedBy=multi-user.target`}
      />

      <SectionHeading id="windows-backup">SQLite Live Backup</SectionHeading>
      <p>
        Use <code className="rounded bg-secondary px-1 py-0.5 text-xs">sqlite3 .backup</code> for
        consistent live snapshots while the server is running:
      </p>
      <CodeBlock
        language="powershell"
        code={`sqlite3 data\\messages.db ".backup 'backups\\messages-backup.db'"`}
      />

      <SectionHeading id="tailscale">Tailscale Access &amp; Origin Guard</SectionHeading>
      <p>
        While <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed</code> refuses
        non-loopback <code className="rounded bg-secondary px-1 py-0.5 text-xs">server.listen</code>{" "}
        addresses at startup, you can securely expose it across your tailnet using{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">tailscale serve</code>:
      </p>
      <CodeBlock
        language="bash"
        code={`tailscale serve --bg 8787`}
      />
      <p>
        Both the Admin API origin guard and the{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed mcp</code> stdio client
        validate and permit same-origin{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">*.ts.net</code> MagicDNS
        hostnames, Tailscale CGNAT IPs (<code className="rounded bg-secondary px-1 py-0.5 text-xs">100.64.0.0/10</code>),
        and Tailscale IPv6 (<code className="rounded bg-secondary px-1 py-0.5 text-xs">fd7a:115c:a1e0::/48</code>).
      </p>

      <SectionHeading id="hosting-site">Hosting Site, Dashboard (/app) &amp; MCP (/mcp)</SectionHeading>
      <p>
        Build the Go backend (<code className="rounded bg-secondary px-1 py-0.5 text-xs">apps/server</code>),
        Admin Dashboard (<code className="rounded bg-secondary px-1 py-0.5 text-xs">apps/app</code>),
        and public Landing/Docs site (
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">apps/site</code>) so{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">/</code>,{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">/docs</code>,{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">/app</code>, and{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">/mcp</code> run cleanly behind
        one reverse proxy:
      </p>
      <CodeBlock
        language="bash"
        code={`# Build Go backend (./bin/reed), Dashboard (apps/app, :3000), and Site (apps/site, :3001)
cd apps/server && go build -o ../../bin/reed ./cmd/reed
cd ../app && pnpm install && pnpm run build
cd ../site && pnpm install && pnpm run build

# Run each service in its own terminal (or systemd / pm2):
# Terminal 1: ./bin/reed run
# Terminal 2: cd apps/app && pnpm start
# Terminal 3: cd apps/site && pnpm start

# Set server.public_url: "https://reed.jiksi.xyz" in config.yaml, then
# generate a one-time Passkey enrollment URL:
./bin/reed owner invite --url https://reed.jiksi.xyz`}
      />
      <p>
        Example <code className="rounded bg-secondary px-1 py-0.5 text-xs">Caddyfile</code> reverse-proxy
        configuration routing admin API &amp; MCP directly to the Go backend (
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">127.0.0.1:8787</code>),{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">/app*</code> and{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">/app-assets/*</code> to{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">apps/app</code> (
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">127.0.0.1:3000</code>), and{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">/</code> +{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">/docs*</code> to{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">apps/site</code> (
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">127.0.0.1:3001</code>):
      </p>
      <CodeBlock
        language="caddyfile"
        filename="Caddyfile"
        code={`reed.jiksi.xyz {
	encode zstd gzip

	handle /api/admin/* {
		reverse_proxy 127.0.0.1:8787 {
			flush_interval -1
		}
	}

	handle /mcp {
		reverse_proxy 127.0.0.1:8787
	}
	handle /mcp/* {
		reverse_proxy 127.0.0.1:8787
	}

	handle /health {
		reverse_proxy 127.0.0.1:8787
	}

	handle /app* {
		reverse_proxy 127.0.0.1:3000
	}
	handle /app-assets/* {
		reverse_proxy 127.0.0.1:3000
	}

	handle {
		reverse_proxy 127.0.0.1:3001
	}
}`}
      />

      <SectionHeading id="docker">Docker &amp; Docker Compose</SectionHeading>
      <p>
        Run both <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed</code> and{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed-app</code> using the root{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">docker-compose.yml</code>{" "}
        (compatible with both <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">docker-compose</code>{" "}
        v1 and <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">docker compose</code> v2). Both
        services use{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">network_mode: host</code> so the
        Go backend keeps its strict loopback-only bind (
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">127.0.0.1:8787</code>) while{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">reed-app</code> proxies{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">/api/*</code>,{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">/mcp</code>, and{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">/health</code> directly over
        localhost.
      </p>
      <CodeBlock
        language="bash"
        code={`# Optional: copy .env.example to .env to customize REED_APP_PORT or TZ
docker compose up -d --build

# Generate a one-time Passkey enrollment link
docker compose exec reed reed owner invite`}
      />
      <Callout type="tip" title="Low-RAM Hosts">
        On memory-constrained servers, build one container at a time to avoid concurrent Go and
        Vite/Node builds competing for RAM:{" "}
        <code className="rounded bg-secondary px-1 py-0.5 text-xs">
          docker compose up -d --build reed &amp;&amp; docker compose up -d --build reed-app
        </code>
        .
      </Callout>
    </>
  )
}
