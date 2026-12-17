import { Link } from "@tanstack/react-router"
import { ReedLogo } from "@/components/ReedLogo"
import { LINKS } from "@/lib/links"

export function Footer() {
  return (
    <footer className="border-t border-border bg-card/50 py-12">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          <div>
            <div className="flex flex-wrap items-center gap-2.5">
              <a href="#" className="inline-flex items-center gap-2.5">
                <ReedLogo className="h-7 w-7 rounded-md" />
                <span className="font-brand text-lg font-bold tracking-[-0.04em] text-foreground">
                  reed
                </span>
              </a>
              <span className="inline-flex items-center rounded-full border border-amber-500/35 bg-amber-500/10 px-2 py-0.5 text-[10px] font-medium text-amber-700 dark:text-amber-300">
                Experimental
              </span>
            </div>
            <p className="mt-3 text-xs leading-relaxed text-muted-foreground">
              Local, strictly read-only WhatsApp MCP server and REST API written in Go with a
              unified React + shadcn/ui Web App.
            </p>
          </div>

          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-foreground">
              Documentation
            </h3>
            <ul className="mt-3 space-y-2 text-xs text-muted-foreground">
              <li>
                <Link to="/docs/$slug" params={{ slug: "getting-started" }} className="hover:text-foreground">
                  Getting Started
                </Link>
              </li>
              <li>
                <Link to="/docs/$slug" params={{ slug: "architecture" }} className="hover:text-foreground">
                  Architecture &amp; Security
                </Link>
              </li>
              <li>
                <Link to="/docs/$slug" params={{ slug: "web-ui" }} className="hover:text-foreground">
                  Web App Guide
                </Link>
              </li>
              <li>
                <Link to="/docs/$slug" params={{ slug: "connectors" }} className="hover:text-foreground">
                  Storage Connectors
                </Link>
              </li>
            </ul>
          </div>

          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-foreground">
              Reference
            </h3>
            <ul className="mt-3 space-y-2 text-xs text-muted-foreground">
              <li>
                <Link to="/docs/$slug" params={{ slug: "mcp" }} className="hover:text-foreground">
                  MCP Tools
                </Link>
              </li>
              <li>
                <Link to="/docs/$slug" params={{ slug: "rest-api" }} className="hover:text-foreground">
                  REST API
                </Link>
              </li>
              <li>
                <Link to="/docs/$slug" params={{ slug: "cli" }} className="hover:text-foreground">
                  CLI Reference
                </Link>
              </li>
              <li>
                <Link to="/docs/$slug" params={{ slug: "deployment" }} className="hover:text-foreground">
                  Deployment &amp; Tailscale
                </Link>
              </li>
            </ul>
          </div>

          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-foreground">
              Project &amp; Community
            </h3>
            <ul className="mt-3 space-y-2 text-xs text-muted-foreground">
              <li>
                <Link to={LINKS.app} className="hover:text-foreground">
                  Admin Web App
                </Link>
              </li>
              <li>
                <a
                  href={LINKS.github}
                  target="_blank"
                  rel="noreferrer"
                  className="hover:text-foreground"
                >
                  GitHub Repository
                </a>
              </li>
              <li>
                <a
                  href={LINKS.githubContributing}
                  target="_blank"
                  rel="noreferrer"
                  className="hover:text-foreground"
                >
                  Contributing Guide
                </a>
              </li>
              <li>
                <a
                  href={LINKS.githubCodeOfConduct}
                  target="_blank"
                  rel="noreferrer"
                  className="hover:text-foreground"
                >
                  Code of Conduct
                </a>
              </li>
              <li>
                <a
                  href={LINKS.githubSecurity}
                  target="_blank"
                  rel="noreferrer"
                  className="hover:text-foreground"
                >
                  Security Policy
                </a>
              </li>
              <li>
                <a
                  href={LINKS.githubLicense}
                  target="_blank"
                  rel="noreferrer"
                  className="hover:text-foreground"
                >
                  MIT License
                </a>
              </li>
            </ul>
          </div>
        </div>

        <div className="mt-10 flex flex-col items-center justify-between gap-3 border-t border-border pt-6 text-xs text-muted-foreground sm:flex-row">
          <span>Copyright © 2026 Jiksi · Experimental · MIT License</span>
          <div className="flex items-center gap-4">
            <Link to={LINKS.site} className="hover:text-foreground">
              reed.jiksi.xyz
            </Link>
            <Link to={LINKS.docs} className="hover:text-foreground">
              reed.jiksi.xyz/docs
            </Link>
            <a
              href={LINKS.githubIssues}
              target="_blank"
              rel="noreferrer"
              className="hover:text-foreground"
            >
              Issues
            </a>
          </div>
        </div>
      </div>
    </footer>
  )
}
