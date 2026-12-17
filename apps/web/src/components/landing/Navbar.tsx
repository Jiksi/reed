import { useState } from "react"
import { Link } from "@tanstack/react-router"
import { BookOpen, FlaskConical, LayoutDashboard, Menu, Moon, Sun, X } from "lucide-react"
import { GithubIcon, ReedLogo } from "@/components/ReedLogo"
import { LINKS } from "@/lib/links"

interface NavbarProps {
  theme: "dark" | "light"
  onToggleTheme: () => void
}

const sectionLinks = [
  { label: "Preview", href: "#preview" },
  { label: "Security", href: "#security" },
  { label: "Features", href: "#features" },
  { label: "Integration", href: "#integration" },
]

export function Navbar({ theme, onToggleTheme }: NavbarProps) {
  const [mobileOpen, setMobileOpen] = useState(false)

  return (
    <header className="sticky top-0 z-40 border-b border-border/70 bg-background/85 backdrop-blur-md">
      <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
        <a href="#" className="flex items-center gap-2.5 shrink-0">
          <ReedLogo className="h-8 w-8 rounded-lg shadow-sm" />
          <span className="font-brand text-xl font-bold tracking-[-0.04em] text-[#103D33] dark:text-[#F5F7F4]">
            reed
          </span>
          <span className="hidden sm:inline-flex items-center rounded-full border border-primary/25 bg-primary/10 px-2 py-0.5 text-[11px] font-medium text-primary">
            Read-Only MCP
          </span>
          <span className="inline-flex items-center gap-1 rounded-full border border-amber-500/35 bg-amber-500/10 px-2 py-0.5 text-[11px] font-medium text-amber-700 dark:text-amber-300">
            <FlaskConical className="h-3 w-3" />
            Experimental
          </span>
        </a>

        <nav className="hidden md:flex items-center gap-6 text-sm font-medium text-muted-foreground">
          {sectionLinks.map((item) => (
            <a
              key={item.href}
              href={item.href}
              className="transition-colors hover:text-foreground"
            >
              {item.label}
            </a>
          ))}
          <Link
            to={LINKS.docs}
            className="inline-flex items-center gap-1.5 text-foreground transition-colors hover:text-primary"
          >
            <BookOpen className="h-3.5 w-3.5" />
            Docs
          </Link>
          <Link
            to={LINKS.app}
            className="inline-flex items-center gap-1.5 text-foreground transition-colors hover:text-primary"
          >
            <LayoutDashboard className="h-3.5 w-3.5" />
            App
          </Link>
        </nav>

        <div className="hidden md:flex items-center gap-2">
          <button
            type="button"
            onClick={onToggleTheme}
            aria-label="Toggle theme"
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-border bg-card/60 text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </button>

          <a
            href={LINKS.github}
            target="_blank"
            rel="noreferrer"
            className="inline-flex h-9 items-center gap-1.5 rounded-lg border border-border bg-card/60 px-3 text-sm font-medium text-foreground transition-colors hover:bg-secondary"
          >
            <GithubIcon className="h-4 w-4" />
            GitHub
          </a>

          <Link
            to="/docs/$slug"
            params={{ slug: "getting-started" }}
            className="inline-flex h-9 items-center rounded-lg bg-primary px-3.5 text-sm font-semibold text-primary-foreground shadow-sm transition-opacity hover:opacity-90"
          >
            Get Started
          </Link>
        </div>

        <div className="flex md:hidden items-center gap-2">
          <button
            type="button"
            onClick={onToggleTheme}
            aria-label="Toggle theme"
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-border bg-card text-muted-foreground"
          >
            {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </button>
          <button
            type="button"
            onClick={() => setMobileOpen((v) => !v)}
            aria-label="Toggle menu"
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-border bg-card text-foreground"
          >
            {mobileOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
          </button>
        </div>
      </div>

      {mobileOpen && (
        <div className="border-t border-border bg-background px-4 py-4 md:hidden">
          <div className="flex flex-col gap-3 text-sm font-medium">
            {sectionLinks.map((item) => (
              <a
                key={item.href}
                href={item.href}
                onClick={() => setMobileOpen(false)}
                className="py-1 text-muted-foreground hover:text-foreground"
              >
                {item.label}
              </a>
            ))}
            <Link
              to={LINKS.docs}
              onClick={() => setMobileOpen(false)}
              className="py-1 text-foreground hover:text-primary"
            >
              Documentation
            </Link>
            <Link
              to={LINKS.app}
              onClick={() => setMobileOpen(false)}
              className="py-1 text-foreground hover:text-primary"
            >
              Open Web App
            </Link>
            <a
              href={LINKS.github}
              target="_blank"
              rel="noreferrer"
              className="py-1 text-foreground hover:text-primary"
            >
              GitHub Repository
            </a>
            <Link
              to="/docs/$slug"
              params={{ slug: "getting-started" }}
              onClick={() => setMobileOpen(false)}
              className="mt-1 inline-flex h-10 items-center justify-center rounded-lg bg-primary px-4 text-sm font-semibold text-primary-foreground"
            >
              Get Started
            </Link>
          </div>
        </div>
      )}
    </header>
  )
}
