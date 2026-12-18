// Cross-platform root task runner for reed. Runs on plain Node >= 22.18, zero dependencies.
import { spawnSync } from "node:child_process"
import { join } from "node:path"
import { fileURLToPath } from "node:url"

const root = fileURLToPath(new URL("..", import.meta.url))
const isWin = process.platform === "win32"
const pnpmCmd = isWin ? "pnpm.cmd" : "pnpm"

function run(cmd: string, args: string[], cwdRel = "."): void {
  const cwd = join(root, cwdRel)
  const label = cwdRel === "." ? `${cmd} ${args.join(" ")}` : `[${cwdRel}] ${cmd} ${args.join(" ")}`
  console.log(`> ${label}`)
  const execCmd = isWin && cmd.endsWith(".cmd") ? "cmd.exe" : cmd
  const execArgs = isWin && cmd.endsWith(".cmd") ? ["/d", "/s", "/c", cmd, ...args] : args
  const res = spawnSync(execCmd, execArgs, {
    cwd,
    stdio: "inherit",
  })
  if (res.error) {
    console.error(`failed to run "${label}": ${res.error.message}`)
    process.exit(1)
  }
  if ((res.status ?? 1) !== 0) {
    process.exit(res.status ?? 1)
  }
}

function runGoFmtCheck(): void {
  const cwd = join(root, "apps/server")
  console.log("> [apps/server] gofmt -l .")
  const res = spawnSync("gofmt", ["-l", "."], { cwd, encoding: "utf8" })
  if (res.error) {
    console.error(`failed to run gofmt: ${res.error.message}`)
    process.exit(1)
  }
  if ((res.status ?? 1) !== 0) {
    console.error(res.stderr)
    process.exit(res.status ?? 1)
  }
  const unformatted = res.stdout.trim()
  if (unformatted) {
    console.error("FAIL: unformatted Go files:\n" + unformatted)
    process.exit(1)
  }
}

const task = process.argv[2]

switch (task) {
  case "dev:server":
    run("go", ["run", "./cmd/reed", "run"], "apps/server")
    break
  case "dev:app":
    run(pnpmCmd, ["dev"], "apps/app")
    break
  case "dev:site":
    run(pnpmCmd, ["dev"], "apps/site")
    break
  case "typecheck":
    run(pnpmCmd, ["run", "typecheck"], "apps/app")
    run(pnpmCmd, ["run", "typecheck"], "apps/site")
    break
  case "test:web":
    run(pnpmCmd, ["test"], "apps/site")
    break
  case "test:go":
    runGoFmtCheck()
    run("go", ["vet", "./..."], "apps/server")
    run("go", ["test", isWin ? "-count=1" : "-race", "./..."], "apps/server")
    break
  case "test":
    run(process.execPath, ["scripts/check-readonly.ts"])
    run(pnpmCmd, ["test"], "apps/site")
    runGoFmtCheck()
    run("go", ["vet", "./..."], "apps/server")
    run("go", ["test", isWin ? "-count=1" : "-race", "./..."], "apps/server")
    break
  case "build:web":
    run(pnpmCmd, ["run", "build"], "apps/app")
    run(pnpmCmd, ["run", "build"], "apps/site")
    break
  case "build:go":
    run("go", ["build", "./..."], "apps/server")
    break
  case "build":
    run(pnpmCmd, ["run", "build"], "apps/app")
    run(pnpmCmd, ["run", "build"], "apps/site")
    run("go", ["build", "./..."], "apps/server")
    break
  case "check":
    run(process.execPath, ["scripts/check-readonly.ts"])
    run(pnpmCmd, ["run", "typecheck"], "apps/app")
    run(pnpmCmd, ["run", "typecheck"], "apps/site")
    run(pnpmCmd, ["test"], "apps/site")
    runGoFmtCheck()
    run("go", ["vet", "./..."], "apps/server")
    run("go", ["test", isWin ? "-count=1" : "-race", "./..."], "apps/server")
    run(pnpmCmd, ["run", "build"], "apps/app")
    run(pnpmCmd, ["run", "build"], "apps/site")
    run("go", ["build", "./..."], "apps/server")
    run(process.execPath, ["scripts/release.ts", "check"])
    break
  default:
    console.error(
      "usage: node scripts/run.ts <dev:server|dev:app|dev:site|typecheck|test|test:web|test:go|build|build:web|build:go|check>",
    )
    process.exit(1)
}
