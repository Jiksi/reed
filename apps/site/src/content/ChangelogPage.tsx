import type { ReactNode } from "react"
import changelogMd from "@/content/changelog.md?raw"
import { Callout, SectionHeading, SubHeading } from "@/components/docs/DocPrimitives"
import { parseChangelog, type Entry, type EntryType } from "@/lib/changelog"
import { LINKS } from "@/lib/links"

const TYPE_STYLES: Record<EntryType | "Breaking", string> = {
  Added: "border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300",
  Changed: "border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-300",
  Fixed: "border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300",
  Breaking: "border-rose-500/35 bg-rose-500/10 text-rose-700 dark:text-rose-300",
}

function renderInline(text: string): ReactNode[] {
  const tokenRe = /(`[^`]+`|\[[^\]]+\]\([^)]+\))/g
  const parts = text.split(tokenRe)
  return parts.map((part, idx) => {
    if (part.startsWith("`") && part.endsWith("`")) {
      return (
        <code key={idx} className="rounded bg-secondary px-1.5 py-0.5 font-mono text-xs text-foreground">
          {part.slice(1, -1)}
        </code>
      )
    }
    const linkMatch = /^\[([^\]]+)\]\(([^)]+)\)$/.exec(part)
    if (linkMatch) {
      return (
        <a
          key={idx}
          href={linkMatch[2]}
          target="_blank"
          rel="noreferrer"
          className="text-primary underline underline-offset-4 hover:opacity-80"
        >
          {linkMatch[1]}
        </a>
      )
    }
    return part
  })
}

function groupByCategory(entries: Entry[]): Array<{ category: string; items: Entry[] }> {
  const groups = new Map<string, Entry[]>()
  for (const entry of entries) {
    const list = groups.get(entry.category)
    if (list) list.push(entry)
    else groups.set(entry.category, [entry])
  }
  return Array.from(groups, ([category, items]) => ({ category, items }))
}

export function ChangelogPage() {
  const parsed = parseChangelog(changelogMd)

  return (
    <div className="space-y-6 text-sm leading-relaxed text-muted-foreground">
      <p>
        Every versioned <strong className="text-foreground">reed</strong> release is tagged from the
        root <code className="rounded bg-secondary px-1.5 py-0.5 font-mono text-xs text-foreground">package.json</code>{" "}
        and ships as a self-hosting source bundle (zip and tarball) on{" "}
        <a
          href={LINKS.githubReleases}
          target="_blank"
          rel="noreferrer"
          className="text-primary underline underline-offset-4 hover:opacity-80"
        >
          GitHub Releases
        </a>
        . Website-only updates deploy continuously from{" "}
        <code className="rounded bg-secondary px-1.5 py-0.5 font-mono text-xs text-foreground">apps/site</code>.
      </p>

      <Callout type="warning" title="Before upgrading">
        Back up <code className="rounded bg-secondary px-1 py-0.5 font-mono text-xs">data/</code>{" "}
        before upgrading to a new release, and read any <strong>Breaking</strong> section first.
      </Callout>

      {parsed.releases.map((release) => {
        const categories = groupByCategory(release.entries)
        return (
          <section key={release.version} className="space-y-4">
            <SectionHeading id={`v${release.version}`}>
              <span className="inline-flex flex-wrap items-center gap-3">
                <span className="font-mono">v{release.version}</span>
                {release.date && (
                  <span className="rounded-full border border-border bg-card px-2.5 py-0.5 font-sans text-xs font-medium text-muted-foreground">
                    {release.date}
                  </span>
                )}
              </span>
            </SectionHeading>

            {categories.map(({ category, items }) => (
              <div key={category} className="space-y-2">
                <SubHeading>{category}</SubHeading>
                <ul className="space-y-2">
                  {items.map((item, idx) => {
                    const badgeLabel = category === "Breaking" ? "Breaking" : item.type
                    const badgeClass = badgeLabel ? TYPE_STYLES[badgeLabel] : ""
                    const lines = item.text.split("\n")
                    return (
                      <li key={idx} className="flex flex-col gap-1">
                        <div className="flex items-start gap-2.5">
                          {badgeLabel && (
                            <span
                              className={`mt-0.5 inline-flex shrink-0 items-center rounded-md border px-1.5 py-0.5 font-mono text-[11px] font-medium ${badgeClass}`}
                            >
                              {badgeLabel}
                            </span>
                          )}
                          <span className="text-foreground/90">{renderInline(lines[0])}</span>
                        </div>
                        {lines.slice(1).map((extra, eIdx) => (
                          <div key={eIdx} className="pl-16 text-xs text-muted-foreground">
                            {renderInline(extra)}
                          </div>
                        ))}
                      </li>
                    )
                  })}
                </ul>
              </div>
            ))}
          </section>
        )
      })}
    </div>
  )
}
