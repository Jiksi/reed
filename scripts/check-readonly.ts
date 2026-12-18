// Verifies reed's strictly read-only WhatsApp invariant across apps/server/internal and apps/server/cmd.
// Runs on plain Node >= 22.18 (type stripping), zero external dependencies.
import { readdirSync, readFileSync, statSync } from "node:fs"
import { join, relative } from "node:path"
import { fileURLToPath } from "node:url"

const root = fileURLToPath(new URL("..", import.meta.url))
const scanDirs = ["apps/server/internal", "apps/server/cmd"]
const forbiddenRe =
  /SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage/

function collectGoFiles(dir: string, out: string[]): void {
  let entries: string[]
  try {
    entries = readdirSync(dir)
  } catch {
    return
  }
  for (const name of entries) {
    const full = join(dir, name)
    const st = statSync(full)
    if (st.isDirectory()) {
      collectGoFiles(full, out)
    } else if (name.endsWith(".go")) {
      out.push(full)
    }
  }
}

const files: string[] = []
for (const rel of scanDirs) {
  collectGoFiles(join(root, rel), files)
}

const hits: string[] = []
for (const file of files) {
  const lines = readFileSync(file, "utf8").split(/\r?\n/)
  for (let i = 0; i < lines.length; i++) {
    if (forbiddenRe.test(lines[i])) {
      const relPath = relative(root, file).replace(/\\/g, "/")
      hits.push(`${relPath}:${i + 1}: ${lines[i].trim()}`)
    }
  }
}

if (hits.length > 0) {
  console.error("FAIL: forbidden whatsmeow write/mutation symbol(s) found:")
  for (const hit of hits) {
    console.error(`  ${hit}`)
  }
  process.exit(1)
}

console.log(`ok: read-only invariant verified (${files.length} Go files scanned)`)
