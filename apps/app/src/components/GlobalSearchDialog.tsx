import React, { useEffect, useMemo, useRef, useState } from "react"
import { useNavigate } from "@tanstack/react-router"
import {
  Activity,
  CheckSquare,
  CornerDownLeft,
  KeyRound,
  LayoutDashboard,
  Loader2,
  MessageSquareText,
  Plug,
  Search,
  ShieldCheck,
  Users,
  X,
} from "lucide-react"
import {
  type AccountWithStatus,
  type AdminSearchResult,
  api,
  type DirectoryEntry,
} from "@/lib/api"
import type { TranslationKey } from "@/lib/i18n"
import { cn, formatNumber, formatRelativeTime } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog"

interface NavTarget {
  to:
    | "/app"
    | "/app/ui/whitelist"
    | "/app/ui/chats"
    | "/app/ui/mcp"
    | "/app/ui/connectors"
    | "/app/ui/privacy"
    | "/app/ui/audit"
  labelKey: TranslationKey
  icon: React.ComponentType<{ className?: string }>
  keywords: string
}

const NAV_TARGETS: NavTarget[] = [
  { to: "/app", labelKey: "nav.dashboard", icon: LayoutDashboard, keywords: "dashboard home overview status" },
  { to: "/app/ui/whitelist", labelKey: "nav.whitelist", icon: CheckSquare, keywords: "whitelist sync groups contacts" },
  { to: "/app/ui/chats", labelKey: "nav.chats", icon: MessageSquareText, keywords: "chat explorer messages history" },
  { to: "/app/ui/mcp", labelKey: "nav.mcp", icon: KeyRound, keywords: "mcp tokens api keys auth" },
  { to: "/app/ui/connectors", labelKey: "nav.connectors", icon: Plug, keywords: "connectors s3 crate integration" },
  { to: "/app/ui/privacy", labelKey: "nav.privacy", icon: ShieldCheck, keywords: "privacy redaction pii rules" },
  { to: "/app/ui/audit", labelKey: "nav.audit", icon: Activity, keywords: "audit logs activity" },
]

type PaletteItem =
  | { kind: "page"; id: string; target: NavTarget }
  | { kind: "chat"; id: string; entry: DirectoryEntry }
  | { kind: "message"; id: string; msg: AdminSearchResult }

interface GlobalSearchDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  selectedAccountId: string
  accounts: AccountWithStatus[]
}

