export interface WAStatus {
  account_id?: string
  state: "disconnected" | "connecting" | "qr_pending" | "connected" | "logged_out" | "error"
  qr_code?: string
  phone?: string
  push_name?: string
  last_error?: string
  connected_at?: number
}

export interface AccountRef {
  id: string
  name: string
  color?: string
  phone?: string
}

export interface AccountWithStatus {
  id: string
  name: string
  color?: string
  phone?: string
  push_name?: string
  session_path?: string
  paused: boolean
  chat_count: number
  message_count: number
  created_at: number
  updated_at: number
  status: WAStatus
  session_display?: string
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
  account_id?: string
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
  accounts?: AccountWithStatus[]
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
  account_id: string
  account_name?: string
  account_color?: string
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
  last_message_text?: string
  last_message_redacted?: string
  last_message_type?: string
  last_message_from_me?: boolean
  last_message_sender?: string
}

export interface WhitelistUpdateItem {
  account_id?: string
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
  account_id?: string
  account?: string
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
  account_id?: string
  account?: string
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
  accounts: string[]
  account_refs?: AccountRef[]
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
  account_id?: string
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

  overview: (account?: string) => {
    const qs = account && account !== "all" ? `?account=${encodeURIComponent(account)}` : ""
    return reqJSON<OverviewResponse>(`/api/admin/overview${qs}`)
  },
  waStatus: () => reqJSON<WAStatus>("/api/admin/wa/status"),
  waConnect: () => reqJSON<WAStatus>("/api/admin/wa/connect", { method: "POST" }),
  waLogout: () => reqJSON<WAStatus>("/api/admin/wa/logout", { method: "POST" }),
  waRefreshDirectory: (account?: string) => {
    const qs = account && account !== "all" ? `?account=${encodeURIComponent(account)}` : ""
    return reqJSON<{ updated: number }>(`/api/admin/wa/refresh-directory${qs}`, { method: "POST" })
  },

