export interface WAStatus {
  state: "disconnected" | "connecting" | "qr_pending" | "connected" | "logged_out" | "error"
  qr_code?: string
  phone?: string
  push_name?: string
  last_error?: string
  connected_at?: number
}

export interface Stats {
  allowed_chats: number
  discovered_chats: number
  readable_messages: number
  total_messages: number
  audit_entries: number
  active_tokens: number
  paused: boolean
  oldest_message_ts?: number
  newest_message_ts?: number
}

export interface SyncJob {
  id: number
  chat_jid: string
  chat_label?: string
  status: "queued" | "running" | "completed" | "cancelled" | "failed"
  requested_chunks: number
  completed_chunks: number
  messages_added: number
  oldest_ts?: number
  error_msg?: string
  started_at: number
  updated_at: number
}

export interface AuditDailyBucket {
  date: string
  count: number
}

export interface AuditEndpointStat {
  endpoint: string
  count: number
}

export interface AuditSummary {
  last_24h: number
  daily: AuditDailyBucket[]
  top_endpoints: AuditEndpointStat[]
}

export interface OverviewResponse {
  wa_status: WAStatus
  stats: Stats
  recent_jobs: SyncJob[]
  audit_summary: AuditSummary
}

export interface DirectoryCounts {
  all: number
  whitelisted: number
  group: number
  dm: number
  gap: number
  syncable: number
}

export interface DirectoryResponse {
  count: number
  total?: number
  limit?: number
  offset?: number
  counts?: DirectoryCounts
  entries: DirectoryEntry[]
}

export interface ChatGroup {
  id: string
  name: string
  color?: string
  chat_count: number
  created_at: number
  updated_at: number
}

export interface ChatGroupRef {
  id: string
  name: string
  color?: string
}

export interface DirectoryEntry {
  jid: string
  name: string
  phone?: string
  is_group: boolean
  participant_count: number
  last_message_at?: number
  anchor_msg_id?: string
  anchor_ts?: number
  source: string
  updated_at: number
  whitelisted: boolean
  label: string
  max_age_days: number
  download_media: boolean
  auto_whitelist_members?: boolean
  added_at?: number
  message_count: number
  oldest_message_at?: number
  newest_message_at?: number
  has_recent_gap?: boolean
  groups?: ChatGroupRef[]
}

export interface WhitelistUpdateItem {
  jid: string
  whitelisted: boolean
  label: string
  max_age_days: number
  download_media: boolean
  auto_whitelist_members?: boolean
}

export interface MessageReaction {
  sender_jid?: string
  sender: string
  emoji: string
}

export interface AdminMessage {
  id: string
  chat: string
  chat_jid: string
  sender: string
  from_me: boolean
  timestamp: string
  ts: number
  type: string
  text: string
  redacted_text: string
  is_redacted: boolean
  reply_to_id?: string
  media_filename?: string
  media_mimetype?: string
  media_size?: number
  has_media: boolean
  media_storage?: "crate" | "local"
  urls?: string[]
  edited?: boolean
  edited_at?: number
  pinned?: boolean
  reactions?: MessageReaction[]
  forwarded?: boolean
  forwarding_score?: number
}

export interface AdminSearchResult extends AdminMessage {
  snippet: string
  redacted_snippet: string
}

export interface ChatStats {
  chat: string
  total_messages: number
  oldest_ts?: number
  newest_ts?: number
  by_type: Record<string, number>
  top_senders: { sender: string; count: number }[]
  daily_counts: { date: string; count: number }[]
}

export interface TokenRecord {
  name: string
  chats: string[]
  groups: string[]
  group_refs?: ChatGroupRef[]
  max_age_days: number
  created_at: number
  last_used_at?: number
}

export interface AppSettings {
  max_age_days: number
  max_text_len: number
  redact_card_numbers: boolean
  redact_otp: boolean
  redact_keywords: string[]
  download_media_global: boolean
  media_max_mb: number
  audit_enabled: boolean
  audit_retention_days: number
  auto_whitelist_group_members: boolean
  paused: boolean
}

export interface AuditEntry {
  id: number
  ts: number
  token: string
  endpoint: string
  params: string
  n_results: number
  status: number
}

export interface ImportResult {
  chat_jid: string
  chat_label: string
  parsed_count: number
  inserted_count: number
  skipped_duplicates: number
  oldest_ts?: number
  newest_ts?: number
}

export interface LogEntry {
  ts: number
  level: string
  msg: string
  attrs?: Record<string, string>
}

