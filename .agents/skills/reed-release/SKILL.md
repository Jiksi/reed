---
name: reed-release
description: Cut and publish a versioned release of reed. Uses the root package.json as the single source of truth for the version, moves Unreleased entries in apps/site/src/content/changelog.md under the new version, tags vX.Y.Z, and triggers GitHub Releases (with the self-hosting source bundle zip). Use when asked to "release", "cut a release", "bump the version", "ship", "tag it", or "what version are we on".
---

# reed release

The version lives in a single place: `"version"` in the root `package.json`.
The changelog lives in `apps/site/src/content/changelog.md`.
`apps/site/src/lib/changelog.test.ts` and `node scripts/release.ts check` fail CI whenever the two disagree.
The Go server (`apps/server/internal/version`) embeds the version at Docker build time via `-ldflags` from `package.json` and exposes it on `reed version`, `GET /health`, and MCP `NewMCPServer`.

All release mechanics run through `scripts/release.ts` (requires Node >= 22.18, zero external dependencies). Never edit `"version"` in `package.json` or move changelog sections by hand.

## Semver bump rules

`node scripts/release.ts suggest` inspects `## Unreleased` (ignoring `### Site`-only entries):

| Unreleased contains | `0.x` | `>= 1.0` |
| --- | --- | --- |
| Only `Fixed:` entries | `patch` | `patch` |
| Any `Added:` or `Changed:` entry | `minor` | `minor` |
| Any `### Breaking` entry | `minor` | `major` |

Only move to `1.0.0` when explicitly requested by the maintainer.

## Standard release flow (PR-based)

1. From a clean checkout synced with `origin/main`, check what `Unreleased` calls for:
   ```bash
   node scripts/release.ts suggest
   ```
   If it prints `nothing to release`, stop.
2. Cut the release branch `release/vX.Y.Z` and push it:
   ```bash
   node scripts/release.ts open minor   # or patch, major, or an exact X.Y.Z
   ```
3. Open a PR for `release/vX.Y.Z` -> `main` with `node scripts/release.ts notes` as the body.
4. After the PR is merged into `main`, tag the merge commit on `origin/main` and push the tag:
   ```bash
   node scripts/release.ts tag-merged
   ```
5. Pushing tag `vX.Y.Z` triggers `.github/workflows/release.yml`, which:
   - Verifies `vX.Y.Z` matches `package.json` and `node scripts/release.ts check`.
   - Builds `reed-vX.Y.Z.zip` (containing `apps/server`, `apps/app`, `config.yaml`, `docker-compose.yml`, `.dockerignore`, `.env.example`, `package.json`, `LICENSE`, `README.md`, `SECURITY.md` — without `apps/site`) and `SHA256SUMS.txt`.
   - Creates the GitHub Release using the notes from `apps/site/src/content/changelog.md`.

## Direct ship (when skipping the release PR)

Only when explicitly asked to ship directly to `main`:
```bash
node scripts/release.ts ship <patch|minor|major|X.Y.Z>
```
This bumps `package.json` and `changelog.md`, commits on `main`, pushes `origin/main`, creates annotated tag `vX.Y.Z`, and pushes the tag (which triggers `.github/workflows/release.yml`).

## Useful commands

- `node scripts/release.ts check` — verify `changelog.md` and `package.json` agree.
- `node scripts/release.ts notes [X.Y.Z]` — print markdown release notes for a version.
- `node scripts/release.ts prepare <bump>` — update `package.json` and `changelog.md` locally without git.
- `node scripts/release.ts tag` — create and push `v<current>` on `HEAD` (recovery if `ship` pushed `main` but failed to push the tag).
