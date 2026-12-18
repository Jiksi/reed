import { useEffect, useState } from "react"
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
  AlertCircle,
  CheckSquare,
  Download,
  KeyRound,
  LogOut,
  MessageSquare,
  QrCode,
  RefreshCw,
  RotateCcw,
  ScrollText,
  ShieldCheck,
  Smartphone,
  Wifi,
  XCircle,
} from "lucide-react"
import { toast } from "sonner"
import { api, type LogEntry, type OverviewResponse, type SyncJob, type WAStatus } from "@/lib/api"
import { formatNumber, formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { useTheme } from "@/components/ThemeProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Progress } from "@/components/ui/progress"

interface DashboardPageProps {
  waStatus: WAStatus
  syncJobs: SyncJob[]
  onJobsUpdated: (jobs: SyncJob[]) => void
  onWAStatusUpdated: (status: WAStatus) => void
}

export function DashboardPage({
  waStatus,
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

  const load = async () => {
    try {
      const res = await api.overview()
      setOverview(res)
      onWAStatusUpdated(res.wa_status)
      onJobsUpdated(res.recent_jobs)
    } catch (err: any) {
      toast.error(err.message || t("dashboard.loadError"))
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const handleConnect = async () => {
    setBusyAction("connect")
    try {
      const st = await api.waConnect()
      onWAStatusUpdated(st)
      toast.success(t("dashboard.connectToast"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
    }
  }

  const handleLogout = async () => {
    if (!confirm(t("dashboard.logoutConfirm"))) return
    setBusyAction("logout")
    try {
      const st = await api.waLogout()
      onWAStatusUpdated(st)
      toast.success(t("dashboard.logoutSuccess"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
    }
  }

  const handleRefreshDirectory = async () => {
    setBusyAction("refresh")
    try {
      const res = await api.waRefreshDirectory()
      toast.success(t("dashboard.refreshDirSuccess", { count: res.updated }))
      load()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
    }
  }

  const handleSyncAll = async () => {
    setBusyAction("sync_all")
    try {
      const res = await api.syncAll(10)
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
      load()
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleResetSession = async () => {
    if (!confirm(t("dashboard.resetSessionConfirm"))) {
      return
    }
    setBusyAction("reset_session")
    try {
      const res = await api.resetSession()
      onWAStatusUpdated(res.wa_status)
      toast.success(t("dashboard.resetSessionSuccess"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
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
    loadLogs()
  }

  const stats = overview?.stats
  const jobs = syncJobs.length > 0 ? syncJobs : overview?.recent_jobs ?? []
  const dailyData = overview?.audit_summary?.daily ?? []
  const waStateLabel = t(`waState.${waStatus.state}` as any)
  const isErrorState = waStatus.state === "error" || waStatus.state === "logged_out"
  const isConnecting = waStatus.state === "connecting"

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-end gap-2">
        <Button variant="outline" size="sm" onClick={load} disabled={loading}>
          <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
          {t("common.refresh")}
        </Button>
        <Button
          size="sm"
          onClick={handleSyncAll}
          disabled={busyAction !== null || waStatus.state !== "connected"}
        >
          <Download className="h-3.5 w-3.5" />
          {t("dashboard.downloadAllOld")}
        </Button>
      </div>

      <div className="grid gap-3 sm:gap-4 grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 p-3.5 sm:p-5 pb-1.5 sm:pb-2 gap-2">
            <CardTitle className="text-xs sm:text-sm font-medium text-muted-foreground">
              {t("dashboard.kpiWhitelisted")}
            </CardTitle>
            <CheckSquare className="h-4 w-4 text-primary shrink-0" />
          </CardHeader>
          <CardContent className="p-3.5 sm:p-5 pt-0">
            <div className="text-xl sm:text-2xl font-bold">
              {formatNumber(stats?.allowed_chats ?? 0, language)}
            </div>
            <p className="text-xs text-muted-foreground mt-1">
              {t("dashboard.kpiFromDiscovered", {
                count: formatNumber(stats?.discovered_chats ?? 0, language),
              })}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 p-3.5 sm:p-5 pb-1.5 sm:pb-2 gap-2">
            <CardTitle className="text-xs sm:text-sm font-medium text-muted-foreground">
              {t("dashboard.kpiIndexedMessages")}
            </CardTitle>
            <MessageSquare className="h-4 w-4 text-primary shrink-0" />
          </CardHeader>
          <CardContent className="p-3.5 sm:p-5 pt-0">
            <div className="text-xl sm:text-2xl font-bold">
              {formatNumber(stats?.readable_messages ?? 0, language)}
            </div>
            <p className="text-xs text-muted-foreground mt-1">
              {t("dashboard.kpiTotalStored", {
                count: formatNumber(stats?.total_messages ?? 0, language),
              })}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 p-3.5 sm:p-5 pb-1.5 sm:pb-2 gap-2">
            <CardTitle className="text-xs sm:text-sm font-medium text-muted-foreground">
              {t("dashboard.kpiMcpCalls24h")}
            </CardTitle>
            <ShieldCheck className="h-4 w-4 text-primary shrink-0" />
          </CardHeader>
          <CardContent className="p-3.5 sm:p-5 pt-0">
            <div className="text-xl sm:text-2xl font-bold">
              {formatNumber(overview?.audit_summary?.last_24h ?? 0, language)}
            </div>
            <p className="text-xs text-muted-foreground mt-1">
              {t("dashboard.kpiTotalAuditLog", {
                count: formatNumber(stats?.audit_entries ?? 0, language),
              })}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 p-3.5 sm:p-5 pb-1.5 sm:pb-2 gap-2">
            <CardTitle className="text-xs sm:text-sm font-medium text-muted-foreground">
              {t("dashboard.kpiActiveTokens")}
            </CardTitle>
            <KeyRound className="h-4 w-4 text-primary shrink-0" />
          </CardHeader>
          <CardContent className="p-3.5 sm:p-5 pt-0">
            <div className="text-xl sm:text-2xl font-bold">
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

      <div className="grid gap-6 lg:grid-cols-12">
        <Card className="lg:col-span-5 min-w-0 overflow-hidden">
          <CardHeader className="flex flex-col gap-2 space-y-0 sm:flex-row sm:items-start sm:justify-between sm:gap-3">
            <div className="min-w-0">
              <CardTitle className="flex items-start gap-2 text-base leading-snug">
                <Smartphone className="h-4 w-4 text-primary shrink-0 mt-0.5" />
                <span>{t("dashboard.waCardTitle")}</span>
              </CardTitle>
              <CardDescription className="mt-1 leading-relaxed">
                {language === "en" ? "Local session " : "Sesi lokal "}
                <code>data/session.db</code> · strictly read-only.
              </CardDescription>
            </div>
            <Button variant="ghost" size="sm" className="h-7 px-2.5 text-xs shrink-0 self-start" onClick={openLogs}>
              <ScrollText className="h-3.5 w-3.5" /> {t("dashboard.viewLogs")}
            </Button>
          </CardHeader>
          <CardContent className="space-y-4">
            {waStatus.state === "qr_pending" && waStatus.qr_code ? (
              <div className="space-y-3">
                <div className="flex flex-col items-center gap-3 rounded-xl border border-border bg-muted/40 p-4 sm:p-5 dark:border-[#8CF5BE]/15 dark:bg-[#0B1E1A]/75">
                  <div className="rounded-xl border border-border/80 bg-white p-2.5 shadow-xs dark:border-[#8CF5BE]/25 dark:bg-[#EFF7F2] dark:shadow-lg dark:shadow-black/30 [&>svg]:block [&>svg]:max-w-full [&>svg]:h-auto">
                    <QRCodeSVG
                      value={waStatus.qr_code}
                      size={210}
                      bgColor={qrBg}
                      fgColor={qrFg}
                      marginSize={1}
                    />
                  </div>
                  <div className="text-center text-xs text-muted-foreground">
                    {t("dashboard.qrInstructions")}
                  </div>
                </div>
                <div className="flex justify-end">
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={handleResetSession}
                    disabled={busyAction !== null}
                  >
                    <RotateCcw className="h-3.5 w-3.5" /> {t("dashboard.resetSessionQr")}
                  </Button>
                </div>
              </div>
            ) : waStatus.state === "connected" ? (
              <div className="space-y-4">
                <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-[#103D33]/15 bg-[#8CF5BE]/20 p-3.5 sm:p-4 dark:border-[#8CF5BE]/20 dark:bg-[#103D33]/60">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[#103D33]/10 text-[#103D33] dark:bg-[#8CF5BE]/20 dark:text-[#8CF5BE]">
                      <Wifi className="h-5 w-5" />
                    </div>
                    <div className="min-w-0">
                      <div className="font-semibold truncate">+{waStatus.phone || "Connected"}</div>
                      <div className="text-xs text-muted-foreground break-words">
                        {waStatus.push_name || t("dashboard.linkedDeviceFallback")} ·{" "}
                        {t("dashboard.connectedAgo", {
                          time: formatRelativeTime(waStatus.connected_at, language),
                        })}
                      </div>
                    </div>
                  </div>
                  <Badge variant="success" className="shrink-0">{t("dashboard.online")}</Badge>
                </div>

                <div className="grid grid-cols-1 sm:flex sm:flex-wrap gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={handleRefreshDirectory}
                    disabled={busyAction !== null}
                  >
                    <RefreshCw
                      className={`h-3.5 w-3.5 ${busyAction === "refresh" ? "animate-spin" : ""}`}
                    />
                    {t("dashboard.refreshGroupsContacts")}
                  </Button>
                  <Button variant="outline" size="sm" asChild>
                    <Link to="/app/ui/whitelist">{t("dashboard.chooseWhitelist")}</Link>
                  </Button>
                  <Button variant="outline" size="sm" asChild>
                    <Link to="/app/ui/privacy" hash="danger-zone">{t("dashboard.switchAccountReset")}</Link>
                  </Button>
                  <Button
                    variant="destructive"
                    size="sm"
                    onClick={handleLogout}
                    disabled={busyAction !== null}
                  >
                    <LogOut className="h-3.5 w-3.5" />
                    {t("dashboard.unlinkLogout")}
                  </Button>
                </div>
              </div>
            ) : (
              <div className="space-y-4">
                <div
                  className={
                    isErrorState
                      ? "flex items-start gap-3 rounded-lg border border-destructive/30 bg-destructive/5 p-3.5 sm:p-4"
                      : "flex items-start gap-3 rounded-lg border border-dashed p-3.5 sm:p-4"
                  }
                >
                  {isErrorState ? (
                    <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-destructive/10 text-destructive">
                      <AlertCircle className="h-4 w-4" />
                    </div>
                  ) : isConnecting ? (
                    <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-sky-500/10 text-sky-600 dark:text-sky-400">
                      <RefreshCw className="h-4 w-4 animate-spin" />
                    </div>
                  ) : (
                    <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground">
                      <QrCode className="h-4 w-4" />
                    </div>
                  )}
                  <div className="space-y-1 text-sm min-w-0 flex-1">
                    <div className={isErrorState ? "font-medium text-destructive" : "font-medium"}>
                      {t("dashboard.statusLabel", { state: waStateLabel })}
                    </div>
                    <p
                      className={
                        waStatus.last_error
                          ? "text-xs text-muted-foreground leading-relaxed [overflow-wrap:anywhere] max-h-28 overflow-y-auto pr-1"
                          : "text-xs text-muted-foreground leading-relaxed break-words"
                      }
                    >
                      {waStatus.last_error || t("dashboard.connectPrompt")}
                    </p>
                  </div>
                </div>
                <div className="flex flex-wrap gap-2">
                  <Button
                    onClick={handleConnect}
                    disabled={busyAction !== null}
                    className="flex-auto max-w-full"
                  >
                    <QrCode className="h-4 w-4 shrink-0" />
                    {busyAction === "connect"
                      ? t("dashboard.connecting")
                      : t("dashboard.connectShowQr")}
                  </Button>
                  <Button
                    variant="outline"
                    onClick={handleResetSession}
                    disabled={busyAction !== null}
                    className="flex-auto max-w-full"
                  >
                    <RotateCcw className="h-4 w-4 shrink-0" />
                    {t("dashboard.resetWaSession")}
                  </Button>
                </div>
                <div className="text-xs text-muted-foreground text-left sm:text-right">
                  {t("dashboard.switchNumberHint")}{" "}
                  <Link
                    to="/app/ui/privacy"
                    hash="danger-zone"
                    className="text-primary hover:underline whitespace-nowrap"
                  >
                    {t("dashboard.openResetMenu")}
                  </Link>
                </div>
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="lg:col-span-7 min-w-0">
          <CardHeader>
            <CardTitle className="text-base">{t("dashboard.chartTitle")}</CardTitle>
            <CardDescription>{t("dashboard.chartDesc")}</CardDescription>
          </CardHeader>
          <CardContent className="h-56 sm:h-64">
            {dailyData.length === 0 ? (
              <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
                {t("dashboard.chartEmpty")}
              </div>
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
            <CardTitle className="text-base">{t("dashboard.syncHistoryTitle")}</CardTitle>
            <CardDescription>{t("dashboard.syncHistoryDesc")}</CardDescription>
          </div>
          <Button variant="ghost" size="sm" className="self-start sm:self-auto" asChild>
            <Link to="/app/ui/whitelist">{t("dashboard.manageInWhitelist")}</Link>
          </Button>
        </CardHeader>
        <CardContent>
          {jobs.length === 0 ? (
            <div className="py-6 text-center text-sm text-muted-foreground">
              {t("dashboard.syncHistoryEmptyBefore")}
              <Link to="/app/ui/whitelist" className="text-primary underline">
                {t("dashboard.syncHistoryEmptyLink")}
              </Link>
              {t("dashboard.syncHistoryEmptyAfter")}
            </div>
          ) : (
            <div className="space-y-3">
              {jobs.slice(0, 8).map((job) => {
                const pct =
                  job.requested_chunks > 0
                    ? Math.min(100, Math.round((job.completed_chunks / job.requested_chunks) * 100))
                    : 0
                return (
                  <div key={job.id} className="rounded-lg border p-3 space-y-2">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-2 min-w-0">
                        <span className="font-medium text-sm break-words">{job.chat_label || job.chat_jid}</span>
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
                      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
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
                            className="h-6 px-2 text-destructive"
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

      <Dialog open={logsOpen} onOpenChange={setLogsOpen}>
        <DialogContent className="max-w-3xl">
          <DialogHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between pr-8 text-left">
            <div>
              <DialogTitle>{t("dashboard.logsDialogTitle")}</DialogTitle>
              <DialogDescription>{t("dashboard.logsDialogDesc")}</DialogDescription>
            </div>
            <Button variant="outline" size="sm" className="self-start sm:self-auto" onClick={loadLogs} disabled={loadingLogs}>
              <RefreshCw className={`h-3.5 w-3.5 ${loadingLogs ? "animate-spin" : ""}`} />{" "}
              {t("common.refresh")}
            </Button>
          </DialogHeader>
          <div className="max-h-[420px] overflow-y-auto rounded-md border bg-muted/40 p-3 font-mono text-xs space-y-1.5">
            {logs.length === 0 ? (
              <div className="text-center text-muted-foreground py-6">
                {t("dashboard.logsEmpty")}
              </div>
            ) : (
              logs.map((entry, idx) => (
                <div key={idx} className="border-b border-border/50 pb-1 last:border-0 break-all">
                  <span className="text-muted-foreground">
                    [{formatUnixDate(entry.ts, language)}]
                  </span>{" "}
                  <span
                    className={
                      entry.level === "ERROR"
                        ? "text-destructive font-semibold"
                        : entry.level === "WARN"
                        ? "text-amber-500 font-semibold"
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
    </div>
  )
}
