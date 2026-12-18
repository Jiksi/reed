import { Link } from "@tanstack/react-router"
import { ReedLogo } from "@/components/ReedLogo"
import { LINKS } from "@/lib/links"

export function Footer() {
  return (
    <footer className="border-t border-border bg-card/50 py-8">
      <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 px-4 sm:flex-row sm:px-6">
        <div className="flex flex-wrap items-center justify-center gap-x-3 gap-y-1 text-xs text-muted-foreground sm:justify-start">
          <a href="#" className="inline-flex items-center gap-2">
            <ReedLogo className="h-6 w-6 rounded-md" />
            <span className="font-brand text-base font-bold tracking-[-0.04em] text-foreground">
              reed
            </span>
          </a>
          <span className="hidden text-border sm:inline">·</span>
          <span>
            © 2026{" "}
            <a
              href={LINKS.jiksi}
              target="_blank"
              rel="noreferrer"
              className="text-foreground underline-offset-4 hover:underline"
            >
              Jiksi
            </a>{" "}
            · Experimental · MIT License
          </span>
        </div>

        <nav className="flex items-center gap-5 text-xs text-muted-foreground">
          <Link to={LINKS.docs} className="transition-colors hover:text-foreground">
            Docs
          </Link>
          <Link
            to="/docs/$slug"
            params={{ slug: "changelog" }}
            className="transition-colors hover:text-foreground"
          >
            Changelog
          </Link>
          <a
            href={LINKS.githubReleases}
            target="_blank"
            rel="noreferrer"
            className="transition-colors hover:text-foreground"
          >
            Releases
          </a>
          <a
            href={LINKS.github}
            target="_blank"
            rel="noreferrer"
            className="transition-colors hover:text-foreground"
          >
            GitHub
          </a>
          <a
            href={LINKS.githubIssues}
            target="_blank"
            rel="noreferrer"
            className="transition-colors hover:text-foreground"
          >
            Issues
          </a>
          <a
            href={LINKS.githubLicense}
            target="_blank"
            rel="noreferrer"
            className="transition-colors hover:text-foreground"
          >
            License
          </a>
        </nav>
      </div>
    </footer>
  )
}
