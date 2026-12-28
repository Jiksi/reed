import React, { useEffect, useState } from "react"
import { Link, useLocation } from "@tanstack/react-router"
import {
  ArrowLeft,
  ArrowRight,
  ExternalLink,
  FlaskConical,
  Home,
  Download,
  Menu,
  Moon,
  Search,
  Sun,
  X,
} from "lucide-react"
import { GithubIcon, ReedLogo } from "@/components/ReedLogo"
import { SearchModal } from "@/components/docs/SearchModal"
import { DOC_GROUPS, DOC_PAGES, type DocPageMeta } from "@/content/pages"
import { LINKS } from "@/lib/links"

interface DocsLayoutProps {
  page: DocPageMeta
  theme: "dark" | "light"
  onToggleTheme: () => void
  children: React.ReactNode
}

export function DocsLayout({ page, theme, onToggleTheme, children }: DocsLayoutProps) {
  const { pathname } = useLocation()
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [searchOpen, setSearchOpen] = useState(false)
  const [isMac, setIsMac] = useState(false)
  const [activeTocId, setActiveTocId] = useState<string>(page.toc[0]?.id ?? "")

  useEffect(() => {
    setIsMac(typeof navigator !== "undefined" && /Mac|iPhone|iPad|iPod/i.test(navigator.platform))
  }, [])

  useEffect(() => {
    setSidebarOpen(false)
    setActiveTocId(page.toc[0]?.id ?? "")
    if (typeof window !== "undefined") {
      window.scrollTo(0, 0)
    }
  }, [pathname, page.toc])

  useEffect(() => {
    if (typeof window === "undefined" || page.toc.length === 0) return
    const headings = page.toc
      .map((item) => document.getElementById(item.id))
      .filter((el): el is HTMLElement => el !== null)
    if (headings.length === 0) return

    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries.filter((e) => e.isIntersecting)
        if (visible.length > 0) {
          visible.sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)
          setActiveTocId(visible[0].target.id)
        }
      },
      { rootMargin: "-80px 0px -65% 0px", threshold: 0 }
    )
    for (const el of headings) observer.observe(el)
    return () => observer.disconnect()
  }, [page.slug, page.toc])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault()
        setSearchOpen(true)
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [])

  const currentIdx = DOC_PAGES.findIndex((p) => p.slug === page.slug)
  const prevPage = currentIdx > 0 ? DOC_PAGES[currentIdx - 1] : null
  const nextPage =
    currentIdx >= 0 && currentIdx < DOC_PAGES.length - 1 ? DOC_PAGES[currentIdx + 1] : null

  const renderSidebarNav = () => (
    <nav className="space-y-6">
      {DOC_GROUPS.map((group) => {
        const items = DOC_PAGES.filter((p) => p.group === group)
        return (
          <div key={group}>
            <div className="mb-2 px-2.5 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              {group}
            </div>
            <ul className="space-y-1">
              {items.map((item) => {
                const active = item.slug === page.slug
                return (
                  <li key={item.slug}>
                    <Link
                      to={item.slug}
                      className={
                        active
                          ? "block rounded-lg bg-primary/15 px-2.5 py-1.5 text-sm font-semibold text-primary"
                          : "block rounded-lg px-2.5 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary/70 hover:text-foreground"
                      }
                    >
                      {item.title}
                    </Link>
                  </li>
                )
              })}
            </ul>
          </div>
        )
      })}
    </nav>
  )

  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="sticky top-0 z-40 border-b border-border bg-background/90 backdrop-blur-md">
        <div className="mx-auto flex h-14 max-w-7xl items-center justify-between gap-3 px-4 sm:px-6">
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => setSidebarOpen(true)}
              aria-label="Open navigation"
              className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border bg-card text-foreground lg:hidden"
            >
              <Menu className="h-4 w-4" />
            </button>

            <Link to="/docs" className="flex items-center gap-2.5">
              <ReedLogo className="h-7 w-7 rounded-md" />
              <span className="font-brand text-lg font-bold tracking-[-0.04em] text-foreground">
                reed
              </span>
              <span className="rounded-md bg-primary/15 px-2 py-0.5 text-[11px] font-semibold text-primary">
                Docs
              </span>
              <span className="hidden sm:inline-flex items-center gap-1 rounded-full border border-warning-border bg-warning-subtle px-2 py-0.5 text-[10px] font-medium text-warning-foreground">
                <FlaskConical className="h-3 w-3" />
                Experimental
              </span>
            </Link>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              type="button"
              onClick={() => setSearchOpen(true)}
              className="inline-flex h-8 shrink-0 items-center gap-2 whitespace-nowrap rounded-lg border border-border bg-card px-3 text-xs text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
            >
              <Search className="h-3.5 w-3.5 shrink-0" />
              <span className="hidden md:inline">Search docs…</span>
              <kbd className="hidden rounded-sm border border-border bg-surface-subtle px-1.5 py-0.5 font-mono text-[10px] md:inline">
                {isMac ? "⌘K" : "Ctrl K"}
              </kbd>
            </button>

            <Link
              to={LINKS.landing}
              className="hidden lg:inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg border border-border bg-card px-2.5 text-xs font-medium text-foreground transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
            >
              <Home className="h-3.5 w-3.5 shrink-0" />
              Website
            </Link>

            <a
              href={LINKS.githubReleases}
              target="_blank"
              rel="noreferrer"
              className="hidden lg:inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg border border-border bg-card px-2.5 text-xs font-medium text-foreground transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
            >
              <Download className="h-3.5 w-3.5 shrink-0" />
              Releases
            </a>

            <a
              href={LINKS.github}
              target="_blank"
              rel="noreferrer"
              className="inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg border border-border bg-card px-2.5 text-xs font-medium text-foreground transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
            >
              <GithubIcon className="h-3.5 w-3.5 shrink-0" />
              <span className="hidden sm:inline">GitHub</span>
            </a>

            <button
              type="button"
              onClick={onToggleTheme}
              aria-label="Toggle theme"
              className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border bg-card text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
            >
              {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>
          </div>
        </div>
      </header>

      {sidebarOpen && (
        <div className="fixed inset-0 z-50 flex lg:hidden">
          <div className="fixed inset-0 bg-black/60" onClick={() => setSidebarOpen(false)} />
          <div className="relative z-10 w-72 overflow-y-auto border-r border-border bg-background p-5">
            <div className="mb-6 flex items-center justify-between">
              <span className="font-brand text-base font-bold">Documentation</span>
              <button
                type="button"
                onClick={() => setSidebarOpen(false)}
                className="rounded-md p-1 text-muted-foreground hover:bg-secondary"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            {renderSidebarNav()}
            <div className="mt-8 border-t border-border pt-4 text-xs space-y-2">
              <Link to={LINKS.landing} className="block text-muted-foreground hover:text-foreground">
                ← Back to Landing Page
              </Link>
              <a href={LINKS.githubReleases} target="_blank" rel="noreferrer" className="block text-muted-foreground hover:text-foreground">
                Download a Release →
              </a>
              <a
                href={LINKS.github}
                target="_blank"
                rel="noreferrer"
                className="block text-muted-foreground hover:text-foreground"
              >
                GitHub Repository ↗
              </a>
            </div>
          </div>
        </div>
      )}

      <div className="mx-auto grid max-w-7xl grid-cols-1 gap-8 px-4 py-8 sm:px-6 lg:grid-cols-[240px_minmax(0,1fr)] xl:grid-cols-[240px_minmax(0,1fr)_210px]">
        <aside className="hidden lg:block">
          <div data-thin-scroll className="sticky top-20 max-h-[calc(100vh-6rem)] overflow-y-auto pr-2">
            {renderSidebarNav()}
          </div>
        </aside>

        <main className="min-w-0">
          <div className="mb-6 border-b border-border pb-5">
            <div className="text-xs font-semibold uppercase tracking-wider text-primary">
              {page.group}
            </div>
            <h1 className="mt-1.5 font-brand text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
              {page.title}
            </h1>
            <p className="mt-2.5 text-sm leading-relaxed text-muted-foreground sm:text-base">
              {page.summary}
            </p>
          </div>

          <article className="space-y-4 text-sm leading-relaxed text-muted-foreground sm:text-[15px]">
            {children}
          </article>

          <div className="mt-12 grid gap-3 border-t border-border pt-6 sm:grid-cols-2">
            {prevPage ? (
              <Link
                to={prevPage.slug}
                className="flex flex-col rounded-xl border border-border bg-card p-4 transition-colors hover:border-primary/40"
              >
                <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
                  <ArrowLeft className="h-3 w-3" /> Previous
                </span>
                <span className="mt-1 font-brand text-sm font-semibold text-foreground">
                  {prevPage.title}
                </span>
              </Link>
            ) : (
              <div />
            )}
            {nextPage && (
              <Link
                to={nextPage.slug}
                className="flex flex-col items-end rounded-xl border border-border bg-card p-4 text-right transition-colors hover:border-primary/40"
              >
                <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
                  Next <ArrowRight className="h-3 w-3" />
                </span>
                <span className="mt-1 font-brand text-sm font-semibold text-foreground">
                  {nextPage.title}
                </span>
              </Link>
            )}
          </div>

          <footer className="mt-10 flex flex-wrap items-center justify-between gap-3 border-t border-border pt-6 text-xs text-muted-foreground">
            <span>reed · MIT License · Strictly Read-Only WhatsApp MCP</span>
            <div className="flex flex-wrap items-center gap-4">
              <Link to={LINKS.landing} className="hover:text-foreground">
                reed.jiksi.xyz
              </Link>
              <a
                href={LINKS.githubContributing}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1 hover:text-foreground"
              >
                Contributing <ExternalLink className="h-3 w-3" />
              </a>
              <a
                href={LINKS.githubSecurity}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1 hover:text-foreground"
              >
                Security <ExternalLink className="h-3 w-3" />
              </a>
              <a
                href={LINKS.githubCodeOfConduct}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1 hover:text-foreground"
              >
                Code of Conduct <ExternalLink className="h-3 w-3" />
              </a>
            </div>
          </footer>
        </main>

        <aside className="hidden xl:block">
          <div className="sticky top-20">
            <div className="mb-2.5 text-xs font-semibold uppercase tracking-wider text-foreground">
              On this page
            </div>
            <ul className="space-y-1 border-l border-border text-xs">
              {page.toc.map((item) => {
                const isActive = activeTocId === item.id
                return (
                  <li key={item.id}>
                    <a
                      href={`#${item.id}`}
                      onClick={() => setActiveTocId(item.id)}
                      className={
                        isActive
                          ? "-ml-px block border-l-2 border-primary py-1 pl-3 font-medium text-primary"
                          : "block py-1 pl-3 text-muted-foreground transition-colors hover:text-foreground"
                      }
                    >
                      {item.title}
                    </a>
                  </li>
                )
              })}
            </ul>
          </div>
        </aside>
      </div>

      <SearchModal open={searchOpen} onClose={() => setSearchOpen(false)} />
    </div>
  )
}
