import { Link } from "@tanstack/react-router"
import {
  ArrowRight,
  Database,
  HardDrive,
  History,
  LayoutDashboard,
  Network,
  Wrench,
} from "lucide-react"

const features = [
  {
    title: "7 Read-Only MCP Tools",
    description:
      "Expose list_chats, search_messages, get_chat_messages, get_message_context, get_chat_stats, list_shared_links, and get_message_media over Streamable HTTP or stdio.",
    icon: Wrench,
    slug: "mcp",
    cta: "MCP Reference",
  },
  {
    title: "shadcn/ui Web App",
    description:
      "Pair via live QR, inspect redacted vs raw timelines, manage tokens, and test redaction rules in your browser.",
    icon: LayoutDashboard,
    slug: "web-ui",
    cta: "Web App Guide",
  },
  {
    title: "Gap-First Sync & .txt/.zip Import",
    description:
      "Pulls missing recent chunks first, then backfills older history on demand—plus an Android/iOS WhatsApp export importer for multi-year archives.",
    icon: History,
    slug: "sync-and-import",
    cta: "Sync & Import",
  },
  {
    title: "Pure-Go SQLite + FTS5",
    description:
      "Powered by modernc.org/sqlite with zero CGO required. Cross-compile cleanly to Linux, macOS, or Windows with full-text search and 0600 database permissions.",
    icon: Database,
    slug: "configuration",
    cta: "Storage & Config",
  },
  {
    title: "Local Disk or Crate S3 Media",
    description:
      "Store media locally on disk with zero external dependencies, or connect Crate S3 live from the UI for pre-signed attachments and inline MCP image/audio retrieval.",
    icon: HardDrive,
    slug: "connectors",
    cta: "Connectors",
  },
  {
    title: "Loopback & Tailscale Ready",
    description:
      "Rejects non-loopback server bindings at startup while safely supporting same-origin Tailscale (*.ts.net / 100.64.0.0/10) admin access and MCP client connections.",
    icon: Network,
    slug: "deployment",
    cta: "Deployment & Tailscale",
  },
]

export function FeaturesSection() {
  return (
    <section id="features" className="scroll-mt-20 border-b border-border/60 py-16 sm:py-24">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="max-w-2xl">
          <span className="text-xs font-semibold uppercase tracking-wider text-primary">
            Everything in One Place
          </span>
          <h2 className="mt-2 font-brand text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
            Built for local-first AI workflows
          </h2>
          <p className="mt-3 text-sm leading-relaxed text-muted-foreground sm:text-base">
            No third-party cloud relay holding your WhatsApp session keys—your Go server keeps
            WhatsApp and SQLite local while the web frontend stays lightweight.
          </p>
        </div>

        <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {features.map((feat) => (
            <Link
              key={feat.title}
              to="/docs/$slug"
              params={{ slug: feat.slug }}
              className="group flex flex-col justify-between rounded-2xl border border-border bg-card p-6 shadow-xs transition-all hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
            >
              <div>
                <div className="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-primary/15 bg-primary/10 text-primary">
                  <feat.icon className="h-5 w-5" />
                </div>
                <h3 className="mt-4 font-brand text-lg font-semibold text-foreground">
                  {feat.title}
                </h3>
                <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                  {feat.description}
                </p>
              </div>
              <div className="mt-5 inline-flex items-center gap-1.5 text-xs font-semibold text-primary group-hover:underline">
                <span>{feat.cta}</span>
                <ArrowRight className="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" />
              </div>
            </Link>
          ))}
        </div>
      </div>
    </section>
  )
}