export interface CrateConnectorConfig {
  enabled: boolean
  base_url: string
  bucket: string
  token?: string
  has_token?: boolean
  token_hint?: string
  prefix: string
  fallback_local: boolean
  media_types: string[]
  clear_token?: boolean
}

export interface ConnectorsResponse {
  active_backend: "crate" | "local"
  media_dir: string
  download_media_global: boolean
  media_max_mb: number
  media_enabled_chats: number
  crate: CrateConnectorConfig
}

export interface AuthStatus {
  auth_required: boolean
  authenticated: boolean
  passkey_count: number
  public_url?: string
  invite_command?: string
}

export interface PasskeyRecord {
  id: string
  label: string
  created_at: number
  last_used_at?: number
  is_current?: boolean
}

export interface ConnectorTestResult {
  ok: boolean
  latency_ms: number
  s3_connected: boolean
  buckets?: string[]
  bucket_accessible: boolean
  message: string
  error?: string
}

async function reqJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    credentials: "same-origin",
    headers: {
      ...(init?.body instanceof FormData ? {} : { "Content-Type": "application/json" }),
      ...init?.headers,
    },
    ...init,
  })
  const text = await res.text()
  let parsed: any = null
  try {
    parsed = text ? JSON.parse(text) : {}
  } catch {
    throw new Error(text || `HTTP ${res.status}`)
  }
  if (!res.ok) {
    if (res.status === 401 && !url.startsWith("/api/admin/auth/") && typeof window !== "undefined") {
      window.dispatchEvent(new CustomEvent("reed:unauthorized"))
    }
    const err = new Error(parsed?.error?.message || `HTTP ${res.status}`) as Error & { code?: string; status?: number }
    err.code = parsed?.error?.code
    err.status = res.status
    throw err
  }
  return parsed as T
}

