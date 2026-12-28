import React, { memo, useCallback, useEffect, useMemo, useRef, useState } from "react"
import { Link } from "@tanstack/react-router"
import {
  ArrowUpRight,
  Check,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Download,
  Ellipsis,
  FileArchive,
  History,
  MessageSquare,
  Pencil,
  Plus,
  RefreshCw,
  Tags,
  Trash2,
  Upload,
  User,
  Users,
  X,
  XCircle,
} from "lucide-react"
import { toast } from "sonner"
import {
  type AccountWithStatus,
  type AppSettings,
  api,
  type ChatGroup,
  type DirectoryCounts,
  type DirectoryEntry,
  type SyncJob,
  type WAStatus,
} from "@/lib/api"
import {
  getDirectoryPageCache,
  getSettingsCache,
  invalidateDirectoryCache,
  setDirectoryPageCache,
  setSettingsCache,
} from "@/lib/cache"
import { getGroupColorStyle } from "@/lib/groups"
import type { Language, TranslationKey } from "@/lib/i18n"
import { cn, formatNumber, formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { useIsMobile } from "@/hooks/use-mobile"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import { ColorSwatchPicker } from "@/components/ui/color-swatch-picker"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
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
import { EmptyState } from "@/components/ui/empty-state"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { PageHeader } from "@/components/ui/page-header"
import { Progress } from "@/components/ui/progress"
import { SearchInput } from "@/components/ui/search-input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"

const DEFAULT_PAGE_SIZE = 25
const EMPTY_COUNTS: DirectoryCounts = {
  all: 0,
  whitelisted: 0,
  group: 0,
  dm: 0,
  gap: 0,
  syncable: 0,
}

function getPageItems(current: number, totalPages: number): Array<number | "ellipsis"> {
  if (totalPages <= 7) {
    return Array.from({ length: totalPages }, (_, i) => i + 1)
  }
  const items: Array<number | "ellipsis"> = [1]
  const start = Math.max(2, current - 1)
  const end = Math.min(totalPages - 1, current + 1)
  if (start > 2) items.push("ellipsis")
  for (let p = start; p <= end; p++) items.push(p)
  if (end < totalPages - 1) items.push("ellipsis")
  items.push(totalPages)
  return items
}

interface WhitelistPageProps {
  waStatus: WAStatus
  accounts: AccountWithStatus[]
  selectedAccountId: string
  syncJobs: SyncJob[]
  onJobsUpdated: (jobs: SyncJob[]) => void
}

function entryCompositeKey(accountId: string | undefined, jid: string): string {
  return `${accountId || "default"}::${jid}`
}

type TranslateFn = (key: TranslationKey, vars?: Record<string, string | number>) => string

interface RowProps {
  entry: DirectoryEntry
  showAccountBadge: boolean
  groups: ChatGroup[]
  activeJob?: SyncJob
  waConnected: boolean
  language: Language
  t: TranslateFn
  onUpdateRow: (
    entry: DirectoryEntry,
    patch: Partial<{ whitelisted: boolean; label: string; max_age_days: number; download_media: boolean }>
  ) => void
  onSetChatGroups: (entry: DirectoryEntry, groupIds: string[]) => void
  onOpenManageGroups: () => void
  onSyncChat: (entry: DirectoryEntry) => void
  onCancelSync: (jobId: number) => void
  onWhitelistGroupMembers: (entry: DirectoryEntry) => void
  onOpenImportForChat: (entry: DirectoryEntry) => void
  onPurge: (entry: DirectoryEntry) => void
}

function InlineGroupPills({
  entry,
  groups,
  t,
  onSetChatGroups,
  onOpenManageGroups,
}: {
  entry: DirectoryEntry
  groups: ChatGroup[]
  t: TranslateFn
  onSetChatGroups: (entry: DirectoryEntry, groupIds: string[]) => void
  onOpenManageGroups: () => void
}) {
  const assigned = entry.groups ?? []
  const assignedIds = useMemo(() => new Set(assigned.map((g) => g.id)), [assigned])

  const toggleGroup = (groupId: string) => {
    const next = assignedIds.has(groupId)
      ? assigned.filter((g) => g.id !== groupId).map((g) => g.id)
      : [...assigned.map((g) => g.id), groupId]
    onSetChatGroups(entry, next)
  }

  return (
    <div className="flex flex-wrap items-center gap-1">
      {assigned.map((g) => {
        const style = getGroupColorStyle(g.color)
        return (
          <span
            key={g.id}
            className={cn(
              "inline-flex max-w-full items-center gap-1 rounded-full border px-1.5 py-0.5 text-[10px] font-medium leading-tight",
              style.pill
            )}
          >
            <span className={cn("h-1.5 w-1.5 rounded-full shrink-0", style.dot)} />
            <span className="max-w-[104px] truncate">{g.name}</span>
            <button
              type="button"
              onClick={() => toggleGroup(g.id)}
              className="ml-0.5 rounded-full hover:bg-black/10 dark:hover:bg-white/15 p-0.5"
              aria-label={`Remove ${g.name}`}
            >
              <X className="h-2.5 w-2.5" />
            </button>
          </span>
        )
      })}

      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <button
            type="button"
            className="inline-flex items-center gap-0.5 rounded-full border border-dashed border-muted-foreground/40 px-1.5 py-0.5 text-[10px] text-muted-foreground hover:border-foreground/50 hover:text-foreground transition-colors"
          >
            <Plus className="h-2.5 w-2.5" />
            <span>{t("whitelist.addGroupPill")}</span>
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-48">
          {groups.length === 0 ? (
            <div className="px-2 py-1.5 text-xs text-muted-foreground">
              {t("whitelist.noGroupsYet")}
            </div>
          ) : (
            groups.map((g) => {
              const checked = assignedIds.has(g.id)
              const style = getGroupColorStyle(g.color)
              return (
                <DropdownMenuItem
                  key={g.id}
                  onSelect={(e) => {
                    e.preventDefault()
                    toggleGroup(g.id)
                  }}
                  className="text-xs justify-between"
                >
                  <span className="flex items-center gap-2 min-w-0">
                    <span className={cn("h-2 w-2 rounded-full shrink-0", style.dot)} />
                    <span className="truncate">{g.name}</span>
                  </span>
                  {checked && <Check className="h-3.5 w-3.5 text-primary shrink-0" />}
                </DropdownMenuItem>
              )
            })
          )}
          <DropdownMenuSeparator />
          <DropdownMenuItem onClick={onOpenManageGroups} className="text-xs">
            <Tags className="h-3.5 w-3.5" />
            {t("whitelist.manageGroups")}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  )
}

function RowActionsMenu({
  entry,
  t,
  onWhitelistGroupMembers,
  onOpenImportForChat,
  onPurge,
}: {
  entry: DirectoryEntry
  t: TranslateFn
  onWhitelistGroupMembers: (entry: DirectoryEntry) => void
  onOpenImportForChat: (entry: DirectoryEntry) => void
  onPurge: (entry: DirectoryEntry) => void
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon-sm" className="shrink-0" aria-label={t("chats.moreActions")}>
          <Ellipsis className="h-4 w-4" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {entry.is_group && (
          <DropdownMenuItem onClick={() => onWhitelistGroupMembers(entry)}>
            <Users className="h-3.5 w-3.5" /> {t("whitelist.menuWhitelistGroupMembers")}
          </DropdownMenuItem>
        )}
        {entry.whitelisted && (
          <>
            <DropdownMenuItem asChild>
              <Link
                to="/app/ui/chats"
                search={{ chat: entry.label || entry.jid, account: entry.account_id || undefined }}
              >
                <ArrowUpRight className="h-3.5 w-3.5" /> {t("whitelist.menuOpenInExplorer")}
              </Link>
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => onOpenImportForChat(entry)}>
              <FileArchive className="h-3.5 w-3.5" /> {t("whitelist.menuImportToChat")}
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem asChild>
              <a href={api.exportUrl(entry.jid, "json", true, entry.account_id)} download>
                <Download className="h-3.5 w-3.5" /> {t("whitelist.menuExportJsonRedacted")}
              </a>
            </DropdownMenuItem>
            <DropdownMenuItem asChild>
              <a href={api.exportUrl(entry.jid, "md", false, entry.account_id)} download>
                <Download className="h-3.5 w-3.5" /> {t("whitelist.menuExportMdRaw")}
              </a>
            </DropdownMenuItem>
            <DropdownMenuItem asChild>
              <a href={api.exportUrl(entry.jid, "csv", true, entry.account_id)} download>
                <Download className="h-3.5 w-3.5" /> {t("whitelist.menuExportCsv")}
              </a>
            </DropdownMenuItem>
            <DropdownMenuSeparator />
          </>
        )}
        <DropdownMenuItem
          className="text-destructive focus:text-destructive"
          onClick={() => onPurge(entry)}
        >
          <Trash2 className="h-3.5 w-3.5" /> {t("whitelist.menuPurgeAll")}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function formatMessageSummary(entry: DirectoryEntry, language: Language, t: TranslateFn) {
  if (entry.oldest_message_at) {
    return `${t("whitelist.oldestPrefix", {
      time: formatRelativeTime(entry.oldest_message_at, language),
    })}${
      entry.newest_message_at
        ? t("whitelist.newestPrefix", {
            time: formatRelativeTime(entry.newest_message_at, language),
          })
        : ""
    }`
  }
  if (entry.last_message_at) {
    return t("whitelist.activePrefix", {
      time: formatRelativeTime(entry.last_message_at, language),
    })
  }
  return t("whitelist.noMessages")
}

const WhitelistMobileCard = memo(function WhitelistMobileCard({
  entry,
  showAccountBadge,
  groups,
  activeJob,
  waConnected,
  language,
  t,
  onUpdateRow,
  onSetChatGroups,
  onOpenManageGroups,
  onSyncChat,
  onCancelSync,
  onWhitelistGroupMembers,
  onOpenImportForChat,
  onPurge,
}: RowProps) {
  const [labelDraft, setLabelDraft] = useState(entry.label || entry.name || entry.jid)
  useEffect(() => {
    setLabelDraft(entry.label || entry.name || entry.jid)
  }, [entry.label, entry.name, entry.jid])

  const pct =
    activeJob && activeJob.requested_chunks > 0
      ? Math.round((activeJob.completed_chunks / activeJob.requested_chunks) * 100)
      : 0

  return (
    <div className={`p-4 space-y-3 ${entry.whitelisted ? "bg-primary/[0.04]" : ""}`}>
      <div className="flex items-start justify-between gap-2">
        <div className="flex items-start gap-2.5 min-w-0 flex-1">
          <Checkbox
            className="mt-0.5 shrink-0"
            checked={entry.whitelisted}
            onCheckedChange={(checked) => onUpdateRow(entry, { whitelisted: Boolean(checked) })}
          />
          {entry.is_group ? (
            <Users className="h-4 w-4 text-muted-foreground mt-0.5 shrink-0" />
          ) : (
            <User className="h-4 w-4 text-muted-foreground mt-0.5 shrink-0" />
          )}
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-1.5 min-w-0">
              <div className="font-medium text-sm truncate">{entry.name}</div>
              {showAccountBadge && (entry.account_name || entry.account_id) && (
                <span
                  className={cn(
                    "inline-flex items-center gap-1 rounded-full border px-1.5 py-0.5 text-[10px] font-medium leading-none shrink-0",
                    getGroupColorStyle(entry.account_color).pill
                  )}
                >
                  <span
                    className={cn("h-1.5 w-1.5 rounded-full", getGroupColorStyle(entry.account_color).dot)}
                  />
                  {entry.account_name || entry.account_id}
                </span>
              )}
            </div>
            <div className="text-[11px] text-muted-foreground font-mono truncate">{entry.jid}</div>
          </div>
        </div>
        <RowActionsMenu
          entry={entry}
          t={t}
          onWhitelistGroupMembers={onWhitelistGroupMembers}
          onOpenImportForChat={onOpenImportForChat}
          onPurge={onPurge}
        />
      </div>

      <div className="pl-6 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
        <span className="font-medium">
          {t("whitelist.messagesCount", {
            count: formatNumber(entry.message_count, language),
          })}
        </span>
        <span className="text-[11px] text-muted-foreground">
          {formatMessageSummary(entry, language, t)}
        </span>
        {entry.whitelisted && entry.has_recent_gap && (
          <Badge variant="warning" className="w-fit text-[10px] px-1.5 py-0">
            {t("whitelist.recentGapBadge")}
          </Badge>
        )}
      </div>

      {entry.whitelisted && (
        <div className="rounded-lg border border-border bg-surface-subtle/60 p-3 space-y-3">
          <div className="space-y-1.5">
            <Label className="text-xs">{t("whitelist.colAiLabel")}</Label>
            <Input
              value={labelDraft}
              onChange={(e) => setLabelDraft(e.target.value)}
              onBlur={() => {
                const trimmed = labelDraft.trim()
                if (trimmed && trimmed !== entry.label) {
                  onUpdateRow(entry, { label: trimmed })
                }
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  ;(e.target as HTMLInputElement).blur()
                }
              }}
              className="h-8 text-xs"
            />
            <InlineGroupPills
              entry={entry}
              groups={groups}
              t={t}
              onSetChatGroups={onSetChatGroups}
              onOpenManageGroups={onOpenManageGroups}
            />
          </div>

          <div className="flex flex-wrap items-center justify-between gap-3">
            <Select
              value={String(entry.max_age_days)}
              onValueChange={(val) => onUpdateRow(entry, { max_age_days: Number(val) })}
            >
              <SelectTrigger size="sm" className="flex-1 min-w-[140px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="0">{t("whitelist.retentionGlobal")}</SelectItem>
                <SelectItem value="30">{t("whitelist.retentionDays", { days: 30 })}</SelectItem>
                <SelectItem value="90">{t("whitelist.retentionDays", { days: 90 })}</SelectItem>
                <SelectItem value="180">{t("whitelist.retentionDays", { days: 180 })}</SelectItem>
                <SelectItem value="365">{t("whitelist.retentionDays", { days: 365 })}</SelectItem>
                <SelectItem value="-1">{t("whitelist.retentionPermanent")}</SelectItem>
              </SelectContent>
            </Select>

            <label className="flex items-center gap-2 text-xs shrink-0 cursor-pointer">
              <span>{t("whitelist.mediaLabel")}</span>
              <Switch
                checked={entry.download_media}
                onCheckedChange={(v) => onUpdateRow(entry, { download_media: v })}
                title={t("whitelist.mediaTooltip")}
              />
            </label>
          </div>

          {activeJob ? (
            <div className="flex items-center gap-2">
              <div className="flex-1 space-y-1 text-left">
                <div className="text-[11px] font-medium tabular-nums">
                  +{activeJob.messages_added} ({activeJob.completed_chunks}/
                  {activeJob.requested_chunks})
                </div>
                <Progress value={pct} className="h-1.5" />
              </div>
              <Button
                variant="ghost"
                size="icon-sm"
                className="text-destructive hover:text-destructive shrink-0"
                onClick={() => onCancelSync(activeJob.id)}
                title={t("whitelist.cancelSyncTooltip")}
                aria-label={t("whitelist.cancelSyncTooltip")}
              >
                <XCircle className="h-4 w-4" />
              </Button>
            </div>
          ) : (
            <Button
              variant={entry.has_recent_gap ? "default" : "outline"}
              size="sm"
              className="w-full"
              disabled={!waConnected}
              onClick={() => onSyncChat(entry)}
            >
              <History className="h-3.5 w-3.5" />
              {entry.has_recent_gap ? t("whitelist.syncRecent") : t("whitelist.syncOld")}
            </Button>
          )}
        </div>
      )}
    </div>
  )
})

const WhitelistDesktopRow = memo(function WhitelistDesktopRow({
  entry,
  showAccountBadge,
  groups,
  activeJob,
  waConnected,
  language,
  t,
  onUpdateRow,
  onSetChatGroups,
  onOpenManageGroups,
  onSyncChat,
  onCancelSync,
  onWhitelistGroupMembers,
  onOpenImportForChat,
  onPurge,
}: RowProps) {
  const [labelDraft, setLabelDraft] = useState(entry.label || entry.name || entry.jid)
  useEffect(() => {
    setLabelDraft(entry.label || entry.name || entry.jid)
  }, [entry.label, entry.name, entry.jid])

  const pct =
    activeJob && activeJob.requested_chunks > 0
      ? Math.round((activeJob.completed_chunks / activeJob.requested_chunks) * 100)
      : 0

  return (
    <tr
      className={cn(
        "transition-colors",
        entry.whitelisted
          ? "bg-primary/[0.04] hover:bg-primary/[0.07]"
          : "hover:bg-surface-subtle/60"
      )}
    >
      <td className="pl-4 pr-2 py-3 text-center">
        <Checkbox
          checked={entry.whitelisted}
          onCheckedChange={(checked) => onUpdateRow(entry, { whitelisted: Boolean(checked) })}
        />
      </td>

      <td className="px-2.5 py-3">
        <div className="flex items-start gap-2 min-w-0">
          {entry.is_group ? (
            <Users className="h-4 w-4 text-muted-foreground mt-0.5 shrink-0" />
          ) : (
            <User className="h-4 w-4 text-muted-foreground mt-0.5 shrink-0" />
          )}
          <div className="min-w-0 flex-1">
            <div className="font-medium truncate" title={entry.name}>
              {entry.name}
            </div>
            <div className="text-[11px] text-muted-foreground font-mono truncate" title={entry.jid}>
              {entry.jid}
            </div>
            {showAccountBadge && (entry.account_name || entry.account_id) && (
              <span
                className={cn(
                  "mt-1 inline-flex max-w-full items-center gap-1 rounded-full border px-1.5 py-0.5 text-[10px] font-medium leading-tight",
                  getGroupColorStyle(entry.account_color).pill
                )}
              >
                <span
                  className={cn(
                    "h-1.5 w-1.5 rounded-full shrink-0",
                    getGroupColorStyle(entry.account_color).dot
                  )}
                />
                <span className="truncate">{entry.account_name || entry.account_id}</span>
              </span>
            )}
          </div>
        </div>
      </td>

      <td className="px-2.5 py-3">
        {entry.whitelisted ? (
          <div className="space-y-1.5 min-w-0">
            <Input
              value={labelDraft}
              onChange={(e) => setLabelDraft(e.target.value)}
              onBlur={() => {
                const trimmed = labelDraft.trim()
                if (trimmed && trimmed !== entry.label) {
                  onUpdateRow(entry, { label: trimmed })
                }
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  ;(e.target as HTMLInputElement).blur()
                }
              }}
              className="h-8 text-xs"
            />
            <InlineGroupPills
              entry={entry}
              groups={groups}
              t={t}
              onSetChatGroups={onSetChatGroups}
              onOpenManageGroups={onOpenManageGroups}
            />
          </div>
        ) : (
          <span className="text-xs text-muted-foreground">{t("whitelist.notAllowed")}</span>
        )}
      </td>

      <td className="px-2.5 py-3">
        <div className="flex flex-col gap-0.5 min-w-0">
          <span className="font-medium tabular-nums whitespace-nowrap">
            {t("whitelist.messagesCount", {
              count: formatNumber(entry.message_count, language),
            })}
          </span>
          <span className="text-[11px] leading-snug text-muted-foreground">
            {formatMessageSummary(entry, language, t)}
          </span>
          {entry.whitelisted && entry.has_recent_gap && (
            <Badge variant="warning" className="w-fit max-w-full text-[10px] px-1.5 py-0.5 mt-0.5">
              {t("whitelist.recentGapBadge")}
            </Badge>
          )}
        </div>
      </td>

      <td className="px-2.5 py-3">
        {entry.whitelisted ? (
          <Select
            value={String(entry.max_age_days)}
            onValueChange={(val) => onUpdateRow(entry, { max_age_days: Number(val) })}
          >
            <SelectTrigger size="sm" className="w-full px-2 gap-1.5">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="0">{t("whitelist.retentionGlobal")}</SelectItem>
              <SelectItem value="30">{t("whitelist.retentionDays", { days: 30 })}</SelectItem>
              <SelectItem value="90">{t("whitelist.retentionDays", { days: 90 })}</SelectItem>
              <SelectItem value="180">{t("whitelist.retentionDays", { days: 180 })}</SelectItem>
              <SelectItem value="365">{t("whitelist.retentionDays", { days: 365 })}</SelectItem>
              <SelectItem value="-1">{t("whitelist.retentionPermanent")}</SelectItem>
            </SelectContent>
          </Select>
        ) : (
          <span className="text-xs text-muted-foreground">—</span>
        )}
      </td>

      <td className="px-1.5 py-3 text-center">
        {entry.whitelisted ? (
          <Switch
            checked={entry.download_media}
            onCheckedChange={(v) => onUpdateRow(entry, { download_media: v })}
            title={t("whitelist.mediaTooltip")}
          />
        ) : (
          <span className="text-xs text-muted-foreground">—</span>
        )}
      </td>

      <td className="pl-2.5 pr-6 py-3 text-right">
        <div className="flex items-center justify-end gap-1.5 min-w-0">
          {activeJob ? (
            <div className="flex items-center gap-1 min-w-0 flex-1">
              <div className="min-w-0 flex-1 space-y-1 text-left">
                <div className="text-[11px] font-medium tabular-nums truncate">
                  +{activeJob.messages_added} ({activeJob.completed_chunks}/
                  {activeJob.requested_chunks})
                </div>
                <Progress value={pct} className="h-1.5" />
              </div>
              <Button
                variant="ghost"
                size="icon-sm"
                className="h-7 w-7 shrink-0 text-destructive hover:text-destructive"
                onClick={() => onCancelSync(activeJob.id)}
                title={t("whitelist.cancelSyncTooltip")}
                aria-label={t("whitelist.cancelSyncTooltip")}
              >
                <XCircle className="h-4 w-4" />
              </Button>
            </div>
          ) : (
            entry.whitelisted && (
              <Button
                variant={entry.has_recent_gap ? "default" : "outline"}
                size="sm"
                className="px-2.5 shrink-0"
                disabled={!waConnected}
                onClick={() => onSyncChat(entry)}
              >
                <History className="h-3.5 w-3.5" />
                {entry.has_recent_gap ? t("whitelist.syncRecent") : t("whitelist.syncOld")}
              </Button>
            )
          )}

          <RowActionsMenu
            entry={entry}
            t={t}
            onWhitelistGroupMembers={onWhitelistGroupMembers}
            onOpenImportForChat={onOpenImportForChat}
            onPurge={onPurge}
          />
        </div>
      </td>
    </tr>
  )
})

