import React, {
  lazy,
  Suspense,
  useCallback,
  useDeferredValue,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react"
import { useVirtualizer } from "@tanstack/react-virtual"
import {
  ArrowDown,
  ArrowLeft,
  BarChart3,
  ChevronLeft,
  ChevronRight,
  Download,
  Ellipsis,
  Eye,
  Forward,
  History,
  MessageSquareText,
  Pencil,
  Pin,
  Search,
  ShieldCheck,
  Users,
  X,
} from "lucide-react"
import { toast } from "sonner"
import {
  type AccountWithStatus,
  type AdminMessage,
  type AdminSearchResult,
  api,
  type ChatGroup,
  type ChatStats,
  type DirectoryEntry,
  type WAStatus,
} from "@/lib/api"
import {
  getDirectoryWhitelistedCache,
  getMessagesCache,
  setCached,
  setMessagesCache,
} from "@/lib/cache"
import { getGroupColorStyle } from "@/lib/groups"
import { cn, formatNumber, formatRelativeTime, formatUnixDate } from "@/lib/utils"
import {
  buildMessageMediaUrl,
  ChatImageAlbumBubble,
  ChatMessageBubble,
  formatMsgTypeLabel,
} from "@/components/ChatMessageBubble"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { EmptyState } from "@/components/ui/empty-state"
import { SearchInput } from "@/components/ui/search-input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"

const ChatStatsDialog = lazy(() =>
  import("@/components/ChatStatsDialog").then((m) => ({ default: m.ChatStatsDialog }))
)

interface ChatsPageProps {
  waStatus: WAStatus
  accounts: AccountWithStatus[]
  selectedAccountId: string
  eventTick?: number
  urlChat?: string
  urlAccount?: string
  urlMsg?: string
  onUrlChatChange?: (chat?: string, account?: string, msg?: string) => void
}

function getInitials(label: string) {
  const clean = label.trim()
  if (!clean) return "?"
  const parts = clean.split(/\s+/).filter(Boolean)
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase()
  return (parts[0][0] + parts[1][0]).toUpperCase()
}

function formatDayKey(ts: number) {
  const d = new Date(ts * 1000)
  return `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`
}

type TimelineItem =
  | { kind: "load-older"; key: string }
  | { kind: "load-newer"; key: string }
  | { kind: "day"; key: string; label: string }
  | {
      kind: "message"
      key: string
      msg: AdminMessage
      isFirstInGroup: boolean
    }
  | {
      kind: "image-album"
      key: string
      msgs: AdminMessage[]
      isFirstInGroup: boolean
    }

function formatLastMessagePreview(
  c: DirectoryEntry,
  aiView: boolean,
  t: (key: any, vars?: any) => string
): string {
  const rawText = aiView ? (c.last_message_redacted ?? c.last_message_text) : c.last_message_text
  const body =
    rawText?.trim() || (c.last_message_type ? formatMsgTypeLabel(c.last_message_type, t) : "")
  if (!body) {
    return t("chats.noMessagesPreview")
  }
  if (c.last_message_from_me) {
    return `${t("chats.youPrefix")}: ${body}`
  }
  if (c.is_group && c.last_message_sender) {
    return `${c.last_message_sender}: ${body}`
  }
  return body
}

type ScrollIntent =
  | { type: "bottom" }
  | { type: "preserve"; anchorKey: string; anchorOffset: number }
  | { type: "message"; messageId: string }
  | { type: "none" }

function mergeChronologicalMessages(existing: AdminMessage[], latestBatch: AdminMessage[]): AdminMessage[] {
  if (existing.length === 0) return latestBatch
  if (latestBatch.length === 0) return existing
  const oldestLatestTS = latestBatch[0].ts
  const byId = new Map<string, AdminMessage>()
  for (const m of existing) {
    if (m.ts < oldestLatestTS) {
      byId.set(m.id, m)
    }
  }
  for (const m of latestBatch) {
    byId.set(m.id, m)
  }
  return Array.from(byId.values()).sort((a, b) => a.ts - b.ts)
}

export function ChatsPage({
  waStatus,
  accounts,
  selectedAccountId,
  eventTick = 0,
  urlChat = "",
  urlAccount = "",
  urlMsg = "",
  onUrlChatChange,
}: ChatsPageProps) {
  const { language, t } = useLanguage()

  const showAccountBadge = selectedAccountId === "all" && accounts.length > 1
  const accountMap = useMemo(() => new Map(accounts.map((a) => [a.id, a])), [accounts])

  const [isDesktop, setIsDesktop] = useState<boolean>(() =>
    typeof window !== "undefined" ? window.innerWidth >= 1024 : true
  )
  useEffect(() => {
    const mql = window.matchMedia("(min-width: 1024px)")
    const onChange = () => setIsDesktop(mql.matches)
    mql.addEventListener("change", onChange)
    setIsDesktop(mql.matches)
    return () => mql.removeEventListener("change", onChange)
  }, [])

  const cachedChats = selectedAccountId === "all" ? getDirectoryWhitelistedCache() : undefined
  const [mode, setMode] = useState<"viewer" | "search">("viewer")
  const [chats, setChats] = useState<DirectoryEntry[]>(() => cachedChats ?? [])
  const [groups, setGroups] = useState<ChatGroup[]>([])
  const [selectedGroup, setSelectedGroup] = useState<string>("all")
  const [chatFilter, setChatFilter] = useState("")
  const deferredChatFilter = useDeferredValue(chatFilter)
  const [selectedChat, setSelectedChat] = useState<string>(urlChat)
  const [selectedChatAccount, setSelectedChatAccount] = useState<string>(
    urlAccount || (selectedAccountId !== "all" ? selectedAccountId : "")
  )
  const [mobileShowChat, setMobileShowChat] = useState<boolean>(() => Boolean(urlChat))
  const [msgType, setMsgType] = useState("all")
  const [aiView, setAiView] = useState(true)

  const [messages, setMessages] = useState<AdminMessage[]>(() => {
    if (!urlChat) return []
    const cached = getMessagesCache(urlChat, "all", urlAccount || "all")
    if (!cached) return []
    if (urlMsg && !cached.some((m) => m.id === urlMsg)) return []
    return cached
  })
  const [loadingMsgs, setLoadingMsgs] = useState(false)
  const [loadingOlder, setLoadingOlder] = useState(false)
  const [loadingNewer, setLoadingNewer] = useState(false)
  const [hasMoreOlder, setHasMoreOlder] = useState(false)
  const [hasMoreNewer, setHasMoreNewer] = useState(false)
  const [highlightedMsgId, setHighlightedMsgId] = useState<string | null>(null)
  const [pendingJump, setPendingJump] = useState<{
    chat: string
    account: string
    msgId: string
    nonce: number
  } | null>(() =>
    urlChat && urlMsg
      ? {
          chat: urlChat,
          account: urlAccount || (selectedAccountId !== "all" ? selectedAccountId : ""),
          msgId: urlMsg,
          nonce: 1,
        }
      : null
  )
  const chatListRef = useRef<HTMLDivElement>(null)
  const scrollContainerRef = useRef<HTMLDivElement>(null)
  const searchListRef = useRef<HTMLDivElement>(null)
  const scrollIntentRef = useRef<ScrollIntent>(
    urlChat && urlMsg ? { type: "message", messageId: urlMsg } : { type: "bottom" }
  )
  const initialScrollDoneRef = useRef(false)
  const loadingOlderRef = useRef(false)
  const loadingNewerRef = useRef(false)
  const loadingContextRef = useRef(false)
  const msgReqSeqRef = useRef(0)
  const messagesRef = useRef<AdminMessage[]>(messages)
  messagesRef.current = messages
  const hasMoreNewerRef = useRef(hasMoreNewer)
  hasMoreNewerRef.current = hasMoreNewer
  const highlightTimerRef = useRef<number | null>(null)
  const scrollRafRef = useRef<number | null>(null)
  const jumpNonceRef = useRef(urlChat && urlMsg ? 1 : 0)
  const lastHandledUrlRef = useRef<string>(`${urlChat}|${urlAccount}|${urlMsg}`)

  const [statsOpen, setStatsOpen] = useState(false)
  const [chatStats, setChatStats] = useState<ChatStats | null>(null)
  const [loadingStats, setLoadingStats] = useState(false)
  const [gallery, setGallery] = useState<{ messages: AdminMessage[]; index: number } | null>(null)

  const [searchQuery, setSearchQuery] = useState("")
  const [searchChat, setSearchChat] = useState("all")
  const [searchGroup, setSearchGroup] = useState("all")
  const [searchType, setSearchType] = useState("all")
  const [searchResults, setSearchResults] = useState<AdminSearchResult[]>([])
  const [searching, setSearching] = useState(false)
  const [syncingAll, setSyncingAll] = useState(false)

  const refreshChatList = useCallback(() => {
    Promise.all([
      api.directory({
        account: selectedAccountId !== "all" ? selectedAccountId : undefined,
        whitelisted: "true",
      }),
      api.groups().catch(() => ({ count: 0, groups: [] })),
    ])
      .then(([res, grpRes]) => {
        setChats(res.entries)
        setGroups(grpRes.groups)
        if (selectedAccountId === "all") {
          setCached("directory:whitelisted", res.entries)
        }
        setSelectedChat((prev) => {
          const exists = res.entries.some(
            (c) =>
              (c.label === prev || c.jid === prev) &&
              (!selectedChatAccount || (c.account_id || "default") === selectedChatAccount)
          )
          if (prev && exists) return prev
          if (isDesktop && res.entries.length > 0) {
            setSelectedChatAccount(res.entries[0].account_id || "default")
            return res.entries[0].label || res.entries[0].jid
          }
          return exists ? prev : ""
        })
      })
      .catch((err: any) => toast.error(err.message))
  }, [isDesktop, selectedAccountId, selectedChatAccount])

  useEffect(() => {
    refreshChatList()
  }, [refreshChatList])

  useEffect(() => {
    if (isDesktop && !selectedChat && chats.length > 0) {
      setSelectedChat(chats[0].label || chats[0].jid)
      setSelectedChatAccount(chats[0].account_id || "default")
    }
  }, [isDesktop, selectedChat, chats])

  const currentChatEntry = useMemo(
    () =>
      chats.find(
        (c) =>
          (c.label === selectedChat || c.jid === selectedChat) &&
          (!selectedChatAccount || (c.account_id || "default") === selectedChatAccount)
      ) ?? chats.find((c) => c.label === selectedChat || c.jid === selectedChat),
    [chats, selectedChat, selectedChatAccount]
  )
  const effectiveChatAccount =
    selectedChatAccount ||
    currentChatEntry?.account_id ||
    (selectedAccountId !== "all" ? selectedAccountId : undefined)

  const formatDayDivider = useCallback(
    (ts: number) => {
      const now = new Date()
      const target = new Date(ts * 1000)
      const todayKey = `${now.getFullYear()}-${now.getMonth()}-${now.getDate()}`
      const yest = new Date(now)
      yest.setDate(now.getDate() - 1)
      const yestKey = `${yest.getFullYear()}-${yest.getMonth()}-${yest.getDate()}`
      const targetKey = `${target.getFullYear()}-${target.getMonth()}-${target.getDate()}`
      if (targetKey === todayKey) return t("chats.today")
      if (targetKey === yestKey) return t("chats.yesterday")
      return target.toLocaleDateString(language === "en" ? "en-US" : "id-ID", {
        day: "numeric",
        month: "short",
        year: "numeric",
      })
    },
    [language, t]
  )

  const messageById = useMemo(() => {
    const map = new Map<string, AdminMessage>()
    for (const m of messages) {
      map.set(m.id, m)
    }
    return map
  }, [messages])

  const timelineItems = useMemo<TimelineItem[]>(() => {
    const items: TimelineItem[] = []
    if (hasMoreOlder && messages.length > 0) {
      items.push({ kind: "load-older", key: "load-older" })
    }
    for (let i = 0; i < messages.length; i++) {
      const m = messages[i]
      const prev = i > 0 ? messages[i - 1] : null

      const dayKey = formatDayKey(m.ts)
      const prevDayKey = prev ? formatDayKey(prev.ts) : null

      if (!prev || dayKey !== prevDayKey) {
        items.push({
          kind: "day",
          key: `day:${dayKey}`,
          label: formatDayDivider(m.ts),
        })
      }

      const sameAsPrev =
        Boolean(prev) &&
        dayKey === prevDayKey &&
        prev!.from_me === m.from_me &&
        (m.from_me || prev!.sender === m.sender) &&
        m.ts - prev!.ts <= 300

      if (m.has_media && m.type === "image" && !m.reply_to_id) {
        const albumMsgs: AdminMessage[] = [m]
        let j = i + 1
        while (j < messages.length) {
          const next = messages[j]
          const nextDayKey = formatDayKey(next.ts)
          const sameSender =
            nextDayKey === dayKey &&
            next.from_me === m.from_me &&
            (m.from_me || next.sender === m.sender) &&
            next.ts - albumMsgs[albumMsgs.length - 1].ts <= 300
          if (sameSender && next.has_media && next.type === "image" && !next.reply_to_id) {
            albumMsgs.push(next)
            j++
          } else {
            break
          }
        }
        if (albumMsgs.length >= 2) {
          items.push({
            kind: "image-album",
            key: `album:${m.id}`,
            msgs: albumMsgs,
            isFirstInGroup: !sameAsPrev,
          })
          i = j - 1
          continue
        }
      }

      items.push({
        kind: "message",
        key: `msg:${m.id}`,
        msg: m,
        isFirstInGroup: !sameAsPrev,
      })
    }
    if (hasMoreNewer && messages.length > 0) {
      items.push({ kind: "load-newer", key: "load-newer" })
    }
    return items
  }, [formatDayDivider, hasMoreNewer, hasMoreOlder, messages])

  const timelineItemsRef = useRef<TimelineItem[]>(timelineItems)
  timelineItemsRef.current = timelineItems

  const visibleChats = useMemo(() => {
    const q = deferredChatFilter.trim().toLowerCase()
    return chats.filter((c) => {
      if (selectedGroup === "ungrouped") {
        if (c.groups && c.groups.length > 0) return false
      } else if (selectedGroup !== "all") {
        if (!c.groups?.some((g) => g.id === selectedGroup)) return false
      }
      if (!q) return true
      return (c.label || c.name).toLowerCase().includes(q) || c.jid.toLowerCase().includes(q)
    })
  }, [chats, deferredChatFilter, selectedGroup])

  const chatVirtualizer = useVirtualizer({
    count: visibleChats.length,
    getScrollElement: () => chatListRef.current,
    estimateSize: () => 62,
    overscan: 10,
    getItemKey: (idx) => {
      const c = visibleChats[idx]
      return c ? `${c.account_id || "default"}::${c.jid}` : idx
    },
  })

  const messageVirtualizer = useVirtualizer({
    count: timelineItems.length,
    getScrollElement: () => scrollContainerRef.current,
    getItemKey: (idx) => timelineItems[idx]?.key ?? idx,
    estimateSize: (idx) => {
      const item = timelineItems[idx]
      if (!item) return 64
      if (item.kind === "load-older" || item.kind === "load-newer") return 44
      if (item.kind === "day") return 38
      if (item.kind === "image-album") {
        let h = 280
        if (item.isFirstInGroup) h += 16
        return h
      }
      const m = item.msg
      const text = aiView ? m.redacted_text : m.text
      const lineEst = text ? Math.min(12, Math.max(1, Math.ceil(text.length / 44))) : 0
      let h = 44 + lineEst * 20
      if (item.isFirstInGroup) h += 16
      if (m.forwarded || (m.forwarding_score && m.forwarding_score > 0)) h += 20
      if (m.reply_to_id) h += 44
      if (m.has_media && (m.type === "image" || m.type === "video")) h += 230
      else if (m.type !== "text") h += 52
      if (m.reactions && m.reactions.length > 0) h += 24
      return h
    },
    overscan: 12,
  })

  const searchVirtualizer = useVirtualizer({
    count: searchResults.length,
    getScrollElement: () => searchListRef.current,
    estimateSize: () => 104,
    overscan: 8,
    getItemKey: (idx) => {
      const hit = searchResults[idx]
      return hit ? `${hit.account_id || "default"}-${hit.chat_jid}-${hit.id}` : idx
    },
  })

  const triggerHighlight = useCallback((msgId: string) => {
    if (highlightTimerRef.current !== null) {
      window.clearTimeout(highlightTimerRef.current)
    }
    setHighlightedMsgId(msgId)
    highlightTimerRef.current = window.setTimeout(() => {
      setHighlightedMsgId((cur) => (cur === msgId ? null : cur))
      highlightTimerRef.current = null
    }, 2600)
  }, [])

  useEffect(() => {
    return () => {
      if (highlightTimerRef.current !== null) {
        window.clearTimeout(highlightTimerRef.current)
      }
      if (scrollRafRef.current !== null) {
        cancelAnimationFrame(scrollRafRef.current)
      }
    }
  }, [])

  const findTimelineIndexForMessage = useCallback(
    (items: TimelineItem[], targetId: string) =>
      items.findIndex(
        (item) =>
          (item.kind === "message" && item.msg.id === targetId) ||
          (item.kind === "image-album" && item.msgs.some((m) => m.id === targetId))
      ),
    []
  )

  const scrollToTimelineIndexCentered = useCallback(
    (targetIdx: number) => {
      if (targetIdx < 0) {
        initialScrollDoneRef.current = true
        return
      }
      if (scrollRafRef.current !== null) {
        cancelAnimationFrame(scrollRafRef.current)
      }
      messageVirtualizer.scrollToIndex(targetIdx, { align: "center" })
      scrollRafRef.current = requestAnimationFrame(() => {
        messageVirtualizer.scrollToIndex(targetIdx, { align: "center" })
        scrollRafRef.current = requestAnimationFrame(() => {
          messageVirtualizer.scrollToIndex(targetIdx, { align: "center" })
          scrollRafRef.current = null
          initialScrollDoneRef.current = true
        })
      })
    },
    [messageVirtualizer]
  )

  const loadMessages = useCallback(
    async (
      chatRef: string,
      accountRef: string | undefined,
      typeFilter: string,
      beforeTS?: number,
      silent = false
    ) => {
      if (!chatRef) return
      const reqSeq = beforeTS ? msgReqSeqRef.current : ++msgReqSeqRef.current
      if (beforeTS) {
        if (loadingOlderRef.current) return
        loadingOlderRef.current = true
        setLoadingOlder(true)
      } else if (!silent) {
        setLoadingMsgs(true)
      }

      let anchorKey = ""
      let anchorOffset = 0
      const viewport = scrollContainerRef.current
      if (beforeTS && viewport) {
        const vItems = messageVirtualizer.getVirtualItems()
        const anchorItem =
          vItems.find((vi) => timelineItems[vi.index]?.kind === "message") ?? vItems[0]
        if (anchorItem && timelineItems[anchorItem.index]) {
          anchorKey = timelineItems[anchorItem.index].key
          anchorOffset = anchorItem.start - viewport.scrollTop
        }
      }

      try {
        const res = await api.messages({
          account: accountRef,
          chat: chatRef,
          msg_type: typeFilter,
          limit: 50,
          before: beforeTS,
        })
        if (reqSeq !== msgReqSeqRef.current) return
        if (silent && !beforeTS && (hasMoreNewerRef.current || loadingContextRef.current)) return

        const chronological = [...res.messages].reverse()
        if (beforeTS) {
          if (anchorKey) {
            scrollIntentRef.current = { type: "preserve", anchorKey, anchorOffset }
          } else {
            scrollIntentRef.current = { type: "none" }
          }
          setMessages((prev) => {
            const seen = new Set(prev.map((m) => m.id))
            const older = chronological.filter((m) => !seen.has(m.id))
            return older.length > 0 ? [...older, ...prev] : prev
          })
          setHasMoreOlder(res.messages.length === 50)
        } else {
          const nearBottom =
            !viewport ||
            viewport.scrollHeight - viewport.scrollTop - viewport.clientHeight < 120
          scrollIntentRef.current =
            !silent || nearBottom ? { type: "bottom" } : { type: "none" }
          setMessages((prev) => {
            const next = silent ? mergeChronologicalMessages(prev, chronological) : chronological
            setMessagesCache(chatRef, typeFilter, chronological, accountRef || "all")
            return next
          })
          setHasMoreOlder((prevHasMore) => (silent ? prevHasMore : res.messages.length === 50))
        }
      } catch (err: any) {
        if (!silent) toast.error(err.message || t("chats.loadMsgsError"))
      } finally {
        if (beforeTS) {
          if (reqSeq === msgReqSeqRef.current) {
            loadingOlderRef.current = false
            setLoadingOlder(false)
          }
        } else if (reqSeq === msgReqSeqRef.current) {
          setLoadingMsgs(false)
        }
      }
    },
    [messageVirtualizer, t, timelineItems]
  )

  const loadMessageContext = useCallback(
    async (chatRef: string, accountRef: string | undefined, targetMsgId: string) => {
      if (!chatRef || !targetMsgId) return
      const reqSeq = ++msgReqSeqRef.current
      loadingContextRef.current = true
      loadingOlderRef.current = false
      setLoadingOlder(false)
      loadingNewerRef.current = false
      setLoadingNewer(false)
      initialScrollDoneRef.current = false
      setLoadingMsgs(true)
      try {
        const res = await api.messageContext({
          account: accountRef,
          chat: chatRef,
          message_id: targetMsgId,
          before: 25,
          after: 25,
        })
        if (reqSeq !== msgReqSeqRef.current) return
        hasMoreNewerRef.current = res.has_newer
        scrollIntentRef.current = { type: "message", messageId: targetMsgId }
        setMessages(res.messages)
        setHasMoreOlder(res.has_older)
        setHasMoreNewer(res.has_newer)
        triggerHighlight(targetMsgId)
      } catch (err: any) {
        if (reqSeq !== msgReqSeqRef.current) return
        toast.error(
          err?.status === 404
            ? t("chats.jumpTargetNotFound")
            : err.message || t("chats.loadMsgsError")
        )
        hasMoreNewerRef.current = false
        setHasMoreNewer(false)
        const nextAcc = accountRef || ""
        lastHandledUrlRef.current = `${chatRef}|${nextAcc}|`
        onUrlChatChange?.(chatRef, nextAcc || undefined, undefined)
        setPendingJump(null)
      } finally {
        if (reqSeq === msgReqSeqRef.current) {
          loadingContextRef.current = false
          setLoadingMsgs(false)
        }
      }
    },
    [onUrlChatChange, t, triggerHighlight]
  )

  const loadOlderMessages = useCallback(async () => {
    const currentMsgs = messagesRef.current
    if (!selectedChat || currentMsgs.length === 0 || loadingOlderRef.current) return
    if (msgType !== "all") {
      await loadMessages(selectedChat, effectiveChatAccount, msgType, currentMsgs[0].ts)
      return
    }
    const reqSeq = msgReqSeqRef.current
    loadingOlderRef.current = true
    setLoadingOlder(true)

    let anchorKey = ""
    let anchorOffset = 0
    const viewport = scrollContainerRef.current
    const items = timelineItemsRef.current
    if (viewport) {
      const vItems = messageVirtualizer.getVirtualItems()
      const anchorItem =
        vItems.find((vi) => items[vi.index]?.kind === "message" || items[vi.index]?.kind === "image-album") ??
        vItems[0]
      if (anchorItem && items[anchorItem.index]) {
        anchorKey = items[anchorItem.index].key
        anchorOffset = anchorItem.start - viewport.scrollTop
      }
    }

    try {
      const res = await api.messageContext({
        account: effectiveChatAccount,
        chat: selectedChat,
        message_id: currentMsgs[0].id,
        before: 50,
        after: 0,
      })
      if (reqSeq !== msgReqSeqRef.current) return
      if (anchorKey) {
        scrollIntentRef.current = { type: "preserve", anchorKey, anchorOffset }
      } else {
        scrollIntentRef.current = { type: "none" }
      }
      setMessages((prev) => {
        const seen = new Set(prev.map((m) => m.id))
        const older = res.messages.filter((m) => !seen.has(m.id))
        return older.length > 0 ? [...older, ...prev] : prev
      })
      setHasMoreOlder(res.has_older)
    } catch (err: any) {
      if (reqSeq !== msgReqSeqRef.current) return
      if (err?.status === 404 && currentMsgs[0]) {
        loadingOlderRef.current = false
        setLoadingOlder(false)
        await loadMessages(selectedChat, effectiveChatAccount, msgType, currentMsgs[0].ts)
        return
      }
      toast.error(err.message || t("chats.loadMsgsError"))
    } finally {
      if (reqSeq === msgReqSeqRef.current) {
        loadingOlderRef.current = false
        setLoadingOlder(false)
      }
    }
  }, [effectiveChatAccount, loadMessages, messageVirtualizer, msgType, selectedChat, t])

  const loadNewerMessages = useCallback(async () => {
    const currentMsgs = messagesRef.current
    if (!selectedChat || currentMsgs.length === 0 || loadingNewerRef.current) return
    const lastMsg = currentMsgs[currentMsgs.length - 1]
    const reqSeq = msgReqSeqRef.current
    loadingNewerRef.current = true
    setLoadingNewer(true)
    try {
      const res = await api.messageContext({
        account: effectiveChatAccount,
        chat: selectedChat,
        message_id: lastMsg.id,
        before: 0,
        after: 50,
      })
      if (reqSeq !== msgReqSeqRef.current) return
      scrollIntentRef.current = { type: "none" }
      setMessages((prev) => {
        const seen = new Set(prev.map((m) => m.id))
        const newer = res.messages.filter((m) => !seen.has(m.id))
        return newer.length > 0 ? [...prev, ...newer] : prev
      })
      hasMoreNewerRef.current = res.has_newer
      setHasMoreNewer(res.has_newer)
    } catch (err: any) {
      if (reqSeq !== msgReqSeqRef.current) return
      toast.error(err.message || t("chats.loadMsgsError"))
    } finally {
      if (reqSeq === msgReqSeqRef.current) {
        loadingNewerRef.current = false
        setLoadingNewer(false)
      }
    }
  }, [effectiveChatAccount, selectedChat, t])

  useLayoutEffect(() => {
    if (timelineItems.length === 0) return
    const intent = scrollIntentRef.current
    if (intent.type === "none") return

    const viewport = scrollContainerRef.current
    if (!viewport) return

    if (intent.type === "preserve") {
      const targetIdx = timelineItems.findIndex((item) => item.key === intent.anchorKey)
      if (targetIdx >= 0) {
        messageVirtualizer.scrollToIndex(targetIdx, { align: "start" })
        requestAnimationFrame(() => {
          if (scrollContainerRef.current) {
            scrollContainerRef.current.scrollTop -= intent.anchorOffset
          }
        })
      }
      scrollIntentRef.current = { type: "none" }
      return
    }

    if (intent.type === "message") {
      const targetIdx = findTimelineIndexForMessage(timelineItems, intent.messageId)
      scrollIntentRef.current = { type: "none" }
      scrollToTimelineIndexCentered(targetIdx)
      return
    }

    const lastIdx = timelineItems.length - 1
    if (scrollRafRef.current !== null) {
      cancelAnimationFrame(scrollRafRef.current)
    }
    messageVirtualizer.scrollToIndex(lastIdx, { align: "end" })
    scrollIntentRef.current = { type: "none" }
    scrollRafRef.current = requestAnimationFrame(() => {
      messageVirtualizer.scrollToIndex(lastIdx, { align: "end" })
      if (scrollContainerRef.current) {
        scrollContainerRef.current.scrollTop = scrollContainerRef.current.scrollHeight
      }
      scrollRafRef.current = null
      initialScrollDoneRef.current = true
    })
  }, [
    findTimelineIndexForMessage,
    messageVirtualizer,
    scrollToTimelineIndexCentered,
    selectedChat,
    timelineItems,
  ])

  const applyChatSelection = useCallback(
    (chatRef: string, accountRef?: string, msgId?: string, updateUrl = false) => {
      const nextAcc = accountRef || ""
      const nextMsg = msgId || ""
      setSelectedChat(chatRef)
      setSelectedChatAccount(nextAcc)
      setMobileShowChat(Boolean(chatRef))
      setMode("viewer")
      if (nextMsg) {
        setMsgType("all")
        jumpNonceRef.current += 1
        setPendingJump({
          chat: chatRef,
          account: nextAcc,
          msgId: nextMsg,
          nonce: jumpNonceRef.current,
        })
      } else {
        loadingContextRef.current = false
        hasMoreNewerRef.current = false
        setPendingJump(null)
        setHasMoreNewer(false)
        setHighlightedMsgId(null)
      }
      if (updateUrl) {
        lastHandledUrlRef.current = `${chatRef}|${nextAcc}|${nextMsg}`
        onUrlChatChange?.(chatRef || undefined, nextAcc || undefined, nextMsg || undefined)
      }
    },
    [onUrlChatChange]
  )

  useEffect(() => {
    const onChatJump = (e: Event) => {
      const detail = (e as CustomEvent<{ chat?: string; account?: string; msg?: string }>).detail
      if (!detail?.chat) return
      const nextChat = detail.chat
      const nextAcc = detail.account || ""
      const nextMsg = detail.msg || ""
      lastHandledUrlRef.current = `${nextChat}|${nextAcc}|${nextMsg}`
      applyChatSelection(nextChat, nextAcc, nextMsg, false)
    }
    window.addEventListener("reed:chat-jump", onChatJump)
    return () => window.removeEventListener("reed:chat-jump", onChatJump)
  }, [applyChatSelection])

  useEffect(() => {
    const urlKey = `${urlChat}|${urlAccount}|${urlMsg}`
    if (urlKey === lastHandledUrlRef.current) return
    lastHandledUrlRef.current = urlKey
    if (!urlChat) return
    applyChatSelection(urlChat, urlAccount, urlMsg, false)
  }, [urlChat, urlAccount, urlMsg, applyChatSelection])

  useEffect(() => {
    if (!selectedChat) return
    if (pendingJump && pendingJump.chat === selectedChat) {
      const alreadyLoaded =
        msgType === "all" &&
        messagesRef.current.some(
          (m) =>
            m.id === pendingJump.msgId &&
            (m.chat_jid === selectedChat || m.chat === selectedChat) &&
            (!effectiveChatAccount || (m.account_id || "default") === effectiveChatAccount)
        )
      if (alreadyLoaded) {
        const targetIdx = findTimelineIndexForMessage(timelineItemsRef.current, pendingJump.msgId)
        scrollToTimelineIndexCentered(targetIdx)
        triggerHighlight(pendingJump.msgId)
        return
      }
      void loadMessageContext(selectedChat, effectiveChatAccount, pendingJump.msgId)
      return
    }

    loadingContextRef.current = false
    hasMoreNewerRef.current = false
    setHasMoreNewer(false)
    initialScrollDoneRef.current = false
    const cached = getMessagesCache(selectedChat, msgType, effectiveChatAccount || "all")
    if (cached) {
      scrollIntentRef.current = { type: "bottom" }
      setMessages(cached)
      setHasMoreOlder(cached.length === 50)
      loadMessages(selectedChat, effectiveChatAccount, msgType, undefined, true)
    } else {
      setMessages([])
      setHasMoreOlder(false)
      loadMessages(selectedChat, effectiveChatAccount, msgType, undefined, false)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedChat, effectiveChatAccount, msgType, pendingJump])

  const prevEventTickRef = useRef(eventTick)
  useEffect(() => {
    if (eventTick === prevEventTickRef.current) return
    prevEventTickRef.current = eventTick
    refreshChatList()
    if (selectedChat && !hasMoreNewerRef.current && !loadingContextRef.current) {
      loadMessages(selectedChat, effectiveChatAccount, msgType, undefined, true)
    }
  }, [eventTick, refreshChatList, selectedChat, effectiveChatAccount, msgType, loadMessages])

  const handleMessageScroll = useCallback(() => {
    const viewport = scrollContainerRef.current
    if (!viewport) return
    if (
      initialScrollDoneRef.current &&
      hasMoreOlder &&
      !loadingMsgs &&
      !loadingOlderRef.current &&
      messages.length > 0 &&
      viewport.scrollHeight > viewport.clientHeight + 80 &&
      viewport.scrollTop < 100
    ) {
      void loadOlderMessages()
    }
    if (
      initialScrollDoneRef.current &&
      hasMoreNewer &&
      !loadingMsgs &&
      !loadingNewerRef.current &&
      messages.length > 0 &&
      viewport.scrollHeight > viewport.clientHeight + 80 &&
      viewport.scrollHeight - viewport.scrollTop - viewport.clientHeight < 100
    ) {
      void loadNewerMessages()
    }
  }, [
    hasMoreNewer,
    hasMoreOlder,
    loadNewerMessages,
    loadOlderMessages,
    loadingMsgs,
    messages.length,
  ])

  const handleSelectChat = (labelOrJID: string, accountId?: string, targetMsgId?: string) => {
    applyChatSelection(labelOrJID, accountId, targetMsgId, true)
  }

  const handleMsgTypeChange = (nextType: string) => {
    loadingContextRef.current = false
    hasMoreNewerRef.current = false
    setPendingJump(null)
    setHasMoreNewer(false)
    setHighlightedMsgId(null)
    setMsgType(nextType)
    if (urlMsg && selectedChat) {
      const nextAcc = effectiveChatAccount || ""
      lastHandledUrlRef.current = `${selectedChat}|${nextAcc}|`
      onUrlChatChange?.(selectedChat, nextAcc || undefined, undefined)
    }
  }

  const handleJumpToLatest = useCallback(() => {
    if (!selectedChat) return
    const hadPendingJump = pendingJump !== null
    loadingContextRef.current = false
    hasMoreNewerRef.current = false
    setHasMoreNewer(false)
    setHighlightedMsgId(null)
    const nextAcc = effectiveChatAccount || ""
    lastHandledUrlRef.current = `${selectedChat}|${nextAcc}|`
    onUrlChatChange?.(selectedChat, nextAcc || undefined, undefined)
    if (hadPendingJump) {
      setPendingJump(null)
    } else {
      initialScrollDoneRef.current = false
      void loadMessages(selectedChat, effectiveChatAccount, msgType, undefined, false)
    }
  }, [effectiveChatAccount, loadMessages, msgType, onUrlChatChange, pendingJump, selectedChat])

  const handleMobileBack = () => {
    setMobileShowChat(false)
    if (urlChat || urlMsg) {
      lastHandledUrlRef.current = "||"
      onUrlChatChange?.(undefined, undefined, undefined)
    }
  }

  const handleOpenStats = async () => {
    if (!selectedChat) return
    setStatsOpen(true)
    setLoadingStats(true)
    try {
      const st = await api.chatStats(selectedChat, effectiveChatAccount)
      setChatStats(st)
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setLoadingStats(false)
    }
  }

  const handleSyncOlder = async () => {
    if (!currentChatEntry) return
    try {
      await api.syncChat(currentChatEntry.jid, 10, currentChatEntry.account_id)
      toast.success(t("chats.syncOlderToast"))
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleSyncAll = async (onlyGaps = false) => {
    setSyncingAll(true)
    try {
      const res = await api.syncAll(10, onlyGaps, selectedAccountId)
      if (res.count > 0) {
        toast.success(
          onlyGaps
            ? t("chats.syncRecentStartedToast", { count: res.count })
            : t("chats.syncAllStartedToast", { count: res.count })
        )
      } else {
        toast.info(t("chats.alreadySyncedInfoToast"))
      }
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSyncingAll(false)
    }
  }

  const handleGlobalSearch = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!searchQuery.trim()) return
    setSearching(true)
    try {
      let chatParam = searchChat
      let accountParam = selectedAccountId !== "all" ? selectedAccountId : undefined
      if (searchChat !== "all" && searchChat.includes("::")) {
        const idx = searchChat.indexOf("::")
        accountParam = searchChat.slice(0, idx)
        chatParam = searchChat.slice(idx + 2)
      }
      const res = await api.search({
        account: accountParam,
        q: searchQuery.trim(),
        chat: chatParam,
        group: searchGroup,
        msg_type: searchType,
        limit: 50,
      })
      setSearchResults(res.results)
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSearching(false)
    }
  }

  const gapCount = useMemo(() => chats.filter((c) => c.has_recent_gap).length, [chats])
  const syncableCount = useMemo(
    () => chats.filter((c) => Boolean(c.anchor_msg_id) || c.message_count > 0).length,
    [chats]
  )

  const viewModeLabel = aiView ? t("chats.redactedLabel") : t("chats.rawLabel")

  const msgTypeOptions = [
    { value: "all", label: t("chats.typeAll") },
    { value: "text", label: t("chats.typeText") },
    { value: "image", label: t("chats.typeImage") },
    { value: "video", label: t("chats.typeVideo") },
    { value: "document", label: t("chats.typeDocument") },
    { value: "audio", label: t("chats.typeAudio") },
    { value: "sticker", label: t("chats.typeSticker") },
    { value: "location", label: t("chats.typeLocation") },
    { value: "contact", label: t("chats.typeContact") },
    { value: "poll", label: t("chats.typePoll") },
    { value: "event", label: t("chats.typeEvent") },
    { value: "call", label: t("chats.typeCall") },
    { value: "pin", label: t("chats.typePin") },
    { value: "link", label: t("chats.typeLink") },
  ]

  const waConnected =
    selectedAccountId !== "all"
      ? (accountMap.get(selectedAccountId)?.status?.state ?? waStatus.state) === "connected"
      : accounts.length > 0
      ? accounts.some((a) => a.status?.state === "connected")
      : waStatus.state === "connected"

  const currentChatConnected = currentChatEntry
    ? (accountMap.get(currentChatEntry.account_id || "default")?.status?.state ?? waStatus.state) ===
      "connected"
    : waConnected

  if (mode === "search") {
    return (
      <div className="flex-1 min-h-0 flex flex-col w-full bg-card overflow-hidden lg:rounded-xl lg:border lg:border-border">
        <div className="flex items-center justify-between gap-2 border-b border-border px-3 py-2.5 shrink-0">
          <div className="flex items-center gap-2 min-w-0">
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setMode("viewer")}
            >
              <ArrowLeft className="h-4 w-4" />
              <span>{t("chats.tabViewer")}</span>
            </Button>
            <span className="text-xs font-medium text-muted-foreground truncate hidden sm:inline">
              {t("chats.tabSearch")}
            </span>
          </div>

          <button
            type="button"
            onClick={() => setAiView((v) => !v)}
            className={cn(
              "inline-flex h-8 items-center gap-1.5 rounded-full border px-3 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60",
              aiView
                ? "border-success-border bg-success-subtle text-success-foreground"
                : "border-warning-border bg-warning-subtle text-warning-foreground"
            )}
          >
            {aiView ? <ShieldCheck className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
            <span>{aiView ? "AI" : "Raw"}</span>
          </button>
        </div>

        <div className="p-3 border-b border-border bg-surface-subtle/50 shrink-0">
          <form onSubmit={handleGlobalSearch} className="flex flex-col gap-2 sm:flex-row">
            <SearchInput
              placeholder={t("chats.searchPlaceholder")}
              value={searchQuery}
              onChange={setSearchQuery}
              clearLabel={t("common.clearSearch")}
              containerClassName="flex-1"
            />
            <div className="flex flex-wrap gap-2">
              {groups.length > 0 && (
                <Select value={searchGroup} onValueChange={setSearchGroup}>
                  <SelectTrigger className="flex-1 sm:flex-none sm:w-40 text-xs">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{t("chats.allGroupsOption")}</SelectItem>
                    {groups.map((g) => (
                      <SelectItem key={g.id} value={g.id}>
                        {g.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
              <Select value={searchChat} onValueChange={setSearchChat}>
                <SelectTrigger className="flex-1 sm:w-48 text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{t("chats.allChatsOption")}</SelectItem>
                  {chats.map((c) => {
                    const key = `${c.account_id || "default"}::${c.jid}`
                    const val = `${c.account_id || "default"}::${c.label || c.jid}`
                    return (
                      <SelectItem key={key} value={val}>
                        {c.label || c.name}
                        {showAccountBadge && (c.account_name || c.account_id)
                          ? ` (${c.account_name || c.account_id})`
                          : ""}
                      </SelectItem>
                    )
                  })}
                </SelectContent>
              </Select>
              <Select value={searchType} onValueChange={setSearchType}>
                <SelectTrigger className="w-32 text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{t("chats.typeAll")}</SelectItem>
                  <SelectItem value="text">{t("chats.typeText")}</SelectItem>
                  <SelectItem value="document">{t("chats.typeDocument")}</SelectItem>
                  <SelectItem value="image">{t("chats.typeImage")}</SelectItem>
                  <SelectItem value="link">{t("chats.typeLink")}</SelectItem>
                </SelectContent>
              </Select>
              <Button type="submit" disabled={searching}>
                {searching ? t("chats.searching") : t("chats.searchBtn")}
              </Button>
            </div>
          </form>
        </div>

        <div
          ref={searchListRef}
          data-thin-scroll
          className="flex-1 min-h-0 overflow-y-auto overscroll-y-contain p-3 bg-[hsl(var(--chat-canvas))]"
        >
          {searchResults.length > 0 && (
            <div
              className="relative w-full max-w-4xl mx-auto"
              style={{ height: `${searchVirtualizer.getTotalSize()}px` }}
            >
              {searchVirtualizer.getVirtualItems().map((virtualRow) => {
                const hit = searchResults[virtualRow.index]
                if (!hit) return null
                return (
                  <div
                    key={virtualRow.key}
                    data-index={virtualRow.index}
                    ref={searchVirtualizer.measureElement}
                    className="pb-2.5"
                    style={{
                      position: "absolute",
                      top: 0,
                      left: 0,
                      width: "100%",
                      transform: `translateY(${virtualRow.start}px)`,
                    }}
                  >
                    <Card>
                      <CardContent className="p-3 sm:p-3.5 space-y-1.5">
                        <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                          <div className="flex flex-wrap items-center gap-1.5">
                            <Badge variant="outline">{hit.chat}</Badge>
                            {showAccountBadge && (hit.account || hit.account_id) && (
                              <Badge variant="secondary" className="text-[10px]">
                                {hit.account || hit.account_id}
                              </Badge>
                            )}
                            <span className="font-semibold">
                              {hit.from_me ? t("chats.meSender") : hit.sender}
                            </span>
                            {hit.pinned && (
                              <Badge variant="secondary" className="gap-1">
                                <Pin className="h-2.5 w-2.5" />
                                {t("chats.pinnedBadge")}
                              </Badge>
                            )}
                            {(hit.forwarded || (hit.forwarding_score && hit.forwarding_score > 0)) && (
                              <Badge variant="outline" className="gap-1">
                                <Forward className="h-2.5 w-2.5" />
                                {(hit.forwarding_score ?? 0) >= 5
                                  ? t("chats.forwardedManyTimesBadge")
                                  : t("chats.forwardedBadge")}
                              </Badge>
                            )}
                            {hit.edited && (
                              <Badge variant="outline" className="gap-1">
                                <Pencil className="h-2.5 w-2.5" />
                                {t("chats.editedBadge")}
                              </Badge>
                            )}
                            {hit.is_redacted && (
                              <Badge variant="warning">{t("chats.redactedLabel")}</Badge>
                            )}
                          </div>
                          <div className="flex items-center gap-3 text-muted-foreground">
                            <span>{formatUnixDate(hit.ts, language)}</span>
                            <Button
                              variant="link"
                              size="sm"
                              className="h-auto p-0 text-xs"
                              onClick={() => handleSelectChat(hit.chat || hit.chat_jid, hit.account_id, hit.id)}
                            >
                              {t("chats.openChatBtn")}
                            </Button>
                          </div>
                        </div>
                        <p className="text-sm whitespace-pre-wrap break-words">
                          {aiView ? hit.redacted_text : hit.text}
                        </p>
                      </CardContent>
                    </Card>
                  </div>
                )
              })}
            </div>
          )}
        </div>
      </div>
    )
  }

  return (
    <div className="flex-1 min-h-0 flex w-full bg-card overflow-hidden lg:rounded-xl lg:border">
      {/* Left Pane: WhatsApp-style Chat List */}
      <div
        className={cn(
          "w-full lg:w-[330px] xl:w-[360px] lg:border-r flex flex-col min-h-0 bg-card",
          mobileShowChat ? "hidden lg:flex" : "flex"
        )}
      >
        <div className="px-3 py-2.5 border-b border-border flex items-center gap-1.5 shrink-0">
          <SearchInput
            placeholder={t("chats.filterWhitelistedPlaceholder")}
            value={chatFilter}
            onChange={setChatFilter}
            clearLabel={t("common.clearSearch")}
            containerClassName="flex-1 min-w-0"
            className="h-9 rounded-full bg-surface-subtle border-transparent text-sm"
          />

          <Button
            variant="ghost"
            size="icon"
            className="shrink-0 rounded-full"
            title={t("chats.tabSearch")}
            aria-label={t("chats.tabSearch")}
            onClick={() => setMode("search")}
          >
            <Search className="h-4 w-4" />
          </Button>

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                className="shrink-0 rounded-full"
                title={t("chats.moreActions")}
                aria-label={t("chats.moreActions")}
              >
                <Ellipsis className="h-4 w-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-56">
              <div
                className="flex items-center justify-between gap-2 px-2 py-1.5 text-xs cursor-pointer"
                onClick={(e) => {
                  e.preventDefault()
                  setAiView((v) => !v)
                }}
              >
                <span className="flex items-center gap-1.5 font-medium">
                  {aiView ? (
                    <ShieldCheck className="h-3.5 w-3.5 text-primary" />
                  ) : (
                    <Eye className="h-3.5 w-3.5 text-amber-500" />
                  )}
                  {aiView ? t("chats.aiViewRedacted") : t("chats.rawView")}
                </span>
                <Switch checked={aiView} onCheckedChange={setAiView} />
              </div>
              <DropdownMenuSeparator />
              {gapCount > 0 && (
                <DropdownMenuItem
                  disabled={syncingAll || !waConnected}
                  onClick={() => handleSyncAll(true)}
                >
                  <History className="h-3.5 w-3.5" />
                  {t("chats.syncAllRecent", { count: gapCount })}
                </DropdownMenuItem>
              )}
              <DropdownMenuItem
                disabled={syncingAll || !waConnected || syncableCount === 0}
                onClick={() => handleSyncAll(false)}
              >
                <History className="h-3.5 w-3.5" />
                {t("chats.syncAll")}
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "json", aiView, selectedAccountId)} download>
                  <Download className="h-3.5 w-3.5" /> {t("chats.exportAll")} · JSON ({viewModeLabel})
                </a>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "md", aiView, selectedAccountId)} download>
                  <Download className="h-3.5 w-3.5" /> {t("chats.exportAll")} · MD ({viewModeLabel})
                </a>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "csv", aiView, selectedAccountId)} download>
                  <Download className="h-3.5 w-3.5" /> {t("chats.exportAll")} · CSV ({viewModeLabel})
                </a>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        {groups.length > 0 && (
          <div
            data-thin-scroll
            className="px-3 py-1.5 border-b flex items-center gap-1.5 overflow-x-auto shrink-0"
          >
            <button
              type="button"
              onClick={() => setSelectedGroup("all")}
              className={cn(
                "inline-flex items-center rounded-full border px-2 py-0.5 text-[11px] font-medium whitespace-nowrap transition-colors shrink-0",
                selectedGroup === "all"
                  ? "border-primary bg-primary text-primary-foreground"
                  : "border-border bg-card text-muted-foreground hover:text-foreground"
              )}
            >
              {t("chats.allGroupsOption")}
            </button>
            {groups.map((g) => {
              const style = getGroupColorStyle(g.color)
              const active = selectedGroup === g.id
              return (
                <button
                  key={g.id}
                  type="button"
                  onClick={() => setSelectedGroup(active ? "all" : g.id)}
                  className={cn(
                    "inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium whitespace-nowrap transition-colors shrink-0",
                    active ? style.pillActive : style.pill
                  )}
                >
                  <span
                    className={cn(
                      "h-1.5 w-1.5 rounded-full shrink-0",
                      active ? "bg-current opacity-80" : style.dot
                    )}
                  />
                  <span>{g.name}</span>
                </button>
              )
            })}
            <button
              type="button"
              onClick={() => setSelectedGroup(selectedGroup === "ungrouped" ? "all" : "ungrouped")}
              className={cn(
                "inline-flex items-center rounded-full border px-2 py-0.5 text-[11px] font-medium whitespace-nowrap transition-colors shrink-0",
                selectedGroup === "ungrouped"
                  ? "border-primary bg-primary text-primary-foreground"
                  : "border-dashed border-border bg-card text-muted-foreground hover:text-foreground"
              )}
            >
              {t("chats.ungroupedOption")}
            </button>
          </div>
        )}

        <div ref={chatListRef} data-thin-scroll className="flex-1 min-h-0 overflow-y-auto overscroll-y-contain">
          {visibleChats.length === 0 ? (
            <div className="p-8 text-center text-xs text-muted-foreground">
              {selectedGroup !== "all" ? t("chats.noChatsInGroup") : t("chats.noWhitelistedChats")}
            </div>
          ) : (
            <div
              className="relative w-full"
              style={{ height: `${chatVirtualizer.getTotalSize()}px` }}
            >
              {chatVirtualizer.getVirtualItems().map((virtualRow) => {
                const c = visibleChats[virtualRow.index]
                if (!c) return null
                const label = c.label || c.name || c.jid
                const active =
                  (selectedChat === label || selectedChat === c.jid) &&
                  (!effectiveChatAccount || (c.account_id || "default") === effectiveChatAccount)
                return (
                  <button
                    key={virtualRow.key}
                    type="button"
                    onClick={() => handleSelectChat(label, c.account_id || "default")}
                    style={{
                      position: "absolute",
                      top: 0,
                      left: 0,
                      width: "100%",
                      height: `${virtualRow.size}px`,
                      transform: `translateY(${virtualRow.start}px)`,
                    }}
                    className={cn(
                      "w-full text-left px-3 py-2.5 flex items-center gap-3 border-b border-border/50 transition-colors hover:bg-muted/50",
                      active && "bg-accent/60"
                    )}
                  >
                    <div
                      className={cn(
                        "flex size-10 shrink-0 items-center justify-center rounded-full text-xs font-semibold",
                        active
                          ? "bg-[#103D33] text-[#8CF5BE]"
                          : "bg-[#103D33]/10 text-[#103D33] dark:bg-[#8CF5BE]/15 dark:text-[#8CF5BE]"
                      )}
                    >
                      {c.is_group ? <Users className="h-4 w-4" /> : getInitials(label)}
                    </div>

                    <div className="min-w-0 flex-1">
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex items-center gap-1.5 min-w-0">
                          <span className="font-medium text-sm truncate">{label}</span>
                          {showAccountBadge && (c.account_name || c.account_id) && (
                            <span
                              className={cn(
                                "inline-flex items-center gap-1 rounded-full border px-1.5 py-0 text-[10px] leading-4 shrink-0",
                                getGroupColorStyle(c.account_color).pill
                              )}
                            >
                              {c.account_name || c.account_id}
                            </span>
                          )}
                        </div>
                        <span className="text-[11px] text-muted-foreground shrink-0">
                          {formatRelativeTime(c.newest_message_at || c.last_message_at, language)}
                        </span>
                      </div>
                      <div className="flex items-center justify-between gap-2 mt-0.5 text-xs text-muted-foreground">
                        <div className="flex items-center gap-1.5 min-w-0">
                          <span className="truncate">
                            {formatLastMessagePreview(c, aiView, t)}
                          </span>
                          {c.groups && c.groups.length > 0 && (
                            <span className="inline-flex items-center gap-1 shrink-0">
                              {c.groups.slice(0, 2).map((g) => {
                                const style = getGroupColorStyle(g.color)
                                return (
                                  <span
                                    key={g.id}
                                    className={cn(
                                      "inline-flex items-center gap-1 rounded-full border px-1.5 py-0 text-[10px] leading-4 max-w-[72px] truncate",
                                      style.pill
                                    )}
                                  >
                                    {g.name}
                                  </span>
                                )
                              })}
                              {c.groups.length > 2 && (
                                <span className="text-[10px] text-muted-foreground">
                                  +{c.groups.length - 2}
                                </span>
                              )}
                            </span>
                          )}
                        </div>
                        {c.has_recent_gap && (
                          <span
                            title={t("chats.notLatestBadge")}
                            className="size-2 rounded-full bg-amber-500 shrink-0"
                          />
                        )}
                      </div>
                    </div>
                  </button>
                )
              })}
            </div>
          )}
        </div>
      </div>

      {/* Right Pane: WhatsApp-style Conversation View */}
      <div
        className={cn(
          "flex-1 flex flex-col min-w-0 min-h-0 bg-[hsl(var(--chat-canvas))]",
          mobileShowChat ? "flex" : "hidden lg:flex"
        )}
      >
        {selectedChat ? (
          <>
            <div className="px-2 sm:px-3.5 py-2 border-b bg-card flex items-center justify-between gap-2 shrink-0">
              <div className="flex items-center gap-2 min-w-0 flex-1">
                <Button
                  variant="ghost"
                  size="icon"
                  className="lg:hidden h-8 w-8 shrink-0"
                  onClick={handleMobileBack}
                  title={t("chats.backToList")}
                  aria-label={t("chats.backToList")}
                >
                  <ArrowLeft className="h-4 w-4" />
                </Button>

                <div className="flex size-8 shrink-0 items-center justify-center rounded-full bg-[#103D33] text-[#8CF5BE] text-xs font-semibold">
                  {currentChatEntry?.is_group ? (
                    <Users className="h-3.5 w-3.5" />
                  ) : (
                    getInitials(currentChatEntry?.label || currentChatEntry?.name || selectedChat)
                  )}
                </div>

                <div className="min-w-0 flex-1" title={currentChatEntry?.jid}>
                  <div className="flex items-center gap-1.5 min-w-0">
                    <span className="font-semibold text-sm truncate leading-tight">
                      {currentChatEntry?.label || currentChatEntry?.name || selectedChat}
                    </span>
                    {accounts.length > 1 &&
                      (currentChatEntry?.account_name || currentChatEntry?.account_id) && (
                        <span
                          className={cn(
                            "inline-flex items-center gap-1 rounded-full border px-1.5 py-0 text-[10px] font-medium leading-4 shrink-0",
                            getGroupColorStyle(currentChatEntry.account_color).pill
                          )}
                        >
                          <span
                            className={cn(
                              "h-1.5 w-1.5 rounded-full shrink-0",
                              getGroupColorStyle(currentChatEntry.account_color).dot
                            )}
                          />
                          {currentChatEntry.account_name || currentChatEntry.account_id}
                        </span>
                      )}
                    {currentChatEntry?.groups && currentChatEntry.groups.length > 0 && (
                      <div className="hidden sm:flex items-center gap-1 shrink-0">
                        {currentChatEntry.groups.map((g) => {
                          const style = getGroupColorStyle(g.color)
                          return (
                            <span
                              key={g.id}
                              className={cn(
                                "inline-flex items-center gap-1 rounded-full border px-1.5 py-0 text-[10px] font-medium leading-4",
                                style.pill
                              )}
                            >
                              <span className={cn("h-1.5 w-1.5 rounded-full shrink-0", style.dot)} />
                              {g.name}
                            </span>
                          )
                        })}
                      </div>
                    )}
                  </div>
                  <div className="text-[11px] text-muted-foreground truncate leading-tight">
                    {currentChatEntry
                      ? `${
                          currentChatEntry.is_group
                            ? `${t("chats.groupBadge")} · `
                            : ""
                        }${t("chats.messagesCount", {
                          count: formatNumber(currentChatEntry.message_count, language),
                        })}`
                      : ""}
                  </div>
                </div>
              </div>

              <div className="flex items-center gap-1.5 shrink-0">
                <button
                  type="button"
                  onClick={() => setAiView((v) => !v)}
                  title={aiView ? t("chats.aiViewRedacted") : t("chats.rawView")}
                  className={cn(
                    "inline-flex h-8 items-center gap-1.5 rounded-full border px-2.5 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60",
                    aiView
                      ? "border-success-border bg-success-subtle text-success-foreground"
                      : "border-warning-border bg-warning-subtle text-warning-foreground"
                  )}
                >
                  {aiView ? (
                    <ShieldCheck className="h-3.5 w-3.5" />
                  ) : (
                    <Eye className="h-3.5 w-3.5" />
                  )}
                  <span>{aiView ? "AI" : "Raw"}</span>
                </button>

                <div className="hidden sm:block">
                  <Select value={msgType} onValueChange={handleMsgTypeChange}>
                    <SelectTrigger size="sm" className="w-[126px]">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {msgTypeOptions.map((opt) => (
                        <SelectItem key={opt.value} value={opt.value}>
                          {opt.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button variant="ghost" size="icon-sm" className="shrink-0" aria-label={t("chats.moreActions")}>
                      <Ellipsis className="h-4 w-4" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end" className="w-56">
                    <div className="sm:hidden px-2 py-1.5">
                      <div className="text-[11px] font-medium text-muted-foreground mb-1">
                        {t("chats.filterType")}
                      </div>
                      <Select value={msgType} onValueChange={handleMsgTypeChange}>
                        <SelectTrigger size="sm" className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          {msgTypeOptions.map((opt) => (
                            <SelectItem key={opt.value} value={opt.value}>
                              {opt.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>
                    <DropdownMenuSeparator className="sm:hidden" />
                    <DropdownMenuItem onClick={handleOpenStats}>
                      <BarChart3 className="h-3.5 w-3.5" /> {t("chats.statsBtn")}
                    </DropdownMenuItem>
                    <DropdownMenuItem disabled={!currentChatConnected} onClick={handleSyncOlder}>
                      <History className="h-3.5 w-3.5" />
                      {currentChatEntry?.has_recent_gap
                        ? t("chats.syncRecent")
                        : t("chats.syncOlder")}
                    </DropdownMenuItem>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem asChild>
                      <a href={api.exportUrl(selectedChat, "json", aiView, effectiveChatAccount)} download>
                        <Download className="h-3.5 w-3.5" /> JSON ({viewModeLabel})
                      </a>
                    </DropdownMenuItem>
                    <DropdownMenuItem asChild>
                      <a href={api.exportUrl(selectedChat, "md", aiView, effectiveChatAccount)} download>
                        <Download className="h-3.5 w-3.5" /> Markdown ({viewModeLabel})
                      </a>
                    </DropdownMenuItem>
                    <DropdownMenuItem asChild>
                      <a href={api.exportUrl(selectedChat, "csv", aiView, effectiveChatAccount)} download>
                        <Download className="h-3.5 w-3.5" /> CSV ({viewModeLabel})
                      </a>
                    </DropdownMenuItem>
                    <DropdownMenuItem asChild>
                      <a href={api.exportUrl(selectedChat, "txt", aiView, effectiveChatAccount)} download>
                        <Download className="h-3.5 w-3.5" /> TXT ({viewModeLabel})
                      </a>
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </div>

            {msgType !== "all" && (
              <div className="flex items-center justify-between gap-2 border-b bg-card/80 px-3 py-1.5 text-xs shrink-0">
                <span className="text-muted-foreground">
                  {t("chats.filterType")}: <strong>{formatMsgTypeLabel(msgType, t)}</strong>
                </span>
                <button
                  type="button"
                  onClick={() => handleMsgTypeChange("all")}
                  className="inline-flex items-center gap-1 text-primary hover:underline"
                >
                  <X className="h-3 w-3" /> {t("common.all")}
                </button>
              </div>
            )}

            {currentChatEntry?.has_recent_gap && (
              <div className="flex items-center justify-between gap-2 border-b border-warning-border bg-warning-subtle px-3.5 py-2 text-xs shrink-0">
                <span className="text-warning-foreground truncate">
                  {t("chats.gapBannerBefore")}
                  <strong>
                    {formatRelativeTime(
                      currentChatEntry.last_message_at || currentChatEntry.anchor_ts,
                      language
                    )}
                  </strong>
                  {t("chats.gapBannerMid")}
                  <strong>{t("chats.gapBannerStrong")}</strong>
                </span>
                <Button
                  size="sm"
                  className="shrink-0"
                  disabled={!currentChatConnected}
                  onClick={handleSyncOlder}
                >
                  <History className="h-3.5 w-3.5" /> {t("chats.syncRecent")}
                </Button>
              </div>
            )}

            {hasMoreNewer && (
              <div className="flex items-center justify-between gap-2 border-b border-info-border bg-info-subtle px-3.5 py-2 text-xs shrink-0">
                <span className="text-info-foreground truncate">
                  {t("chats.viewingOlderMessages")}
                </span>
                <Button
                  size="sm"
                  variant="outline"
                  className="h-7 shrink-0 rounded-full bg-card text-xs"
                  disabled={loadingMsgs}
                  onClick={handleJumpToLatest}
                >
                  <ArrowDown className="h-3.5 w-3.5" /> {t("chats.jumpToLatest")}
                </Button>
              </div>
            )}

            <div
              ref={scrollContainerRef}
              data-thin-scroll
              onScroll={handleMessageScroll}
              className="flex-1 min-h-0 overflow-y-auto overscroll-y-contain px-2.5 sm:px-4 py-3"
            >
              {loadingMsgs && messages.length === 0 ? (
                <div className="max-w-4xl mx-auto space-y-3 py-4" aria-label={t("chats.loadingMessages")}>
                  <div className="flex justify-start">
                    <Skeleton className="h-14 w-64 max-w-[75%] rounded-2xl rounded-tl-[4px]" />
                  </div>
                  <div className="flex justify-end">
                    <Skeleton className="h-12 w-52 max-w-[70%] rounded-2xl rounded-tr-[4px]" />
                  </div>
                  <div className="flex justify-start">
                    <Skeleton className="h-20 w-80 max-w-[80%] rounded-2xl rounded-tl-[4px]" />
                  </div>
                  <div className="flex justify-end">
                    <Skeleton className="h-16 w-60 max-w-[72%] rounded-2xl rounded-tr-[4px]" />
                  </div>
                </div>
              ) : messages.length === 0 ? (
                <div className="py-12 text-center text-sm text-muted-foreground">
                  {t("chats.noMatchingMessages")}
                </div>
              ) : (
                <div
                  className="relative max-w-4xl mx-auto"
                  style={{ height: `${messageVirtualizer.getTotalSize()}px` }}
                >
                  {messageVirtualizer.getVirtualItems().map((virtualRow) => {
                    const item = timelineItems[virtualRow.index]
                    if (!item) return null
                    return (
                      <div
                        key={virtualRow.key}
                        data-index={virtualRow.index}
                        ref={messageVirtualizer.measureElement}
                        style={{
                          position: "absolute",
                          top: 0,
                          left: 0,
                          width: "100%",
                          transform: `translateY(${virtualRow.start}px)`,
                        }}
                      >
                        {item.kind === "load-older" ? (
                          <div className="text-center pb-2">
                            <Button
                              variant="outline"
                              size="sm"
                              className="h-7 text-xs rounded-full bg-card"
                              disabled={loadingOlder || loadingMsgs}
                              onClick={() => void loadOlderMessages()}
                            >
                              {loadingOlder
                                ? t("chats.loadingOlder")
                                : t("chats.loadOlderMessages")}
                            </Button>
                          </div>
                        ) : item.kind === "load-newer" ? (
                          <div className="text-center pt-2">
                            <Button
                              variant="outline"
                              size="sm"
                              className="h-7 text-xs rounded-full bg-card"
                              disabled={loadingNewer || loadingMsgs}
                              onClick={() => void loadNewerMessages()}
                            >
                              {loadingNewer
                                ? t("chats.loadingNewer")
                                : t("chats.loadNewerMessages")}
                            </Button>
                          </div>
                        ) : item.kind === "day" ? (
                          <div className="flex justify-center py-2">
                            <span className="rounded-full border bg-card/90 px-3 py-0.5 text-[11px] font-medium text-muted-foreground shadow-sm">
                              {item.label}
                            </span>
                          </div>
                        ) : item.kind === "image-album" ? (
                          <ChatImageAlbumBubble
                            messages={item.msgs}
                            aiView={aiView}
                            isGroup={Boolean(currentChatEntry?.is_group)}
                            isFirstInGroup={item.isFirstInGroup}
                            highlighted={Boolean(
                              highlightedMsgId && item.msgs.some((m) => m.id === highlightedMsgId)
                            )}
                            language={language}
                            t={t}
                            onOpenGallery={(msgs, index) => setGallery({ messages: msgs, index })}
                          />
                        ) : (
                          <ChatMessageBubble
                            message={item.msg}
                            replyTarget={
                              item.msg.reply_to_id
                                ? messageById.get(item.msg.reply_to_id)
                                : undefined
                            }
                            aiView={aiView}
                            isGroup={Boolean(currentChatEntry?.is_group)}
                            isFirstInGroup={item.isFirstInGroup}
                            highlighted={highlightedMsgId === item.msg.id}
                            language={language}
                            t={t}
                            onOpenImage={(msg) => setGallery({ messages: [msg], index: 0 })}
                          />
                        )}
                      </div>
                    )
                  })}
                </div>
              )}
            </div>
          </>
        ) : (
          <EmptyState
            icon={MessageSquareText}
            description={t("chats.selectChatPrompt")}
            className="flex-1"
          />
        )}
      </div>

      {statsOpen && (
        <Suspense fallback={null}>
          <ChatStatsDialog
            open={statsOpen}
            onOpenChange={setStatsOpen}
            selectedChat={currentChatEntry?.label || currentChatEntry?.name || selectedChat}
            loading={loadingStats}
            stats={chatStats}
          />
        </Suspense>
      )}

      {gallery && gallery.messages[gallery.index] && (() => {
        const activeImg = gallery.messages[gallery.index]
        const activeUrl = buildMessageMediaUrl(activeImg)
        const activeCaption = aiView ? activeImg.redacted_text : activeImg.text
        const totalImgs = gallery.messages.length
        return (
          <Dialog open={true} onOpenChange={(open) => { if (!open) setGallery(null) }}>
            <DialogContent className="max-w-3xl">
              <DialogHeader className="flex flex-row items-center justify-between gap-3">
                <DialogTitle className="text-sm font-medium truncate">
                  {activeImg.media_filename || formatMsgTypeLabel(activeImg.type, t)}
                  {totalImgs > 1 && (
                    <span className="ml-2 text-xs font-normal text-muted-foreground">
                      {t("chats.galleryCounter", { current: gallery.index + 1, total: totalImgs })}
                    </span>
                  )}
                </DialogTitle>
                <a
                  href={activeUrl}
                  download={activeImg.media_filename || undefined}
                  className="inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium hover:bg-muted transition-colors shrink-0"
                >
                  <Download className="h-3.5 w-3.5" />
                  {t("chats.galleryDownload")}
                </a>
              </DialogHeader>

              <div className="relative flex items-center justify-center rounded-xl bg-black/5 dark:bg-black/30 overflow-hidden min-h-[240px] max-h-[65vh]">
                <img
                  src={activeUrl}
                  alt={activeImg.media_filename || "image"}
                  className="max-h-[65vh] max-w-full object-contain"
                />
                {totalImgs > 1 && (
                  <>
                    <Button
                      type="button"
                      variant="secondary"
                      size="icon"
                      className="absolute left-2 top-1/2 -translate-y-1/2 h-8 w-8 rounded-full opacity-85 hover:opacity-100"
                      disabled={gallery.index === 0}
                      onClick={() =>
                        setGallery((prev) =>
                          prev ? { ...prev, index: Math.max(0, prev.index - 1) } : null
                        )
                      }
                    >
                      <ChevronLeft className="h-4 w-4" />
                    </Button>
                    <Button
                      type="button"
                      variant="secondary"
                      size="icon"
                      className="absolute right-2 top-1/2 -translate-y-1/2 h-8 w-8 rounded-full opacity-85 hover:opacity-100"
                      disabled={gallery.index === totalImgs - 1}
                      onClick={() =>
                        setGallery((prev) =>
                          prev ? { ...prev, index: Math.min(totalImgs - 1, prev.index + 1) } : null
                        )
                      }
                    >
                      <ChevronRight className="h-4 w-4" />
                    </Button>
                  </>
                )}
              </div>

              {(activeCaption || activeImg.ts) && (
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
                  <span className="break-words">{activeCaption}</span>
                  <span className="shrink-0">{formatUnixDate(activeImg.ts, language)}</span>
                </div>
              )}

              {totalImgs > 1 && (
                <div className="flex gap-1.5 overflow-x-auto pt-1">
                  {gallery.messages.map((gm, idx) => (
                    <button
                      key={gm.id}
                      type="button"
                      onClick={() => setGallery({ messages: gallery.messages, index: idx })}
                      className={cn(
                        "h-12 w-12 shrink-0 overflow-hidden rounded-md border-2 transition-opacity",
                        idx === gallery.index ? "border-primary opacity-100" : "border-transparent opacity-60 hover:opacity-90"
                      )}
                    >
                      <img
                        src={buildMessageMediaUrl(gm)}
                        alt={gm.media_filename || `thumb-${idx + 1}`}
                        className="h-full w-full object-cover"
                      />
                    </button>
                  ))}
                </div>
              )}
            </DialogContent>
          </Dialog>
        )
      })()}
    </div>
  )
}
