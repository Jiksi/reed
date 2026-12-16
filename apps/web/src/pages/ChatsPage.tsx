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
import { useSearchParams } from "react-router-dom"
import {
  ArrowLeft,
  BarChart3,
  Calendar,
  Contact,
  Download,
  ExternalLink,
  Eye,
  FileText,
  History,
  Image as ImageIcon,
  Link2,
  ListChecks,
  MapPin,
  MessageSquareText,
  Mic,
  MoreVertical,
  Pencil,
  Phone,
  Pin,
  Search,
  ShieldAlert,
  ShieldCheck,
  ShoppingBag,
  Smile,
  UserPlus,
  Users,
  Video,
  X,
} from "lucide-react"
import { toast } from "sonner"
import {
  AdminMessage,
  AdminSearchResult,
  api,
  ChatStats,
  DirectoryEntry,
  MessageReaction,
  WAStatus,
} from "@/lib/api"
import {
  getDirectoryWhitelistedCache,
  getMessagesCache,
  setCached,
  setMessagesCache,
} from "@/lib/cache"
import { cn, formatBytes, formatNumber, formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"

const ChatStatsDialog = lazy(() =>
  import("@/components/ChatStatsDialog").then((m) => ({ default: m.ChatStatsDialog }))
)

interface ChatsPageProps {
  waStatus: WAStatus
  eventTick?: number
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

function formatTimeHM(ts: number, lang: "id" | "en") {
  return new Date(ts * 1000).toLocaleTimeString(lang === "en" ? "en-US" : "id-ID", {
    hour: "2-digit",
    minute: "2-digit",
  })
}

export function ChatsPage({ waStatus, eventTick = 0 }: ChatsPageProps) {
  const { language, t } = useLanguage()
  const [searchParams, setSearchParams] = useSearchParams()
  const urlChat = searchParams.get("chat") || ""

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

  const cachedChats = getDirectoryWhitelistedCache()
  const [mode, setMode] = useState<"viewer" | "search">("viewer")
  const [chats, setChats] = useState<DirectoryEntry[]>(() => cachedChats ?? [])
  const [chatFilter, setChatFilter] = useState("")
  const deferredChatFilter = useDeferredValue(chatFilter)
  const [selectedChat, setSelectedChat] = useState<string>(urlChat)
  const [mobileShowChat, setMobileShowChat] = useState<boolean>(() => Boolean(urlChat))
  const [msgType, setMsgType] = useState("all")
  const [aiView, setAiView] = useState(true)

  const [messages, setMessages] = useState<AdminMessage[]>(() =>
    urlChat ? getMessagesCache(urlChat, "all") ?? [] : []
  )
  const [loadingMsgs, setLoadingMsgs] = useState(false)
  const [hasMoreOlder, setHasMoreOlder] = useState(false)
  const scrollContainerRef = useRef<HTMLDivElement>(null)
  const scrollActionRef = useRef<{ type: "bottom" | "preserve"; prevHeight: number }>({
    type: "bottom",
    prevHeight: 0,
  })

  const [statsOpen, setStatsOpen] = useState(false)
  const [chatStats, setChatStats] = useState<ChatStats | null>(null)
  const [loadingStats, setLoadingStats] = useState(false)

  const [searchQuery, setSearchQuery] = useState("")
  const [searchChat, setSearchChat] = useState("all")
  const [searchType, setSearchType] = useState("all")
  const [searchResults, setSearchResults] = useState<AdminSearchResult[]>([])
  const [searching, setSearching] = useState(false)
  const [syncingAll, setSyncingAll] = useState(false)

  const refreshChatList = useCallback(() => {
    api
      .directory({ whitelisted: "true" })
      .then((res) => {
        setChats(res.entries)
        setCached("directory:whitelisted", res.entries)
        setSelectedChat((prev) => {
          if (prev) return prev
          if (isDesktop && res.entries.length > 0) {
            return res.entries[0].label || res.entries[0].jid
          }
          return prev
        })
      })
      .catch((err: any) => toast.error(err.message))
  }, [isDesktop])

  useEffect(() => {
    refreshChatList()
  }, [refreshChatList])

  useEffect(() => {
    if (isDesktop && !selectedChat && chats.length > 0) {
      setSelectedChat(chats[0].label || chats[0].jid)
    }
  }, [isDesktop, selectedChat, chats])

  const currentChatEntry = useMemo(
    () => chats.find((c) => c.label === selectedChat || c.jid === selectedChat),
    [chats, selectedChat]
  )

  const loadMessages = useCallback(
    async (chatRef: string, typeFilter: string, beforeTS?: number, silent = false) => {
      if (!chatRef) return
      if (!silent) setLoadingMsgs(true)
      const viewport = scrollContainerRef.current
      const prevHeight = viewport ? viewport.scrollHeight : 0

      try {
        const res = await api.messages({
          chat: chatRef,
          msg_type: typeFilter,
          limit: 50,
          before: beforeTS,
        })
        const chronological = [...res.messages].reverse()
        if (beforeTS) {
          scrollActionRef.current = { type: "preserve", prevHeight }
          setMessages((prev) => [...chronological, ...prev])
        } else {
          scrollActionRef.current = { type: "bottom", prevHeight: 0 }
          setMessages(chronological)
          setMessagesCache(chatRef, typeFilter, chronological)
        }
        setHasMoreOlder(res.messages.length === 50)
      } catch (err: any) {
        if (!silent) toast.error(err.message || t("chats.loadMsgsError"))
      } finally {
        if (!silent) setLoadingMsgs(false)
      }
    },
    [t]
  )

  useLayoutEffect(() => {
    if (messages.length === 0) return
    const viewport = scrollContainerRef.current
    if (!viewport) return

    const action = scrollActionRef.current
    if (action.type === "preserve") {
      const diff = viewport.scrollHeight - action.prevHeight
      if (diff > 0) {
        viewport.scrollTop += diff
      }
    } else {
      viewport.scrollTop = viewport.scrollHeight
      requestAnimationFrame(() => {
        if (scrollContainerRef.current) {
          scrollContainerRef.current.scrollTop = scrollContainerRef.current.scrollHeight
        }
      })
    }
  }, [messages, selectedChat])

  useEffect(() => {
    if (!selectedChat) return
    const cached = getMessagesCache(selectedChat, msgType)
    if (cached) {
      scrollActionRef.current = { type: "bottom", prevHeight: 0 }
      setMessages(cached)
      setHasMoreOlder(cached.length === 50)
      loadMessages(selectedChat, msgType, undefined, true)
    } else {
      loadMessages(selectedChat, msgType, undefined, false)
    }
  }, [selectedChat, msgType, loadMessages])

  const prevEventTickRef = useRef(eventTick)
  useEffect(() => {
    if (eventTick === prevEventTickRef.current) return
    prevEventTickRef.current = eventTick
    refreshChatList()
    if (selectedChat) {
      loadMessages(selectedChat, msgType, undefined, true)
    }
  }, [eventTick, refreshChatList, selectedChat, msgType, loadMessages])

  const handleSelectChat = (labelOrJID: string) => {
    setSelectedChat(labelOrJID)
    setSearchParams({ chat: labelOrJID })
    setMobileShowChat(true)
    setMode("viewer")
  }

  const handleMobileBack = () => {
    setMobileShowChat(false)
    if (searchParams.has("chat")) {
      setSearchParams({})
    }
  }

  const handleOpenStats = async () => {
    if (!selectedChat) return
    setStatsOpen(true)
    setLoadingStats(true)
    try {
      const st = await api.chatStats(selectedChat)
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
      await api.syncChat(currentChatEntry.jid, 10)
      toast.success(t("chats.syncOlderToast"))
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleSyncAll = async (onlyGaps = false) => {
    setSyncingAll(true)
    try {
      const res = await api.syncAll(10, onlyGaps)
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
      const res = await api.search({
        q: searchQuery.trim(),
        chat: searchChat,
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

  const visibleChats = useMemo(() => {
    const q = deferredChatFilter.trim().toLowerCase()
    if (!q) return chats
    return chats.filter(
      (c) => (c.label || c.name).toLowerCase().includes(q) || c.jid.toLowerCase().includes(q)
    )
  }, [chats, deferredChatFilter])

  const gapCount = useMemo(() => chats.filter((c) => c.has_recent_gap).length, [chats])
  const syncableCount = useMemo(
    () => chats.filter((c) => Boolean(c.anchor_msg_id) || c.message_count > 0).length,
    [chats]
  )

  const viewModeLabel = aiView ? t("chats.redactedLabel") : t("chats.rawLabel")

  const formatDayDivider = (ts: number) => {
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
  }

  const renderTypeIcon = (type: string) => {
    switch (type) {
      case "image":
        return <ImageIcon className="h-3.5 w-3.5 shrink-0" />
      case "video":
        return <Video className="h-3.5 w-3.5 shrink-0" />
      case "audio":
        return <Mic className="h-3.5 w-3.5 shrink-0" />
      case "sticker":
        return <Smile className="h-3.5 w-3.5 shrink-0" />
      case "location":
        return <MapPin className="h-3.5 w-3.5 shrink-0" />
      case "contact":
        return <Contact className="h-3.5 w-3.5 shrink-0" />
      case "poll":
        return <ListChecks className="h-3.5 w-3.5 shrink-0" />
      case "event":
        return <Calendar className="h-3.5 w-3.5 shrink-0" />
      case "call":
        return <Phone className="h-3.5 w-3.5 shrink-0" />
      case "pin":
        return <Pin className="h-3.5 w-3.5 shrink-0" />
      case "invite":
        return <UserPlus className="h-3.5 w-3.5 shrink-0" />
      case "product":
      case "order":
        return <ShoppingBag className="h-3.5 w-3.5 shrink-0" />
      default:
        return <FileText className="h-3.5 w-3.5 shrink-0" />
    }
  }

  const formatTypeLabel = (type: string) => {
    switch (type) {
      case "text":
        return t("chats.typeText")
      case "image":
        return t("chats.typeImage")
      case "video":
        return t("chats.typeVideo")
      case "document":
        return t("chats.typeDocument")
      case "audio":
        return t("chats.typeAudio")
      case "sticker":
        return t("chats.typeSticker")
      case "location":
        return t("chats.typeLocation")
      case "contact":
        return t("chats.typeContact")
      case "poll":
        return t("chats.typePoll")
      case "event":
        return t("chats.typeEvent")
      case "call":
        return t("chats.typeCall")
      case "pin":
        return t("chats.typePin")
      case "invite":
        return t("chats.typeInvite")
      case "product":
        return t("chats.typeProduct")
      case "order":
        return t("chats.typeOrder")
      case "other":
        return t("chats.typeOther")
      case "link":
        return t("chats.typeLink")
      default:
        return type
    }
  }

  const groupReactions = (reactions?: MessageReaction[]) => {
    if (!reactions || reactions.length === 0) return []
    const map = new Map<string, string[]>()
    for (const r of reactions) {
      if (!r.emoji) continue
      const list = map.get(r.emoji) ?? []
      list.push(r.sender || r.sender_jid || "")
      map.set(r.emoji, list)
    }
    return Array.from(map.entries()).map(([emoji, senders]) => ({
      emoji,
      count: senders.length,
      senders: senders.filter(Boolean).join(", "),
    }))
  }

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

  const waConnected = waStatus.state === "connected"

  if (mode === "search") {
    return (
      <div className="flex-1 min-h-0 flex flex-col w-full bg-card lg:rounded-xl lg:border lg:overflow-hidden">
        <div className="flex items-center justify-between gap-2 border-b px-3 py-2 shrink-0">
          <div className="flex items-center gap-2 min-w-0">
            <Button
              variant="ghost"
              size="sm"
              className="h-8 px-2 text-xs gap-1.5"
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
              "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium transition-colors",
              aiView
                ? "border-[#103D33]/25 bg-[#8CF5BE]/35 text-[#103D33] dark:border-[#8CF5BE]/30 dark:bg-[#8CF5BE]/15 dark:text-[#8CF5BE]"
                : "border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-300"
            )}
          >
            {aiView ? <ShieldCheck className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
            <span>{aiView ? "AI" : "Raw"}</span>
          </button>
        </div>

        <div className="p-3 border-b bg-muted/20 shrink-0">
          <form onSubmit={handleGlobalSearch} className="flex flex-col gap-2 sm:flex-row">
            <div className="relative flex-1">
              <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
              <Input
                placeholder={t("chats.searchPlaceholder")}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="pl-8 h-9"
              />
            </div>
            <div className="flex gap-2">
              <select
                value={searchChat}
                onChange={(e) => setSearchChat(e.target.value)}
                className="h-9 flex-1 sm:w-44 rounded-md border border-input bg-background px-2 text-xs focus:outline-none focus:ring-1 focus:ring-ring"
              >
                <option value="all">{t("chats.allChatsOption")}</option>
                {chats.map((c) => (
                  <option key={c.jid} value={c.label || c.jid}>
                    {c.label || c.name}
                  </option>
                ))}
              </select>
              <select
                value={searchType}
                onChange={(e) => setSearchType(e.target.value)}
                className="h-9 w-28 sm:w-32 rounded-md border border-input bg-background px-2 text-xs focus:outline-none focus:ring-1 focus:ring-ring"
              >
                <option value="all">{t("chats.typeAll")}</option>
                <option value="text">{t("chats.typeText")}</option>
                <option value="document">{t("chats.typeDocument")}</option>
                <option value="image">{t("chats.typeImage")}</option>
                <option value="link">{t("chats.typeLink")}</option>
              </select>
              <Button type="submit" size="sm" className="h-9" disabled={searching}>
                {searching ? t("chats.searching") : t("chats.searchBtn")}
              </Button>
            </div>
          </form>
        </div>

        <div className="flex-1 min-h-0 overflow-y-auto p-3 space-y-2.5 bg-[hsl(var(--chat-canvas))]">
          {searchResults.map((hit) => (
            <Card key={`${hit.chat_jid}-${hit.id}`}>
              <CardContent className="p-3 sm:p-3.5 space-y-1.5">
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <Badge variant="outline">{hit.chat}</Badge>
                    <span className="font-semibold">
                      {hit.from_me ? t("chats.meSender") : hit.sender}
                    </span>
                    {hit.pinned && (
                      <Badge variant="secondary" className="gap-1">
                        <Pin className="h-2.5 w-2.5" />
                        {t("chats.pinnedBadge")}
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
                      onClick={() => handleSelectChat(hit.chat)}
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
          ))}
        </div>
      </div>
    )
  }

  return (
    <div className="flex-1 min-h-0 flex w-full bg-card lg:rounded-xl lg:border lg:overflow-hidden">
      {/* Left Pane: WhatsApp-style Chat List */}
      <div
        className={cn(
          "w-full lg:w-[330px] xl:w-[360px] lg:border-r flex flex-col min-h-0 bg-card",
          mobileShowChat ? "hidden lg:flex" : "flex"
        )}
      >
        <div className="px-3 py-2 border-b flex items-center gap-1.5 shrink-0">
          <div className="relative flex-1 min-w-0">
            <Search className="absolute left-3 top-2.5 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder={t("chats.filterWhitelistedPlaceholder")}
              value={chatFilter}
              onChange={(e) => setChatFilter(e.target.value)}
              className="h-9 rounded-full bg-muted/60 border-0 pl-9 pr-3 text-sm focus-visible:ring-1"
            />
          </div>

          <Button
            variant="ghost"
            size="icon"
            className="h-9 w-9 shrink-0 rounded-full"
            title={t("chats.tabSearch")}
            onClick={() => setMode("search")}
          >
            <Search className="h-4 w-4" />
          </Button>

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                className="h-9 w-9 shrink-0 rounded-full"
                title={t("chats.moreActions")}
              >
                <MoreVertical className="h-4 w-4" />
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
                <a href={api.exportUrl("*", "json", aiView)} download>
                  <Download className="h-3.5 w-3.5" /> {t("chats.exportAll")} · JSON ({viewModeLabel})
                </a>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "md", aiView)} download>
                  <Download className="h-3.5 w-3.5" /> {t("chats.exportAll")} · MD ({viewModeLabel})
                </a>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "csv", aiView)} download>
                  <Download className="h-3.5 w-3.5" /> {t("chats.exportAll")} · CSV ({viewModeLabel})
                </a>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        <div className="flex-1 min-h-0 overflow-y-auto divide-y divide-border/50">
          {visibleChats.length === 0 ? (
            <div className="p-8 text-center text-xs text-muted-foreground">
              {t("chats.noWhitelistedChats")}
            </div>
          ) : (
            visibleChats.map((c) => {
              const label = c.label || c.name || c.jid
              const active = selectedChat === label || selectedChat === c.jid
              return (
                <button
                  key={c.jid}
                  type="button"
                  onClick={() => handleSelectChat(label)}
                  className={cn(
                    "w-full text-left px-3 py-2.5 flex items-center gap-3 transition-colors hover:bg-muted/50",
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
                      <span className="font-medium text-sm truncate">{label}</span>
                      <span className="text-[11px] text-muted-foreground shrink-0">
                        {formatRelativeTime(c.newest_message_at || c.last_message_at, language)}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2 mt-0.5 text-xs text-muted-foreground">
                      <span className="truncate">
                        {c.is_group ? t("chats.groupBadge") : t("chats.dmBadge")} ·{" "}
                        {t("chats.messagesCount", {
                          count: formatNumber(c.message_count, language),
                        })}
                      </span>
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
            })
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
                    getInitials(selectedChat)
                  )}
                </div>

                <div className="min-w-0 flex-1" title={currentChatEntry?.jid}>
                  <div className="font-semibold text-sm truncate leading-tight">
                    {selectedChat}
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
                    "inline-flex h-8 items-center gap-1 rounded-full border px-2.5 text-xs font-medium transition-colors",
                    aiView
                      ? "border-[#103D33]/25 bg-[#8CF5BE]/35 text-[#103D33] dark:border-[#8CF5BE]/30 dark:bg-[#8CF5BE]/15 dark:text-[#8CF5BE]"
                      : "border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-300"
                  )}
                >
                  {aiView ? (
                    <ShieldCheck className="h-3.5 w-3.5" />
                  ) : (
                    <Eye className="h-3.5 w-3.5" />
                  )}
                  <span>{aiView ? "AI" : "Raw"}</span>
                </button>

                <select
                  value={msgType}
                  onChange={(e) => setMsgType(e.target.value)}
                  className="hidden sm:block h-8 rounded-md border border-input bg-background px-2 text-xs focus:outline-none focus:ring-1 focus:ring-ring"
                >
                  {msgTypeOptions.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>

                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button variant="ghost" size="icon" className="h-8 w-8 shrink-0">
                      <MoreVertical className="h-4 w-4" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end" className="w-52">
                    <div className="sm:hidden px-2 py-1.5">
                      <div className="text-[11px] font-medium text-muted-foreground mb-1">
                        {t("chats.filterType")}
                      </div>
                      <select
                        value={msgType}
                        onChange={(e) => setMsgType(e.target.value)}
                        className="h-8 w-full rounded-md border border-input bg-background px-2 text-xs"
                      >
                        {msgTypeOptions.map((opt) => (
                          <option key={opt.value} value={opt.value}>
                            {opt.label}
                          </option>
                        ))}
                      </select>
                    </div>
                    <DropdownMenuSeparator className="sm:hidden" />
                    <DropdownMenuItem onClick={handleOpenStats}>
                      <BarChart3 className="h-3.5 w-3.5" /> {t("chats.statsBtn")}
                    </DropdownMenuItem>
                    <DropdownMenuItem disabled={!waConnected} onClick={handleSyncOlder}>
                      <History className="h-3.5 w-3.5" />
                      {currentChatEntry?.has_recent_gap
                        ? t("chats.syncRecent")
                        : t("chats.syncOlder")}
                    </DropdownMenuItem>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem asChild>
                      <a href={api.exportUrl(selectedChat, "json", aiView)} download>
                        <Download className="h-3.5 w-3.5" /> JSON ({viewModeLabel})
                      </a>
                    </DropdownMenuItem>
                    <DropdownMenuItem asChild>
                      <a href={api.exportUrl(selectedChat, "md", aiView)} download>
                        <Download className="h-3.5 w-3.5" /> Markdown ({viewModeLabel})
                      </a>
                    </DropdownMenuItem>
                    <DropdownMenuItem asChild>
                      <a href={api.exportUrl(selectedChat, "csv", aiView)} download>
                        <Download className="h-3.5 w-3.5" /> CSV ({viewModeLabel})
                      </a>
                    </DropdownMenuItem>
                    <DropdownMenuItem asChild>
                      <a href={api.exportUrl(selectedChat, "txt", aiView)} download>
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
                  {t("chats.filterType")}: <strong>{formatTypeLabel(msgType)}</strong>
                </span>
                <button
                  type="button"
                  onClick={() => setMsgType("all")}
                  className="inline-flex items-center gap-1 text-primary hover:underline"
                >
                  <X className="h-3 w-3" /> {t("common.all")}
                </button>
              </div>
            )}

            {currentChatEntry?.has_recent_gap && (
              <div className="flex items-center justify-between gap-2 border-b bg-amber-500/10 px-3 py-1.5 text-xs shrink-0">
                <span className="text-amber-800 dark:text-amber-300 truncate">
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
                  className="h-7 px-2.5 text-xs shrink-0"
                  disabled={!waConnected}
                  onClick={handleSyncOlder}
                >
                  <History className="h-3 w-3" /> {t("chats.syncRecent")}
                </Button>
              </div>
            )}

            <div
              ref={scrollContainerRef}
              className="flex-1 min-h-0 overflow-y-auto px-2.5 sm:px-4 py-3"
            >
              <div className="space-y-1.5 max-w-4xl mx-auto">
                {hasMoreOlder && messages.length > 0 && (
                  <div className="text-center pb-2">
                    <Button
                      variant="outline"
                      size="sm"
                      className="h-7 text-xs rounded-full bg-card"
                      disabled={loadingMsgs}
                      onClick={() => loadMessages(selectedChat, msgType, messages[0].ts)}
                    >
                      {t("chats.loadOlderMessages")}
                    </Button>
                  </div>
                )}

                {loadingMsgs && messages.length === 0 ? (
                  <div className="py-12 text-center text-sm text-muted-foreground">
                    {t("chats.loadingMessages")}
                  </div>
                ) : messages.length === 0 ? (
                  <div className="py-12 text-center text-sm text-muted-foreground">
                    {t("chats.noMatchingMessages")}
                  </div>
                ) : (
                  messages.map((m, idx) => {
                    const displayText = aiView ? m.redacted_text : m.text
                    const groupedReactions = groupReactions(m.reactions)
                    const dayKey = formatDayKey(m.ts)
                    const prevDayKey = idx > 0 ? formatDayKey(messages[idx - 1].ts) : null
                    const showDayDivider = idx === 0 || dayKey !== prevDayKey

                    return (
                      <React.Fragment key={m.id}>
                        {showDayDivider && (
                          <div className="flex justify-center py-2">
                            <span className="rounded-full border bg-card/90 px-3 py-0.5 text-[11px] font-medium text-muted-foreground shadow-sm">
                              {formatDayDivider(m.ts)}
                            </span>
                          </div>
                        )}

                        <div
                          className={cn(
                            "flex flex-col max-w-[88%] sm:max-w-[78%] rounded-2xl px-3 py-2 text-sm shadow-[0_1px_1px_rgba(0,0,0,0.04)]",
                            m.from_me
                              ? "ml-auto bg-[hsl(var(--chat-outgoing))] border border-[hsl(var(--chat-outgoing-border))] rounded-tr-sm"
                              : "mr-auto bg-card border border-border/60 rounded-tl-sm"
                          )}
                        >
                          {(!m.from_me || m.pinned || m.is_redacted) && (
                            <div className="flex flex-wrap items-center justify-between gap-1.5 mb-0.5 text-xs">
                              {!m.from_me && (
                                <span className="font-semibold text-primary truncate">
                                  {m.sender}
                                </span>
                              )}
                              <div className="flex flex-wrap items-center gap-1 ml-auto">
                                {m.pinned && (
                                  <Badge
                                    variant="secondary"
                                    className="text-[10px] py-0 px-1.5 gap-0.5"
                                  >
                                    <Pin className="h-2.5 w-2.5" />
                                    {t("chats.pinnedBadge")}
                                  </Badge>
                                )}
                                {m.is_redacted && (
                                  <Badge
                                    variant="warning"
                                    className="text-[10px] py-0 px-1.5 gap-0.5"
                                  >
                                    <ShieldAlert className="h-2.5 w-2.5" />
                                    {aiView
                                      ? t("chats.redactedForAi")
                                      : t("chats.containsRedactedData")}
                                  </Badge>
                                )}
                              </div>
                            </div>
                          )}

                          {m.type !== "text" && (
                            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground py-0.5">
                              {renderTypeIcon(m.type)}
                              <span className="uppercase font-medium">
                                {formatTypeLabel(m.type)}
                              </span>
                              {m.media_filename && (
                                <span className="break-all">· {m.media_filename}</span>
                              )}
                              {m.media_size ? <span>({formatBytes(m.media_size)})</span> : null}
                              {m.has_media && (
                                <>
                                  {m.media_storage && (
                                    <Badge variant="outline" className="text-[10px] px-1.5 py-0">
                                      {m.media_storage === "crate"
                                        ? t("chats.storageCrate")
                                        : t("chats.storageLocal")}
                                    </Badge>
                                  )}
                                  <a
                                    href={`/api/admin/media/${encodeURIComponent(
                                      m.chat_jid
                                    )}/${encodeURIComponent(m.id)}`}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-primary hover:underline inline-flex items-center gap-0.5"
                                  >
                                    {t("chats.openMedia")} <ExternalLink className="h-3 w-3" />
                                  </a>
                                </>
                              )}
                            </div>
                          )}

                          {m.has_media && m.type === "image" && (
                            <img
                              src={`/api/admin/media/${encodeURIComponent(
                                m.chat_jid
                              )}/${encodeURIComponent(m.id)}`}
                              alt={m.media_filename || "image"}
                              className="max-h-60 rounded-lg border object-contain bg-black/5 my-1"
                              loading="lazy"
                            />
                          )}

                          {m.has_media && m.type === "video" && (
                            <video
                              src={`/api/admin/media/${encodeURIComponent(
                                m.chat_jid
                              )}/${encodeURIComponent(m.id)}`}
                              controls
                              preload="metadata"
                              className="max-h-64 w-full rounded-lg border bg-black my-1"
                            />
                          )}

                          {m.has_media && m.type === "audio" && (
                            <audio
                              src={`/api/admin/media/${encodeURIComponent(
                                m.chat_jid
                              )}/${encodeURIComponent(m.id)}`}
                              controls
                              preload="metadata"
                              className="w-full max-w-xs my-1"
                            />
                          )}

                          {displayText && (
                            <div className="whitespace-pre-wrap break-words leading-snug">
                              {displayText}
                            </div>
                          )}

                          {m.urls && m.urls.length > 0 && (
                            <div className="flex flex-wrap gap-1.5 pt-1">
                              {m.urls.map((u) => (
                                <a
                                  key={u}
                                  href={u}
                                  target="_blank"
                                  rel="noreferrer"
                                  className="inline-flex items-center gap-1 rounded bg-secondary/80 px-2 py-0.5 text-[11px] text-primary hover:underline max-w-full truncate"
                                >
                                  <Link2 className="h-3 w-3 shrink-0" />
                                  <span className="truncate">{u}</span>
                                </a>
                              ))}
                            </div>
                          )}

                          <div className="flex items-end justify-between gap-2 mt-1">
                            {groupedReactions.length > 0 ? (
                              <div className="flex flex-wrap gap-1">
                                {groupedReactions.map((gr) => (
                                  <span
                                    key={gr.emoji}
                                    title={gr.senders}
                                    className="inline-flex items-center gap-1 rounded-full border bg-background/80 px-1.5 py-0.5 text-[11px]"
                                  >
                                    <span>{gr.emoji}</span>
                                    {gr.count > 1 && (
                                      <span className="text-[10px] text-muted-foreground">
                                        {gr.count}
                                      </span>
                                    )}
                                  </span>
                                ))}
                              </div>
                            ) : (
                              <span />
                            )}

                            <div
                              title={formatUnixDate(m.ts, language)}
                              className="inline-flex items-center gap-1 text-[10px] text-muted-foreground shrink-0 select-none"
                            >
                              {m.edited && (
                                <span
                                  title={
                                    m.edited_at
                                      ? `${t("chats.editedBadge")} · ${formatUnixDate(
                                          m.edited_at,
                                          language
                                        )}`
                                      : t("chats.editedBadge")
                                  }
                                  className="inline-flex items-center gap-0.5 italic"
                                >
                                  <Pencil className="h-2.5 w-2.5" />
                                  {t("chats.editedBadge")}
                                </span>
                              )}
                              <span>{formatTimeHM(m.ts, language)}</span>
                            </div>
                          </div>
                        </div>
                      </React.Fragment>
                    )
                  })
                )}
              </div>
            </div>
          </>
        ) : (
          <div className="flex flex-1 flex-col items-center justify-center gap-2 p-6 text-center text-sm text-muted-foreground">
            <MessageSquareText className="h-8 w-8 opacity-40" />
            <span>{t("chats.selectChatPrompt")}</span>
          </div>
        )}
      </div>

      {statsOpen && (
        <Suspense fallback={null}>
          <ChatStatsDialog
            open={statsOpen}
            onOpenChange={setStatsOpen}
            selectedChat={selectedChat}
            loading={loadingStats}
            stats={chatStats}
          />
        </Suspense>
      )}
    </div>
  )
}
