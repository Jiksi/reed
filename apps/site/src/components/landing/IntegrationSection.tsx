import { useState } from "react"
import { ArrowUpRight, Check, Copy } from "lucide-react"
import { LINKS } from "@/lib/links"

const TABS = [
  {
    id: "http",
    label: "Streamable HTTP (/mcp)",
    docsHref: LINKS.docsMcp,
    docsLabel: "MCP Integration Docs",
    code: `{
  "mcpServers": {
    "reed": {
      "url": "http://127.0.0.1:8787/mcp",
      "headers": {
        "Authorization": "Bearer <your-raw-token>"
      }
    }
  }
}`,
  },
  {
    id: "stdio",
    label: "Stdio (reed mcp)",
    docsHref: LINKS.docsMcp,
    docsLabel: "Stdio Setup Docs",
    code: `{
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
}`,
  },
  {
    id: "rest",
    label: "GET-Only REST API",
    docsHref: LINKS.docsRestApi,
    docsLabel: "REST API Reference",
    code: `# List whitelisted chats accessible to your token
curl -H "Authorization: Bearer $REED_TOKEN" \\
  "http://127.0.0.1:8787/chats"

# Full-text FTS5 search with relative time filter
curl -H "Authorization: Bearer $REED_TOKEN" \\
  "http://127.0.0.1:8787/search?q=release&since=7d&limit=20"`,
  },
  {
    id: "cli",
    label: "CLI Reference",
    docsHref: LINKS.docsCli,
    docsLabel: "CLI Reference Docs",
    code: `# Start WhatsApp reader, Web UI, REST API & HTTP MCP
./bin/reed run

# Create a scoped token for a specific chat
./bin/reed tokens new --name claude --chats "Engineering Core" --max-age 30

# Emergency kill switch (returns 503 on AI endpoints)
./bin/reed pause`,
  },
] as const

export function IntegrationSection() {
  const [activeTab, setActiveTab] = useState<(typeof TABS)[number]["id"]>("http")
  const [copied, setCopied] = useState(false)

  const current = TABS.find((t) => t.id === activeTab) ?? TABS[0]

  const copySnippet = async () => {
    try {
      await navigator.clipboard.writeText(current.code)
      setCopied(true)
      setTimeout(() => setCopied(false), 1800)
    } catch {
      // ignore clipboard errors
    }
  }

  return (
    <section id="integration" className="scroll-mt-20 border-b border-border/60 py-16 sm:py-24">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="grid grid-cols-1 gap-10 lg:grid-cols-12 lg:items-center">
          <div className="min-w-0 lg:col-span-5">
            <span className="text-xs font-semibold uppercase tracking-wider text-primary">
              Developer Experience
            </span>
            <h2 className="mt-2 font-brand text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
              Connect Claude, Cursor, or your own agent in 60 seconds
            </h2>
            <p className="mt-3 text-sm leading-relaxed text-muted-foreground sm:text-base">
              Every MCP response includes prompt-injection boundary instructions marking WhatsApp
              messages strictly as untrusted third-party data.
            </p>

            <div className="mt-6 flex flex-col gap-2">
              {TABS.map((tab) => {
                const active = tab.id === activeTab
                return (
                  <button
                    key={tab.id}
                    type="button"
                    onClick={() => setActiveTab(tab.id)}
                    className={
                      active
                        ? "flex items-center justify-between gap-3 rounded-xl border border-primary/40 bg-primary/10 px-4 py-3 text-left text-sm font-semibold text-foreground"
                        : "flex items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-3 text-left text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                    }
                  >
                    <span className="min-w-0 truncate">{tab.label}</span>
                    {active && <span className="h-2 w-2 shrink-0 rounded-full bg-primary" />}
                  </button>
                )
              })}
            </div>
          </div>

          <div className="min-w-0 lg:col-span-7">
            <div className="overflow-hidden rounded-2xl border border-border bg-card shadow-lg">
              <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-2 border-b border-border bg-secondary/50 px-4 py-3">
                <span className="min-w-0 truncate font-mono text-xs font-semibold text-foreground">
                  {current.label}
                </span>
                <div className="flex w-full flex-wrap items-center justify-between gap-x-3 gap-y-1.5 sm:w-auto sm:justify-end">
                  <a
                    href={current.docsHref}
                    className="inline-flex min-w-0 items-center gap-1 text-xs font-medium text-primary hover:underline"
                  >
                    <span className="truncate">{current.docsLabel}</span>
                    <ArrowUpRight className="h-3.5 w-3.5 shrink-0" />
                  </a>
                  <button
                    type="button"
                    onClick={copySnippet}
                    className="inline-flex shrink-0 items-center gap-1 rounded-md border border-border bg-background px-2.5 py-1 text-xs font-medium text-foreground hover:bg-secondary"
                  >
                    {copied ? (
                      <Check className="h-3.5 w-3.5 text-primary" />
                    ) : (
                      <Copy className="h-3.5 w-3.5" />
                    )}
                    {copied ? "Copied" : "Copy"}
                  </button>
                </div>
              </div>
              <pre className="max-w-full overflow-x-auto bg-surface-code p-4 text-xs leading-relaxed text-surface-code-foreground sm:p-5 sm:text-sm">
                <code>{current.code}</code>
              </pre>
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
