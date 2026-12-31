export interface AuditQueryParam {
  key: string
  value: string
}

export type ParsedAuditParams =
  | { kind: "empty"; raw: "" }
  | { kind: "json"; raw: string; formatted: string }
  | { kind: "query"; raw: string; pairs: AuditQueryParam[] }
  | { kind: "raw"; raw: string }

const QUERY_KEY_PATTERN = /^[A-Za-z0-9_.-]+$/

function safeDecodeRestQueryComponent(input: string): string {
  if (!input) return ""
  const normalized = input.replace(/\+/g, " ")
  try {
    return decodeURIComponent(normalized)
  } catch {
    return input
  }
}

export function parseAuditParams(raw: string, endpoint?: string): ParsedAuditParams {
  if (!raw || raw.trim() === "") {
    return { kind: "empty", raw: "" }
  }

  const trimmed = raw.trim()

  if (
    (trimmed.startsWith("{") && trimmed.endsWith("}")) ||
    (trimmed.startsWith("[") && trimmed.endsWith("]"))
  ) {
    try {
      const parsed: unknown = JSON.parse(trimmed)
      if (parsed !== null && typeof parsed === "object") {
        return {
          kind: "json",
          raw,
          formatted: JSON.stringify(parsed, null, 2),
        }
      }
    } catch {
      // Fall through to query / raw parsing when JSON is malformed.
    }
  }

  const queryBody = trimmed.startsWith("?") ? trimmed.slice(1) : trimmed
  if (queryBody.includes("=")) {
    const segments = queryBody.split("&").filter((segment) => segment.length > 0)
    if (segments.length > 0) {
      const isMcpEndpoint = endpoint?.startsWith("mcp:") ?? false
      const pairs: AuditQueryParam[] = []
      let valid = true

      for (const segment of segments) {
        const eqIndex = segment.indexOf("=")
        if (eqIndex <= 0) {
          valid = false
          break
        }
        const rawKey = segment.slice(0, eqIndex)
        const rawValue = segment.slice(eqIndex + 1)
        const key = isMcpEndpoint ? rawKey : safeDecodeRestQueryComponent(rawKey)
        if (!QUERY_KEY_PATTERN.test(key)) {
          valid = false
          break
        }
        const value = isMcpEndpoint ? rawValue : safeDecodeRestQueryComponent(rawValue)
        pairs.push({ key, value })
      }

      if (valid && pairs.length > 0) {
        return { kind: "query", raw, pairs }
      }
    }
  }

  return { kind: "raw", raw }
}

export function getCopyableAuditParams(parsed: ParsedAuditParams): string {
  if (parsed.kind === "empty") return ""
  if (parsed.kind === "json") return parsed.formatted
  return parsed.raw
}

export function formatAuditTooltipParams(raw: string, endpoint?: string): string {
  const parsed = parseAuditParams(raw, endpoint)
  if (parsed.kind === "json") return parsed.formatted
  return raw
}

export function getAuditStatusVariant(
  status: number
): "success" | "destructive" | "secondary" {
  if (status >= 200 && status < 300) return "success"
  if (status >= 400) return "destructive"
  return "secondary"
}
