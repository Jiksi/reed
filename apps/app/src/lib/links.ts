// The landing page and docs are a separate site (apps/site). The dashboard
// links out to the public docs instead of bundling them.
const DOCS_BASE = (import.meta.env.VITE_REED_DOCS_URL || "https://reed.jiksi.xyz/docs").replace(/\/+$/, "")

export const LINKS = {
  website: "https://reed.jiksi.xyz",
  docs: DOCS_BASE,
  docsGettingStarted: `${DOCS_BASE}/getting-started`,
  docsMcp: `${DOCS_BASE}/mcp`,
  docsChangelog: `${DOCS_BASE}/changelog`,
  github: "https://github.com/Jiksi/reed",
  githubReleases: "https://github.com/Jiksi/reed/releases",
  githubIssues: "https://github.com/Jiksi/reed/issues",
} as const
