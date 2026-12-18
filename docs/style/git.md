# Git, Pull Requests, and Releases

Conventions for branches, commits, pull requests, changelog entries, and versioned releases in `Jiksi/reed`.

## Branches

- Branch from `origin/main` and open pull requests against `main`.
- Name feature and fix branches `type/short-name`, for example `feat/export-filter`, `fix/sync-cursor`, or `docs/mcp-setup`.
- Release branches are `release/vX.Y.Z`, created only by `node scripts/release.ts open <bump>`.
- Never force push to `main` or shared branches. Fix mistakes with a follow-up commit.

## Commits

Follow [Conventional Commits](https://www.conventionalcommits.org/): `type(scope): description`.

- **Types:** `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.
- **Scopes:** `server`, `api`, `mcp`, `wa`, `store`, `privacy`, `app`, `site`, `ci`, `docker`, `release` (or omit scope for repo-wide chores).
- Write the description in lowercase imperative mood without a trailing period, for example `fix(api): enforce method guard on links endpoint`.
- Mark breaking changes with `!` after the type/scope (`feat(api)!: ...`) or a `BREAKING CHANGE:` footer.
- Keep one logical change per commit, with tests passing at each commit.

## Pull Requests

- Every feature or user-visible change enters `main` via a **draft PR** first (see `.agents/skills/reed-pr/SKILL.md`).
- Title the PR using the main commit's Conventional Commit subject.
- Follow `.github/pull_request_template.md`: include `TL;DR:`, `## What changed`, `## How I checked` (commands run + observed output, plus before/after screenshots for visible UI changes), `## Changelog`, and `## Invariants`.

## Changelog

The changelog lives at `apps/site/src/content/changelog.md` and is validated by `node scripts/release.ts check` and `apps/site/src/lib/changelog.test.ts`.

- Any PR that changes user-visible or self-hoster behavior adds one short bullet under `## Unreleased` in the same PR. Internal-only refactors, tests, and agent docs do not need an entry.
- Keep category headings in the exact order defined by `CATEGORIES` in `apps/site/src/lib/changelog.ts`: `Breaking`, `Sync`, `MCP & API`, `Dashboard`, `Privacy & Security`, `Self-hosting`, `Site`.
- Prefix non-Breaking bullets with `Added: `, `Changed: `, or `Fixed: ` and keep each bullet at most 30 words.
- Link the PR at the end of the bullet once opened: `([#12](https://github.com/Jiksi/reed/pull/12))`. All released entries strictly after `0.1.0` require a PR link.
- Never write a version heading by hand or bump `"version"` in `package.json` inside a feature or fix PR.

## Versions and Releases

- [Semantic Versioning](https://semver.org/): the single source of truth is `"version"` in root `package.json` (stamped into the Go binary via `-ldflags` at Docker build time).
- While on `0.x`, `Added:`, `Changed:`, and `Breaking` entries call for a `minor` bump; `Fixed:`-only entries call for a `patch` bump. `1.0.0` is cut only when explicitly requested by the maintainer.
- Releases run on-demand via `.agents/skills/reed-release/SKILL.md` (`node scripts/release.ts suggest` -> `open` -> merge release PR -> `tag-merged`).
- Never move, reuse, or delete a published `vX.Y.Z` tag. Ship a follow-up patch release instead.
