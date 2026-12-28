import { Link } from "@tanstack/react-router"
import { AlertTriangle, BookOpen, Scale } from "lucide-react"
import { GithubIcon } from "@/components/ReedLogo"
import { LINKS } from "@/lib/links"

export function OpenSourceCta() {
  return (
    <section className="py-16 sm:py-20">
      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <div className="rounded-2xl border border-border bg-card p-6 shadow-xs sm:p-10">
          <div className="grid gap-8 lg:grid-cols-12 lg:items-center">
            <div className="lg:col-span-8">
              <div className="inline-flex items-center gap-2 rounded-full border border-border bg-surface-subtle px-3 py-1 text-xs font-medium text-foreground">
                <Scale className="h-3.5 w-3.5 text-primary" />
                MIT Licensed · Open Source
              </div>
              <h2 className="mt-4 font-brand text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
                Ready to run your own read-only WhatsApp MCP?
              </h2>
              <p className="mt-3 max-w-2xl text-sm leading-relaxed text-muted-foreground sm:text-base">
                Read the full documentation to build from source, configure redaction and Crate S3
                storage, or contribute safely while preserving the strictly read-only guarantee.
              </p>

              <div className="mt-6 flex items-start gap-2.5 rounded-xl border border-warning-border bg-warning-subtle p-4 text-xs leading-relaxed text-warning-foreground">
                <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
                <span>
                  <strong>Experimental Software &amp; WhatsApp ToS Notice:</strong> reed is
                  currently experimental and under active development — breaking changes may occur,
                  so back up <code className="font-mono">data/</code> before upgrading. It uses{" "}
                  <code className="font-mono">go.mau.fi/whatsmeow</code> (unofficial WhatsApp Web
                  multi-device protocol). Test with a secondary number first and review WhatsApp&apos;s
                  Terms of Service before linking a primary account.
                </span>
              </div>
            </div>

            <div className="flex flex-col gap-3 lg:col-span-4">
              <Link
                to={LINKS.docs}
                className="inline-flex h-10 items-center justify-center gap-2 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60 focus-visible:ring-offset-2"
              >
                <BookOpen className="h-4 w-4" />
                Explore Documentation
              </Link>
              <a
                href={LINKS.github}
                target="_blank"
                rel="noreferrer"
                className="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-border bg-surface-subtle px-5 text-sm font-semibold text-foreground transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60 focus-visible:ring-offset-2"
              >
                <GithubIcon className="h-4 w-4" />
                Star on GitHub
              </a>
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
