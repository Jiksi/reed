// Release helper. Runs on plain Node >= 22.18 (type stripping), no dependencies.
//
//   node scripts/release.ts suggest                which bump Unreleased calls for, and the next version
//   node scripts/release.ts open <patch|minor|major|X.Y.Z> [--date YYYY-MM-DD]
//                                                  on a clean checkout of origin/main: cut the release on
//                                                  release/vX.Y.Z, commit and push it (open the PR next)
//   node scripts/release.ts tag-merged             tag the commits on origin/main that set each untagged
//                                                  version and push the tags (no-op when it's tagged)
//   node scripts/release.ts ship <bump> [--date]   cut, commit, push main, tag and push the tag in one go
//                                                  (only when the owner says to skip the release PR)
//   node scripts/release.ts check                  changelog and package.json agree
//   node scripts/release.ts notes [X.Y.Z]          print a release's notes (default: current)
//   node scripts/release.ts prepare <bump> [--date]  only bump and move Unreleased, no git
//   node scripts/release.ts tag                    only tag HEAD and push it (recovery)
//
// Pushing a vX.Y.Z tag runs .github/workflows/release.yml, which creates the
// GitHub Release with these notes; GitHub attaches the source zip and tarball.
// The workflow lives in .agents/skills/reed-release/SKILL.md.
import { execFileSync } from "node:child_process"
import { readFileSync, writeFileSync } from "node:fs"
import { fileURLToPath } from "node:url"
import {
  bumpVersion,
  checkChangelog,
  compareVersions,
  cutRelease,
  parseChangelog,
  releaseNotes,
  suggestBump,
  type Bump,
} from "../apps/site/src/lib/changelog.ts"

const root = fileURLToPath(new URL("..", import.meta.url))
const PKG_REL = "package.json"
const CHANGELOG_REL = "apps/site/src/content/changelog.md"
const PKG = `${root}${PKG_REL}`
const CHANGELOG = `${root}${CHANGELOG_REL}`
const BRANCH_PREFIX = "release/v"
const TIME_ZONE = "Asia/Makassar"

const read = (p: string) => readFileSync(p, "utf8")
const git = (...args: string[]) => execFileSync("git", args, { cwd: root, encoding: "utf8" }).trim()
const currentVersion = () => (JSON.parse(read(PKG)) as { version: string }).version

function fail(msg: string): never {
  console.error(`release: ${msg}`)
  process.exit(1)
}

function today(): string {
  // en-CA formats as YYYY-MM-DD.
  return new Intl.DateTimeFormat("en-CA", { timeZone: TIME_ZONE }).format(new Date())
}

function check(): void {
  const problems = checkChangelog(read(CHANGELOG), currentVersion())
  if (problems.length) fail(`changelog problems:\n${problems.map((p) => `  - ${p}`).join("\n")}`)
  console.log(`ok: ${currentVersion()}`)
}

function suggest(): void {
  const from = currentVersion()
  const { bump, reason } = suggestBump(read(CHANGELOG), from)
  if (!bump) {
    console.log(`nothing to release: ${reason} (still ${from})`)
    return
  }
  console.log(`${bump}: ${from} -> ${bumpVersion(from, bump)} (${reason})`)
}

function nextVersion(target: string | undefined): string {
  if (!target) fail("say which bump: patch, minor, major or an exact X.Y.Z")
  const from = currentVersion()
  const to = ["patch", "minor", "major"].includes(target) ? bumpVersion(from, target as Bump) : target
  if (!/^\d+\.\d+\.\d+$/.test(to)) fail(`not a version: ${to}`)
  if (compareVersions(to, from) <= 0) fail(`${to} is not newer than ${from}`)
  return to
}

// Bumps package.json and moves Unreleased under the new version. Returns the new version.
function prepare(target: string | undefined, date: string): string {
  const from = currentVersion()
  const to = nextVersion(target)
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) fail(`not a date: ${date}`)
  let next: string
  try {
    next = cutRelease(read(CHANGELOG), to, date)
  } catch (e) {
    fail((e as Error).message)
  }
  const pkg = read(PKG)
  const bumped = pkg.replace(`"version": "${from}"`, `"version": "${to}"`)
  if (bumped === pkg) fail(`couldn't find "version": "${from}" in package.json`)
  const problems = checkChangelog(next, to)
  if (problems.length) fail(`the result wouldn't pass the check:\n${problems.map((p) => `  - ${p}`).join("\n")}`)
  writeFileSync(CHANGELOG, next)
  writeFileSync(PKG, bumped)
  console.log(`${from} -> ${to} (${date})`)
  return to
}

// HEAD must be exactly origin/main with a clean tree.
function assertOnFreshMain(): void {
  if (git("status", "--porcelain")) fail("working tree isn't clean")
  git("fetch", "--quiet", "--tags", "origin", "main")
  if (git("rev-parse", "HEAD") !== git("rev-parse", "origin/main"))
    fail("HEAD isn't origin/main. Run `git switch main && git pull --ff-only` (or `git switch --detach origin/main`) first")
}