export function WhitelistPage({
  waStatus,
  accounts,
  selectedAccountId,
  syncJobs,
  onJobsUpdated,
}: WhitelistPageProps) {
  const { language, t } = useLanguage()
  const isMobile = useIsMobile()

  const showAccountBadge = selectedAccountId === "all" && accounts.length > 1
  const accountMap = useMemo(() => new Map(accounts.map((a) => [a.id, a])), [accounts])

  const [filterTab, setFilterTab] = useState<"all" | "whitelisted" | "group" | "dm">("all")
  const [groupFilter, setGroupFilter] = useState<string>("all")
  const [groups, setGroups] = useState<ChatGroup[]>([])
  const [manageGroupsOpen, setManageGroupsOpen] = useState(false)
  const [newGroupName, setNewGroupName] = useState("")
  const [newGroupColor, setNewGroupColor] = useState<string>("emerald")
  const [creatingGroup, setCreatingGroup] = useState(false)
  const [editingGroupId, setEditingGroupId] = useState<string | null>(null)
  const [editGroupName, setEditGroupName] = useState("")
  const [editGroupColor, setEditGroupColor] = useState<string>("emerald")
  const [savingGroup, setSavingGroup] = useState(false)

  const [query, setQuery] = useState("")
  const [debouncedQuery, setDebouncedQuery] = useState("")
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE)

  const initialCache = getDirectoryPageCache(
    "all",
    "",
    1,
    DEFAULT_PAGE_SIZE,
    "all",
    selectedAccountId
  )
  const [entries, setEntries] = useState<DirectoryEntry[]>(() => initialCache?.entries ?? [])
  const [total, setTotal] = useState<number>(() => initialCache?.total ?? 0)
  const [counts, setCounts] = useState<DirectoryCounts>(() => initialCache?.counts ?? EMPTY_COUNTS)
  const [loading, setLoading] = useState<boolean>(() => !initialCache)
  const [fetching, setFetching] = useState(false)

  const [chunksPerSync, setChunksPerSync] = useState("10")
  const [refreshingDir, setRefreshingDir] = useState(false)
  const [syncingAll, setSyncingAll] = useState(false)
  const [settings, setSettings] = useState<AppSettings | null>(() => getSettingsCache() ?? null)

  const [importOpen, setImportOpen] = useState(false)
  const [importAccountId, setImportAccountId] = useState("default")
  const [importJID, setImportJID] = useState("")
  const [importLabel, setImportLabel] = useState("")
  const [importFile, setImportFile] = useState<File | null>(null)
  const [importing, setImporting] = useState(false)
  const [importOptions, setImportOptions] = useState<DirectoryEntry[]>([])
  const [confirmBusy, setConfirmBusy] = useState(false)
  const [pendingConfirm, setPendingConfirm] = useState<{
    title: string
    description: string
    confirmLabel: string
    onConfirm: () => Promise<void>
  } | null>(null)

  const listCardRef = useRef<HTMLDivElement>(null)
  const reqSeqRef = useRef(0)
  const settingsRef = useRef<AppSettings | null>(settings)
  settingsRef.current = settings

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setDebouncedQuery(query.trim())
    }, 200)
    return () => window.clearTimeout(timer)
  }, [query])

  const loadGroups = useCallback(async () => {
    try {
      const res = await api.groups()
      setGroups(res.groups)
    } catch {
      // ignore initial group load errors
    }
  }, [])

  useEffect(() => {
    setPage(1)
  }, [selectedAccountId])

  const loadDirectoryPage = useCallback(
    async (opts?: { silent?: boolean }) => {
      const seq = ++reqSeqRef.current
      const q = debouncedQuery
      const cached = getDirectoryPageCache(
        filterTab,
        q,
        page,
        pageSize,
        groupFilter,
        selectedAccountId
      )
      if (cached && !opts?.silent) {
        setEntries(cached.entries)
        setTotal(cached.total)
        setCounts(cached.counts)
        setLoading(false)
      } else if (!opts?.silent && entries.length === 0) {
        setLoading(true)
      }
      setFetching(true)

      try {
        const res = await api.directory({
          account: selectedAccountId !== "all" ? selectedAccountId : undefined,
          q: q || undefined,
          type: filterTab === "group" || filterTab === "dm" ? filterTab : undefined,
          whitelisted:
            filterTab === "whitelisted"
              ? "true"
              : groupFilter === "all"
              ? "false"
              : undefined,
          group: groupFilter !== "all" ? groupFilter : undefined,
          limit: pageSize,
          offset: (page - 1) * pageSize,
        })
        if (seq !== reqSeqRef.current) return

        const nextTotal = res.total ?? res.entries.length
        const nextCounts = res.counts ?? EMPTY_COUNTS
        const maxPage = Math.max(1, Math.ceil(nextTotal / pageSize))
        if (page > maxPage) {
          setPage(maxPage)
          return
        }

        setEntries(res.entries)
        setTotal(nextTotal)
        setCounts(nextCounts)
        setDirectoryPageCache(
          filterTab,
          q,
          page,
          pageSize,
          {
            entries: res.entries,
            total: nextTotal,
            counts: nextCounts,
          },
          groupFilter,
          selectedAccountId
        )
      } catch (err: any) {
        if (seq === reqSeqRef.current && !opts?.silent) {
          toast.error(err.message || t("whitelist.loadError"))
        }
      } finally {
        if (seq === reqSeqRef.current) {
          setLoading(false)
          setFetching(false)
        }
      }
    },
    [debouncedQuery, entries.length, filterTab, groupFilter, page, pageSize, selectedAccountId, t]
  )

  useEffect(() => {
    loadDirectoryPage()
  }, [loadDirectoryPage])

  useEffect(() => {
    void loadGroups()

    api
      .syncJobs()
      .then((jobsRes) => onJobsUpdated(jobsRes.jobs))
      .catch(() => {})

    api
      .getSettings()
      .then((settingsRes) => {
        setSettings(settingsRes)
        setSettingsCache(settingsRes)
      })
      .catch(() => {})
  }, [loadGroups, onJobsUpdated])

  useEffect(() => {
    if (!importOpen) return
    const targetAcc =
      importAccountId && importAccountId !== "all"
        ? importAccountId
        : selectedAccountId !== "all"
        ? selectedAccountId
        : accounts[0]?.id || "default"
    api
      .directory({ account: targetAcc, limit: 150, offset: 0 })
      .then((res) => setImportOptions(res.entries))
      .catch(() => {})
  }, [importOpen, importAccountId, selectedAccountId, accounts])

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
      invalidateDirectoryCache()
      loadDirectoryPage({ silent: true })
    }
  }, [finishedJobsCount, loadDirectoryPage])

  const activeJobByChat = useMemo(() => {
    const map = new Map<string, SyncJob>()
    for (const j of syncJobs) {
      const key = entryCompositeKey(j.account_id, j.chat_jid)
      if ((j.status === "running" || j.status === "queued") && !map.has(key)) {
        map.set(key, j)
      }
    }
    return map
  }, [syncJobs])

  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const startItem = total === 0 ? 0 : (page - 1) * pageSize + 1
  const endItem = Math.min(page * pageSize, total)
  const pageItems = useMemo(() => getPageItems(page, totalPages), [page, totalPages])

  const goToPage = useCallback(
    (nextPage: number) => {
      const clamped = Math.max(1, Math.min(nextPage, totalPages))
      if (clamped === page) return
      setPage(clamped)
      const rect = listCardRef.current?.getBoundingClientRect()
      if (rect && rect.top < 64) {
        listCardRef.current?.scrollIntoView({ behavior: "smooth", block: "start" })
      }
    },
    [page, totalPages]
  )

  const updateRow = useCallback(
    async (
      entry: DirectoryEntry,
      patch: Partial<{
        whitelisted: boolean
        label: string
        max_age_days: number
        download_media: boolean
      }>
    ) => {
      const autoMembers = Boolean(settingsRef.current?.auto_whitelist_group_members && entry.is_group)
      const next = {
        account_id: entry.account_id || "default",
        jid: entry.jid,
        whitelisted: patch.whitelisted ?? entry.whitelisted,
        label: patch.label ?? (entry.label || entry.name || entry.jid),
        max_age_days: patch.max_age_days ?? entry.max_age_days,
        download_media: patch.download_media ?? entry.download_media,
        auto_whitelist_members: autoMembers,
      }
      try {
        const res = await api.updateWhitelist([next])
        invalidateDirectoryCache()
        if ((res.added_members ?? 0) > 0) {
          toast.success(
            t("whitelist.groupAddedToast", {
              label: next.label,
              count: res.added_members ?? 0,
            })
          )
          loadDirectoryPage({ silent: true })
          return
        }
        setEntries((prev) => {
          const hideInCurrentTab =
            (filterTab === "whitelisted" && !next.whitelisted) ||
            (filterTab !== "whitelisted" && groupFilter === "all" && next.whitelisted)
          if (hideInCurrentTab) {
            return prev.filter(
              (item) =>
                !(
                  item.jid === entry.jid &&
                  (item.account_id || "default") === (entry.account_id || "default")
                )
            )
          }
          return prev.map((item) =>
            item.jid === entry.jid && (item.account_id || "default") === (entry.account_id || "default")
              ? {
                  ...item,
                  whitelisted: next.whitelisted,
                  label: next.whitelisted ? next.label : "",
                  max_age_days: next.max_age_days,
                  download_media: next.download_media,
                }
              : item
          )
        })
        toast.success(
          next.whitelisted
            ? t("whitelist.addedToast", { label: next.label })
            : t("whitelist.removedToast", { label: entry.label || entry.name })
        )
        void loadGroups()
        loadDirectoryPage({ silent: true })
      } catch (err: any) {
        toast.error(err.message)
      }
    },
    [filterTab, groupFilter, loadDirectoryPage, loadGroups, t]
  )

  const handleSetChatGroups = useCallback(
    async (entry: DirectoryEntry, groupIds: string[]) => {
      try {
        const res = await api.setChatGroups(entry.jid, groupIds, entry.account_id)
        setEntries((prev) =>
          prev.map((item) =>
            item.jid === entry.jid && (item.account_id || "default") === (entry.account_id || "default")
              ? { ...item, groups: res.groups }
              : item
          )
        )
        invalidateDirectoryCache()
        toast.success(t("whitelist.groupAssignedToast", { label: entry.label || entry.name }))
        void loadGroups()
        if (groupFilter !== "all") {
          loadDirectoryPage({ silent: true })
        }
      } catch (err: any) {
        toast.error(err.message)
      }
    },
    [groupFilter, loadDirectoryPage, loadGroups, t]
  )

  const handleCreateGroup = async (e: React.FormEvent) => {
    e.preventDefault()
    const name = newGroupName.trim()
    if (!name) return
    setCreatingGroup(true)
    try {
      const created = await api.createGroup({ name, color: newGroupColor })
      setNewGroupName("")
      toast.success(t("whitelist.groupCreatedToast", { name: created.name }))
      await loadGroups()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setCreatingGroup(false)
    }
  }

  const handleSaveEditGroup = async (id: string) => {
    const name = editGroupName.trim()
    if (!name) return
    setSavingGroup(true)
    try {
      const updated = await api.updateGroup(id, { name, color: editGroupColor })
      setEditingGroupId(null)
      invalidateDirectoryCache()
      toast.success(t("whitelist.groupUpdatedToast", { name: updated.name }))
      await loadGroups()
      loadDirectoryPage({ silent: true })
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSavingGroup(false)
    }
  }

  const handleDeleteGroup = (grp: ChatGroup) => {
    setPendingConfirm({
      title: t("common.delete"),
      description: t("whitelist.groupDeleteConfirm", { name: grp.name, count: grp.chat_count }),
      confirmLabel: t("common.delete"),
      onConfirm: async () => {
        setConfirmBusy(true)
        try {
          await api.deleteGroup(grp.id)
          invalidateDirectoryCache()
          if (groupFilter === grp.id) {
            setGroupFilter("all")
            setPage(1)
          }
          toast.success(t("whitelist.groupDeletedToast", { name: grp.name }))
          setPendingConfirm(null)
          await loadGroups()
          loadDirectoryPage({ silent: true })
        } catch (err: any) {
          toast.error(err.message)
        } finally {
          setConfirmBusy(false)
        }
      },
    })
  }

  const handleToggleAutoGroupMembers = async (checked: boolean) => {
    if (!settings) return
    const next = { ...settings, auto_whitelist_group_members: checked }
    setSettings(next)
    setSettingsCache(next)
    try {
      await api.updateSettings(next)
      toast.success(
        checked ? t("whitelist.autoMembersOnToast") : t("whitelist.autoMembersOffToast")
      )
    } catch (err: any) {
      toast.error(err.message)
      setSettings(settings)
      setSettingsCache(settings)
    }
  }

  const handleWhitelistGroupMembers = useCallback(
    async (entry: DirectoryEntry) => {
      try {
        const res = await api.whitelistGroupMembers(entry.jid, entry.account_id)
        toast.success(
          t("whitelist.groupMembersAddedToast", {
            added: res.added_members,
            label: entry.label || entry.name,
            total: res.total_members,
          })
        )
        invalidateDirectoryCache()
        loadDirectoryPage({ silent: true })
      } catch (err: any) {
        toast.error(err.message)
      }
    },
    [loadDirectoryPage, t]
  )

  const handleRefreshDirectory = async () => {
    setRefreshingDir(true)
    try {
      const res = await api.waRefreshDirectory(selectedAccountId)
      toast.success(t("whitelist.refreshDirToast", { count: res.updated }))
      invalidateDirectoryCache()
      loadDirectoryPage({ silent: true })
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setRefreshingDir(false)
    }
  }

  const syncJobsRef = useRef(syncJobs)
  syncJobsRef.current = syncJobs

  const handleSyncChat = useCallback(
    async (entry: DirectoryEntry) => {
      try {
        const job = await api.syncChat(entry.jid, Number(chunksPerSync), entry.account_id)
        onJobsUpdated([job, ...syncJobsRef.current])
        toast.success(t("whitelist.syncChatToast", { label: entry.label || entry.name }))
      } catch (err: any) {
        toast.error(err.message)
      }
    },
    [chunksPerSync, onJobsUpdated, t]
  )

  const handleCancelSync = useCallback((jobId: number) => {
    api.cancelSyncJob(jobId).catch((err: any) => toast.error(err.message))
  }, [])

  const handleOpenImportForChat = useCallback((entry: DirectoryEntry) => {
    setImportAccountId(entry.account_id || "default")
    setImportJID(entry.jid)
    setImportLabel(entry.label || entry.name)
    setImportOpen(true)
  }, [])

  const [backfillingMedia, setBackfillingMedia] = useState(false)

  const handleDownloadAllMedia = async () => {
    setBackfillingMedia(true)
    try {
      const res = await api.backfillWhitelistedMedia(selectedAccountId)
      invalidateDirectoryCache()
      if (res.queued > 0) {
        toast.success(
          t("whitelist.downloadAllMediaStarted", {
            enabled: res.enabled_chats,
            queued: res.queued,
          })
        )
      } else {
        toast.success(
          t("whitelist.downloadAllMediaDone", {
            enabled: res.enabled_chats,
          })
        )
      }
      loadDirectoryPage({ silent: true })
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBackfillingMedia(false)
    }
  }

  const handleSyncAll = async (onlyGaps = false) => {
    setSyncingAll(true)
    try {
      const res = await api.syncAll(Number(chunksPerSync), onlyGaps, selectedAccountId)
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

  const handlePurge = useCallback(
    (entry: DirectoryEntry) => {
      setPendingConfirm({
        title: t("whitelist.menuPurgeAll"),
        description: t("whitelist.purgeConfirm", {
          label: entry.label || entry.name,
          count: entry.message_count,
        }),
        confirmLabel: t("whitelist.menuPurgeAll"),
        onConfirm: async () => {
          setConfirmBusy(true)
          try {
            const res = await api.purgeChat(entry.jid, entry.account_id)
            toast.success(t("whitelist.purgeSuccess", { count: res.deleted }))
            setPendingConfirm(null)
            invalidateDirectoryCache()
            loadDirectoryPage({ silent: true })
          } catch (err: any) {
            toast.error(err.message)
          } finally {
            setConfirmBusy(false)
          }
        },
      })
    },
    [loadDirectoryPage, t]
  )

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
        true,
        importAccountId
      )
      toast.success(
        t("whitelist.importSuccessToast", {
          inserted: res.inserted_count,
          skipped: res.skipped_duplicates,
        })
      )
      setImportOpen(false)
      setImportFile(null)
      invalidateDirectoryCache()
      loadDirectoryPage({ silent: true })
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setImporting(false)
    }
  }

  const waConnected =
    selectedAccountId !== "all"
      ? (accountMap.get(selectedAccountId)?.status?.state ?? waStatus.state) === "connected"
      : accounts.length > 0
      ? accounts.some((a) => a.status?.state === "connected")
      : waStatus.state === "connected"

  const isEntryAccountConnected = (entry: DirectoryEntry) => {
    const acc = accountMap.get(entry.account_id || "default")
    if (acc?.status) return acc.status.state === "connected"
    return waConnected
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title={t("whitelist.title")}
        description={t("whitelist.subtitle")}
        actions={
          <>
            <div className="flex items-center gap-2">
              <span className="text-xs text-muted-foreground">{t("whitelist.syncDepth")}</span>
              <Select value={chunksPerSync} onValueChange={setChunksPerSync}>
                <SelectTrigger size="sm" className="w-[144px]">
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
              disabled={refreshingDir || !waConnected}
            >
              <RefreshCw className={`h-3.5 w-3.5 ${refreshingDir ? "animate-spin" : ""}`} />
              {t("whitelist.refreshWa")}
            </Button>

            <Button
              variant="outline"
              size="sm"
              onClick={() => {
                setImportAccountId(
                  selectedAccountId !== "all" ? selectedAccountId : accounts[0]?.id || "default"
                )
                setImportOpen(true)
              }}
            >
              <Upload className="h-3.5 w-3.5" />
              {t("whitelist.importExport")}
            </Button>

            {counts.gap > 0 && (
              <Button
                size="sm"
                onClick={() => handleSyncAll(true)}
                disabled={syncingAll || !waConnected}
              >
                <History className="h-3.5 w-3.5" />
                {t("whitelist.syncAllRecent", { count: counts.gap })}
              </Button>
            )}

            <Button
              variant={counts.gap > 0 ? "outline" : "default"}
              size="sm"
              onClick={() => handleSyncAll(false)}
              disabled={syncingAll || !waConnected || counts.syncable === 0}
            >
              <History className="h-3.5 w-3.5" />
              {t("whitelist.syncAll", { count: counts.syncable })}
            </Button>

            <Button
              variant="outline"
              size="sm"
              onClick={handleDownloadAllMedia}
              disabled={backfillingMedia || counts.whitelisted === 0}
            >
              <Download className="h-3.5 w-3.5" />
              {t("whitelist.downloadAllMedia")}
            </Button>
          </>
        }
      />

      <div className="space-y-3">
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <Tabs
            value={filterTab}
            onValueChange={(v) => {
              setFilterTab(v as any)
              setPage(1)
            }}
          >
            <TabsList className="grid grid-cols-2 h-auto gap-1 w-full sm:inline-flex sm:h-9 sm:w-auto">
              <TabsTrigger value="all">
                {t("whitelist.tabAll", { count: Math.max(0, counts.all - counts.whitelisted) })}
              </TabsTrigger>
              <TabsTrigger value="whitelisted">
                {t("whitelist.tabWhitelisted", { count: counts.whitelisted })}
              </TabsTrigger>
              <TabsTrigger value="group">{t("whitelist.tabGroups", { count: counts.group })}</TabsTrigger>
              <TabsTrigger value="dm">{t("whitelist.tabDms", { count: counts.dm })}</TabsTrigger>
            </TabsList>
          </Tabs>

          <div className="flex flex-wrap items-center gap-2.5">
            {settings && (
              <label className="flex h-9 w-full sm:w-auto items-center justify-between sm:justify-start gap-2.5 rounded-lg border border-border bg-card px-3 text-xs font-medium cursor-pointer">
                <span>{t("whitelist.autoWhitelistMembers")}</span>
                <Switch
                  checked={settings.auto_whitelist_group_members}
                  onCheckedChange={handleToggleAutoGroupMembers}
                />
              </label>
            )}

            <SearchInput
              value={query}
              onChange={(val) => {
                setQuery(val)
                setPage(1)
              }}
              placeholder={t("whitelist.searchPlaceholder")}
              clearLabel={t("common.clearSearch")}
              containerClassName="w-full sm:w-72"
            />
          </div>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-1.5">
            {groups.length > 0 && (
              <>
                <button
                  type="button"
                  onClick={() => {
                    setGroupFilter("all")
                    setPage(1)
                  }}
                  className={cn(
                    "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium transition-colors",
                    groupFilter === "all"
                      ? "border-primary bg-primary text-primary-foreground"
                      : "border-border bg-card text-muted-foreground hover:text-foreground"
                  )}
                >
                  {t("whitelist.groupsFilterAll")}
                </button>

                {groups.map((grp) => {
                  const style = getGroupColorStyle(grp.color)
                  const active = groupFilter === grp.id
                  return (
                    <button
                      key={grp.id}
                      type="button"
                      onClick={() => {
                        setGroupFilter(active ? "all" : grp.id)
                        setPage(1)
                      }}
                      className={cn(
                        "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium transition-colors",
                        active ? style.pillActive : style.pill
                      )}
                    >
                      <span
                        className={cn(
                          "h-2 w-2 rounded-full shrink-0",
                          active ? "bg-current opacity-80" : style.dot
                        )}
                      />
                      <span>{grp.name}</span>
                      <span className="opacity-75 text-[11px] tabular-nums">({grp.chat_count})</span>
                    </button>
                  )
                })}

                <button
                  type="button"
                  onClick={() => {
                    setGroupFilter(groupFilter === "ungrouped" ? "all" : "ungrouped")
                    setPage(1)
                  }}
                  className={cn(
                    "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium transition-colors",
                    groupFilter === "ungrouped"
                      ? "border-primary bg-primary text-primary-foreground"
                      : "border-dashed border-border bg-card text-muted-foreground hover:text-foreground"
                  )}
                >
                  {t("whitelist.groupsFilterUngrouped")}
                </button>
              </>
            )}
          </div>

          <Button
            variant="outline"
            size="sm"
            className="shrink-0"
            onClick={() => setManageGroupsOpen(true)}
          >
            <Tags className="h-3.5 w-3.5" />
            {groups.length > 0 ? t("whitelist.manageGroups") : t("whitelist.newGroupBtn")}
          </Button>
        </div>
      </div>

      <Card ref={listCardRef} className="scroll-mt-16 overflow-hidden">
        <CardContent className="p-0">
          {isMobile ? (
            <div className={`divide-y divide-border-subtle transition-opacity ${fetching && !loading ? "opacity-75" : ""}`}>
              {loading ? (
                <div className="divide-y divide-border-subtle" aria-label={t("whitelist.loadingChats")}>
                  {[0, 1, 2, 3, 4].map((i) => (
                    <div key={i} className="p-4 space-y-2.5">
                      <div className="flex items-start gap-2.5">
                        <Skeleton className="mt-0.5 h-4 w-4 rounded-sm shrink-0" />
                        <Skeleton className="mt-0.5 h-4 w-4 rounded-full shrink-0" />
                        <div className="flex-1 space-y-1.5">
                          <Skeleton className="h-4 w-40" />
                          <Skeleton className="h-3 w-48 max-w-full" />
                        </div>
                      </div>
                      <Skeleton className="ml-6 h-3.5 w-44" />
                    </div>
                  ))}
                </div>
              ) : entries.length === 0 ? (
                <EmptyState
                  icon={MessageSquare}
                  description={
                    <>
                      {t("whitelist.emptyChatsBefore")}
                      <strong className="font-semibold text-foreground">
                        {t("whitelist.emptyChatsStrong")}
                      </strong>
                      {t("whitelist.emptyChatsAfter")}
                    </>
                  }
                />
              ) : (
                entries.map((entry) => {
                  const key = entryCompositeKey(entry.account_id, entry.jid)
                  return (
                    <WhitelistMobileCard
                      key={key}
                      entry={entry}
                      showAccountBadge={showAccountBadge}
                      groups={groups}
                      activeJob={activeJobByChat.get(key)}
                      waConnected={isEntryAccountConnected(entry)}
                      language={language}
                      t={t}
                      onUpdateRow={updateRow}
                      onSetChatGroups={handleSetChatGroups}
                      onOpenManageGroups={() => setManageGroupsOpen(true)}
                      onSyncChat={handleSyncChat}
                      onCancelSync={handleCancelSync}
                      onWhitelistGroupMembers={handleWhitelistGroupMembers}
                      onOpenImportForChat={handleOpenImportForChat}
                      onPurge={handlePurge}
                    />
                  )
                })
              )}
            </div>
          ) : (
            <div className={`overflow-x-auto transition-opacity ${fetching && !loading ? "opacity-75" : ""}`}>
              <table className="w-full min-w-[970px] table-fixed text-sm">
                <colgroup>
                  <col className="w-[68px]" />
                  <col />
                  <col className="w-[17.5%]" />
                  <col className="w-[15%]" />
                  <col className="w-[134px]" />
                  <col className="w-[56px]" />
                  <col className="w-[188px]" />
                </colgroup>
                <thead>
                  <tr className="border-b border-border bg-surface-subtle text-left text-xs font-medium text-muted-foreground">
                    <th className="pl-4 pr-2 py-3 text-center whitespace-nowrap">{t("whitelist.colAllow")}</th>
                    <th className="px-2.5 py-3 whitespace-nowrap">{t("whitelist.colChatGroup")}</th>
                    <th className="px-2.5 py-3 whitespace-nowrap">{t("whitelist.colAiLabelGroups")}</th>
                    <th className="px-2.5 py-3 whitespace-nowrap">{t("whitelist.colStoredMessages")}</th>
                    <th className="px-2.5 py-3 whitespace-nowrap">{t("whitelist.colRetention")}</th>
                    <th className="px-1.5 py-3 text-center whitespace-nowrap">{t("whitelist.colMedia")}</th>
                    <th className="pl-2.5 pr-6 py-3 text-right whitespace-nowrap">{t("whitelist.colActionsSync")}</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border-subtle">
                  {loading ? (
                    [0, 1, 2, 3, 4].map((i) => (
                      <tr key={i}>
                        <td className="pl-4 pr-2 py-3 text-center">
                          <Skeleton className="mx-auto h-4 w-4 rounded-sm" />
                        </td>
                        <td className="px-2.5 py-3">
                          <div className="space-y-1.5">
                            <Skeleton className="h-4 w-36 max-w-full" />
                            <Skeleton className="h-3 w-44 max-w-full" />
                          </div>
                        </td>
                        <td className="px-2.5 py-3"><Skeleton className="h-8 w-full max-w-[160px]" /></td>
                        <td className="px-2.5 py-3">
                          <div className="space-y-1.5">
                            <Skeleton className="h-4 w-20 max-w-full" />
                            <Skeleton className="h-3 w-28 max-w-full" />
                          </div>
                        </td>
                        <td className="px-2.5 py-3"><Skeleton className="h-8 w-full" /></td>
                        <td className="px-1.5 py-3 text-center">
                          <Skeleton className="mx-auto h-5 w-9 rounded-full" />
                        </td>
                        <td className="pl-2.5 pr-6 py-3 text-right">
                          <div className="inline-flex gap-1.5">
                            <Skeleton className="h-8 w-24" />
                            <Skeleton className="h-8 w-8" />
                          </div>
                        </td>
                      </tr>
                    ))
                  ) : entries.length === 0 ? (
                    <tr>
                      <td colSpan={7} className="p-4">
                        <EmptyState
                          icon={MessageSquare}
                          description={
                            <>
                              {t("whitelist.emptyChatsBefore")}
                              <strong className="font-semibold text-foreground">
                                {t("whitelist.emptyChatsStrong")}
                              </strong>
                              {t("whitelist.emptyChatsAfter")}
                            </>
                          }
                        />
                      </td>
                    </tr>
                  ) : (
                    entries.map((entry) => {
                      const key = entryCompositeKey(entry.account_id, entry.jid)
                      return (
                        <WhitelistDesktopRow
                          key={key}
                          entry={entry}
                          showAccountBadge={showAccountBadge}
                          groups={groups}
                          activeJob={activeJobByChat.get(key)}
                          waConnected={isEntryAccountConnected(entry)}
                          language={language}
                          t={t}
                          onUpdateRow={updateRow}
                          onSetChatGroups={handleSetChatGroups}
                          onOpenManageGroups={() => setManageGroupsOpen(true)}
                          onSyncChat={handleSyncChat}
                          onCancelSync={handleCancelSync}
                          onWhitelistGroupMembers={handleWhitelistGroupMembers}
                          onOpenImportForChat={handleOpenImportForChat}
                          onPurge={handlePurge}
                        />
                      )
                    })
                  )}
                </tbody>
              </table>
            </div>
          )}

          {total > 0 && (
            <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between border-t border-border px-5 py-3 text-xs text-muted-foreground">
              <div className="flex flex-wrap items-center gap-3">
                <span className="tabular-nums">
                  {t("whitelist.showingRange", {
                    start: formatNumber(startItem, language),
                    end: formatNumber(endItem, language),
                    total: formatNumber(total, language),
                  })}
                </span>
                <div className="flex items-center gap-1.5">
                  <span>{t("whitelist.perPage")}</span>
                  <Select
                    value={String(pageSize)}
                    onValueChange={(val) => {
                      setPageSize(Number(val))
                      setPage(1)
                    }}
                  >
                    <SelectTrigger size="sm" className="w-[74px]">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="25">25</SelectItem>
                      <SelectItem value="50">50</SelectItem>
                      <SelectItem value="100">100</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>

              <div className="flex items-center justify-between sm:justify-end gap-1">
                <Button
                  variant="outline"
                  size="icon-sm"
                  disabled={page <= 1 || fetching}
                  onClick={() => goToPage(1)}
                  aria-label="First page"
                >
                  <ChevronsLeft className="h-3.5 w-3.5" />
                </Button>
                <Button
                  variant="outline"
                  size="icon-sm"
                  disabled={page <= 1 || fetching}
                  onClick={() => goToPage(page - 1)}
                  aria-label={t("common.previous")}
                >
                  <ChevronLeft className="h-3.5 w-3.5" />
                </Button>

                <div className="hidden sm:flex items-center gap-1">
                  {pageItems.map((item, idx) =>
                    item === "ellipsis" ? (
                      <span key={`e-${idx}`} className="px-1.5 text-muted-foreground">
                        …
                      </span>
                    ) : (
                      <Button
                        key={item}
                        variant={item === page ? "default" : "outline"}
                        size="sm"
                        className="min-w-8 px-2 tabular-nums"
                        disabled={fetching && item !== page}
                        onClick={() => goToPage(item)}
                      >
                        {item}
                      </Button>
                    )
                  )}
                </div>

                <span className="sm:hidden px-2 text-xs font-medium text-foreground tabular-nums">
                  {t("whitelist.pageOf", { page, total: totalPages })}
                </span>

                <Button
                  variant="outline"
                  size="icon-sm"
                  disabled={page >= totalPages || fetching}
                  onClick={() => goToPage(page + 1)}
                  aria-label={t("common.next")}
                >
                  <ChevronRight className="h-3.5 w-3.5" />
                </Button>
                <Button
                  variant="outline"
                  size="icon-sm"
                  disabled={page >= totalPages || fetching}
                  onClick={() => goToPage(totalPages)}
                  aria-label="Last page"
                >
                  <ChevronsRight className="h-3.5 w-3.5" />
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {syncJobs.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>{t("whitelist.syncQueueTitle")}</CardTitle>
            <CardDescription>{t("whitelist.syncQueueDesc")}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2.5">
            {syncJobs.slice(0, 10).map((job) => (
              <div key={job.id} className="rounded-lg border border-border bg-surface-subtle/40 p-3 text-xs space-y-1.5">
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
                    <span className="font-medium break-words">
                      {job.chat_label || job.chat_jid}
                    </span>
                  </div>
                  <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-muted-foreground tabular-nums">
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

      <Dialog
        open={manageGroupsOpen}
        onOpenChange={(open) => {
          setManageGroupsOpen(open)
          if (!open) setEditingGroupId(null)
        }}
      >
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>{t("whitelist.groupsDialogTitle")}</DialogTitle>
            <DialogDescription>{t("whitelist.groupsDialogDesc")}</DialogDescription>
          </DialogHeader>

          <form onSubmit={handleCreateGroup} className="space-y-3">
            <div className="flex gap-2">
              <Input
                placeholder={t("whitelist.groupNamePlaceholder")}
                value={newGroupName}
                onChange={(e) => setNewGroupName(e.target.value)}
                maxLength={64}
                required
              />
              <Button type="submit" className="shrink-0" disabled={creatingGroup}>
                <Plus className="h-4 w-4" />
                {t("whitelist.createGroupBtn")}
              </Button>
            </div>

            <ColorSwatchPicker value={newGroupColor} onChange={setNewGroupColor} size="sm" />
          </form>

          <div className="max-h-72 overflow-y-auto divide-y divide-border-subtle rounded-lg border border-border">
            {groups.length === 0 ? (
              <EmptyState icon={Tags} description={t("whitelist.noGroupsYet")} compact />
            ) : (
              groups.map((grp) => {
                const style = getGroupColorStyle(grp.color)
                const isEditing = editingGroupId === grp.id
                return (
                  <div key={grp.id} className="p-3 flex flex-col gap-2.5">
                    {isEditing ? (
                      <>
                        <div className="flex items-center gap-2">
                          <Input
                            value={editGroupName}
                            onChange={(e) => setEditGroupName(e.target.value)}
                            maxLength={64}
                            className="h-8 text-xs"
                            autoFocus
                            onKeyDown={(e) => {
                              if (e.key === "Enter") {
                                e.preventDefault()
                                void handleSaveEditGroup(grp.id)
                              } else if (e.key === "Escape") {
                                setEditingGroupId(null)
                              }
                            }}
                          />
                          <Button
                            type="button"
                            size="sm"
                            disabled={savingGroup}
                            onClick={() => void handleSaveEditGroup(grp.id)}
                          >
                            {t("common.save")}
                          </Button>
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            onClick={() => setEditingGroupId(null)}
                          >
                            {t("common.cancel")}
                          </Button>
                        </div>
                        <ColorSwatchPicker value={editGroupColor} onChange={setEditGroupColor} size="sm" />
                      </>
                    ) : (
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex items-center gap-2 min-w-0">
                          <span className={cn("h-2.5 w-2.5 rounded-full shrink-0", style.dot)} />
                          <span className="font-medium text-sm truncate">{grp.name}</span>
                          <Badge variant="secondary" className="text-[11px] px-1.5 py-0 tabular-nums shrink-0">
                            {t("whitelist.groupChatCount", { count: grp.chat_count })}
                          </Badge>
                        </div>
                        <div className="flex items-center gap-1 shrink-0">
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            onClick={() => {
                              setEditingGroupId(grp.id)
                              setEditGroupName(grp.name)
                              setEditGroupColor(grp.color || "emerald")
                            }}
                          >
                            <Pencil className="h-3.5 w-3.5" />
                            {t("whitelist.renameGroupBtn")}
                          </Button>
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon-sm"
                            className="text-destructive hover:text-destructive"
                            onClick={() => handleDeleteGroup(grp)}
                            aria-label={t("common.delete")}
                          >
                            <Trash2 className="h-3.5 w-3.5" />
                          </Button>
                        </div>
                      </div>
                    )}
                  </div>
                )
              })
            )}
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setManageGroupsOpen(false)}>
              {t("common.close")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={importOpen} onOpenChange={setImportOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("whitelist.importDialogTitle")}</DialogTitle>
            <DialogDescription>{t("whitelist.importDialogDesc")}</DialogDescription>
          </DialogHeader>
          {importOpen && (
            <form onSubmit={handleImportSubmit} className="space-y-4">
              {accounts.length > 1 && (
                <div className="space-y-1.5">
                  <Label>{t("accounts.importAccountLabel")}</Label>
                  <Select value={importAccountId} onValueChange={setImportAccountId}>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {accounts.map((acc) => (
                        <SelectItem key={acc.id} value={acc.id}>
                          {acc.name}
                          {acc.phone ? ` (+${acc.phone})` : ""}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              )}

              <div className="space-y-1.5">
                <Label>{t("whitelist.importTargetLabel")}</Label>
                <Select
                  value={importOptions.some((e) => e.jid === importJID) ? importJID : ""}
                  onValueChange={(jid) => {
                    setImportJID(jid)
                    const found = importOptions.find((e) => e.jid === jid)
                    if (found) setImportLabel(found.label || found.name)
                  }}
                >
                  <SelectTrigger>
                    <SelectValue placeholder={t("whitelist.importSelectPlaceholder")} />
                  </SelectTrigger>
                  <SelectContent>
                    {importOptions.map((e) => (
                      <SelectItem key={entryCompositeKey(e.account_id, e.jid)} value={e.jid}>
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
          )}
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={pendingConfirm !== null}
        onOpenChange={(open) => {
          if (!open && !confirmBusy) setPendingConfirm(null)
        }}
        title={pendingConfirm?.title ?? ""}
        description={pendingConfirm?.description ?? ""}
        confirmLabel={pendingConfirm?.confirmLabel ?? t("common.confirm")}
        cancelLabel={t("common.cancel")}
        destructive
        busy={confirmBusy}
        onConfirm={() => pendingConfirm?.onConfirm()}
      />
    </div>
  )
}
