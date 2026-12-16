import React, { useEffect, useMemo, useRef, useState } from "react"
import { Link } from "react-router-dom"
import {
  Download,
  ExternalLink,
  FileArchive,
  History,
  MoreHorizontal,
  RefreshCw,
  Search,
  Trash2,
  Upload,
  Users,
  User,
  XCircle,
} from "lucide-react"
import { toast } from "sonner"
import { AppSettings, api, DirectoryEntry, SyncJob, WAStatus } from "@/lib/api"
import { formatNumber, formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Progress } from "@/components/ui/progress"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"

interface WhitelistPageProps {
  waStatus: WAStatus
  syncJobs: SyncJob[]
  onJobsUpdated: (jobs: SyncJob[]) => void
}

export function WhitelistPage({ waStatus, syncJobs, onJobsUpdated }: WhitelistPageProps) {
  const { language, t } = useLanguage()
  const [entries, setEntries] = useState<DirectoryEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [query, setQuery] = useState("")
  const [filterTab, setFilterTab] = useState<"all" | "whitelisted" | "group" | "dm">("all")
  const [chunksPerSync, setChunksPerSync] = useState("10")
  const [editingLabels, setEditingLabels] = useState<Record<string, string>>({})
  const [refreshingDir, setRefreshingDir] = useState(false)
  const [syncingAll, setSyncingAll] = useState(false)
  const [settings, setSettings] = useState<AppSettings | null>(null)

  const [importOpen, setImportOpen] = useState(false)
  const [importJID, setImportJID] = useState("")
  const [importLabel, setImportLabel] = useState("")
  const [importFile, setImportFile] = useState<File | null>(null)
  const [importing, setImporting] = useState(false)

  const loadDirectory = async () => {
    try {
      const [dirRes, jobsRes, settingsRes] = await Promise.all([
        api.directory(),
        api.syncJobs(),
        api.getSettings(),
      ])
      setEntries(dirRes.entries)
      onJobsUpdated(jobsRes.jobs)
      setSettings(settingsRes)
    } catch (err: any) {
      toast.error(err.message || t("whitelist.loadError"))
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadDirectory()
  }, [])

  const finishedJobsCount = useMemo(
    () => syncJobs.filter((j) => j.status === "completed" || j.status === "failed").length,
    [syncJobs]
  )
  const prevFinishedJobsRef = useRef<number | null>(null)

  useEffect(() => {
    if (prevFinishedJobsRef.current === null) {
      prevFinishedJobsRef.current = finishedJobsCount
      return
    }
    if (finishedJobsCount > prevFinishedJobsRef.current) {
      prevFinishedJobsRef.current = finishedJobsCount
      loadDirectory()
    }
  }, [finishedJobsCount])

  const activeJobByChat = useMemo(() => {
    const map = new Map<string, SyncJob>()
    for (const j of syncJobs) {
      if ((j.status === "running" || j.status === "queued") && !map.has(j.chat_jid)) {
        map.set(j.chat_jid, j)
      }
    }
    return map
  }, [syncJobs])

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return entries.filter((e) => {
      if (filterTab === "whitelisted" && !e.whitelisted) return false
      if (filterTab === "group" && !e.is_group) return false
      if (filterTab === "dm" && e.is_group) return false
      if (!q) return true
      return (
        e.name.toLowerCase().includes(q) ||
        e.label.toLowerCase().includes(q) ||
        e.jid.toLowerCase().includes(q) ||
        (e.phone || "").toLowerCase().includes(q)
      )
    })
  }, [entries, query, filterTab])

  const updateRow = async (
    entry: DirectoryEntry,
    patch: Partial<{ whitelisted: boolean; label: string; max_age_days: number; download_media: boolean }>
  ) => {
    const autoMembers = Boolean(settings?.auto_whitelist_group_members && entry.is_group)
    const next = {
      jid: entry.jid,
      whitelisted: patch.whitelisted ?? entry.whitelisted,
      label: patch.label ?? (entry.label || entry.name || entry.jid),
      max_age_days: patch.max_age_days ?? entry.max_age_days,
      download_media: patch.download_media ?? entry.download_media,
      auto_whitelist_members: autoMembers,
    }
    try {
      const res = await api.updateWhitelist([next])
      if ((res.added_members ?? 0) > 0) {
        toast.success(
          t("whitelist.groupAddedToast", {
            label: next.label,
            count: res.added_members ?? 0,
          })
        )
        await loadDirectory()
        return
      }
      setEntries((prev) =>
        prev.map((item) =>
          item.jid === entry.jid
            ? {
                ...item,
                whitelisted: next.whitelisted,
                label: next.whitelisted ? next.label : "",
                max_age_days: next.max_age_days,
                download_media: next.download_media,
              }
            : item
        )
      )
      toast.success(
        next.whitelisted
          ? t("whitelist.addedToast", { label: next.label })
          : t("whitelist.removedToast", { label: entry.label || entry.name })
      )
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleToggleAutoGroupMembers = async (checked: boolean) => {
    if (!settings) return
    const next = { ...settings, auto_whitelist_group_members: checked }
    setSettings(next)
    try {
      await api.updateSettings(next)
      toast.success(
        checked ? t("whitelist.autoMembersOnToast") : t("whitelist.autoMembersOffToast")
      )
    } catch (err: any) {
      toast.error(err.message)
      setSettings(settings)
    }
  }

  const handleWhitelistGroupMembers = async (entry: DirectoryEntry) => {
    try {
      const res = await api.whitelistGroupMembers(entry.jid)
      toast.success(
        t("whitelist.groupMembersAddedToast", {
          added: res.added_members,
          label: entry.label || entry.name,
          total: res.total_members,
        })
      )
      await loadDirectory()
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleRefreshDirectory = async () => {
    setRefreshingDir(true)
    try {
      const res = await api.waRefreshDirectory()
      toast.success(t("whitelist.refreshDirToast", { count: res.updated }))
      await loadDirectory()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setRefreshingDir(false)
    }
  }

  const handleSyncChat = async (entry: DirectoryEntry) => {
    try {
      const job = await api.syncChat(entry.jid, Number(chunksPerSync))
      onJobsUpdated([job, ...syncJobs])
      toast.success(t("whitelist.syncChatToast", { label: entry.label || entry.name }))
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleSyncAll = async (onlyGaps = false) => {
    setSyncingAll(true)
    try {
      const res = await api.syncAll(Number(chunksPerSync), onlyGaps)
      if (res.jobs.length > 0) {
        onJobsUpdated([...res.jobs, ...syncJobs])
        toast.success(
          onlyGaps
            ? t("whitelist.syncRecentStartedToast", { count: res.count })
            : t("whitelist.syncAllStartedToast", { count: res.count })
        )
      } else {
        toast.info(
          onlyGaps ? t("whitelist.noGapInfoToast") : t("whitelist.alreadySyncedInfoToast")
        )
      }
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSyncingAll(false)
    }
  }

  const handlePurge = async (entry: DirectoryEntry) => {
    if (
      !confirm(
        t("whitelist.purgeConfirm", {
          label: entry.label || entry.name,
          count: entry.message_count,
        })
      )
    ) {
      return
    }
    try {
      const res = await api.purgeChat(entry.jid)
      toast.success(t("whitelist.purgeSuccess", { count: res.deleted }))
      loadDirectory()
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleImportSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!importFile || !importJID.trim()) {
      toast.error(t("whitelist.importValidationError"))
      return
    }
    setImporting(true)
    try {
      const res = await api.importExport(
        importFile,
        importJID.trim(),
        importLabel.trim() || importJID.trim(),
        true
      )
      toast.success(
        t("whitelist.importSuccessToast", {
          inserted: res.inserted_count,
          skipped: res.skipped_duplicates,
        })
      )
      setImportOpen(false)
      setImportFile(null)
      await loadDirectory()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setImporting(false)
    }
  }

  const whitelistedCount = entries.filter((e) => e.whitelisted).length
  const gapCount = entries.filter((e) => e.whitelisted && e.has_recent_gap).length
  const syncableCount = entries.filter(
    (e) => e.whitelisted && (Boolean(e.anchor_msg_id) || e.message_count > 0)
  ).length

  const renderRowActionsMenu = (entry: DirectoryEntry) => (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" className="h-8 w-8 shrink-0">
          <MoreHorizontal className="h-4 w-4" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {entry.is_group && (
          <DropdownMenuItem onClick={() => handleWhitelistGroupMembers(entry)}>
            <Users className="h-3.5 w-3.5" />{" "}
            {t("whitelist.menuWhitelistGroupMembers")}
          </DropdownMenuItem>
        )}
        {entry.whitelisted && (
          <>
            <DropdownMenuItem asChild>
              <Link
                to={`/ui/chats?chat=${encodeURIComponent(entry.label || entry.jid)}`}
              >
                <ExternalLink className="h-3.5 w-3.5" />{" "}
                {t("whitelist.menuOpenInExplorer")}
              </Link>
            </DropdownMenuItem>
            <DropdownMenuItem
              onClick={() => {
                setImportJID(entry.jid)
                setImportLabel(entry.label || entry.name)
                setImportOpen(true)
              }}
            >
              <FileArchive className="h-3.5 w-3.5" />{" "}
              {t("whitelist.menuImportToChat")}
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem asChild>
              <a href={api.exportUrl(entry.jid, "json", true)} download>
                <Download className="h-3.5 w-3.5" />{" "}
                {t("whitelist.menuExportJsonRedacted")}
              </a>
            </DropdownMenuItem>
            <DropdownMenuItem asChild>
              <a href={api.exportUrl(entry.jid, "md", false)} download>
                <Download className="h-3.5 w-3.5" />{" "}
                {t("whitelist.menuExportMdRaw")}
              </a>
            </DropdownMenuItem>
            <DropdownMenuItem asChild>
              <a href={api.exportUrl(entry.jid, "csv", true)} download>
                <Download className="h-3.5 w-3.5" />{" "}
                {t("whitelist.menuExportCsv")}
              </a>
            </DropdownMenuItem>
            <DropdownMenuSeparator />
          </>
        )}
        <DropdownMenuItem
          className="text-destructive focus:text-destructive"
          onClick={() => handlePurge(entry)}
        >
          <Trash2 className="h-3.5 w-3.5" /> {t("whitelist.menuPurgeAll")}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <h1 className="text-xl sm:text-2xl font-bold tracking-tight">{t("whitelist.title")}</h1>
          <p className="text-sm text-muted-foreground">{t("whitelist.subtitle")}</p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="flex items-center gap-1.5">
            <span className="text-xs text-muted-foreground">{t("whitelist.syncDepth")}</span>
            <Select value={chunksPerSync} onValueChange={setChunksPerSync}>
              <SelectTrigger className="h-8 w-[140px] text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="5">
                  {t("whitelist.chunksOption", { chunks: 5, approx: "250" })}
                </SelectItem>
                <SelectItem value="10">
                  {t("whitelist.chunksOption", { chunks: 10, approx: "500" })}
                </SelectItem>
                <SelectItem value="25">
                  {t("whitelist.chunksOption", { chunks: 25, approx: "1.2k" })}
                </SelectItem>
                <SelectItem value="50">
                  {t("whitelist.chunksOption", { chunks: 50, approx: "2.5k" })}
                </SelectItem>
                <SelectItem value="100">
                  {t("whitelist.chunksOption", { chunks: 100, approx: "5k" })}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <Button
            variant="outline"
            size="sm"
            onClick={handleRefreshDirectory}
            disabled={refreshingDir || waStatus.state !== "connected"}
          >
            <RefreshCw className={`h-3.5 w-3.5 ${refreshingDir ? "animate-spin" : ""}`} />
            {t("whitelist.refreshWa")}
          </Button>

          <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
            <Upload className="h-3.5 w-3.5" />
            {t("whitelist.importExport")}
          </Button>

          {gapCount > 0 && (
            <Button
              size="sm"
              onClick={() => handleSyncAll(true)}
              disabled={syncingAll || waStatus.state !== "connected"}
            >
              <History className="h-3.5 w-3.5" />
              {t("whitelist.syncAllRecent", { count: gapCount })}
            </Button>
          )}

          <Button
            variant={gapCount > 0 ? "outline" : "default"}
            size="sm"
            onClick={() => handleSyncAll(false)}
            disabled={syncingAll || waStatus.state !== "connected" || syncableCount === 0}
          >
            <History className="h-3.5 w-3.5" />
            {t("whitelist.syncAll", { count: syncableCount })}
          </Button>
        </div>
      </div>

      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <Tabs value={filterTab} onValueChange={(v) => setFilterTab(v as any)}>
          <TabsList className="grid grid-cols-2 h-auto gap-1 w-full sm:inline-flex sm:h-9 sm:w-auto">
            <TabsTrigger value="all">
              {t("whitelist.tabAll", { count: entries.length })}
            </TabsTrigger>
            <TabsTrigger value="whitelisted">
              {t("whitelist.tabWhitelisted", { count: whitelistedCount })}
            </TabsTrigger>
            <TabsTrigger value="group">
              {t("whitelist.tabGroups", {
                count: entries.filter((e) => e.is_group).length,
              })}
            </TabsTrigger>
            <TabsTrigger value="dm">
              {t("whitelist.tabDms", {
                count: entries.filter((e) => !e.is_group).length,
              })}
            </TabsTrigger>
          </TabsList>
        </Tabs>

        <div className="flex flex-wrap items-center gap-3">
          {settings && (
            <label className="flex w-full sm:w-auto items-center justify-between sm:justify-start gap-2 rounded-md border px-3 py-1.5 text-xs cursor-pointer bg-card">
              <span>{t("whitelist.autoWhitelistMembers")}</span>
              <Switch
                checked={settings.auto_whitelist_group_members}
                onCheckedChange={handleToggleAutoGroupMembers}
              />
            </label>
          )}

          <div className="relative w-full sm:w-72">
            <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder={t("whitelist.searchPlaceholder")}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              className="pl-8"
            />
          </div>
        </div>
      </div>

      <Card>
        <CardContent className="p-0">
          <div className="md:hidden divide-y">
            {loading ? (
              <div className="p-8 text-center text-sm text-muted-foreground">
                {t("whitelist.loadingChats")}
              </div>
            ) : filtered.length === 0 ? (
              <div className="p-8 text-center text-sm text-muted-foreground">
                {t("whitelist.emptyChatsBefore")}
                <strong>{t("whitelist.emptyChatsStrong")}</strong>
                {t("whitelist.emptyChatsAfter")}
              </div>
            ) : (
              filtered.map((entry) => {
                const activeJob = activeJobByChat.get(entry.jid)
                const labelVal = editingLabels[entry.jid] ?? (entry.label || entry.name || entry.jid)
                const pct =
                  activeJob && activeJob.requested_chunks > 0
                    ? Math.round((activeJob.completed_chunks / activeJob.requested_chunks) * 100)
                    : 0

                return (
                  <div
                    key={entry.jid}
                    className={`p-3.5 space-y-3 ${entry.whitelisted ? "bg-primary/[0.03]" : ""}`}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <div className="flex items-start gap-2.5 min-w-0 flex-1">
                        <Checkbox
                          className="mt-0.5 shrink-0"
                          checked={entry.whitelisted}
                          onCheckedChange={(checked) =>
                            updateRow(entry, { whitelisted: Boolean(checked) })
                          }
                        />
                        {entry.is_group ? (
                          <Users className="h-4 w-4 text-muted-foreground mt-0.5 shrink-0" />
                        ) : (
                          <User className="h-4 w-4 text-muted-foreground mt-0.5 shrink-0" />
                        )}
                        <div className="min-w-0 flex-1">
                          <div className="font-medium text-sm truncate">{entry.name}</div>
                          <div className="text-[11px] text-muted-foreground font-mono truncate">
                            {entry.jid}
                          </div>
                        </div>
                      </div>
                      {renderRowActionsMenu(entry)}
                    </div>

                    <div className="pl-6 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
                      <span className="font-medium">
                        {t("whitelist.messagesCount", {
                          count: formatNumber(entry.message_count, language),
                        })}
                      </span>
                      <span className="text-[11px] text-muted-foreground">
                        {entry.oldest_message_at
                          ? `${t("whitelist.oldestPrefix", {
                              time: formatRelativeTime(entry.oldest_message_at, language),
                            })}${
                              entry.newest_message_at
                                ? t("whitelist.newestPrefix", {
                                    time: formatRelativeTime(entry.newest_message_at, language),
                                  })
                                : ""
                            }`
                          : entry.last_message_at
                          ? t("whitelist.activePrefix", {
                              time: formatRelativeTime(entry.last_message_at, language),
                            })
                          : t("whitelist.noMessages")}
                      </span>
                      {entry.whitelisted && entry.has_recent_gap && (
                        <Badge variant="warning" className="w-fit text-[10px] px-1.5 py-0">
                          {t("whitelist.recentGapBadge")}
                        </Badge>
                      )}
                    </div>

                    {entry.whitelisted && (
                      <div className="rounded-lg border bg-muted/30 p-3 space-y-3">
                        <div className="space-y-1">
                          <Label className="text-xs">{t("whitelist.colAiLabel")}</Label>
                          <Input
                            value={labelVal}
                            onChange={(e) =>
                              setEditingLabels((prev) => ({ ...prev, [entry.jid]: e.target.value }))
                            }
                            onBlur={() => {
                              const trimmed = labelVal.trim()
                              if (trimmed && trimmed !== entry.label) {
                                updateRow(entry, { label: trimmed })
                              }
                            }}
                            onKeyDown={(e) => {
                              if (e.key === "Enter") {
                                ;(e.target as HTMLInputElement).blur()
                              }
                            }}
                            className="h-8 text-xs"
                          />
                        </div>

                        <div className="flex flex-wrap items-center justify-between gap-3">
                          <Select
                            value={String(entry.max_age_days)}
                            onValueChange={(v) => updateRow(entry, { max_age_days: Number(v) })}
                          >
                            <SelectTrigger className="h-8 flex-1 min-w-[140px] text-xs">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectItem value="0">{t("whitelist.retentionGlobal")}</SelectItem>
                              <SelectItem value="30">
                                {t("whitelist.retentionDays", { days: 30 })}
                              </SelectItem>
                              <SelectItem value="90">
                                {t("whitelist.retentionDays", { days: 90 })}
                              </SelectItem>
                              <SelectItem value="180">
                                {t("whitelist.retentionDays", { days: 180 })}
                              </SelectItem>
                              <SelectItem value="365">
                                {t("whitelist.retentionDays", { days: 365 })}
                              </SelectItem>
                              <SelectItem value="-1">
                                {t("whitelist.retentionPermanent")}
                              </SelectItem>
                            </SelectContent>
                          </Select>

                          <label className="flex items-center gap-2 text-xs shrink-0 cursor-pointer">
                            <span>{t("whitelist.mediaLabel")}</span>
                            <Switch
                              checked={entry.download_media}
                              onCheckedChange={(v) => updateRow(entry, { download_media: v })}
                              title={t("whitelist.mediaTooltip")}
                            />
                          </label>
                        </div>

                        {activeJob ? (
                          <div className="flex items-center gap-2">
                            <div className="flex-1 space-y-1 text-left">
                              <div className="text-[11px] font-medium">
                                +{activeJob.messages_added} ({activeJob.completed_chunks}/
                                {activeJob.requested_chunks})
                              </div>
                              <Progress value={pct} className="h-1.5" />
                            </div>
                            <Button
                              variant="ghost"
                              size="icon"
                              className="h-7 w-7 text-destructive shrink-0"
                              onClick={() => api.cancelSyncJob(activeJob.id)}
                              title={t("whitelist.cancelSyncTooltip")}
                            >
                              <XCircle className="h-4 w-4" />
                            </Button>
                          </div>
                        ) : (
                          <Button
                            variant={entry.has_recent_gap ? "default" : "outline"}
                            size="sm"
                            className="w-full h-8 text-xs"
                            disabled={waStatus.state !== "connected"}
                            onClick={() => handleSyncChat(entry)}
                          >
                            <History className="h-3.5 w-3.5" />
                            {entry.has_recent_gap
                              ? t("whitelist.syncRecent")
                              : t("whitelist.syncOld")}
                          </Button>
                        )}
                      </div>
                    )}
                  </div>
                )
              })
            )}
          </div>

          <div className="hidden md:block overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b bg-muted/40 text-left text-xs font-medium text-muted-foreground">
                  <th className="p-3 w-12 text-center">{t("whitelist.colAllow")}</th>
                  <th className="p-3">{t("whitelist.colChatGroup")}</th>
                  <th className="p-3 min-w-[180px]">{t("whitelist.colAiLabel")}</th>
                  <th className="p-3">{t("whitelist.colStoredMessages")}</th>
                  <th className="p-3">{t("whitelist.colRetention")}</th>
                  <th className="p-3 text-center">{t("whitelist.colMedia")}</th>
                  <th className="p-3 text-right">{t("whitelist.colActionsSync")}</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {loading ? (
                  <tr>
                    <td colSpan={7} className="p-8 text-center text-muted-foreground">
                      {t("whitelist.loadingChats")}
                    </td>
                  </tr>
                ) : filtered.length === 0 ? (
                  <tr>
                    <td colSpan={7} className="p-8 text-center text-muted-foreground">
                      {t("whitelist.emptyChatsBefore")}
                      <strong>{t("whitelist.emptyChatsStrong")}</strong>
                      {t("whitelist.emptyChatsAfter")}
                    </td>
                  </tr>
                ) : (
                  filtered.map((entry) => {
                    const activeJob = activeJobByChat.get(entry.jid)
                    const labelVal = editingLabels[entry.jid] ?? (entry.label || entry.name || entry.jid)
                    const pct =
                      activeJob && activeJob.requested_chunks > 0
                        ? Math.round((activeJob.completed_chunks / activeJob.requested_chunks) * 100)
                        : 0

                    return (
                      <tr
                        key={entry.jid}
                        className={entry.whitelisted ? "bg-primary/[0.03]" : "hover:bg-muted/30"}
                      >
                        <td className="p-3 text-center">
                          <Checkbox
                            checked={entry.whitelisted}
                            onCheckedChange={(checked) =>
                              updateRow(entry, { whitelisted: Boolean(checked) })
                            }
                          />
                        </td>

                        <td className="p-3">
                          <div className="flex items-center gap-2">
                            {entry.is_group ? (
                              <Users className="h-4 w-4 text-muted-foreground shrink-0" />
                            ) : (
                              <User className="h-4 w-4 text-muted-foreground shrink-0" />
                            )}
                            <div className="min-w-0">
                              <div className="font-medium truncate max-w-[230px]">{entry.name}</div>
                              <div className="text-[11px] text-muted-foreground font-mono truncate max-w-[230px]">
                                {entry.jid}
                              </div>
                            </div>
                          </div>
                        </td>

                        <td className="p-3">
                          {entry.whitelisted ? (
                            <Input
                              value={labelVal}
                              onChange={(e) =>
                                setEditingLabels((prev) => ({ ...prev, [entry.jid]: e.target.value }))
                              }
                              onBlur={() => {
                                const trimmed = labelVal.trim()
                                if (trimmed && trimmed !== entry.label) {
                                  updateRow(entry, { label: trimmed })
                                }
                              }}
                              onKeyDown={(e) => {
                                if (e.key === "Enter") {
                                  ;(e.target as HTMLInputElement).blur()
                                }
                              }}
                              className="h-8 text-xs"
                            />
                          ) : (
                            <span className="text-xs text-muted-foreground">
                              {t("whitelist.notAllowed")}
                            </span>
                          )}
                        </td>

                        <td className="p-3">
                          <div className="flex flex-col gap-0.5">
                            <span className="font-medium">
                              {t("whitelist.messagesCount", {
                                count: formatNumber(entry.message_count, language),
                              })}
                            </span>
                            <span className="text-[11px] text-muted-foreground">
                              {entry.oldest_message_at
                                ? `${t("whitelist.oldestPrefix", {
                                    time: formatRelativeTime(entry.oldest_message_at, language),
                                  })}${
                                    entry.newest_message_at
                                      ? t("whitelist.newestPrefix", {
                                          time: formatRelativeTime(entry.newest_message_at, language),
                                        })
                                      : ""
                                  }`
                                : entry.last_message_at
                                ? t("whitelist.activePrefix", {
                                    time: formatRelativeTime(entry.last_message_at, language),
                                  })
                                : t("whitelist.noMessages")}
                            </span>
                            {entry.whitelisted && entry.has_recent_gap && (
                              <Badge variant="warning" className="w-fit text-[10px] px-1.5 py-0 mt-0.5">
                                {t("whitelist.recentGapBadge")}
                              </Badge>
                            )}
                          </div>
                        </td>

                        <td className="p-3">
                          {entry.whitelisted ? (
                            <Select
                              value={String(entry.max_age_days)}
                              onValueChange={(v) => updateRow(entry, { max_age_days: Number(v) })}
                            >
                              <SelectTrigger className="h-8 w-[125px] text-xs">
                                <SelectValue />
                              </SelectTrigger>
                              <SelectContent>
                                <SelectItem value="0">{t("whitelist.retentionGlobal")}</SelectItem>
                                <SelectItem value="30">
                                  {t("whitelist.retentionDays", { days: 30 })}
                                </SelectItem>
                                <SelectItem value="90">
                                  {t("whitelist.retentionDays", { days: 90 })}
                                </SelectItem>
                                <SelectItem value="180">
                                  {t("whitelist.retentionDays", { days: 180 })}
                                </SelectItem>
                                <SelectItem value="365">
                                  {t("whitelist.retentionDays", { days: 365 })}
                                </SelectItem>
                                <SelectItem value="-1">
                                  {t("whitelist.retentionPermanent")}
                                </SelectItem>
                              </SelectContent>
                            </Select>
                          ) : (
                            <span className="text-xs text-muted-foreground">—</span>
                          )}
                        </td>

                        <td className="p-3 text-center">
                          {entry.whitelisted ? (
                            <Switch
                              checked={entry.download_media}
                              onCheckedChange={(v) => updateRow(entry, { download_media: v })}
                              title={t("whitelist.mediaTooltip")}
                            />
                          ) : (
                            <span className="text-xs text-muted-foreground">—</span>
                          )}
                        </td>

                        <td className="p-3 text-right">
                          <div className="flex items-center justify-end gap-1.5">
                            {activeJob ? (
                              <div className="flex items-center gap-2 min-w-[140px]">
                                <div className="flex-1 space-y-1 text-left">
                                  <div className="text-[11px] font-medium">
                                    +{activeJob.messages_added} ({activeJob.completed_chunks}/
                                    {activeJob.requested_chunks})
                                  </div>
                                  <Progress value={pct} className="h-1.5" />
                                </div>
                                <Button
                                  variant="ghost"
                                  size="icon"
                                  className="h-7 w-7 text-destructive"
                                  onClick={() => api.cancelSyncJob(activeJob.id)}
                                  title={t("whitelist.cancelSyncTooltip")}
                                >
                                  <XCircle className="h-4 w-4" />
                                </Button>
                              </div>
                            ) : (
                              entry.whitelisted && (
                                <Button
                                  variant={entry.has_recent_gap ? "default" : "outline"}
                                  size="sm"
                                  className="h-8 text-xs"
                                  disabled={waStatus.state !== "connected"}
                                  onClick={() => handleSyncChat(entry)}
                                >
                                  <History className="h-3.5 w-3.5" />
                                  {entry.has_recent_gap
                                    ? t("whitelist.syncRecent")
                                    : t("whitelist.syncOld")}
                                </Button>
                              )
                            )}

                            {renderRowActionsMenu(entry)}
                          </div>
                        </td>
                      </tr>
                    )
                  })
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>

      {syncJobs.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">{t("whitelist.syncQueueTitle")}</CardTitle>
            <CardDescription>{t("whitelist.syncQueueDesc")}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2">
            {syncJobs.slice(0, 10).map((job) => (
              <div
                key={job.id}
                className="rounded-lg border px-3 py-2.5 text-xs space-y-1.5"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-2 min-w-0">
                    <Badge
                      variant={
                        job.status === "completed"
                          ? "success"
                          : job.status === "running" || job.status === "queued"
                          ? "warning"
                          : job.status === "failed"
                          ? "destructive"
                          : "secondary"
                      }
                    >
                      {t(`syncStatus.${job.status}` as any)}
                    </Badge>
                    <span className="font-medium break-words">{job.chat_label || job.chat_jid}</span>
                  </div>
                  <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-muted-foreground">
                    <span>{t("dashboard.messagesAdded", { count: job.messages_added })}</span>
                    <span>
                      {t("dashboard.chunkProgress", {
                        completed: job.completed_chunks,
                        requested: job.requested_chunks,
                      })}
                    </span>
                    {job.oldest_ts ? (
                      <span>
                        {t("dashboard.oldestLabel", {
                          date: formatUnixDate(job.oldest_ts, language),
                        })}
                      </span>
                    ) : null}
                  </div>
                </div>
                {job.error_msg && <div className="text-destructive break-words">{job.error_msg}</div>}
              </div>
            ))}
          </CardContent>
        </Card>
      )}

      <Dialog open={importOpen} onOpenChange={setImportOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("whitelist.importDialogTitle")}</DialogTitle>
            <DialogDescription>{t("whitelist.importDialogDesc")}</DialogDescription>
          </DialogHeader>
          <form onSubmit={handleImportSubmit} className="space-y-4">
            <div className="space-y-1.5">
              <Label>{t("whitelist.importTargetLabel")}</Label>
              <Select
                value={entries.some((e) => e.jid === importJID) ? importJID : ""}
                onValueChange={(jid) => {
                  setImportJID(jid)
                  const found = entries.find((e) => e.jid === jid)
                  if (found) setImportLabel(found.label || found.name)
                }}
              >
                <SelectTrigger>
                  <SelectValue placeholder={t("whitelist.importSelectPlaceholder")} />
                </SelectTrigger>
                <SelectContent>
                  {entries.map((e) => (
                    <SelectItem key={e.jid} value={e.jid}>
                      {e.label || e.name} ({e.jid})
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Input
                placeholder={t("whitelist.importManualPlaceholder")}
                value={importJID}
                onChange={(e) => setImportJID(e.target.value)}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label>{t("whitelist.importChatLabel")}</Label>
              <Input
                placeholder={t("whitelist.importChatLabelPlaceholder")}
                value={importLabel}
                onChange={(e) => setImportLabel(e.target.value)}
              />
            </div>

            <div className="space-y-1.5">
              <Label>{t("whitelist.importFileLabel")}</Label>
              <Input
                type="file"
                accept=".txt,.zip"
                onChange={(e) => setImportFile(e.target.files?.[0] || null)}
                required
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setImportOpen(false)}>
                {t("common.cancel")}
              </Button>
              <Button type="submit" disabled={importing}>
                {importing ? t("whitelist.importSubmitting") : t("whitelist.importSubmit")}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
