import React, { useEffect, useLayoutEffect, useRef, useState } from "react"
import { useSearchParams } from "react-router-dom"
import { Bar, BarChart, ResponsiveContainer, Tooltip as RechartsTooltip, XAxis, YAxis } from "recharts"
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
  Mic,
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
} from "lucide-react"
import { toast } from "sonner"
import { AdminMessage, AdminSearchResult, api, ChatStats, DirectoryEntry, MessageReaction, WAStatus } from "@/lib/api"
import { cn, formatBytes, formatNumber, formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { ScrollArea } from "@/components/ui/scroll-area"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"

interface ChatsPageProps {
  waStatus: WAStatus
}

export function ChatsPage({ waStatus }: ChatsPageProps) {
  const { language, t } = useLanguage()
  const [searchParams, setSearchParams] = useSearchParams()
  const [tab, setTab] = useState<"viewer" | "search">("viewer")
  const [chats, setChats] = useState<DirectoryEntry[]>([])
  const [chatFilter, setChatFilter] = useState("")
  const [selectedChat, setSelectedChat] = useState<string>(searchParams.get("chat") || "")
  const [mobileShowChat, setMobileShowChat] = useState<boolean>(() => Boolean(searchParams.get("chat")))
  const [msgType, setMsgType] = useState("all")
  const [aiView, setAiView] = useState(true)

  const [messages, setMessages] = useState<AdminMessage[]>([])
  const [loadingMsgs, setLoadingMsgs] = useState(false)
  const [hasMoreOlder, setHasMoreOlder] = useState(false)
  const scrollAreaRef = useRef<HTMLDivElement>(null)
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

  useEffect(() => {
    api
      .directory({ whitelisted: "true" })
      .then((res) => {
        setChats(res.entries)
        if (!selectedChat && res.entries.length > 0) {
          setSelectedChat(res.entries[0].label || res.entries[0].jid)
        }
      })
      .catch((err: any) => toast.error(err.message))
  }, [])

  const currentChatEntry = chats.find(
    (c) => c.label === selectedChat || c.jid === selectedChat
  )

  const loadMessages = async (chatRef: string, typeFilter: string, beforeTS?: number) => {
    if (!chatRef) return
    setLoadingMsgs(true)
    const viewport = scrollAreaRef.current?.querySelector(
      "[data-radix-scroll-area-viewport]"
    ) as HTMLElement | null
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
      }
      setHasMoreOlder(res.messages.length === 50)
    } catch (err: any) {
      toast.error(err.message || t("chats.loadMsgsError"))
    } finally {
      setLoadingMsgs(false)
    }
  }

  useLayoutEffect(() => {
    if (messages.length === 0) return
    const viewport = scrollAreaRef.current?.querySelector(
      "[data-radix-scroll-area-viewport]"
    ) as HTMLElement | null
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
        viewport.scrollTop = viewport.scrollHeight
      })
    }
  }, [messages, selectedChat])

  useEffect(() => {
    if (selectedChat) {
      loadMessages(selectedChat, msgType)
    }
  }, [selectedChat, msgType])

  const handleSelectChat = (labelOrJID: string) => {
    setSelectedChat(labelOrJID)
    setSearchParams({ chat: labelOrJID })
    setMobileShowChat(true)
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

  const visibleChats = chats.filter((c) => {
    const q = chatFilter.trim().toLowerCase()
    if (!q) return true
    return (c.label || c.name).toLowerCase().includes(q) || c.jid.toLowerCase().includes(q)
  })

  const gapCount = chats.filter((c) => c.has_recent_gap).length
  const syncableCount = chats.filter(
    (c) => Boolean(c.anchor_msg_id) || c.message_count > 0
  ).length

  const viewModeLabel = aiView ? t("chats.redactedLabel") : t("chats.rawLabel")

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

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-xl sm:text-2xl font-bold tracking-tight">{t("chats.title")}</h1>
          <p className="text-sm text-muted-foreground">{t("chats.subtitle")}</p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="flex items-center gap-2 rounded-lg border px-3 py-1.5 bg-card">
            {aiView ? (
              <ShieldCheck className="h-4 w-4 text-primary" />
            ) : (
              <Eye className="h-4 w-4 text-amber-500" />
            )}
            <span className="text-xs font-medium">
              {aiView ? t("chats.aiViewRedacted") : t("chats.rawView")}
            </span>
            <Switch checked={aiView} onCheckedChange={setAiView} />
          </div>

          {gapCount > 0 && (
            <Button
              size="sm"
              onClick={() => handleSyncAll(true)}
              disabled={syncingAll || waStatus.state !== "connected"}
            >
              <History className="h-3.5 w-3.5" />
              {t("chats.syncAllRecent", { count: gapCount })}
            </Button>
          )}

          <Button
            variant="outline"
            size="sm"
            onClick={() => handleSyncAll(false)}
            disabled={syncingAll || waStatus.state !== "connected" || syncableCount === 0}
          >
            <History className="h-3.5 w-3.5" />
            {t("chats.syncAll")}
          </Button>

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="outline" size="sm">
                <Download className="h-3.5 w-3.5" /> {t("chats.exportAll")}
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "json", aiView)} download>
                  JSON ({viewModeLabel})
                </a>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "md", aiView)} download>
                  Markdown ({viewModeLabel})
                </a>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "csv", aiView)} download>
                  CSV ({viewModeLabel})
                </a>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <a href={api.exportUrl("*", "txt", aiView)} download>
                  TXT ({viewModeLabel})
                </a>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      <Tabs value={tab} onValueChange={(v) => setTab(v as any)}>
        <TabsList className="grid grid-cols-2 w-full sm:inline-flex sm:w-auto">
          <TabsTrigger value="viewer">{t("chats.tabViewer")}</TabsTrigger>
          <TabsTrigger value="search">{t("chats.tabSearch")}</TabsTrigger>
        </TabsList>

        <TabsContent value="viewer" className="mt-4">
          <div className="grid gap-4 lg:grid-cols-12 lg:h-[calc(100svh-14.5rem)] lg:min-h-[540px]">
            <Card
              className={cn(
                "lg:col-span-4 flex flex-col overflow-hidden h-[calc(100svh-16rem)] min-h-[420px] lg:h-full",
                mobileShowChat ? "hidden lg:flex" : "flex"
              )}
            >
              <div className="p-3 border-b">
                <div className="relative">
                  <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                  <Input
                    placeholder={t("chats.filterWhitelistedPlaceholder")}
                    value={chatFilter}
                    onChange={(e) => setChatFilter(e.target.value)}
                    className="pl-8 h-9"
                  />
                </div>
              </div>
              <ScrollArea className="flex-1">
                <div className="divide-y">
                  {visibleChats.length === 0 ? (
                    <div className="p-6 text-center text-xs text-muted-foreground">
                      {t("chats.noWhitelistedChats")}
                    </div>
                  ) : (
                    visibleChats.map((c) => {
                      const label = c.label || c.name || c.jid
                      const active = selectedChat === label || selectedChat === c.jid
                      return (
                        <button
                          key={c.jid}
                          onClick={() => handleSelectChat(label)}
                          className={cn(
                            "w-full text-left px-4 py-3 transition-colors hover:bg-muted/50",
                            active && "bg-primary/10 border-l-2 border-l-primary"
                          )}
                        >
                          <div className="flex items-center justify-between gap-2">
                            <span className="font-medium text-sm truncate">{label}</span>
                            <span className="text-[11px] text-muted-foreground shrink-0">
                              {formatRelativeTime(c.newest_message_at || c.last_message_at, language)}
                            </span>
                          </div>
                          <div className="flex items-center justify-between mt-1 text-xs text-muted-foreground">
                            <span>{c.is_group ? t("chats.groupBadge") : t("chats.dmBadge")}</span>
                            <div className="flex items-center gap-1.5">
                              {c.has_recent_gap && (
                                <Badge variant="warning" className="text-[10px] px-1.5 py-0">
                                  {t("chats.notLatestBadge")}
                                </Badge>
                              )}
                              <span>
                                {t("chats.messagesCount", {
                                  count: formatNumber(c.message_count, language),
                                })}
                              </span>
                            </div>
                          </div>
                        </button>
                      )
                    })
                  )}
                </div>
              </ScrollArea>
            </Card>

            <Card
              className={cn(
                "lg:col-span-8 flex flex-col overflow-hidden h-[calc(100svh-13.5rem)] min-h-[440px] lg:h-full",
                mobileShowChat ? "flex" : "hidden lg:flex"
              )}
            >
              {selectedChat ? (
                <>
                  <div className="flex flex-wrap items-center justify-between gap-2 border-b px-3 sm:px-4 py-3">
                    <div className="flex items-center gap-2 min-w-0 flex-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        className="lg:hidden -ml-2 h-8 px-2 shrink-0"
                        onClick={() => setMobileShowChat(false)}
                      >
                        <ArrowLeft className="h-4 w-4" />
                        <span>{t("chats.backToList")}</span>
                      </Button>
                      <div className="min-w-0 flex-1">
                        <div className="font-semibold flex items-center gap-2 truncate">
                          {currentChatEntry?.is_group && <Users className="h-4 w-4 text-muted-foreground shrink-0" />}
                          <span className="truncate">{selectedChat}</span>
                        </div>
                        <div className="text-xs text-muted-foreground font-mono truncate">
                          {currentChatEntry?.jid}
                        </div>
                      </div>
                    </div>

                    <div className="flex flex-wrap items-center gap-1.5 sm:gap-2">
                      <Select value={msgType} onValueChange={setMsgType}>
                        <SelectTrigger className="h-8 w-[125px] text-xs">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="all">{t("chats.typeAll")}</SelectItem>
                          <SelectItem value="text">{t("chats.typeText")}</SelectItem>
                          <SelectItem value="image">{t("chats.typeImage")}</SelectItem>
                          <SelectItem value="video">{t("chats.typeVideo")}</SelectItem>
                          <SelectItem value="document">{t("chats.typeDocument")}</SelectItem>
                          <SelectItem value="audio">{t("chats.typeAudio")}</SelectItem>
                          <SelectItem value="sticker">{t("chats.typeSticker")}</SelectItem>
                          <SelectItem value="location">{t("chats.typeLocation")}</SelectItem>
                          <SelectItem value="contact">{t("chats.typeContact")}</SelectItem>
                          <SelectItem value="poll">{t("chats.typePoll")}</SelectItem>
                          <SelectItem value="event">{t("chats.typeEvent")}</SelectItem>
                          <SelectItem value="call">{t("chats.typeCall")}</SelectItem>
                          <SelectItem value="pin">{t("chats.typePin")}</SelectItem>
                          <SelectItem value="link">{t("chats.typeLink")}</SelectItem>
                        </SelectContent>
                      </Select>

                      <Button variant="outline" size="sm" className="h-8 text-xs" onClick={handleOpenStats}>
                        <BarChart3 className="h-3.5 w-3.5" /> {t("chats.statsBtn")}
                      </Button>

                      <Button
                        variant={currentChatEntry?.has_recent_gap ? "default" : "outline"}
                        size="sm"
                        className="h-8 text-xs"
                        disabled={waStatus.state !== "connected"}
                        onClick={handleSyncOlder}
                      >
                        <History className="h-3.5 w-3.5" />
                        {currentChatEntry?.has_recent_gap
                          ? t("chats.syncRecent")
                          : t("chats.syncOlder")}
                      </Button>

                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button variant="outline" size="sm" className="h-8 text-xs">
                            <Download className="h-3.5 w-3.5" /> {t("chats.export")}
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          <DropdownMenuItem asChild>
                            <a href={api.exportUrl(selectedChat, "json", aiView)} download>
                              JSON ({viewModeLabel})
                            </a>
                          </DropdownMenuItem>
                          <DropdownMenuItem asChild>
                            <a href={api.exportUrl(selectedChat, "md", aiView)} download>
                              Markdown ({viewModeLabel})
                            </a>
                          </DropdownMenuItem>
                          <DropdownMenuItem asChild>
                            <a href={api.exportUrl(selectedChat, "csv", aiView)} download>
                              CSV ({viewModeLabel})
                            </a>
                          </DropdownMenuItem>
                          <DropdownMenuItem asChild>
                            <a href={api.exportUrl(selectedChat, "txt", aiView)} download>
                              TXT ({viewModeLabel})
                            </a>
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </div>
                  </div>

                  {currentChatEntry?.has_recent_gap && (
                    <div className="flex flex-wrap items-center justify-between gap-2 border-b bg-amber-500/10 px-4 py-2 text-xs">
                      <span className="text-amber-800 dark:text-amber-300">
                        {t("chats.gapBannerBefore")}
                        <strong>
                          {formatRelativeTime(
                            currentChatEntry.last_message_at || currentChatEntry.anchor_ts,
                            language
                          )}
                        </strong>
                        {t("chats.gapBannerMid")}
                        <strong>{t("chats.gapBannerStrong")}</strong>
                        {t("chats.gapBannerAfter")}
                      </span>
                      <Button
                        size="sm"
                        className="h-7 text-xs"
                        disabled={waStatus.state !== "connected"}
                        onClick={handleSyncOlder}
                      >
                        <History className="h-3.5 w-3.5" /> {t("chats.syncRecent")}
                      </Button>
                    </div>
                  )}

                  <ScrollArea ref={scrollAreaRef} className="flex-1 p-4">
                    <div className="space-y-3">
                      {hasMoreOlder && messages.length > 0 && (
                        <div className="text-center pb-2">
                          <Button
                            variant="outline"
                            size="sm"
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
                        messages.map((m) => {
                          const displayText = aiView ? m.redacted_text : m.text
                          const groupedReactions = groupReactions(m.reactions)
                          return (
                            <div
                              key={m.id}
                              className={cn(
                                "flex flex-col max-w-[92%] sm:max-w-[85%] rounded-xl border px-3 py-2 sm:px-3.5 sm:py-2.5 text-sm space-y-1",
                                m.from_me
                                  ? "ml-auto bg-primary/10 border-primary/25"
                                  : "mr-auto bg-card"
                              )}
                            >
                              <div className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 text-xs">
                                <span className="font-semibold text-primary">
                                  {m.from_me ? t("chats.meSender") : m.sender}
                                </span>
                                <div className="flex flex-wrap items-center gap-1.5 text-muted-foreground">
                                  {m.pinned && (
                                    <Badge variant="secondary" className="text-[10px] py-0 px-1.5 gap-1">
                                      <Pin className="h-2.5 w-2.5" />
                                      {t("chats.pinnedBadge")}
                                    </Badge>
                                  )}
                                  {m.is_redacted && (
                                    <Badge variant="warning" className="text-[10px] py-0 px-1.5 gap-1">
                                      <ShieldAlert className="h-2.5 w-2.5" />
                                      {aiView
                                        ? t("chats.redactedForAi")
                                        : t("chats.containsRedactedData")}
                                    </Badge>
                                  )}
                                  {m.edited && (
                                    <span
                                      title={
                                        m.edited_at
                                          ? `${t("chats.editedBadge")} · ${formatUnixDate(m.edited_at, language)}`
                                          : t("chats.editedBadge")
                                      }
                                      className="inline-flex items-center gap-0.5 text-[11px] italic"
                                    >
                                      <Pencil className="h-2.5 w-2.5" />
                                      {t("chats.editedBadge")}
                                    </span>
                                  )}
                                  <span>{formatUnixDate(m.ts, language)}</span>
                                </div>
                              </div>

                              {m.type !== "text" && (
                                <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground pt-0.5">
                                  {renderTypeIcon(m.type)}
                                  <span className="uppercase font-medium">{formatTypeLabel(m.type)}</span>
                                  {m.media_filename && <span className="break-all">· {m.media_filename}</span>}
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
                                        href={`/api/admin/media/${encodeURIComponent(m.chat_jid)}/${encodeURIComponent(m.id)}`}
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
                                  src={`/api/admin/media/${encodeURIComponent(m.chat_jid)}/${encodeURIComponent(m.id)}`}
                                  alt={m.media_filename || "image"}
                                  className="max-h-60 rounded-md border object-contain bg-black/5 mt-1"
                                  loading="lazy"
                                />
                              )}

                              {m.has_media && m.type === "video" && (
                                <video
                                  src={`/api/admin/media/${encodeURIComponent(m.chat_jid)}/${encodeURIComponent(m.id)}`}
                                  controls
                                  preload="metadata"
                                  className="max-h-64 w-full rounded-md border bg-black mt-1"
                                />
                              )}

                              {m.has_media && m.type === "audio" && (
                                <audio
                                  src={`/api/admin/media/${encodeURIComponent(m.chat_jid)}/${encodeURIComponent(m.id)}`}
                                  controls
                                  preload="metadata"
                                  className="w-full max-w-xs mt-1"
                                />
                              )}

                              {displayText && (
                                <div className="whitespace-pre-wrap break-words leading-relaxed">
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
                                      className="inline-flex items-center gap-1 rounded bg-secondary px-2 py-0.5 text-[11px] text-primary hover:underline max-w-full truncate"
                                    >
                                      <Link2 className="h-3 w-3 shrink-0" />
                                      <span className="truncate">{u}</span>
                                    </a>
                                  ))}
                                </div>
                              )}

                              {groupedReactions.length > 0 && (
                                <div className="flex flex-wrap gap-1 pt-1">
                                  {groupedReactions.map((gr) => (
                                    <span
                                      key={gr.emoji}
                                      title={gr.senders}
                                      className="inline-flex items-center gap-1 rounded-full border bg-background/80 px-2 py-0.5 text-xs"
                                    >
                                      <span>{gr.emoji}</span>
                                      {gr.count > 1 && (
                                        <span className="text-[11px] text-muted-foreground">
                                          {gr.count}
                                        </span>
                                      )}
                                    </span>
                                  ))}
                                </div>
                              )}
                            </div>
                          )
                        })
                      )}
                    </div>
                  </ScrollArea>
                </>
              ) : (
                <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
                  {t("chats.selectChatPrompt")}
                </div>
              )}
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="search" className="mt-4 space-y-4">
          <Card>
            <CardContent className="pt-5">
              <form onSubmit={handleGlobalSearch} className="flex flex-col gap-3 sm:flex-row">
                <div className="relative flex-1">
                  <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                  <Input
                    placeholder={t("chats.searchPlaceholder")}
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="pl-8"
                  />
                </div>
                <Select value={searchChat} onValueChange={setSearchChat}>
                  <SelectTrigger className="w-full sm:w-48">
                    <SelectValue placeholder={t("chats.allChatsOption")} />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{t("chats.allChatsOption")}</SelectItem>
                    {chats.map((c) => (
                      <SelectItem key={c.jid} value={c.label || c.jid}>
                        {c.label || c.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select value={searchType} onValueChange={setSearchType}>
                  <SelectTrigger className="w-full sm:w-36">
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
              </form>
            </CardContent>
          </Card>

          <div className="space-y-2.5">
            {searchResults.map((hit) => (
              <Card key={`${hit.chat_jid}-${hit.id}`}>
                <CardContent className="p-3 sm:p-4 space-y-1.5">
                  <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                    <div className="flex flex-wrap items-center gap-2">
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
                        onClick={() => {
                          handleSelectChat(hit.chat)
                          setTab("viewer")
                        }}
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
        </TabsContent>
      </Tabs>

      <Dialog open={statsOpen} onOpenChange={setStatsOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{t("chats.statsDialogTitle", { chat: selectedChat })}</DialogTitle>
            <DialogDescription>{t("chats.statsDialogDesc")}</DialogDescription>
          </DialogHeader>
          {loadingStats ? (
            <div className="py-8 text-center text-sm text-muted-foreground">
              {t("chats.calculatingStats")}
            </div>
          ) : chatStats ? (
            <div className="space-y-5">
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-2.5 sm:gap-3">
                <div className="rounded-lg border p-3">
                  <div className="text-xs text-muted-foreground">{t("chats.totalMessages")}</div>
                  <div className="text-xl font-bold">
                    {formatNumber(chatStats.total_messages, language)}
                  </div>
                </div>
                <div className="rounded-lg border p-3">
                  <div className="text-xs text-muted-foreground">{t("chats.oldestMessage")}</div>
                  <div className="text-xs font-medium mt-1">
                    {formatUnixDate(chatStats.oldest_ts, language)}
                  </div>
                </div>
                <div className="rounded-lg border p-3">
                  <div className="text-xs text-muted-foreground">{t("chats.newestMessage")}</div>
                  <div className="text-xs font-medium mt-1">
                    {formatUnixDate(chatStats.newest_ts, language)}
                  </div>
                </div>
              </div>

              {chatStats.daily_counts.length > 0 && (
                <div>
                  <div className="text-xs font-medium mb-2">{t("chats.dailyActivity30d")}</div>
                  <div className="h-44">
                    <ResponsiveContainer width="100%" height="100%">
                      <BarChart data={chatStats.daily_counts}>
                        <XAxis dataKey="date" tick={{ fontSize: 10 }} />
                        <YAxis allowDecimals={false} tick={{ fontSize: 10 }} />
                        <RechartsTooltip
                          contentStyle={{
                            backgroundColor: "hsl(var(--card))",
                            borderColor: "hsl(var(--border))",
                            borderRadius: "8px",
                          }}
                        />
                        <Bar dataKey="count" fill="hsl(var(--primary))" radius={[4, 4, 0, 0]} />
                      </BarChart>
                    </ResponsiveContainer>
                  </div>
                </div>
              )}

              {chatStats.top_senders.length > 0 && (
                <div>
                  <div className="text-xs font-medium mb-2">{t("chats.topSenders")}</div>
                  <div className="space-y-1.5 max-h-40 overflow-y-auto">
                    {chatStats.top_senders.map((s) => (
                      <div key={s.sender} className="flex items-center justify-between text-xs border-b pb-1">
                        <span className="truncate">{s.sender}</span>
                        <Badge variant="secondary">{formatNumber(s.count, language)}</Badge>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          ) : null}
        </DialogContent>
      </Dialog>
    </div>
  )
}
