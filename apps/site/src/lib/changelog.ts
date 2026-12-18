// Changelog model shared by the docs page (/docs/changelog) and the release
// script (scripts/release.ts). Plain, erasable TypeScript with no imports so
// Node can run it directly with type stripping.
//
// Shape of apps/site/src/content/changelog.md:
//
//   # Changelog
//   <intro>
//   ## Unreleased
//   ### <Category>
//   - Added: <what the person running reed notices>. ([#12](https://github.com/Jiksi/reed/pull/12))
//   ## 0.2.0 (2026-12-20)
//   ...

export type Bump = "patch" | "minor" | "major"
export type EntryType = "Added" | "Changed" | "Fixed"

// Order matters: sections must list categories in this order.
export const CATEGORIES = [
  "Breaking",
  "Sync",
  "MCP & API",
  "Dashboard",
  "Privacy & Security",
  "Self-hosting",
  "Site",
] as const

// Site entries ship with the website on every push, so on their own they
// don't call for a new release of the downloadable app and server.
export const NON_RELEASING_CATEGORIES: readonly string[] = ["Site"]

export const ENTRY_TYPES: readonly EntryType[] = ["Added", "Changed", "Fixed"]
export const MAX_ENTRY_WORDS = 30
export const EMPTY_UNRELEASED = "Nothing yet."
// Releases up to 0.1.0 predated PR-link enforcement. Every newer release
// requires a trailing PR link on each entry.
export const PR_LINK_REQUIRED_AFTER = "0.1.0"

export interface Entry {
  category: string
  type: EntryType | null
  // Text after the "Added: " prefix, continuation lines joined with "\n".
  text: string
}

export interface Section {
  // null for "## Unreleased".
  version: string | null
  date: string | null
  heading: string
  // Raw markdown between this heading and the next "## " heading, trimmed.
  body: string
  entries: Entry[]
  // Problems found while parsing this section (unknown lines, bad types...).
  problems: string[]
}

export interface Changelog {
  unreleased: Section | null
  releases: Section[]
  // "## " headings that are neither Unreleased nor "X.Y.Z (YYYY-MM-DD)".
  badHeadings: string[]
  // Whether "## Unreleased" is the first "## " section.
  unreleasedFirst: boolean
}

