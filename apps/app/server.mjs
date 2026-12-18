import { createReadStream } from "node:fs"
import { stat } from "node:fs/promises"
import http from "node:http"
import path from "node:path"
import { Readable } from "node:stream"
import { fileURLToPath } from "node:url"

import serverEntry from "./dist/server/server.js"

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const CLIENT_DIR = path.resolve(__dirname, "dist", "client")

const MIME_TYPES = {
  ".css": "text/css; charset=utf-8",
  ".html": "text/html; charset=utf-8",
  ".ico": "image/x-icon",
  ".jpeg": "image/jpeg",
  ".jpg": "image/jpeg",
  ".js": "application/javascript; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".mjs": "application/javascript; charset=utf-8",
  ".png": "image/png",
  ".svg": "image/svg+xml",
  ".txt": "text/plain; charset=utf-8",
  ".webp": "image/webp",
  ".woff": "font/woff",
  ".woff2": "font/woff2",
}

async function tryServeStatic(req, res, pathname) {
  if (req.method !== "GET" && req.method !== "HEAD") return false

  let decodedPath
  try {
    decodedPath = decodeURIComponent(pathname)
  } catch {
    return false
  }

  const relativePath = decodedPath.replace(/^\/+/, "")
  if (!relativePath) return false

  const filePath = path.resolve(CLIENT_DIR, relativePath)
  if (!filePath.startsWith(CLIENT_DIR + path.sep)) {
    return false
  }

  let fileStat
  try {
    fileStat = await stat(filePath)
  } catch {
    return false
  }
  if (!fileStat.isFile()) return false

  const ext = path.extname(filePath).toLowerCase()
  const contentType = MIME_TYPES[ext] || "application/octet-stream"
  res.setHeader("Content-Type", contentType)
  res.setHeader("Content-Length", String(fileStat.size))
  if (relativePath.startsWith("app-assets/")) {
    res.setHeader("Cache-Control", "public, max-age=31536000, immutable")
  } else {
    res.setHeader("Cache-Control", "public, max-age=3600")
  }

  res.statusCode = 200
  if (req.method === "HEAD") {
    res.end()
    return true
  }

  await new Promise((resolve, reject) => {
    const stream = createReadStream(filePath)
    stream.on("error", reject)
    stream.on("end", resolve)
    stream.pipe(res)
  })
  return true
}

function toWebRequest(req, signal) {
  const host = req.headers.host || `127.0.0.1:${process.env.PORT || 3000}`
  const proto = req.headers["x-forwarded-proto"] || "http"
  const url = new URL(req.url || "/", `${proto}://${host}`)

  const headers = new Headers()
  for (const [key, value] of Object.entries(req.headers)) {
    if (value === undefined) continue
    if (Array.isArray(value)) {
      for (const item of value) headers.append(key, item)
    } else {
      headers.set(key, value)
    }
  }

  const method = (req.method || "GET").toUpperCase()
  const hasBody = method !== "GET" && method !== "HEAD"

  const init = {
    method,
    headers,
    signal,
  }

  if (hasBody) {
    init.body = Readable.toWeb(req)
    init.duplex = "half"
  }

  return new Request(url.href, init)
}

const port = Number(process.env.PORT || 3000)
const host = process.env.HOST || "127.0.0.1"

const server = http.createServer(async (req, res) => {
  const rawUrl = req.url || "/"
  const pathname = rawUrl.split("?")[0] || "/"

  try {
    if (await tryServeStatic(req, res, pathname)) {
      return
    }

    const abortController = new AbortController()
    res.on("close", () => {
      if (!res.writableEnded) {
        abortController.abort()
      }
    })

    const request = toWebRequest(req, abortController.signal)
    const response = await serverEntry.fetch(request)

    res.statusCode = response.status
    res.statusMessage = response.statusText

    response.headers.forEach((value, key) => {
      if (key.toLowerCase() === "set-cookie") return
      res.setHeader(key, value)
    })

    const setCookies =
      typeof response.headers.getSetCookie === "function" ? response.headers.getSetCookie() : []
    if (setCookies.length > 0) {
      res.setHeader("Set-Cookie", setCookies)
    }

    if (!response.body || req.method === "HEAD") {
      res.end()
      return
    }

    const nodeStream = Readable.fromWeb(response.body)
    nodeStream.on("error", () => {
      if (!res.writableEnded) res.end()
    })
    nodeStream.pipe(res)
  } catch (err) {
    if (!res.headersSent) {
      res.statusCode = 500
      res.setHeader("Content-Type", "text/plain; charset=utf-8")
      res.end(err instanceof Error ? err.message : "Internal Server Error")
    } else if (!res.writableEnded) {
      res.end()
    }
  }
})

server.listen(port, host, () => {
  console.log(`reed app listening on http://${host}:${port} (API -> ${process.env.REED_API_URL || "http://127.0.0.1:8787"})`)
})
