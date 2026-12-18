import { useState } from "react"
import { Link } from "@tanstack/react-router"
import { ArrowRight, BookOpen, Check, Copy, Download, FlaskConical, Lock, ShieldCheck, Terminal } from "lucide-react"
import { GithubIcon } from "@/components/ReedLogo"
import { LINKS } from "@/lib/links"

const INSTALL_CMD = "git clone https://github.com/Jiksi/reed.git && cd reed && docker compose up -d --build"

const SCREENSHOTS = [
  {
    id: "dashboard",
    label: "Dashboard",
    lightSrc: "/screenshots/dashboard-light.png",
    darkSrc: "/screenshots/dashboard-dark.png",
    caption: "Live WhatsApp linked-device status, indexed stats, audit activity, and backfill sync progress.",
  },
  {
    id: "chats",
    label: "Chat Explorer",
    lightSrc: "/screenshots/chats-light.png",
    darkSrc: "/screenshots/chats-dark.png",
    caption: "Full-text FTS5 timeline with AI Redacted vs Raw view, reactions, pins, and Crate media previews.",
  },
  {
    id: "whitelist",
    label: "Whitelist & Sync",
    lightSrc: "/screenshots/whitelist-light.png",
    darkSrc: "/screenshots/whitelist-dark.png",
    caption: "Default-deny allowlist with per-chat retention, gap-first history sync, and .txt/.zip archive import.",
  },
  {
    id: "mcp",
    label: "MCP & Tokens",
    lightSrc: "/screenshots/mcp-light.png",
    darkSrc: "/screenshots/mcp-dark.png",
    caption: "Scoped SHA-256 bearer tokens and ready-to-copy Streamable HTTP (/mcp) & stdio configs.",
  },
] as const

