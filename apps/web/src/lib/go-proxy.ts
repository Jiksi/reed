const HOP_BY_HOP_HEADERS = new Set([
  "connection",
  "keep-alive",
  "proxy-authenticate",
  "proxy-authorization",
  "te",
  "trailer",
  "transfer-encoding",
  "upgrade",
  "host",
  "content-length",
  "accept-encoding",
])

export function getGoBackendUrl(): string {
  const raw = process.env.REED_API_URL || "http://127.0.0.1:8787"
  return raw.replace(/\/+$/, "")
}

/**
 * Streams a browser or MCP client request to the Go backend (`apps/server`)
 * while preserving Passkey session cookies, SSE streams, and multipart uploads.
 */
export async function proxyToGoBackend(request: Request, targetPath: string): Promise<Response> {
  const baseUrl = getGoBackendUrl()
  const incomingUrl = new URL(request.url)
  const normalizedPath = targetPath.startsWith("/") ? targetPath : `/${targetPath}`
  const targetUrl = `${baseUrl}${normalizedPath}${incomingUrl.search}`

  const headers = new Headers()
  request.headers.forEach((value, key) => {
    if (!HOP_BY_HOP_HEADERS.has(key.toLowerCase())) {
      headers.set(key, value)
    }
  })

  if (!headers.has("x-forwarded-host")) {
    headers.set("x-forwarded-host", incomingUrl.host)
  }
  if (!headers.has("x-forwarded-proto")) {
    headers.set("x-forwarded-proto", incomingUrl.protocol.replace(":", ""))
  }

  const method = request.method.toUpperCase()
  const hasBody = method !== "GET" && method !== "HEAD" && request.body !== null

  const init: RequestInit & { duplex?: "half" } = {
    method,
    headers,
    redirect: "manual",
  }

  if (hasBody) {
    init.body = request.body
    init.duplex = "half"
  }

  let upstream: Response
  try {
    upstream = await fetch(targetUrl, init)
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    return Response.json(
      {
        error: {
          code: "backend_unreachable",
          message: `Could not reach Go backend at ${baseUrl}: ${message}`,
        },
      },
      { status: 502 }
    )
  }

  const responseHeaders = new Headers()
  upstream.headers.forEach((value, key) => {
    const lower = key.toLowerCase()
    if (lower === "set-cookie" || HOP_BY_HOP_HEADERS.has(lower) || lower === "content-encoding") {
      return
    }
    responseHeaders.append(key, value)
  })

  const setCookies =
    typeof upstream.headers.getSetCookie === "function" ? upstream.headers.getSetCookie() : []
  for (const cookie of setCookies) {
    responseHeaders.append("set-cookie", cookie)
  }

  const contentType = upstream.headers.get("content-type") || ""
  if (contentType.includes("text/event-stream")) {
    responseHeaders.set("cache-control", "no-cache")
    responseHeaders.set("x-accel-buffering", "no")
  }

  return new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers: responseHeaders,
  })
}
