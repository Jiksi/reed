import { useState } from "react"
import { Link } from "@tanstack/react-router"
import { FlaskConical, Menu, Moon, Sun, X } from "lucide-react"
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
    <header className="sticky top-0 z-40 border-b border-border bg-background/90 backdrop-blur-md">
      <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
        <a href="#" className="flex items-center gap-2.5 shrink-0 rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60">
          <ReedLogo className="h-8 w-8 rounded-lg shadow-xs" />
          <span className="font-brand text-xl font-bold tracking-[-0.04em] text-foreground">
            reed
          </span>
          <span className="inline-flex items-center gap-1 rounded-full border border-warning-border bg-warning-subtle px-2.5 py-0.5 text-[11px] font-medium text-warning-foreground">
            <FlaskConical className="h-3 w-3" />
            Experimental
          </span>
        </a>

        <nav className="hidden lg:flex items-center gap-6 text-sm font-medium text-muted-foreground">
          {sectionLinks.map((item) => (
            <a
              key={item.href}
              href={item.href}
              className="rounded-md px-1 py-0.5 transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
            >
              {item.label}
            </a>
          ))}
        </nav>

        <div className="hidden lg:flex items-center gap-2 shrink-0">
          <button
            type="button"
            onClick={onToggleTheme}
            aria-label="Toggle theme"
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-border bg-card text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60 focus-visible:ring-offset-1"
          >
            {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </button>

          <a
            href={LINKS.github}
            target="_blank"
            rel="noreferrer"
            className="inline-flex h-9 items-center gap-1.5 whitespace-nowrap rounded-lg border border-border bg-card px-3 text-sm font-medium text-foreground transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60 focus-visible:ring-offset-1"
          >
            <GithubIcon className="h-4 w-4" />
            GitHub
          </a>

          <Link
            to="/docs/$slug"
            params={{ slug: "getting-started" }}
            className="inline-flex h-9 items-center whitespace-nowrap rounded-lg bg-primary px-4 text-sm font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60 focus-visible:ring-offset-1"
          >
            Get Started
          </Link>
        </div>

        <div className="flex lg:hidden items-center gap-2 shrink-0">
          <button
            type="button"
            onClick={onToggleTheme}
            aria-label="Toggle theme"
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-border bg-card text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
          >
            {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </button>
          <button
            type="button"
            onClick={() => setMobileOpen((v) => !v)}
            aria-label="Toggle menu"
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-border bg-card text-foreground transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
          >
            {mobileOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
          </button>
        </div>
      </div>

      {mobileOpen && (
        <div className="border-t border-border bg-background px-4 py-4 lg:hidden">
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