const VERSION_RE = /^\d+\.\d+\.\d+$/
const RELEASE_HEADING_RE = /^## (\d+\.\d+\.\d+) \((\d{4}-\d{2}-\d{2})\)$/
const TYPE_RE = /^(Added|Changed|Fixed): (.+)$/
const PR_LINK_RE = /\s*\((\[#\d+\]\([^)]+\)(,\s*)?)+\)\s*$/

function parseSectionBody(heading: string, lines: string[], version: string | null): Section {
  const entries: Entry[] = []
  const problems: string[] = []
  let category: string | null = null
  let current: Entry | null = null
  const label = version ?? "Unreleased"

  for (const line of lines) {
    if (line.trim() === "") continue
    if (line.startsWith("### ")) {
      category = line.slice(4).trim()
      current = null
      if (!(CATEGORIES as readonly string[]).includes(category))
        problems.push(`${label}: unknown category "${category}" (use one of: ${CATEGORIES.join(", ")})`)
      continue
    }
    if (line.startsWith("- ")) {
      const raw = line.slice(2).trim()
      if (!category) {
        problems.push(`${label}: entry outside a category: "${raw}"`)
        current = null
        continue
      }
      const m = TYPE_RE.exec(raw)
      if (category === "Breaking") {
        current = { category, type: null, text: raw }
      } else if (m) {
        current = { category, type: m[1] as EntryType, text: m[2] }
      } else {
        problems.push(`${label}: entry needs an "Added: ", "Changed: " or "Fixed: " prefix: "${raw}"`)
        current = { category, type: null, text: raw }
      }
      entries.push(current)
      continue
    }
    if (/^\s+\S/.test(line) && current) {
      current.text += `\n${line.trim()}`
      continue
    }
    if (version === null && line.trim() === EMPTY_UNRELEASED) continue
    problems.push(`${label}: unexpected line: "${line.trim()}"`)
  }

  return { version, date: null, heading, body: lines.join("\n").trim(), entries, problems }
}

export function parseChangelog(md: string): Changelog {
  const lines = md.replace(/\r\n/g, "\n").split("\n")
  const result: Changelog = { unreleased: null, releases: [], badHeadings: [], unreleasedFirst: false }
  let heading: string | null = null
  let body: string[] = []
  let sectionIndex = 0

  const flush = () => {
    if (heading === null) return
    if (heading === "## Unreleased") {
      if (sectionIndex === 0) result.unreleasedFirst = true
      result.unreleased = parseSectionBody(heading, body, null)
    } else {
      const m = RELEASE_HEADING_RE.exec(heading)
      if (m) {
        const section = parseSectionBody(heading, body, m[1])
        section.date = m[2]
        result.releases.push(section)
      } else {
        result.badHeadings.push(heading)
      }
    }
    sectionIndex++
  }

  for (const line of lines) {
    if (line.startsWith("## ")) {
      flush()
      heading = line.trim()
      body = []
    } else if (heading !== null) {
      body.push(line)
    }
  }
  flush()
  return result
}

export function compareVersions(a: string, b: string): number {
  const pa = a.split(".").map(Number)
  const pb = b.split(".").map(Number)
  for (let i = 0; i < 3; i++) {
    if (pa[i] !== pb[i]) return pa[i] - pb[i]
  }
  return 0
}

export function bumpVersion(from: string, bump: Bump): string {
  const [major, minor, patch] = from.split(".").map(Number)
  if (bump === "major") return `${major + 1}.0.0`
  if (bump === "minor") return `${major}.${minor + 1}.0`
  return `${major}.${minor}.${patch + 1}`
}

function wordCount(text: string): number {
  const plain = text
    .replace(PR_LINK_RE, "")
    .replace(/\[([^\]]+)\]\([^)]+\)/g, "$1")
    .split("\n")[0]
  return plain.split(/\s+/).filter(Boolean).length
}

function isValidDate(date: string): boolean {
  const d = new Date(`${date}T00:00:00Z`)
  return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === date
}

// Problems that make the changelog and package.json disagree or break the
// format. Empty when everything is fine.
export function checkChangelog(md: string, packageVersion: string): string[] {
  const log = parseChangelog(md)
  const problems: string[] = []

  if (!log.unreleased) problems.push('missing "## Unreleased" section')
  else if (!log.unreleasedFirst) problems.push('"## Unreleased" must be the first "## " section')
  for (const h of log.badHeadings)
    problems.push(`bad heading "${h}" (use "## Unreleased" or "## X.Y.Z (YYYY-MM-DD)")`)

  const sections = [...(log.unreleased ? [log.unreleased] : []), ...log.releases]
  for (const section of sections) {
    problems.push(...section.problems)
    const label = section.version ?? "Unreleased"
    let lastCategory = -1
    for (const entry of section.entries) {
      const idx = (CATEGORIES as readonly string[]).indexOf(entry.category)
      if (idx >= 0 && idx < lastCategory) problems.push(`${label}: categories out of order at "${entry.category}"`)
      if (idx >= 0) lastCategory = Math.max(lastCategory, idx)
      if (wordCount(entry.text) > MAX_ENTRY_WORDS)
        problems.push(`${label}: entry over ${MAX_ENTRY_WORDS} words: "${entry.text.split("\n")[0]}"`)
      if (section.version !== null && compareVersions(section.version, PR_LINK_REQUIRED_AFTER) > 0) {
        const firstLine = entry.text.split("\n")[0]
        if (!PR_LINK_RE.test(firstLine)) {
          problems.push(`${label}: released entry is missing a PR link: "${firstLine}"`)
        }
      }
    }
    if (section.version !== null) {
      if (!section.entries.length) problems.push(`${label}: release has no entries`)
      if (section.date && !isValidDate(section.date)) problems.push(`${label}: invalid date ${section.date}`)
    }
  }

  const seen = new Set<string>()
  for (let i = 0; i < log.releases.length; i++) {
    const v = log.releases[i].version!
    if (seen.has(v)) problems.push(`duplicate release ${v}`)
    seen.add(v)
    if (i > 0 && compareVersions(log.releases[i - 1].version!, v) <= 0)
      problems.push(`releases out of order: ${log.releases[i - 1].version} is listed above ${v}`)
  }

  if (!VERSION_RE.test(packageVersion)) problems.push(`package.json version "${packageVersion}" isn't X.Y.Z`)
  const newest = log.releases[0]?.version
  if (newest !== packageVersion)
    problems.push(`package.json says ${packageVersion} but the newest changelog release is ${newest ?? "missing"}`)

  return problems
}

// Which bump the Unreleased notes call for.
export function suggestBump(md: string, from: string): { bump: Bump | null; reason: string } {
  const log = parseChangelog(md)
  const entries = (log.unreleased?.entries ?? []).filter((e) => !NON_RELEASING_CATEGORIES.includes(e.category))
  const siteOnly = (log.unreleased?.entries.length ?? 0) > 0 && entries.length === 0
  if (!entries.length) {
    return { bump: null, reason: siteOnly ? "Unreleased only has Site entries" : "Unreleased is empty" }
  }
  const count = (pred: (e: Entry) => boolean) => entries.filter(pred).length
  const breaking = count((e) => e.category === "Breaking")
  const added = count((e) => e.type === "Added")
  const changed = count((e) => e.type === "Changed")
  const fixed = count((e) => e.type === "Fixed")
  const parts = [
    breaking && `${breaking} Breaking`,
    added && `${added} Added`,
    changed && `${changed} Changed`,
    fixed && `${fixed} Fixed`,
  ].filter(Boolean)
  const reason = parts.join(", ")
  const preOne = Number(from.split(".")[0]) < 1
  if (breaking) return { bump: preOne ? "minor" : "major", reason }
  if (added || changed) return { bump: "minor", reason }
  return { bump: "patch", reason }
}

// Moves the Unreleased body under "## <version> (<date>)" and resets
// Unreleased to "Nothing yet.".
export function cutRelease(md: string, version: string, date: string): string {
  const log = parseChangelog(md)
  if (!log.unreleased) throw new Error('missing "## Unreleased" section')
  if (!log.unreleased.entries.length) throw new Error("Unreleased has no entries to release")
  if (log.releases.some((r) => r.version === version)) throw new Error(`${version} is already in the changelog`)

  const normalized = md.replace(/\r\n/g, "\n")
  const start = normalized.indexOf("## Unreleased")
  const afterHeading = start + "## Unreleased".length
  const nextHeading = normalized.indexOf("\n## ", afterHeading)
  const end = nextHeading === -1 ? normalized.length : nextHeading + 1
  const body = normalized.slice(afterHeading, end).trim()
  const replacement = `## Unreleased\n\n${EMPTY_UNRELEASED}\n\n## ${version} (${date})\n\n${body}\n\n`
  return `${normalized.slice(0, start)}${replacement}${normalized.slice(end)}`.replace(/\n{3,}/g, "\n\n")
}

// The markdown body of one release, for tags and GitHub Release notes.
export function releaseNotes(md: string, version: string): string | null {
  const release = parseChangelog(md).releases.find((r) => r.version === version)
  return release ? release.body : null
}