export function HeroSection() {
  const [copied, setCopied] = useState(false)
  const [activeShot, setActiveShot] = useState<(typeof SCREENSHOTS)[number]["id"]>("dashboard")

  const currentShot = SCREENSHOTS.find((s) => s.id === activeShot) ?? SCREENSHOTS[0]

  const copyInstall = async () => {
    try {
      await navigator.clipboard.writeText(INSTALL_CMD)
      setCopied(true)
      setTimeout(() => setCopied(false), 1800)
    } catch {
      // ignore clipboard errors
    }
  }

  return (
    <section className="relative overflow-hidden border-b border-border/60 pt-14 pb-16 sm:pt-20 sm:pb-24">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 -top-24 mx-auto h-96 max-w-4xl rounded-full bg-[#8CF5BE]/15 blur-3xl dark:bg-[#8CF5BE]/10"
      />

      <div className="relative mx-auto max-w-6xl px-4 sm:px-6">
        <div className="mx-auto max-w-3xl text-center">
          <div className="flex flex-wrap items-center justify-center gap-2">
            <span className="inline-flex items-center gap-1.5 rounded-full border border-amber-500/35 bg-amber-500/10 px-3 py-1 text-xs font-medium text-amber-700 dark:text-amber-300">
              <FlaskConical className="h-3.5 w-3.5" />
              Experimental · Active Development
            </span>
            <div className="inline-flex items-center gap-2 rounded-full border border-primary/25 bg-primary/10 px-3.5 py-1 text-xs font-medium text-primary">
              <ShieldCheck className="h-3.5 w-3.5" />
              Strictly Read-Only by Construction · Go + TanStack Start
            </div>
          </div>

          <h1 className="mt-6 font-brand text-4xl font-bold tracking-tight text-foreground sm:text-5xl lg:text-6xl">
            Let AI read your WhatsApp{" "}
            <span className="text-[#103D33] underline decoration-[#8CF5BE] decoration-4 underline-offset-4 dark:text-[#8CF5BE] dark:decoration-[#8CF5BE]/50">
              safely on localhost
            </span>
          </h1>

          <p className="mt-5 text-base leading-relaxed text-muted-foreground sm:text-lg">
            <strong className="font-semibold text-foreground">reed</strong> is a local, strictly
            read-only WhatsApp MCP server and <code className="rounded bg-secondary px-1.5 py-0.5 text-sm">GET</code>-only
            REST API in Go—paired with a React + shadcn/ui dashboard, SQLite FTS5 search,
            automatic PII redaction, and scoped bearer tokens.
          </p>

          <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
            <Link
              to="/docs/$slug"
              params={{ slug: "getting-started" }}
              className="inline-flex h-11 items-center gap-2 rounded-xl bg-primary px-5 text-sm font-semibold text-primary-foreground shadow-sm transition-all hover:opacity-90"
            >
              <BookOpen className="h-4 w-4" />
              Read the Docs
              <ArrowRight className="h-4 w-4" />
            </Link>

            <a
              href={LINKS.githubReleasesLatest}
              target="_blank"
              rel="noreferrer"
              className="inline-flex h-11 items-center gap-2 rounded-xl border border-primary/30 bg-primary/10 px-5 text-sm font-semibold text-primary transition-colors hover:bg-primary/15"
            >
              <Download className="h-4 w-4" />
              Download Latest Release
            </a>

            <a
              href={LINKS.github}
              target="_blank"
              rel="noreferrer"
              className="inline-flex h-11 items-center gap-2 rounded-xl border border-border bg-card px-5 text-sm font-semibold text-foreground transition-colors hover:bg-secondary"
            >
              <GithubIcon className="h-4 w-4" />
              View on GitHub
            </a>
          </div>

          <div className="mx-auto mt-6 max-w-2xl">
            <div className="flex items-center justify-between gap-2 rounded-xl border border-border bg-card/90 px-3.5 py-2.5 text-left shadow-sm">
              <div className="flex min-w-0 items-center gap-2.5">
                <Terminal className="h-4 w-4 shrink-0 text-primary" />
                <code className="truncate text-xs text-muted-foreground sm:text-sm">
                  {INSTALL_CMD}
                </code>
              </div>
              <button
                type="button"
                onClick={copyInstall}
                className="inline-flex shrink-0 items-center gap-1 rounded-lg border border-border bg-secondary/80 px-2.5 py-1 text-xs font-medium text-foreground transition-colors hover:bg-secondary"
              >
                {copied ? <Check className="h-3.5 w-3.5 text-primary" /> : <Copy className="h-3.5 w-3.5" />}
                {copied ? "Copied" : "Copy"}
              </button>
            </div>
            <p className="mt-2 text-xs text-muted-foreground">
              Requires Docker (or Go 1.26+ and Node 22+ to run from source). Pinned versions ship as source zips on{" "}
              <a href={LINKS.githubReleases} target="_blank" rel="noreferrer" className="underline hover:text-foreground">
                GitHub Releases
              </a>
              . Experimental software — APIs &amp; sync behavior may change; test with a secondary WhatsApp number first.
            </p>
          </div>
        </div>

        <div id="preview" className="mt-14 scroll-mt-24">
          <div className="mb-4 flex flex-wrap items-center justify-center gap-2">
            {SCREENSHOTS.map((shot) => {
              const active = shot.id === activeShot
              return (
                <button
                  key={shot.id}
                  type="button"
                  onClick={() => setActiveShot(shot.id)}
                  className={
                    active
                      ? "rounded-lg bg-primary px-3.5 py-1.5 text-xs font-semibold text-primary-foreground shadow-sm"
                      : "rounded-lg border border-border bg-card px-3.5 py-1.5 text-xs font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                  }
                >
                  {shot.label}
                </button>
              )
            })}
          </div>

          <div className="overflow-hidden rounded-2xl border border-border bg-card shadow-2xl">
            <div className="flex items-center justify-between border-b border-border bg-secondary/60 px-4 py-2.5">
              <div className="flex items-center gap-1.5">
                <span className="h-2.5 w-2.5 rounded-full bg-rose-500/70" />
                <span className="h-2.5 w-2.5 rounded-full bg-amber-500/70" />
                <span className="h-2.5 w-2.5 rounded-full bg-emerald-500/70" />
              </div>
              <span className="inline-flex items-center gap-1.5 rounded-md border border-border bg-background/80 px-3 py-1 text-[11px] text-muted-foreground">
                <Lock className="h-3 w-3 text-primary" />
                <span>127.0.0.1:3000/app</span>
              </span>
              <Link
                to="/docs/$slug"
                params={{ slug: "web-ui" }}
                className="text-[11px] font-medium text-primary hover:underline"
              >
                Web App Guide →
              </Link>
            </div>

            <div className="bg-background">
              <img
                src={currentShot.lightSrc}
                alt={`reed Web App — ${currentShot.label}`}
                className="block w-full object-cover dark:hidden"
              />
              <img
                src={currentShot.darkSrc}
                alt={`reed Web App — ${currentShot.label}`}
                className="hidden w-full object-cover dark:block"
              />
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2 border-t border-border bg-card px-4 py-2.5 text-xs text-muted-foreground">
              <span>{currentShot.caption}</span>
              <span className="font-mono text-[11px] text-primary">Go backend + TanStack Start</span>
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