export function GlobalSearchDialog({
  open,
  onOpenChange,
  selectedAccountId,
  accounts,
}: GlobalSearchDialogProps) {
  const navigate = useNavigate()
  const { t } = useLanguage()
  const inputRef = useRef<HTMLInputElement>(null)

  const [query, setQuery] = useState("")
  const [chats, setChats] = useState<DirectoryEntry[]>([])
  const [messages, setMessages] = useState<AdminSearchResult[]>([])
  const [loadingChats, setLoadingChats] = useState(false)
  const [loadingMessages, setLoadingMessages] = useState(false)
  const [activeIndex, setActiveIndex] = useState(0)

  const trimmed = query.trim()

  useEffect(() => {
    if (!open) {
      setQuery("")
      setMessages([])
      setActiveIndex(0)
      return
    }
    const timer = window.setTimeout(() => inputRef.current?.focus(), 10)
    return () => window.clearTimeout(timer)
  }, [open])

  useEffect(() => {
    if (!open) return
    let cancelled = false
    const delay = trimmed ? 180 : 0
    setLoadingChats(true)

    const timer = window.setTimeout(() => {
      api
        .directory({
          account: selectedAccountId,
          q: trimmed || undefined,
          whitelisted: "true",
          limit: 6,
        })
        .then((res) => {
          if (!cancelled) {
            setChats(res.entries ?? [])
          }
        })
        .catch(() => {
          if (!cancelled) setChats([])
        })
        .finally(() => {
          if (!cancelled) setLoadingChats(false)
        })
    }, delay)

    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [open, trimmed, selectedAccountId])

  useEffect(() => {
    if (!open || trimmed.length < 2) {
      setMessages([])
      setLoadingMessages(false)
      return
    }
    let cancelled = false
    setLoadingMessages(true)

    const timer = window.setTimeout(() => {
      api
        .search({
          account: selectedAccountId,
          q: trimmed,
          limit: 8,
        })
        .then((res) => {
          if (!cancelled) {
            setMessages(res.results ?? [])
          }
        })
        .catch(() => {
          if (!cancelled) setMessages([])
        })
        .finally(() => {
          if (!cancelled) setLoadingMessages(false)
        })
    }, 240)

    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [open, trimmed, selectedAccountId])

  const filteredPages = useMemo(() => {
    if (!trimmed) return NAV_TARGETS
    const q = trimmed.toLowerCase()
    return NAV_TARGETS.filter((item) => {
      const label = t(item.labelKey).toLowerCase()
      return label.includes(q) || item.keywords.includes(q)
    })
  }, [trimmed, t])

  const items = useMemo<PaletteItem[]>(() => {
    const list: PaletteItem[] = []
    for (const target of filteredPages) {
      list.push({ kind: "page", id: `page:${target.to}`, target })
    }
    for (const entry of chats) {
      list.push({ kind: "chat", id: `chat:${entry.account_id}:${entry.jid}`, entry })
    }
    for (const msg of messages) {
      list.push({ kind: "message", id: `msg:${msg.account_id ?? ""}:${msg.chat_jid}:${msg.id}`, msg })
    }
    return list
  }, [filteredPages, chats, messages])

  useEffect(() => {
    setActiveIndex(0)
  }, [trimmed, items.length])

  const activateItem = (item: PaletteItem) => {
    onOpenChange(false)
    if (item.kind === "page") {
      void navigate({ to: item.target.to })
      return
    }
    if (item.kind === "chat") {
      const search = {
        chat: item.entry.jid,
        ...(item.entry.account_id ? { account: item.entry.account_id } : {}),
      }
      if (typeof window !== "undefined") {
        window.dispatchEvent(new CustomEvent("reed:chat-jump", { detail: search }))
      }
      void navigate({
        to: "/app/ui/chats",
        search,
      })
      return
    }
    const search = {
      chat: item.msg.chat_jid,
      ...(item.msg.account_id ? { account: item.msg.account_id } : {}),
      ...(item.msg.id ? { msg: item.msg.id } : {}),
    }
    if (typeof window !== "undefined") {
      window.dispatchEvent(new CustomEvent("reed:chat-jump", { detail: search }))
    }
    void navigate({
      to: "/app/ui/chats",
      search,
    })
  }

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (items.length === 0) return
    if (e.key === "ArrowDown") {
      e.preventDefault()
      setActiveIndex((prev) => (prev + 1) % items.length)
    } else if (e.key === "ArrowUp") {
      e.preventDefault()
      setActiveIndex((prev) => (prev - 1 + items.length) % items.length)
    } else if (e.key === "Enter") {
      e.preventDefault()
      const current = items[activeIndex]
      if (current) activateItem(current)
    }
  }

  const multiAccount = selectedAccountId === "all" && accounts.length > 1
  const isLoading = loadingChats || loadingMessages
  const pageOffset = 0
  const chatOffset = filteredPages.length
  const messageOffset = filteredPages.length + chats.length

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="p-0 gap-0 overflow-hidden sm:max-w-xl [&>button]:hidden">
        <DialogTitle className="sr-only">{t("search.dialogTitle")}</DialogTitle>
        <DialogDescription className="sr-only">{t("search.dialogDesc")}</DialogDescription>

        <div className="flex items-center border-b border-border px-4">
          <Search className="mr-2.5 h-4 w-4 shrink-0 text-muted-foreground" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder={t("search.inputPlaceholder")}
            className="flex h-12 w-full bg-transparent py-3 text-sm outline-none placeholder:text-muted-foreground"
            aria-label={t("search.dialogTitle")}
          />
          {isLoading ? (
            <Loader2 className="ml-2 h-4 w-4 shrink-0 animate-spin text-muted-foreground" />
          ) : query ? (
            <button
              type="button"
              onClick={() => setQuery("")}
              className="ml-2 inline-flex h-7 w-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
              aria-label={t("common.clearSearch")}
            >
              <X className="h-3.5 w-3.5" />
            </button>
          ) : null}
        </div>

        <div className="max-h-[min(62vh,440px)] overflow-y-auto p-2 space-y-3">
          {items.length === 0 && !isLoading && (
            <div className="py-10 text-center text-sm text-muted-foreground">
              {trimmed ? t("search.empty", { query: trimmed }) : t("search.messagesHint")}
            </div>
          )}

          {filteredPages.length > 0 && (
            <div>
              <div className="px-2 py-1 text-[11px] font-medium text-muted-foreground">
                {t("search.pagesGroup")}
              </div>
              <div className="space-y-0.5">
                {filteredPages.map((target, idx) => {
                  const globalIdx = pageOffset + idx
                  const active = globalIdx === activeIndex
                  const Icon = target.icon
                  return (
                    <button
                      key={target.to}
                      type="button"
                      onMouseEnter={() => setActiveIndex(globalIdx)}
                      onClick={() =>
                        activateItem({ kind: "page", id: `page:${target.to}`, target })
                      }
                      className={cn(
                        "flex w-full items-center justify-between rounded-md px-2.5 py-2 text-left text-sm transition-colors",
                        active ? "bg-accent text-accent-foreground" : "hover:bg-accent/50"
                      )}
                    >
                      <span className="flex items-center gap-2.5 min-w-0">
                        <Icon className="h-4 w-4 shrink-0 text-muted-foreground" />
                        <span className="truncate font-medium">{t(target.labelKey)}</span>
                      </span>
                      {active && <CornerDownLeft className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />}
                    </button>
                  )
                })}
              </div>
            </div>
          )}

          {chats.length > 0 && (
            <div>
              <div className="px-2 py-1 text-[11px] font-medium text-muted-foreground">
                {t("search.chatsGroup")}
              </div>
              <div className="space-y-0.5">
                {chats.map((entry, idx) => {
                  const globalIdx = chatOffset + idx
                  const active = globalIdx === activeIndex
                  const displayName = entry.label || entry.name || entry.jid
                  return (
                    <button
                      key={`${entry.account_id}:${entry.jid}`}
                      type="button"
                      onMouseEnter={() => setActiveIndex(globalIdx)}
                      onClick={() =>
                        activateItem({
                          kind: "chat",
                          id: `chat:${entry.account_id}:${entry.jid}`,
                          entry,
                        })
                      }
                      className={cn(
                        "flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-2 text-left text-sm transition-colors",
                        active ? "bg-accent text-accent-foreground" : "hover:bg-accent/50"
                      )}
                    >
                      <span className="flex items-center gap-2.5 min-w-0">
                        {entry.is_group ? (
                          <Users className="h-4 w-4 shrink-0 text-muted-foreground" />
                        ) : (
                          <MessageSquareText className="h-4 w-4 shrink-0 text-muted-foreground" />
                        )}
                        <span className="truncate font-medium">{displayName}</span>
                        {multiAccount && entry.account_name && (
                          <Badge variant="outline" className="h-4 px-1.5 text-[10px] shrink-0">
                            {entry.account_name}
                          </Badge>
                        )}
                      </span>
                      <span className="text-[11px] text-muted-foreground tabular-nums shrink-0">
                        {t("search.messagesCount", { count: formatNumber(entry.message_count) })}
                      </span>
                    </button>
                  )
                })}
              </div>
            </div>
          )}

          {messages.length > 0 && (
            <div>
              <div className="px-2 py-1 text-[11px] font-medium text-muted-foreground">
                {t("search.messagesGroup")}
              </div>
              <div className="space-y-0.5">
                {messages.map((msg, idx) => {
                  const globalIdx = messageOffset + idx
                  const active = globalIdx === activeIndex
                  const preview = msg.snippet || msg.text || msg.redacted_snippet || msg.redacted_text
                  return (
                    <button
                      key={`${msg.account_id ?? ""}:${msg.chat_jid}:${msg.id}`}
                      type="button"
                      onMouseEnter={() => setActiveIndex(globalIdx)}
                      onClick={() =>
                        activateItem({
                          kind: "message",
                          id: `msg:${msg.account_id ?? ""}:${msg.chat_jid}:${msg.id}`,
                          msg,
                        })
                      }
                      className={cn(
                        "flex w-full flex-col gap-0.5 rounded-md px-2.5 py-2 text-left transition-colors",
                        active ? "bg-accent text-accent-foreground" : "hover:bg-accent/50"
                      )}
                    >
                      <div className="flex w-full items-center justify-between gap-2 text-xs">
                        <span className="font-medium truncate">
                          {msg.chat || msg.chat_jid}
                          {msg.sender ? ` · ${msg.sender}` : ""}
                        </span>
                        <span className="text-[11px] text-muted-foreground shrink-0">
                          {formatRelativeTime(msg.ts)}
                        </span>
                      </div>
                      <p className="text-xs text-muted-foreground line-clamp-1">
                        {preview}
                      </p>
                    </button>
                  )
                })}
              </div>
            </div>
          )}
        </div>

        <div className="flex items-center justify-between border-t border-border bg-surface-subtle px-4 py-2.5 text-[11px] text-muted-foreground">
          <div className="flex items-center gap-3">
            <span className="flex items-center gap-1">
              <kbd className="rounded border bg-background px-1 py-0.5 font-mono text-[10px]">↑↓</kbd>
              {t("search.navHint")}
            </span>
            <span className="flex items-center gap-1">
              <kbd className="rounded border bg-background px-1 py-0.5 font-mono text-[10px]">↵</kbd>
              {t("search.openHint")}
            </span>
          </div>
          <span className="flex items-center gap-1">
            <kbd className="rounded border bg-background px-1 py-0.5 font-mono text-[10px]">esc</kbd>
            {t("search.closeHint")}
          </span>
        </div>
      </DialogContent>
    </Dialog>
  )
}