export const api = {
  authStatus: () => reqJSON<AuthStatus>("/api/admin/auth/status"),
  authLoginBegin: () =>
    reqJSON<{ challenge_id: string; options: any }>("/api/admin/auth/login/begin", {
      method: "POST",
    }),
  authLoginFinish: (challenge_id: string, response: any) =>
    reqJSON<{ ok: boolean; passkey_id: string }>("/api/admin/auth/login/finish", {
      method: "POST",
      body: JSON.stringify({ challenge_id, response }),
    }),
  authLogout: () => reqJSON<{ ok: boolean }>("/api/admin/auth/logout", { method: "POST" }),
  authInviteCheck: (token: string) =>
    reqJSON<{ valid: boolean; note?: string; expires_at: number }>(
      `/api/admin/auth/invite/${encodeURIComponent(token)}`
    ),
  authInviteBegin: (token: string) =>
    reqJSON<{ challenge_id: string; options: any }>(
      `/api/admin/auth/invite/${encodeURIComponent(token)}/begin`,
      { method: "POST" }
    ),
  authInviteFinish: (token: string, challenge_id: string, label: string, response: any) =>
    reqJSON<{ ok: boolean; passkey: PasskeyRecord }>(
      `/api/admin/auth/invite/${encodeURIComponent(token)}/finish`,
      {
        method: "POST",
        body: JSON.stringify({ challenge_id, label, response }),
      }
    ),

  listPasskeys: () => reqJSON<{ count: number; passkeys: PasskeyRecord[] }>("/api/admin/passkeys"),
  registerPasskeyBegin: () =>
    reqJSON<{ challenge_id: string; options: any }>("/api/admin/passkeys/register/begin", {
      method: "POST",
    }),
  registerPasskeyFinish: (challenge_id: string, label: string, response: any) =>
    reqJSON<{ ok: boolean; passkey: PasskeyRecord }>("/api/admin/passkeys/register/finish", {
      method: "POST",
      body: JSON.stringify({ challenge_id, label, response }),
    }),
  renamePasskey: (id: string, label: string) =>
    reqJSON<{ ok: boolean }>(`/api/admin/passkeys/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: JSON.stringify({ label }),
    }),
  deletePasskey: (id: string) =>
    reqJSON<{ deleted: boolean }>(`/api/admin/passkeys/${encodeURIComponent(id)}`, {
      method: "DELETE",
    }),
  createPasskeyInvite: (note?: string) =>
    reqJSON<{ token: string; invite_url: string; expires_at: number }>(
      "/api/admin/passkeys/invite",
      {
        method: "POST",
        body: JSON.stringify({ note: note || "" }),
      }
    ),

  overview: () => reqJSON<OverviewResponse>("/api/admin/overview"),
  waStatus: () => reqJSON<WAStatus>("/api/admin/wa/status"),
  waConnect: () => reqJSON<WAStatus>("/api/admin/wa/connect", { method: "POST" }),
  waLogout: () => reqJSON<WAStatus>("/api/admin/wa/logout", { method: "POST" }),
  waRefreshDirectory: () =>
    reqJSON<{ updated: number }>("/api/admin/wa/refresh-directory", { method: "POST" }),

  directory: (params?: {
    q?: string
    type?: string
    whitelisted?: string
    group?: string
    limit?: number
    offset?: number
  }) => {
    const sp = new URLSearchParams()
    if (params?.q) sp.set("q", params.q)
    if (params?.type && params.type !== "all") sp.set("type", params.type)
    if (params?.whitelisted && params.whitelisted !== "all") sp.set("whitelisted", params.whitelisted)
    if (params?.group && params.group !== "all") sp.set("group", params.group)
    if (params?.limit && params.limit > 0) sp.set("limit", String(params.limit))
    if (params?.offset && params.offset > 0) sp.set("offset", String(params.offset))
    const qs = sp.toString()
    return reqJSON<DirectoryResponse>(`/api/admin/directory${qs ? `?${qs}` : ""}`)
  },

  groups: () => reqJSON<{ count: number; groups: ChatGroup[] }>("/api/admin/groups"),

  createGroup: (data: { name: string; color?: string }) =>
    reqJSON<ChatGroup>("/api/admin/groups", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  updateGroup: (id: string, data: { name: string; color?: string }) =>
    reqJSON<ChatGroup>(`/api/admin/groups/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: JSON.stringify(data),
    }),

  deleteGroup: (id: string) =>
    reqJSON<{ deleted: boolean; id: string }>(`/api/admin/groups/${encodeURIComponent(id)}`, {
      method: "DELETE",
    }),

  setChatGroups: (jid: string, groupIds: string[]) =>
    reqJSON<{ jid: string; groups: ChatGroupRef[] }>(
      `/api/admin/chats/${encodeURIComponent(jid)}/groups`,
      {
        method: "PUT",
        body: JSON.stringify({ group_ids: groupIds }),
      }
    ),

  updateWhitelist: (updates: WhitelistUpdateItem[]) =>
    reqJSON<{ updated: number; added_members?: number }>("/api/admin/whitelist", {
      method: "PUT",
      body: JSON.stringify({ updates }),
    }),

  whitelistGroupMembers: (groupJID: string) =>
    reqJSON<{ group_jid: string; added_members: number; total_members: number }>(
      "/api/admin/whitelist/group-members",
      {
        method: "POST",
        body: JSON.stringify({ group_jid: groupJID }),
      }
    ),

  purgeChat: (jid: string) =>
    reqJSON<{ deleted: number }>(`/api/admin/chats/${encodeURIComponent(jid)}/purge`, {
      method: "DELETE",
    }),

  syncChat: (chatJID: string, maxChunks = 10) =>
    reqJSON<SyncJob>("/api/admin/sync/chat", {
      method: "POST",
      body: JSON.stringify({ chat_jid: chatJID, max_chunks: maxChunks }),
    }),

  syncAll: (maxChunks = 10, onlyGaps = false) =>
    reqJSON<{ count: number; only_gaps?: boolean; jobs: SyncJob[] }>("/api/admin/sync/all", {
      method: "POST",
      body: JSON.stringify({ max_chunks: maxChunks, only_gaps: onlyGaps }),
    }),

  syncJobs: () => reqJSON<{ count: number; jobs: SyncJob[] }>("/api/admin/sync/jobs"),

  cancelSyncJob: (id: number) =>
    reqJSON<{ cancelled: boolean }>(`/api/admin/sync/jobs/${id}/cancel`, { method: "POST" }),

  importExport: (file: File, chatJID: string, chatLabel: string, autoWhitelist = true) => {
    const fd = new FormData()
    fd.append("file", file)
    fd.append("chat_jid", chatJID)
    fd.append("chat_label", chatLabel)
    fd.append("auto_whitelist", String(autoWhitelist))
    return reqJSON<ImportResult>("/api/admin/import", {
      method: "POST",
      body: fd,
    })
  },

  messages: (params: { chat: string; msg_type?: string; limit?: number; before?: number }) => {
    const sp = new URLSearchParams({ chat: params.chat })
    if (params.msg_type && params.msg_type !== "all") sp.set("msg_type", params.msg_type)
    if (params.limit) sp.set("limit", String(params.limit))
    if (params.before) sp.set("before", String(params.before))
    return reqJSON<{ chat: string; count: number; messages: AdminMessage[] }>(
      `/api/admin/messages?${sp.toString()}`
    )
  },

  search: (params: { q: string; chat?: string; group?: string; msg_type?: string; limit?: number }) => {
    const sp = new URLSearchParams({ q: params.q })
    if (params.chat && params.chat !== "all") sp.set("chat", params.chat)
    if (params.group && params.group !== "all") sp.set("group", params.group)
    if (params.msg_type && params.msg_type !== "all") sp.set("msg_type", params.msg_type)
    if (params.limit) sp.set("limit", String(params.limit))
    return reqJSON<{ query: string; count: number; results: AdminSearchResult[] }>(
      `/api/admin/search?${sp.toString()}`
    )
  },

  chatStats: (chat: string) =>
    reqJSON<ChatStats>(`/api/admin/chats/${encodeURIComponent(chat)}/stats`),

  exportUrl: (chat: string, format: "json" | "md" | "csv" | "txt", redact: boolean) => {
    const sp = new URLSearchParams({
      chat,
      format,
      redact: String(redact),
    })
    return `/api/admin/export?${sp.toString()}`
  },

  tokens: () => reqJSON<{ count: number; tokens: TokenRecord[] }>("/api/admin/tokens"),

  createToken: (data: { name: string; chats: string[]; groups?: string[]; max_age_days: number }) =>
    reqJSON<{ token: string; record: TokenRecord }>("/api/admin/tokens", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  updateToken: (name: string, data: { chats: string[]; groups: string[]; max_age_days: number }) =>
    reqJSON<{ record: TokenRecord }>(`/api/admin/tokens/${encodeURIComponent(name)}`, {
      method: "PATCH",
      body: JSON.stringify(data),
    }),

  revokeToken: (name: string) =>
    reqJSON<{ revoked: boolean }>(`/api/admin/tokens/${encodeURIComponent(name)}`, {
      method: "DELETE",
    }),

  getSettings: () => reqJSON<AppSettings>("/api/admin/settings"),

  updateSettings: (settings: AppSettings) =>
    reqJSON<AppSettings>("/api/admin/settings", {
      method: "PUT",
      body: JSON.stringify(settings),
    }),

  getConnectors: () => reqJSON<ConnectorsResponse>("/api/admin/connectors"),

  updateCrateConnector: (cfg: Partial<CrateConnectorConfig>) =>
    reqJSON<{ active_backend: "crate" | "local"; crate: CrateConnectorConfig }>(
      "/api/admin/connectors/crate",
      {
        method: "PUT",
        body: JSON.stringify(cfg),
      }
    ),

  testCrateConnector: (cfg: Partial<CrateConnectorConfig>) =>
    reqJSON<ConnectorTestResult>("/api/admin/connectors/crate/test", {
      method: "POST",
      body: JSON.stringify(cfg),
    }),

  pause: () => reqJSON<{ paused: boolean }>("/api/admin/pause", { method: "POST" }),
  resume: () => reqJSON<{ paused: boolean }>("/api/admin/resume", { method: "POST" }),

  testRedaction: (payload: {
    sample: string
    card_numbers?: boolean
    otp?: boolean
    keywords?: string[]
    max_text_len?: number
  }) =>
    reqJSON<{ raw: string; redacted: string; changed: boolean; truncated: boolean }>(
      "/api/admin/redaction/test",
      {
        method: "POST",
        body: JSON.stringify(payload),
      }
    ),

  audit: (params?: { token?: string; endpoint?: string; limit?: number; offset?: number }) => {
    const sp = new URLSearchParams()
    if (params?.token) sp.set("token", params.token)
    if (params?.endpoint) sp.set("endpoint", params.endpoint)
    if (params?.limit) sp.set("limit", String(params.limit))
    if (params?.offset) sp.set("offset", String(params.offset))
    const qs = sp.toString()
    return reqJSON<{ total: number; entries: AuditEntry[]; summary: AuditSummary }>(
      `/api/admin/audit${qs ? `?${qs}` : ""}`
    )
  },

  logs: (limit = 120) =>
    reqJSON<{ count: number; entries: LogEntry[] }>(`/api/admin/logs?limit=${limit}`),

  resetSession: () =>
    reqJSON<{ reset: string; wa_status: WAStatus }>("/api/admin/reset/session", {
      method: "POST",
    }),

  resetAccount: () =>
    reqJSON<{ reset: string; wa_status: WAStatus }>("/api/admin/reset/account", {
      method: "POST",
    }),

  resetAll: (confirm: string) =>
    reqJSON<{ reset: string; wa_status: WAStatus }>("/api/admin/reset/all", {
      method: "POST",
      body: JSON.stringify({ confirm }),
    }),
}
