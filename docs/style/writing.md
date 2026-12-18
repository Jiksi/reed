# Writing Style

Guidance for docs, site copy, UI text, commit messages, PR descriptions, and code comments in `Jiksi/reed`.

> Note: This document is guidance-only and is not enforced as a blocking CI check.

## Language & Tone

- Write in clear, direct engineering English for repository docs, commits, PRs, issues, and comments.
- Lead with the point in the first sentence. Skip preambles and restating the question.
- Use plain verbs ("use", "fix", "add", "check", "show") and concrete specifics ("12 tests pass", "`GET /health` returns 200") instead of vague claims.
- Use contractions naturally ("it's", "don't", "won't") in docs and PR prose.

## Clarity & Restraint

- Prefer one idea per sentence.
- Avoid filler buzzwords ("leverage", "utilize", "seamless", "delve", "streamline", "robust", "comprehensive", "crucial", "pivotal", "foster", "elevate") and stiff transitions ("additionally", "furthermore", "moreover", "notably").
- Avoid em dashes when a comma, colon, period, or parentheses reads cleaner. Hyphens in compound modifiers (`read-only`, `self-hosted`) are fine.
- Wrap commands, file paths, flags, environment variables, and symbols in inline code backticks.

## Changelog & PR Copy

- Describe what a user or self-hoster notices, not internal refactoring details.
- Keep changelog bullets concise (under 30 words) and end with the PR link once opened.
- Keep Markdown list items and GitHub PR paragraphs on single lines so GitHub renders wrapping cleanly.
