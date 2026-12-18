import { ArrowUpRight, EyeOff, Filter, KeyRound, PauseOctagon, ShieldAlert } from "lucide-react"
import { LINKS } from "@/lib/links"

const layers = [
  {
    step: "Layer 1",
    title: "Default-Deny Ingestion Allowlist",
    description:
      "Only explicitly whitelisted groups and DMs store message payloads. Transparent @lid ↔ phone resolution and contact mention resolution keep FTS5 search accurate without storing non-whitelisted content.",
    icon: Filter,
  },
  {
    step: "Layer 2",
    title: "SQLite View Enforcement",
    description:
      "Every AI REST and MCP query reads exclusively from the readable_messages SQLite view, enforcing allowed_chats membership and per-chat or global max_age_days retention.",
    icon: ShieldAlert,
  },
  {
    step: "Layer 3",
    title: "Automatic Redaction Engine",
    description:
      "Masks credit cards ([REDACTED-CARD]), OTP codes ([REDACTED-OTP]), custom sensitive keywords, and URL secret query parameters before data leaves the server—while preserving numeric @mentions.",
    icon: EyeOff,
  },
  {
    step: "Layer 4",
    title: "Scoped SHA-256 Bearer Tokens",
    description:
      "Mint per-client tokens restricted to specific chat labels and message age limits. Raw tokens are revealed once and stored solely as SHA-256 hashes verified in constant time.",
    icon: KeyRound,
  },
  {
    step: "Layer 5",
    title: "Content-Free Audit & Kill Switch",
    description:
      "Every AI query logs metadata only (never message text). Hit Pause in the Web UI or run reed pause to halt ingestion and return HTTP 503 on AI endpoints immediately.",
    icon: PauseOctagon,
  },
]

export function SecurityLayersSection() {
  return (
    <section id="security" className="scroll-mt-20 border-b border-border/60 py-16 sm:py-24">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
          <div className="max-w-2xl">
            <span className="text-xs font-semibold uppercase tracking-wider text-primary">
              Defense in Depth
            </span>
            <h2 className="mt-2 font-brand text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
              5-Layer Privacy &amp; Security Model
            </h2>
            <p className="mt-3 text-sm leading-relaxed text-muted-foreground sm:text-base">
              Built so an AI assistant can search work or community chats without ever accessing
              private family threads, raw credentials, or send permissions.
            </p>
          </div>
          <a
            href={LINKS.docsArchitecture}
            className="inline-flex items-center gap-1.5 text-sm font-semibold text-primary hover:underline"
          >
            Read architecture docs
            <ArrowUpRight className="h-4 w-4" />
          </a>
        </div>

        <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
          {layers.map((layer) => (
            <div
              key={layer.step}
              className="flex flex-col rounded-2xl border border-border bg-card p-5 transition-colors hover:border-primary/40"
            >
              <div className="flex items-center justify-between">
                <span className="rounded-md bg-primary/10 px-2 py-0.5 font-mono text-[11px] font-semibold text-primary">
                  {layer.step}
                </span>
                <layer.icon className="h-4 w-4 text-primary" />
              </div>
              <h3 className="mt-4 font-brand text-base font-semibold text-foreground">
                {layer.title}
              </h3>
              <p className="mt-2 text-xs leading-relaxed text-muted-foreground">
                {layer.description}
              </p>
            </div>
          ))}
        </div>

        <div className="mt-8 flex flex-col justify-between gap-4 rounded-2xl border border-primary/25 bg-primary/5 p-5 sm:flex-row sm:items-center">
          <div>
            <div className="font-mono text-xs font-semibold text-primary">
              Read-Only Invariant · CI Enforced
            </div>
            <p className="mt-1 text-sm text-muted-foreground">
              Zero <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">SendMessage</code>,{" "}
              <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">MarkRead</code>,{" "}
              <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">BuildReaction</code>, or group
              mutation calls exist anywhere in <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">./internal</code> or{" "}
              <code className="rounded bg-secondary px-1.5 py-0.5 text-xs">./cmd</code>.
            </p>
          </div>
          <a
            href={LINKS.githubSecurity}
            target="_blank"
            rel="noreferrer"
            className="inline-flex shrink-0 items-center gap-1.5 rounded-lg border border-border bg-card px-3.5 py-2 text-xs font-semibold text-foreground hover:bg-secondary"
          >
            Security Policy
            <ArrowUpRight className="h-3.5 w-3.5" />
          </a>
        </div>
      </div>
    </section>
  )
}