// Annotated tag vX.Y.Z on `sha`, with that release's notes as the message.
function createTag(sha: string, version: string, changelog: string, strict = true): string {
  const name = `v${version}`
  if (git("tag", "--list", name)) fail(`${name} already exists`)
  const problems = strict ? checkChangelog(changelog, version) : []
  if (problems.length) fail(`changelog problems at ${sha.slice(0, 7)}:\n${problems.map((p) => `  - ${p}`).join("\n")}`)
  const release = parseChangelog(changelog).releases[0]
  if (release?.version !== version) fail(`the newest changelog release at ${sha.slice(0, 7)} isn't ${version}`)
  git("tag", "--annotate", name, sha, "--message", `reed ${version} (${release.date})\n\n${release.body}`)
  return name
}

function open(target: string | undefined, date: string): void {
  assertOnFreshMain()
  const branch = `${BRANCH_PREFIX}${nextVersion(target)}`
  if (git("ls-remote", "--heads", "origin", branch))
    fail(`${branch} already exists on origin. Close its PR with --delete-branch first, or merge it`)
  const version = prepare(target, date)
  git("switch", "--quiet", "--create", branch)
  git("add", PKG, CHANGELOG)
  git("commit", "--quiet", "--message", `chore(release): v${version}`)
  git("push", "--quiet", "--set-upstream", "origin", branch)
  console.log(`pushed ${branch} at ${git("rev-parse", "--short", "HEAD")}`)
}

const versionAt = (rev: string): string | undefined => {
  try {
    return (JSON.parse(git("show", `${rev}:${PKG_REL}`)) as { version: string }).version
  } catch {
    return undefined
  }
}

// Every first-parent commit on origin/main that set a new package.json version,
// newest first, down to the newest version that has a tag. Returned oldest first.
function untaggedReleases(): { version: string; sha: string }[] {
  const shas = git("log", "--first-parent", "--format=%H", "origin/main", "--", PKG_REL).split("\n").filter(Boolean)
  const found: { version: string; sha: string }[] = []
  const seen = new Set<string>()
  for (const sha of shas) {
    const version = versionAt(sha)
    if (!version || version === versionAt(`${sha}^1`) || seen.has(version)) continue
    seen.add(version)
    if (git("tag", "--list", `v${version}`)) break
    found.push({ version, sha })
  }
  return found.reverse()
}

function tagMerged(): void {
  git("fetch", "--quiet", "--tags", "origin", "main")
  const current = versionAt("origin/main")
  if (!current) fail("origin/main has no package.json version yet")
  const releases = untaggedReleases()
  if (!releases.length) {
    console.log(`v${current} already tagged`)
    return
  }
  if (releases.at(-1)!.version !== current) fail(`couldn't find the commit on origin/main that set ${current}`)
  for (const { version, sha } of releases) {
    const name = createTag(sha, version, git("show", `${sha}:${CHANGELOG_REL}`), false)
    git("push", "--quiet", "origin", name)
    console.log(`tagged ${name} at ${sha.slice(0, 7)}`)
  }
}

function tag(): void {
  const name = createTag(git("rev-parse", "HEAD"), currentVersion(), read(CHANGELOG))
  git("push", "--quiet", "origin", name)
  console.log(`tagged and pushed ${name}`)
}

function ship(target: string | undefined, date: string): void {
  assertOnFreshMain()
  const version = prepare(target, date)
  git("add", PKG, CHANGELOG)
  git("commit", "--quiet", "--message", `chore(release): v${version}`)
  try {
    git("push", "--quiet", "origin", "HEAD:main")
  } catch (e) {
    fail(
      `pushing main failed, so nothing is tagged. The release commit is only local.\n` +
        `Drop it with \`git reset --hard origin/main\`, refetch and ship again.\n${(e as Error).message}`,
    )
  }
  tag()
}

function notes(version: string): void {
  const body = releaseNotes(read(CHANGELOG), version)
  if (body === null) fail(`no release ${version} in the changelog`)
  console.log(body)
}

const [cmd, ...rest] = process.argv.slice(2)
const flag = (name: string): string | undefined => {
  const i = rest.indexOf(name)
  return i >= 0 ? rest[i + 1] : undefined
}
const positional = (): string | undefined => rest.find((a, i) => !a.startsWith("--") && rest[i - 1] !== "--date")

switch (cmd) {
  case "suggest":
    suggest()
    break
  case "open":
    open(positional(), flag("--date") ?? today())
    break
  case "tag-merged":
    tagMerged()
    break
  case "ship":
    ship(positional(), flag("--date") ?? today())
    break
  case "check":
    check()
    break
  case "prepare":
    prepare(positional(), flag("--date") ?? today())
    break
  case "notes":
    notes(positional() ?? currentVersion())
    break
  case "tag":
    tag()
    break
  default:
    fail("usage: node scripts/release.ts <suggest|open|tag-merged|ship|check|notes|prepare|tag>")
}
