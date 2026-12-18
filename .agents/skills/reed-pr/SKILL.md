---
name: reed-pr
description: Open a pull request in Jiksi/reed following repository conventions. Branches from origin/main, runs verification checks for touched packages, ensures changelog entries exist, opens a draft PR against main, and links the new PR in apps/site/src/content/changelog.md. Use when asked to "open a PR", "create a PR", or prepare changes for review in reed.
---

# reed Pull Request

## Before pushing

1. Branch from `origin/main` using `type/short-name` (for example `feat/link-filter`, `fix/sync-cursor`, `docs/mcp-setup`). Never force push to `main` or shared branches.
2. Keep commits focused and formatted as [Conventional Commits](https://www.conventionalcommits.org/): `type(scope): description`. Scopes in use: `server`, `api`, `mcp`, `wa`, `store`, `privacy`, `app`, `site`, `ci`, `docker`, `release`.
3. Run the read-only invariant check and the checks for every package touched (`git diff --name-only origin/main...`):
   ```bash
   node scripts/check-readonly.ts
   ```
   - Backend (`apps/server`): `gofmt -l .` (must print nothing), `go vet ./...`, `go test -race ./...` (or `go test -count=1 ./...` on Windows without CGO/gcc), `go build ./...`
   - Dashboard (`apps/app`): `pnpm --dir apps/app run typecheck && pnpm --dir apps/app run build`
   - Site (`apps/site`): `pnpm --dir apps/site run typecheck && pnpm --dir apps/site test && pnpm --dir apps/site run build`
   - Or run the full cross-platform gate from the root: `pnpm run check` (or `node scripts/run.ts check`).
4. Changelog (`reed-changelog`): if the PR changes what a user or self-hoster notices, add one bullet under `## Unreleased` in `apps/site/src/content/changelog.md` (max 30 words) and run `node scripts/release.ts check`. Never bump the version in `package.json` outside `scripts/release.ts`.
5. Schema changed? Follow `reed-schema-change` (`apps/server/migrations/NNN_*.sql` numbered after `main`'s latest migration, embedded in `embed.go`, tested in `apps/server/internal/store`).
6. Visible dashboard or site change? Follow `reed-ui-check` and capture before and after screenshots.

## Open the draft PR

Follow `.github/pull_request_template.md`. Write the PR body to a temporary file and pass `--body-file` to `gh pr create`:

```markdown
TL;DR: <one or two sentences on what changes for someone running reed>

## What changed

- <bullet per logical change>

## How I checked

- <commands run and observed output, e.g. "apps/site: 8 tests pass">
- <before/after screenshots for visible UI changes>

## Changelog

<the Unreleased bullet(s) this PR adds, or "None: internal only">

## Invariants

- [x] Strictly read-only preserved (no forbidden `whatsmeow` write/mutation symbols, AI REST routes remain `GET`-only)
- [x] No personal WhatsApp data, raw bearer tokens, `.env`, or real phone numbers included
```

Create the PR as a draft targeting `main`:

```bash
gh pr create --draft --base main --title "<type(scope): subject>" --body-file <body-file>
```

## Link the PR in the changelog

Right after `gh pr create` returns the PR number `#N`, if the PR added an `## Unreleased` bullet in `apps/site/src/content/changelog.md`, append `([#N](https://github.com/Jiksi/reed/pull/N))` to that bullet, verify with `node scripts/release.ts check`, commit as `docs(changelog): link PR #N`, and push.

Report the PR URL and the output of `node scripts/release.ts suggest` in your reply.