  accounts: () => reqJSON<{ count: number; accounts: AccountWithStatus[] }>("/api/admin/accounts"),
  createAccount: (data: { name: string; color?: string }) =>
    reqJSON<AccountWithStatus>("/api/admin/accounts", {
      method: "POST",
      body: JSON.stringify(data),
    }),
  updateAccount: (id: string, data: { name: string; color?: string }) =>
    reqJSON<AccountWithStatus>(`/api/admin/accounts/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: JSON.stringify(data),
    }),
  deleteAccount: (id: string) =>
    reqJSON<{ deleted: boolean; id: string }>(`/api/admin/accounts/${encodeURIComponent(id)}`, {
      method: "DELETE",
    }),
  accountConnect: (id: string) =>
    reqJSON<WAStatus>(`/api/admin/accounts/${encodeURIComponent(id)}/connect`, { method: "POST" }),
  accountLogout: (id: string) =>
    reqJSON<WAStatus>(`/api/admin/accounts/${encodeURIComponent(id)}/logout`, { method: "POST" }),
  accountResetSession: (id: string) =>
    reqJSON<{ reset: string; account_id: string; wa_status: WAStatus }>(
      `/api/admin/accounts/${encodeURIComponent(id)}/reset-session`,
      { method: "POST" }
    ),
  accountResetData: (id: string) =>
    reqJSON<{ reset: string; account_id: string; wa_status: WAStatus }>(
      `/api/admin/accounts/${encodeURIComponent(id)}/reset-data`,
      { method: "POST" }
    ),
  accountPause: (id: string) =>
    reqJSON<{ account_id: string; paused: boolean }>(
      `/api/admin/accounts/${encodeURIComponent(id)}/pause`,
      { method: "POST" }
    ),
  accountResume: (id: string) =>
    reqJSON<{ account_id: string; paused: boolean }>(
      `/api/admin/accounts/${encodeURIComponent(id)}/resume`,
      { method: "POST" }
    ),
  accountRefreshDirectory: (id: string) =>
    reqJSON<{ account_id: string; updated: number }>(
      `/api/admin/accounts/${encodeURIComponent(id)}/refresh-directory`,
      { method: "POST" }
    ),

  directory: (params?: {
    account?: string
    q?: string
    type?: string
    whitelisted?: string
    group?: string
    limit?: number
    offset?: number
  }) => {
    const sp = new URLSearchParams()
    if (params?.account && params.account !== "all") sp.set("account", params.account)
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

  setChatGroups: (jid: string, groupIds: string[], accountId?: string) =>
    reqJSON<{ account_id?: string; jid: string; groups: ChatGroupRef[] }>(
      `/api/admin/chats/${encodeURIComponent(jid)}/groups`,
      {
        method: "PUT",
        body: JSON.stringify({ account_id: accountId || undefined, group_ids: groupIds }),
      }
    ),

  updateWhitelist: (updates: WhitelistUpdateItem[]) =>
    reqJSON<{ updated: number; added_members?: number }>("/api/admin/whitelist", {
      method: "PUT",
      body: JSON.stringify({ updates }),
    }),

  whitelistGroupMembers: (groupJID: string, accountId?: string) =>
    reqJSON<{ account_id?: string; group_jid: string; added_members: number; total_members: number }>(
      "/api/admin/whitelist/group-members",
      {
        method: "POST",
        body: JSON.stringify({ account_id: accountId || undefined, group_jid: groupJID }),
      }
    ),

  purgeChat: (jid: string, accountId?: string) => {
    const qs = accountId ? `?account=${encodeURIComponent(accountId)}` : ""
    return reqJSON<{ deleted: number }>(`/api/admin/chats/${encodeURIComponent(jid)}/purge${qs}`, {
      method: "DELETE",
    })
  },

  syncChat: (chatJID: string, maxChunks = 10, accountId?: string) =>
    reqJSON<SyncJob>("/api/admin/sync/chat", {
      method: "POST",
      body: JSON.stringify({ account_id: accountId || undefined, chat_jid: chatJID, max_chunks: maxChunks }),
    }),

  syncAll: (maxChunks = 10, onlyGaps = false, accountId?: string) =>
    reqJSON<{ count: number; only_gaps?: boolean; jobs: SyncJob[] }>("/api/admin/sync/all", {
      method: "POST",
      body: JSON.stringify({
        account_id: accountId && accountId !== "all" ? accountId : undefined,
        max_chunks: maxChunks,
        only_gaps: onlyGaps,
      }),
    }),

  syncJobs: (account?: string) => {
    const qs = account && account !== "all" ? `?account=${encodeURIComponent(account)}` : ""
    return reqJSON<{ count: number; jobs: SyncJob[] }>(`/api/admin/sync/jobs${qs}`)
  },

  cancelSyncJob: (id: number) =>
    reqJSON<{ cancelled: boolean }>(`/api/admin/sync/jobs/${id}/cancel`, { method: "POST" }),

  backfillWhitelistedMedia: (accountId?: string) =>
    reqJSON<{ enabled_chats: number; queued: number }>("/api/admin/media/backfill", {
      method: "POST",
      body: JSON.stringify({
        account_id: accountId && accountId !== "all" ? accountId : undefined,
      }),
    }),

  importExport: (file: File, chatJID: string, chatLabel: string, autoWhitelist = true, accountId?: string) => {
    const fd = new FormData()
    fd.append("file", file)
    fd.append("chat_jid", chatJID)
    fd.append("chat_label", chatLabel)
    fd.append("auto_whitelist", String(autoWhitelist))
    if (accountId && accountId !== "all") {
      fd.append("account_id", accountId)
    }
    return reqJSON<ImportResult>("/api/admin/import", {
      method: "POST",
      body: fd,
    })
  },

  messages: (params: { account?: string; chat: string; msg_type?: string; limit?: number; before?: number }) => {
    const sp = new URLSearchParams({ chat: params.chat })
    if (params.account && params.account !== "all") sp.set("account", params.account)
    if (params.msg_type && params.msg_type !== "all") sp.set("msg_type", params.msg_type)
    if (params.limit) sp.set("limit", String(params.limit))
    if (params.before) sp.set("before", String(params.before))
    return reqJSON<{ chat: string; count: number; messages: AdminMessage[] }>(
      `/api/admin/messages?${sp.toString()}`
    )
  },

  messageContext: (params: {
    account?: string
    chat: string
    message_id: string
    before?: number
    after?: number
  }) => {
    const sp = new URLSearchParams({
      chat: params.chat,
      message_id: params.message_id,
    })
    if (params.account && params.account !== "all") sp.set("account", params.account)
    if (params.before !== undefined) sp.set("before", String(params.before))
    if (params.after !== undefined) sp.set("after", String(params.after))
    return reqJSON<{
      chat: string
      message_id: string
      count: number
      has_older: boolean
      has_newer: boolean
      messages: AdminMessage[]
    }>(`/api/admin/messages/context?${sp.toString()}`)
  },

  search: (params: { account?: string; q: string; chat?: string; group?: string; msg_type?: string; limit?: number }) => {
    const sp = new URLSearchParams({ q: params.q })
    if (params.account && params.account !== "all") sp.set("account", params.account)
    if (params.chat && params.chat !== "all") sp.set("chat", params.chat)
    if (params.group && params.group !== "all") sp.set("group", params.group)
    if (params.msg_type && params.msg_type !== "all") sp.set("msg_type", params.msg_type)
    if (params.limit) sp.set("limit", String(params.limit))
    return reqJSON<{ query: string; count: number; results: AdminSearchResult[] }>(
      `/api/admin/search?${sp.toString()}`
    )
  },

  chatStats: (chat: string, account?: string) => {
    const qs = account && account !== "all" ? `?account=${encodeURIComponent(account)}` : ""
    return reqJSON<ChatStats>(`/api/admin/chats/${encodeURIComponent(chat)}/stats${qs}`)
  },

  exportUrl: (chat: string, format: "json" | "md" | "csv" | "txt", redact: boolean, account?: string) => {
    const sp = new URLSearchParams({
      chat,
      format,
      redact: String(redact),
    })
    if (account && account !== "all") sp.set("account", account)
    return `/api/admin/export?${sp.toString()}`
  },

  tokens: () => reqJSON<{ count: number; tokens: TokenRecord[] }>("/api/admin/tokens"),

  createToken: (data: {
    name: string
    chats: string[]
    groups?: string[]
    accounts?: string[]
    max_age_days: number
  }) =>
    reqJSON<{ token: string; record: TokenRecord }>("/api/admin/tokens", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  updateToken: (
    name: string,
    data: { chats: string[]; groups: string[]; accounts?: string[]; max_age_days: number }
  ) =>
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

  resetSession: (accountId?: string) =>
    reqJSON<{ reset: string; account_id?: string; wa_status: WAStatus }>("/api/admin/reset/session", {
      method: "POST",
      body: JSON.stringify({ account_id: accountId || undefined }),
    }),

  resetAccount: (accountId?: string) =>
    reqJSON<{ reset: string; account_id?: string; wa_status: WAStatus }>("/api/admin/reset/account", {
      method: "POST",
      body: JSON.stringify({ account_id: accountId || undefined }),
    }),

  resetAll: (confirm: string) =>
    reqJSON<{ reset: string; wa_status: WAStatus }>("/api/admin/reset/all", {
      method: "POST",
      body: JSON.stringify({ confirm }),
    }),
}
