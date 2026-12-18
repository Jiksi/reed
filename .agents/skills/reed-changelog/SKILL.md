---
name: reed-changelog
description: Add a reed change to the Unreleased section of the docs changelog (apps/site/src/content/changelog.md). Use whenever a branch changes something a self-hoster or user would notice (a feature, a fix, a behavior or config change, a migration) before opening a PR, or when asked to "add a changelog entry" or "update the changelog".
---

# reed changelog entry

Every PR that changes what `reed` does for a user or self-hoster adds its bullet to `## Unreleased` in `apps/site/src/content/changelog.md` in the same PR. The release workflow (`reed-release`) later moves `## Unreleased` under a version heading. Never write a version heading yourself, and never bump the root `package.json` outside a release PR.

## Does this change need an entry?

Yes: features, bug fixes users can hit, changed defaults or behavior, new or updated MCP tools, REST routes, CLI flags/subcommands, dashboard pages, Docker/self-hosting changes, migrations.

No: internal refactors with no visible effect, tests, internal agent skills, typo fixes in code comments. When unsure, add one.

## How to write it

1. Open `apps/site/src/content/changelog.md` and find `## Unreleased`. If its body is `Nothing yet.`, replace that line.
2. Put the bullet under the right category heading, keeping categories in this exact order (`CATEGORIES` in `apps/site/src/lib/changelog.ts`):
   - `### Breaking`: anything a self-hoster must do on upgrade. Always first; entries have no `Added:`/`Changed:`/`Fixed:` prefix.
   - `### Sync`: WhatsApp linking, history sync, whitelist/allowlist, `.txt`/`.zip` archive import.
   - `### MCP & API`: MCP tools/transports (`/mcp`, stdio) and REST API routes.
   - `### Dashboard`: pages and behavior in `apps/app` (`/app`).
   - `### Privacy & Security`: redaction rules, passkeys, bearer tokens, audit log, kill switch.
   - `### Self-hosting`: Docker Compose, CLI, `/health`, backups, config seeding.
   - `### Site`: landing page and docs in `apps/site`. (Site-only changes do not trigger a version bump on their own.)
3. Start every non-Breaking bullet with `Added: `, `Changed: `, or `Fixed: `. Inside a category, keep `Added`, then `Changed`, then `Fixed`. `node scripts/release.ts suggest` derives the semver bump from these prefixes, so mark them accurately.
4. Keep each bullet to one concise sentence (or at most two short sentences), **never over 30 words** (`apps/site/src/lib/changelog.test.ts` fails past 30 words). Describe what the user or self-hoster notices, not internal implementation details.
5. Link the PR: for every release after `0.1.0`, every released entry **must** end with its PR link (`([#12](https://github.com/Jiksi/reed/pull/12))`) — `node scripts/release.ts check` and `apps/site/src/lib/changelog.test.ts` fail without it. Add the link right after opening the PR (see `reed-pr`).
6. Verify it parses and agrees with `package.json`:
   ```bash
   node scripts/release.ts check
   ```

## Example

```markdown
## Unreleased

### Sync

- Fixed: Gap-first sync no longer skips groups with empty display names. ([#14](https://github.com/Jiksi/reed/pull/14))

### Dashboard

- Added: Copyable Docker Compose snippet on the MCP page. ([#15](https://github.com/Jiksi/reed/pull/15))
```
