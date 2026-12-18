TL;DR: <!-- one or two sentences on what changes for someone running reed -->

## What changed

-

## How I checked

<!-- Commands you ran and their result, e.g. "go test ./... passes". Add before and after screenshots for visible UI changes. -->

-

## Changelog

<!-- The bullet this PR adds under "## Unreleased" in apps/site/src/content/changelog.md, or "None: internal only". -->

## Invariants

- [ ] Strictly read-only preserved (no forbidden `whatsmeow` write/mutation symbols, AI REST routes remain `GET`-only)
- [ ] No personal WhatsApp data, raw bearer tokens, `.env`, or real phone numbers included
