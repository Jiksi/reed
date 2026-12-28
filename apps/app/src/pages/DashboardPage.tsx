import { useCallback, useEffect, useState } from "react"
import { Link } from "@tanstack/react-router"
import { QRCodeSVG } from "qrcode.react"
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip as RechartsTooltip,
  XAxis,
  YAxis,
} from "recharts"
import {
  Activity,
  AlertCircle,
  CheckSquare,
  Download,
  Ellipsis,
  History,
  KeyRound,
  Loader2,
  LogOut,
  MessageSquare,
  Pause,
  Pencil,
  Play,
  Plus,
  QrCode,
  RefreshCw,
  RotateCcw,
  ScrollText,
  Smartphone,
  Trash2,
  Wifi,
  XCircle,
} from "lucide-react"
import { toast } from "sonner"
import {
  api,
  type AccountWithStatus,
  type LogEntry,
  type OverviewResponse,
  type SyncJob,
  type WAStatus,
} from "@/lib/api"
import { getGroupColorStyle } from "@/lib/groups"
import { cn, formatNumber, formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { useTheme } from "@/components/ThemeProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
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

interface DashboardPageProps {
  waStatus: WAStatus
  accounts: AccountWithStatus[]
  selectedAccountId: string
  onSelectAccount: (accountId: string) => void
  onAccountsUpdated: (accounts: AccountWithStatus[]) => void
  onRefreshAccounts: () => Promise<AccountWithStatus[]>
  onOpenAddAccount: () => void
  syncJobs: SyncJob[]
  onJobsUpdated: (jobs: SyncJob[]) => void
  onWAStatusUpdated: (status: WAStatus) => void
}

export function DashboardPage({
  waStatus,
  accounts,
  selectedAccountId,
  onSelectAccount,
  onAccountsUpdated,
  onRefreshAccounts,
  onOpenAddAccount,
  syncJobs,
  onJobsUpdated,
  onWAStatusUpdated,
}: DashboardPageProps) {
  const { language, t } = useLanguage()
  const { theme } = useTheme()
  const isDark = theme === "dark"
  const qrBg = isDark ? "#EFF7F2" : "#FFFFFF"
  const qrFg = isDark ? "#0B1E1A" : "#103D33"

  const [overview, setOverview] = useState<OverviewResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [busyAction, setBusyAction] = useState<string | null>(null)
  const [logsOpen, setLogsOpen] = useState(false)
  const [logs, setLogs] = useState<LogEntry[]>([])
  const [loadingLogs, setLoadingLogs] = useState(false)

  const [editingAccount, setEditingAccount] = useState<AccountWithStatus | null>(null)
  const [editName, setEditName] = useState("")
  const [editColor, setEditColor] = useState("emerald")
  const [savingEdit, setSavingEdit] = useState(false)
  const [pendingConfirm, setPendingConfirm] = useState<{
    title: string
    description: string
    confirmLabel: string
    destructive?: boolean
    onConfirm: () => Promise<void>
  } | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await api.overview(selectedAccountId)
      setOverview(res)
      if (selectedAccountId === "all") {
        onWAStatusUpdated(res.wa_status)
      }
      if (res.accounts) {
        onAccountsUpdated(res.accounts)
      }
      onJobsUpdated(res.recent_jobs)
    } catch (err: any) {
      toast.error(err.message || t("dashboard.loadError"))
    } finally {
      setLoading(false)
    }
  }, [selectedAccountId, onWAStatusUpdated, onAccountsUpdated, onJobsUpdated, t])

  useEffect(() => {
    void load()
  }, [load])

  const effectiveAccounts: AccountWithStatus[] =
    accounts.length > 0
      ? accounts
      : overview?.accounts ?? [
          {
            id: "default",
            name: "Default",
            color: "emerald",
            phone: waStatus.phone,
            push_name: waStatus.push_name,
            paused: false,
            chat_count: overview?.stats.allowed_chats ?? 0,
            message_count: overview?.stats.total_messages ?? 0,
            created_at: 0,
            updated_at: 0,
            status: waStatus,
            session_display: "data/session.db",
          },
        ]

  const focusedAccount =
    selectedAccountId !== "all"
      ? effectiveAccounts.find((a) => a.id === selectedAccountId)
      : undefined
  const visibleAccounts = focusedAccount ? [focusedAccount] : effectiveAccounts
  const anyConnected = visibleAccounts.some((a) => a.status?.state === "connected")
  const accountMap = new Map(effectiveAccounts.map((a) => [a.id, a]))

  const handleAccountConnect = async (acc: AccountWithStatus) => {
    setBusyAction(`connect:${acc.id}`)
    try {
      await api.accountConnect(acc.id)
      await onRefreshAccounts()
      toast.success(t("dashboard.connectToast"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
    }
  }

  const handleAccountLogout = (acc: AccountWithStatus) => {
    setPendingConfirm({
      title: t("dashboard.unlinkLogout"),
      description: t("accounts.logoutConfirm", { name: acc.name }),
      confirmLabel: t("dashboard.unlinkLogout"),
      destructive: true,
      onConfirm: async () => {
        setBusyAction(`logout:${acc.id}`)
        try {
          await api.accountLogout(acc.id)
          await onRefreshAccounts()
          toast.success(t("dashboard.logoutSuccess"))
          setPendingConfirm(null)
        } catch (err: any) {
          toast.error(err.message)
        } finally {
          setBusyAction(null)
        }
      },
    })
  }

  const handleAccountRefreshDirectory = async (acc: AccountWithStatus) => {
    setBusyAction(`refresh:${acc.id}`)
    try {
      const res = await api.accountRefreshDirectory(acc.id)
      toast.success(t("dashboard.refreshDirSuccess", { count: res.updated }))
      void load()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
    }
  }

  const handleAccountResetSession = (acc: AccountWithStatus) => {
    setPendingConfirm({
      title: t("dashboard.resetWaSession"),
      description: t("accounts.resetSessionConfirm", { name: acc.name }),
      confirmLabel: t("dashboard.resetWaSession"),
      destructive: false,
      onConfirm: async () => {
        setBusyAction(`reset_session:${acc.id}`)
        try {
          await api.accountResetSession(acc.id)
          await onRefreshAccounts()
          toast.success(t("dashboard.resetSessionSuccess"))
          setPendingConfirm(null)
        } catch (err: any) {
          toast.error(err.message)
        } finally {
          setBusyAction(null)
        }
      },
    })
  }

  const handleAccountTogglePause = async (acc: AccountWithStatus) => {
    setBusyAction(`pause:${acc.id}`)
    try {
      const res = acc.paused ? await api.accountResume(acc.id) : await api.accountPause(acc.id)
      await onRefreshAccounts()
      toast.success(
        res.paused
          ? t("accounts.pausedToast", { name: acc.name })
          : t("accounts.resumedToast", { name: acc.name })
      )
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
    }
  }

  const handleAccountDelete = (acc: AccountWithStatus) => {
    setPendingConfirm({
      title: t("accounts.removeAction"),
      description: t("accounts.removeConfirm", { name: acc.name }),
      confirmLabel: t("accounts.removeAction"),
      destructive: true,
      onConfirm: async () => {
        setBusyAction(`delete:${acc.id}`)
        try {
          await api.deleteAccount(acc.id)
          if (selectedAccountId === acc.id) {
            onSelectAccount("all")
          }
          await onRefreshAccounts()
          await load()
          toast.success(t("accounts.removedToast", { name: acc.name }))
          setPendingConfirm(null)
        } catch (err: any) {
          toast.error(err.message)
        } finally {
          setBusyAction(null)
        }
      },
    })
  }

  const openEditAccount = (acc: AccountWithStatus) => {
    setEditingAccount(acc)
    setEditName(acc.name)
    setEditColor(acc.color || "emerald")
  }

  const handleSaveEdit = async () => {
    if (!editingAccount) return
    const trimmed = editName.trim()
    if (!trimmed) {
      toast.error(t("accounts.nameRequired"))
      return
    }
    setSavingEdit(true)
    try {
      await api.updateAccount(editingAccount.id, { name: trimmed, color: editColor })
      await onRefreshAccounts()
      setEditingAccount(null)
      toast.success(t("accounts.updatedToast"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSavingEdit(false)
    }
  }

  const handleSyncAll = async () => {
    setBusyAction("sync_all")
    try {
      const res = await api.syncAll(10, false, selectedAccountId)
      toast.success(t("dashboard.syncAllStarted", { count: res.count }))
      onJobsUpdated(res.jobs)
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
    }
  }

  const handleCancelJob = async (id: number) => {
    try {
      await api.cancelSyncJob(id)
      toast.info(t("dashboard.cancelRequested"))
      void load()
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const loadLogs = async () => {
    setLoadingLogs(true)
    try {
      const res = await api.logs(120)
      setLogs(res.entries)
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setLoadingLogs(false)
    }
  }

  const openLogs = () => {
    setLogsOpen(true)
    void loadLogs()
  }

  const stats = overview?.stats
  const allJobs = syncJobs.length > 0 ? syncJobs : overview?.recent_jobs ?? []
  const jobs =
    selectedAccountId === "all"
      ? allJobs
      : allJobs.filter((j) => (j.account_id || "default") === selectedAccountId)
  const dailyData = overview?.audit_summary?.daily ?? []
  const isSingleView = visibleAccounts.length === 1
  const canRemoveAccount = effectiveAccounts.length > 1

  const renderAccountBlock = (acc: AccountWithStatus, compact: boolean) => {
    const st = acc.status ?? { state: "disconnected" as const }
    const colorStyle = getGroupColorStyle(acc.color)
    const waStateLabel = t(`waState.${st.state}` as any)
    const isErrorState = st.state === "error" || st.state === "logged_out"
    const isConnecting = st.state === "connecting"

    return (
      <div
        key={acc.id}
        className={cn(
          compact && "rounded-lg border border-border bg-surface-subtle/50 p-4 space-y-3",
          !compact && "space-y-4"
        )}
      >
        {(compact || effectiveAccounts.length > 1) && (
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 min-w-0">
              <button
                type="button"
                onClick={() => onSelectAccount(selectedAccountId === acc.id ? "all" : acc.id)}
                className={cn(
                  "inline-flex items-center gap-2 rounded-md px-2 py-1 -ml-2 text-sm font-semibold transition-colors min-w-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60",
                  selectedAccountId === acc.id
                    ? "bg-accent text-accent-foreground"
                    : "hover:bg-accent/60"
                )}
                title={t("accounts.focusAccountHint")}
              >
                <span className={cn("h-2.5 w-2.5 rounded-full shrink-0", colorStyle.dot)} />
                <span className="truncate">{acc.name}</span>
              </button>
              {acc.paused && (
                <Badge variant="warning" className="text-[11px] h-5 px-1.5">
                  {t("accounts.pausedBadge")}
                </Badge>
              )}
              {st.state === "connected" ? (
                <Badge variant="success" className="text-[11px] h-5 px-1.5">
                  {t("dashboard.online")}
                </Badge>
              ) : (
                <Badge variant={isErrorState ? "destructive" : "secondary"} className="text-[11px] h-5 px-1.5">
                  {waStateLabel}
                </Badge>
              )}
            </div>

            <div className="flex items-center gap-1 shrink-0">
              <Button
                variant="ghost"
                size="icon-sm"
                disabled={busyAction !== null}
                onClick={() => handleAccountTogglePause(acc)}
                title={acc.paused ? t("accounts.resumeAccount") : t("accounts.pauseAccount")}
                aria-label={acc.paused ? t("accounts.resumeAccount") : t("accounts.pauseAccount")}
              >
                {acc.paused ? <Play className="h-3.5 w-3.5" /> : <Pause className="h-3.5 w-3.5" />}
              </Button>
              <DropdownMenu modal={false}>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="icon-sm" disabled={busyAction !== null} aria-label={t("chats.moreActions")}>
                    <Ellipsis className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-48">
                  <DropdownMenuItem onClick={() => openEditAccount(acc)}>
                    <Pencil className="h-3.5 w-3.5" />
                    {t("accounts.renameAction")}
                  </DropdownMenuItem>
                  {st.state === "connected" ? (
                    <DropdownMenuItem onClick={() => handleAccountRefreshDirectory(acc)}>
                      <RefreshCw className="h-3.5 w-3.5" />
                      {t("dashboard.refreshGroupsContacts")}
                    </DropdownMenuItem>
                  ) : (
                    <DropdownMenuItem onClick={() => handleAccountConnect(acc)}>
                      <QrCode className="h-3.5 w-3.5" />
                      {t("dashboard.connectShowQr")}
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuItem onClick={() => handleAccountResetSession(acc)}>
                    <RotateCcw className="h-3.5 w-3.5" />
                    {t("dashboard.resetWaSession")}
                  </DropdownMenuItem>
                  {st.state === "connected" && (
                    <DropdownMenuItem
                      onClick={() => handleAccountLogout(acc)}
                      className="text-destructive focus:text-destructive"
                    >
                      <LogOut className="h-3.5 w-3.5" />
                      {t("dashboard.unlinkLogout")}
                    </DropdownMenuItem>
                  )}
                  {canRemoveAccount && (
                    <>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        onClick={() => handleAccountDelete(acc)}
                        className="text-destructive focus:text-destructive"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                        {t("accounts.removeAction")}
                      </DropdownMenuItem>
                    </>
                  )}
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>
        )}

        {st.state === "qr_pending" && st.qr_code ? (
          <div className="space-y-3">
            <div className="flex flex-col items-center gap-3 rounded-xl border border-border bg-surface-subtle p-4">
              <div className="rounded-xl border border-border bg-white p-3 shadow-xs dark:border-success-border dark:bg-[#EFF7F2] [&>svg]:block [&>svg]:max-w-full [&>svg]:h-auto">
                <QRCodeSVG
                  value={st.qr_code}
                  size={compact ? 175 : 210}
                  bgColor={qrBg}
                  fgColor={qrFg}
                  marginSize={1}
                />
              </div>
              <div className="text-center text-xs leading-relaxed text-muted-foreground">
                {t("dashboard.qrInstructions")}
              </div>
            </div>
            <div className="flex justify-end">
              <Button
                variant="ghost"
                size="sm"
                onClick={() => handleAccountResetSession(acc)}
                disabled={busyAction !== null}
              >
                <RotateCcw className="h-3.5 w-3.5" /> {t("dashboard.resetSessionQr")}
              </Button>
            </div>
          </div>
        ) : st.state === "connected" ? (
          <div className="space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-success-border bg-success-subtle p-3">
              <div className="flex items-center gap-3 min-w-0">
                <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-primary/10 text-success">
                  <Wifi className="h-4 w-4" />
                </div>
                <div className="min-w-0">
                  <div className="font-semibold text-sm tabular-nums truncate">
                    +{st.phone || acc.phone || "Connected"}
                  </div>
                  <div className="text-xs text-muted-foreground break-words">
                    {st.push_name || acc.push_name || t("dashboard.linkedDeviceFallback")}
                    {st.connected_at
                      ? ` · ${t("dashboard.connectedAgo", {
                          time: formatRelativeTime(st.connected_at, language),
                        })}`
                      : ""}
                  </div>
                </div>
              </div>
              {compact ? (
                <div className="text-xs text-muted-foreground tabular-nums">
                  {t("accounts.chatCountMeta", {
                    chats: formatNumber(acc.chat_count, language),
                    messages: formatNumber(acc.message_count, language),
                  })}
                </div>
              ) : (
                <Badge variant="success" className="shrink-0">
                  {t("dashboard.online")}
                </Badge>
              )}
            </div>

            {!compact && (
              <div className="grid grid-cols-1 sm:flex sm:flex-wrap gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handleAccountRefreshDirectory(acc)}
                  disabled={busyAction !== null}
                >
                  <RefreshCw
                    className={`h-3.5 w-3.5 ${busyAction === `refresh:${acc.id}` ? "animate-spin" : ""}`}
                  />
                  {t("dashboard.refreshGroupsContacts")}
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handleAccountTogglePause(acc)}
                  disabled={busyAction !== null}
                >
                  {acc.paused ? <Play className="h-3.5 w-3.5" /> : <Pause className="h-3.5 w-3.5" />}
                  {acc.paused ? t("accounts.resumeAccount") : t("accounts.pauseAccount")}
                </Button>
                <Button variant="outline" size="sm" asChild>
                  <Link to="/app/ui/whitelist">{t("dashboard.chooseWhitelist")}</Link>
                </Button>
                <Button variant="outline" size="sm" onClick={() => openEditAccount(acc)}>
                  <Pencil className="h-3.5 w-3.5" />
                  {t("accounts.renameAction")}
                </Button>
                <Button
                  variant="destructive"
                  size="sm"
                  onClick={() => handleAccountLogout(acc)}
                  disabled={busyAction !== null}
                >
                  <LogOut className="h-3.5 w-3.5" />
                  {t("dashboard.unlinkLogout")}
                </Button>
              </div>
            )}
          </div>
        ) : (
          <div className="space-y-3">
            <div
              className={
                isErrorState
                  ? "flex items-start gap-3 rounded-lg border border-destructive/35 bg-destructive/5 p-3"
                  : "flex items-start gap-3 rounded-lg border border-dashed border-border p-3"
              }
            >
              {isErrorState ? (
                <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-destructive/10 text-destructive">
                  <AlertCircle className="h-4 w-4" />
                </div>
              ) : isConnecting ? (
                <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-info-subtle text-info">
                  <Loader2 className="h-4 w-4 animate-spin" />
                </div>
              ) : (
                <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-surface-subtle text-muted-foreground">
                  <QrCode className="h-4 w-4" />
                </div>
              )}
              <div className="space-y-1 text-sm min-w-0 flex-1">
                <div className={isErrorState ? "font-medium text-destructive" : "font-medium"}>
                  {t("dashboard.statusLabel", { state: waStateLabel })}
                </div>
                <p
                  className={
                    st.last_error
                      ? "text-xs text-muted-foreground leading-relaxed [overflow-wrap:anywhere] max-h-24 overflow-y-auto pr-1"
                      : "text-xs text-muted-foreground leading-relaxed break-words"
                  }
                >
                  {st.last_error || t("dashboard.connectPrompt")}
                </p>
              </div>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button
                size="sm"
                onClick={() => handleAccountConnect(acc)}
                disabled={busyAction !== null}
                className="flex-auto max-w-full"
              >
                <QrCode className="h-3.5 w-3.5 shrink-0" />
                {busyAction === `connect:${acc.id}`
                  ? t("dashboard.connecting")
                  : t("dashboard.connectShowQr")}
              </Button>
              <Button
                variant="outline"
                size="sm"
                onClick={() => handleAccountResetSession(acc)}
                disabled={busyAction !== null}
                className="flex-auto max-w-full"
              >
                <RotateCcw className="h-3.5 w-3.5 shrink-0" />
                {t("dashboard.resetWaSession")}
              </Button>
            </div>
          </div>
        )}

        <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
          <code className="rounded-md bg-surface-subtle px-1.5 py-0.5 text-[11px]">
            {acc.session_display || (acc.id === "default" ? "data/session.db" : `data/sessions/${acc.id}.db`)}
          </code>
          {!compact && (
            <Link to="/app/ui/privacy" hash="danger-zone" className="text-primary hover:underline">
              {t("dashboard.openResetMenu")}
            </Link>
          )}
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title={t("dashboard.title")}
        description={
          focusedAccount
            ? t("accounts.viewingAccount", { name: focusedAccount.name })
            : effectiveAccounts.length > 1
            ? t("accounts.viewingAllAccounts", { count: effectiveAccounts.length })
            : t("dashboard.subtitle")
        }
        actions={
          <>
            <Button variant="outline" size="sm" onClick={onOpenAddAccount}>
              <Plus className="h-3.5 w-3.5" />
              {t("accounts.addAccountButton")}
            </Button>
            <Button variant="outline" size="sm" onClick={() => void load()} disabled={loading}>
              <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
              {t("common.refresh")}
            </Button>
            <Button size="sm" onClick={handleSyncAll} disabled={busyAction !== null || !anyConnected}>
              <Download className="h-3.5 w-3.5" />
              {t("dashboard.downloadAllOld")}
            </Button>
          </>
        }
      />

      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 p-4 pb-2 sm:p-5 sm:pb-2 gap-2">
            <CardTitle className="font-sans text-xs sm:text-sm font-medium text-muted-foreground">
              {t("dashboard.kpiWhitelisted")}
            </CardTitle>
            <CheckSquare className="h-4 w-4 text-primary shrink-0" />
          </CardHeader>
          <CardContent className="p-4 pt-0 sm:p-5 sm:pt-0">
            <div className="font-brand text-2xl sm:text-3xl font-bold tracking-tight tabular-nums">
              {formatNumber(stats?.allowed_chats ?? 0, language)}
            </div>
            <p className="text-xs text-muted-foreground mt-1 tabular-nums">
              {t("dashboard.kpiFromDiscovered", {
                count: formatNumber(stats?.discovered_chats ?? 0, language),
              })}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 p-4 pb-2 sm:p-5 sm:pb-2 gap-2">
            <CardTitle className="font-sans text-xs sm:text-sm font-medium text-muted-foreground">
              {t("dashboard.kpiIndexedMessages")}
            </CardTitle>
            <MessageSquare className="h-4 w-4 text-primary shrink-0" />
          </CardHeader>
          <CardContent className="p-4 pt-0 sm:p-5 sm:pt-0">
            <div className="font-brand text-2xl sm:text-3xl font-bold tracking-tight tabular-nums">
              {formatNumber(stats?.readable_messages ?? 0, language)}
            </div>
            <p className="text-xs text-muted-foreground mt-1 tabular-nums">
              {t("dashboard.kpiTotalStored", {
                count: formatNumber(stats?.total_messages ?? 0, language),
              })}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 p-4 pb-2 sm:p-5 sm:pb-2 gap-2">
            <CardTitle className="font-sans text-xs sm:text-sm font-medium text-muted-foreground">
              {t("dashboard.kpiMcpCalls24h")}
            </CardTitle>
            <Activity className="h-4 w-4 text-primary shrink-0" />
          </CardHeader>
          <CardContent className="p-4 pt-0 sm:p-5 sm:pt-0">
            <div className="font-brand text-2xl sm:text-3xl font-bold tracking-tight tabular-nums">
              {formatNumber(overview?.audit_summary?.last_24h ?? 0, language)}
            </div>
            <p className="text-xs text-muted-foreground mt-1 tabular-nums">
              {t("dashboard.kpiTotalAuditLog", {
                count: formatNumber(stats?.audit_entries ?? 0, language),
              })}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 p-4 pb-2 sm:p-5 sm:pb-2 gap-2">
            <CardTitle className="font-sans text-xs sm:text-sm font-medium text-muted-foreground">
              {t("dashboard.kpiActiveTokens")}
            </CardTitle>
            <KeyRound className="h-4 w-4 text-primary shrink-0" />
          </CardHeader>
          <CardContent className="p-4 pt-0 sm:p-5 sm:pt-0">
            <div className="font-brand text-2xl sm:text-3xl font-bold tracking-tight tabular-nums">
              {formatNumber(stats?.active_tokens ?? 0, language)}
            </div>
            <p className="text-xs text-muted-foreground mt-1">
              <Link to="/app/ui/mcp" className="text-primary hover:underline">
                {t("dashboard.kpiManageTokens")}
              </Link>
            </p>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-4 lg:grid-cols-12">
        <Card className="lg:col-span-5 min-w-0 overflow-hidden">
          <CardHeader className="flex flex-col gap-2 space-y-0 sm:flex-row sm:items-start sm:justify-between sm:gap-3">
            <div className="min-w-0">
              <CardTitle className="flex items-start gap-2">
                <Smartphone className="h-4 w-4 text-primary shrink-0 mt-0.5" />
                <span>
                  {effectiveAccounts.length > 1 && !focusedAccount
                    ? t("accounts.waAccountsCardTitle", { count: effectiveAccounts.length })
                    : t("dashboard.waCardTitle")}
                </span>
              </CardTitle>
              <CardDescription className="mt-1">
                {effectiveAccounts.length > 1 && !focusedAccount
                  ? t("accounts.waAccountsCardDesc")
                  : `${language === "en" ? "Isolated local session" : "Sesi lokal terisolasi"} · strictly read-only.`}
              </CardDescription>
            </div>
            <div className="flex items-center gap-1 shrink-0 self-start">
              <Button variant="ghost" size="sm" onClick={openLogs}>
                <ScrollText className="h-3.5 w-3.5" /> {t("dashboard.viewLogs")}
              </Button>
            </div>
          </CardHeader>
          <CardContent className="space-y-3">
            {visibleAccounts.map((acc) => renderAccountBlock(acc, !isSingleView))}
          </CardContent>
        </Card>

        <Card className="lg:col-span-7 min-w-0">
          <CardHeader>
            <CardTitle>{t("dashboard.chartTitle")}</CardTitle>
            <CardDescription>{t("dashboard.chartDesc")}</CardDescription>
          </CardHeader>
          <CardContent className="h-56 sm:h-64">
            {dailyData.length === 0 ? (
              <EmptyState
                icon={Activity}
                description={t("dashboard.chartEmpty")}
                compact
                className="h-full"
              />
            ) : (
              <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={dailyData}>
                  <defs>
                    <linearGradient id="mcpArea" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="5%" stopColor="hsl(var(--primary))" stopOpacity={0.35} />
                      <stop offset="95%" stopColor="hsl(var(--primary))" stopOpacity={0} />
                    </linearGradient>
                  </defs>
                  <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
                  <XAxis dataKey="date" tick={{ fontSize: 11 }} className="text-muted-foreground" />
                  <YAxis allowDecimals={false} tick={{ fontSize: 11 }} />
                  <RechartsTooltip
                    contentStyle={{
                      backgroundColor: "hsl(var(--card))",
                      borderColor: "hsl(var(--border))",
                      borderRadius: "8px",
                    }}
                  />
                  <Area
                    type="monotone"
                    dataKey="count"
                    stroke="hsl(var(--primary))"
                    fillOpacity={1}
                    fill="url(#mcpArea)"
                  />
                </AreaChart>
              </ResponsiveContainer>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader className="flex flex-col gap-2 space-y-0 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle>{t("dashboard.syncHistoryTitle")}</CardTitle>
            <CardDescription>{t("dashboard.syncHistoryDesc")}</CardDescription>
          </div>
          <Button variant="ghost" size="sm" className="self-start sm:self-auto" asChild>
            <Link to="/app/ui/whitelist">{t("dashboard.manageInWhitelist")}</Link>
          </Button>
        </CardHeader>
        <CardContent>
          {jobs.length === 0 ? (
            <EmptyState
              icon={History}
              compact
              description={
                <>
                  {t("dashboard.syncHistoryEmptyBefore")}
                  <Link to="/app/ui/whitelist" className="font-medium text-primary hover:underline">
                    {t("dashboard.syncHistoryEmptyLink")}
                  </Link>
                  {t("dashboard.syncHistoryEmptyAfter")}
                </>
              }
            />
          ) : (
            <div className="space-y-3">
              {jobs.slice(0, 8).map((job) => {
                const pct =
                  job.requested_chunks > 0
                    ? Math.min(100, Math.round((job.completed_chunks / job.requested_chunks) * 100))
                    : 0
                const jobAccount = accountMap.get(job.account_id || "default")
                return (
                  <div key={job.id} className="rounded-lg border border-border bg-surface-subtle/40 p-3 space-y-2">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-2 min-w-0">
                        <span className="font-medium text-sm break-words">
                          {job.chat_label || job.chat_jid}
                        </span>
                        {effectiveAccounts.length > 1 && jobAccount && (
                          <span
                            className={cn(
                              "inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium leading-none",
                              getGroupColorStyle(jobAccount.color).pill
                            )}
                          >
                            <span
                              className={cn(
                                "h-1.5 w-1.5 rounded-full",
                                getGroupColorStyle(jobAccount.color).dot
                              )}
                            />
                            {jobAccount.name}
                          </span>
                        )}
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
                      </div>
                      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground tabular-nums">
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
                        {(job.status === "running" || job.status === "queued") && (
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-7 px-2 text-destructive hover:text-destructive"
                            onClick={() => handleCancelJob(job.id)}
                          >
                            <XCircle className="h-3.5 w-3.5" /> {t("dashboard.cancelJob")}
                          </Button>
                        )}
                      </div>
                    </div>
                    {(job.status === "running" || job.status === "queued") && <Progress value={pct} />}
                    {job.error_msg && <div className="text-xs text-destructive break-words">{job.error_msg}</div>}
                  </div>
                )
              })}
            </div>
          )}
        </CardContent>
      </Card>

      <Dialog open={editingAccount !== null} onOpenChange={(o) => !o && setEditingAccount(null)}>
        <DialogContent className="max-w-sm">
          <DialogHeader>
            <DialogTitle>{t("accounts.renameTitle")}</DialogTitle>
            <DialogDescription>{t("accounts.renameDesc")}</DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="edit-account-name">{t("accounts.nameLabel")}</Label>
              <Input
                id="edit-account-name"
                value={editName}
                onChange={(e) => setEditName(e.target.value)}
                maxLength={64}
              />
            </div>
            <div className="space-y-1.5">
              <Label>{t("accounts.colorLabel")}</Label>
              <ColorSwatchPicker value={editColor} onChange={setEditColor} />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditingAccount(null)} disabled={savingEdit}>
              {t("common.cancel")}
            </Button>
            <Button onClick={handleSaveEdit} disabled={savingEdit || !editName.trim()}>
              {t("common.save")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={logsOpen} onOpenChange={setLogsOpen}>
        <DialogContent className="max-w-3xl">
          <DialogHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between text-left">
            <div>
              <DialogTitle>{t("dashboard.logsDialogTitle")}</DialogTitle>
              <DialogDescription>{t("dashboard.logsDialogDesc")}</DialogDescription>
            </div>
            <Button
              variant="outline"
              size="sm"
              className="self-start sm:self-auto"
              onClick={loadLogs}
              disabled={loadingLogs}
            >
              <RefreshCw className={`h-3.5 w-3.5 ${loadingLogs ? "animate-spin" : ""}`} />{" "}
              {t("common.refresh")}
            </Button>
          </DialogHeader>
          <div className="max-h-[420px] overflow-y-auto rounded-lg border border-border bg-surface-subtle p-4 font-mono text-xs space-y-1.5">
            {logs.length === 0 ? (
              <EmptyState icon={ScrollText} description={t("dashboard.logsEmpty")} compact />
            ) : (
              logs.map((entry, idx) => (
                <div key={idx} className="border-b border-border-subtle pb-1.5 last:border-0 break-all">
                  <span className="text-muted-foreground tabular-nums">
                    [{formatUnixDate(entry.ts, language)}]
                  </span>{" "}
                  <span
                    className={
                      entry.level === "ERROR"
                        ? "text-destructive font-semibold"
                        : entry.level === "WARN"
                        ? "text-warning font-semibold"
                        : "text-primary font-semibold"
                    }
                  >
                    {entry.level}
                  </span>{" "}
                  <span>{entry.msg}</span>
                  {entry.attrs && Object.keys(entry.attrs).length > 0 && (
                    <span className="text-muted-foreground">
                      {" "}
                      {Object.entries(entry.attrs)
                        .map(([k, v]) => `${k}=${v}`)
                        .join(" ")}
                    </span>
                  )}
                </div>
              ))
            )}
          </div>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={pendingConfirm !== null}
        onOpenChange={(open) => {
          if (!open && busyAction === null) setPendingConfirm(null)
        }}
        title={pendingConfirm?.title ?? ""}
        description={pendingConfirm?.description ?? ""}
        confirmLabel={pendingConfirm?.confirmLabel ?? t("common.confirm")}
        cancelLabel={t("common.cancel")}
        destructive={pendingConfirm?.destructive}
        busy={busyAction !== null}
        onConfirm={() => pendingConfirm?.onConfirm()}
      />
    </div>
  )
}
