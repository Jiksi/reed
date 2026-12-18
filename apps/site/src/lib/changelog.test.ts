/// <reference types="node" />
// Run with `pnpm test` in apps/site (node --test, type stripping).
import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import { test } from "node:test"
import {
  bumpVersion,
  checkChangelog,
  cutRelease,
  parseChangelog,
  releaseNotes,
  suggestBump,
} from "./changelog.ts"

const read = (rel: string) => readFileSync(new URL(rel, import.meta.url), "utf8")
const rootVersion = (JSON.parse(read("../../../../package.json")) as { version: string }).version

const sample = (unreleased: string) => `# Changelog

Intro.

## Unreleased

${unreleased}

## 0.1.0 (2026-12-18)

### Sync

- Added: First release.
`

test("the real changelog agrees with the root package.json", () => {
  assert.deepEqual(checkChangelog(read("../content/changelog.md"), rootVersion), [])
})

test("an empty Unreleased suggests nothing", () => {
  assert.equal(suggestBump(sample("Nothing yet."), "0.1.0").bump, null)
})

test("Site-only entries don't call for a release", () => {
  const r = suggestBump(sample("### Site\n\n- Changed: New hero copy."), "0.1.0")
  assert.equal(r.bump, null)
  assert.match(r.reason, /Site/)
})

test("bumps follow entry types", () => {
  assert.equal(suggestBump(sample("### Sync\n\n- Fixed: A bug."), "0.1.0").bump, "patch")
  assert.equal(suggestBump(sample("### Sync\n\n- Fixed: A bug.\n- Added: A thing."), "0.1.0").bump, "minor")
  assert.equal(suggestBump(sample("### Breaking\n\n- Renamed a flag."), "0.1.0").bump, "minor")
  assert.equal(suggestBump(sample("### Breaking\n\n- Renamed a flag."), "1.2.0").bump, "major")
})

test("bumpVersion", () => {
  assert.equal(bumpVersion("0.1.9", "patch"), "0.1.10")
  assert.equal(bumpVersion("0.1.9", "minor"), "0.2.0")
  assert.equal(bumpVersion("0.9.1", "major"), "1.0.0")
})

test("cutRelease moves Unreleased under the new version", () => {
  const entry = "- Fixed: Dark mode flicker. ([#12](https://github.com/Jiksi/reed/pull/12))"
  const next = cutRelease(sample(`### Dashboard\n\n${entry}`), "0.1.1", "2026-12-20")
  assert.deepEqual(checkChangelog(next, "0.1.1"), [])
  const log = parseChangelog(next)
  assert.equal(log.unreleased?.entries.length, 0)
  assert.equal(log.releases[0].version, "0.1.1")
  assert.equal(releaseNotes(next, "0.1.1"), `### Dashboard\n\n${entry}`)
})

test("cutRelease refuses an empty Unreleased", () => {
  assert.throws(() => cutRelease(sample("Nothing yet."), "0.1.1", "2026-12-20"))
})

test("check catches format problems", () => {
  const bad = (body: string) => checkChangelog(sample(body), "0.1.0")
  assert.ok(bad("### Sync\n\n- A bug without a type.").some((p) => p.includes("prefix")))
  assert.ok(bad("### Nope\n\n- Added: x.").some((p) => p.includes("unknown category")))
  assert.ok(bad("### Site\n\n- Added: x.\n\n### Sync\n\n- Added: y.").some((p) => p.includes("out of order")))
  assert.ok(bad(`### Sync\n\n- Added: ${"word ".repeat(31)}`).some((p) => p.includes("words")))
  assert.ok(checkChangelog(sample("Nothing yet."), "0.2.0").some((p) => p.includes("package.json")))
  assert.ok(checkChangelog(sample("Nothing yet.").replace("## 0.1.0 (2026-12-18)", "## v0.1.0"), "0.1.0").length > 0)
})

test("check enforces PR links on releases after 0.1.0", () => {
  const missingLink = cutRelease(sample("### Sync\n\n- Fixed: Sync cursor gap."), "0.1.1", "2026-12-20")
  assert.ok(checkChangelog(missingLink, "0.1.1").some((p) => p.includes("PR link")))

  const withLink = cutRelease(
    sample("### Sync\n\n- Fixed: Sync cursor gap. ([#42](https://github.com/Jiksi/reed/pull/42))"),
    "0.1.1",
    "2026-12-20",
  )
  assert.deepEqual(checkChangelog(withLink, "0.1.1"), [])
})
