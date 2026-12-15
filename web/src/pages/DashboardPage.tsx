import { useEffect, useState } from "react"
import { Link } from "react-router-dom"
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
import { api, LogEntry, OverviewResponse, SyncJob, WAStatus } from "@/lib/api"
import { formatRelativeTime, formatUnixDate } from "@/lib/utils"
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
      toast.error(err.message || "Gagal memuat overview")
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
      toast.success("Menghubungkan ke WhatsApp…")
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setBusyAction(null)
    }
  }

  const handleLogout = async () => {
    if (!confirm("Putuskan perangkat tertaut WhatsApp? Anda perlu scan QR ulang nanti.")) return
    setBusyAction("logout")
    try {
      const st = await api.waLogout()
      onWAStatusUpdated(st)
      toast.success("Perangkat WhatsApp berhasil diputus")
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
      toast.success(`Direktori diperbarui (${res.updated} chat ditemukan)`)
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
      toast.success(`Sync all dimulai untuk ${res.count} chat whitelisted`)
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
      toast.info("Permintaan pembatalan dikirim")
      load()
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleResetSession = async () => {
    if (!confirm("Reset sesi WhatsApp (hapus session.db) dan buat QR baru? Pesan & whitelist tetap aman.")) {
      return
    }
    setBusyAction("reset_session")
    try {
      const res = await api.resetSession()
      onWAStatusUpdated(res.wa_status)
      toast.success("Sesi WhatsApp di-reset; menunggu QR baru…")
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

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Dashboard</h1>
          <p className="text-sm text-muted-foreground">
            Monitor koneksi WhatsApp, indeks pesan lokal, dan aktivitas MCP secara real-time.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" onClick={load} disabled={loading}>
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
            Refresh
          </Button>
          <Button
            size="sm"
            onClick={handleSyncAll}
            disabled={busyAction !== null || waStatus.state !== "connected"}
          >
            <Download className="h-3.5 w-3.5" />
            Download All Old Chats
          </Button>
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Whitelisted Chats</CardTitle>
            <CheckSquare className="h-4 w-4 text-primary" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats?.allowed_chats ?? 0}</div>
            <p className="text-xs text-muted-foreground mt-1">
              dari {stats?.discovered_chats ?? 0} chat terdeteksi
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Indexed Messages</CardTitle>
            <MessageSquare className="h-4 w-4 text-primary" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">
              {(stats?.readable_messages ?? 0).toLocaleString("id-ID")}
            </div>
            <p className="text-xs text-muted-foreground mt-1">
              Total tersimpan: {(stats?.total_messages ?? 0).toLocaleString("id-ID")}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">MCP / API Calls (24j)</CardTitle>
            <ShieldCheck className="h-4 w-4 text-primary" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{overview?.audit_summary?.last_24h ?? 0}</div>
            <p className="text-xs text-muted-foreground mt-1">
              Total audit log: {stats?.audit_entries ?? 0}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Active Tokens</CardTitle>
            <KeyRound className="h-4 w-4 text-primary" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats?.active_tokens ?? 0}</div>
            <p className="text-xs text-muted-foreground mt-1">
              <Link to="/ui/mcp" className="text-primary hover:underline">
                Kelola token & config →
              </Link>
            </p>
          </CardContent>
        </Card>
      </div>

      {/* WA Connection + MCP Chart */}
      <div className="grid gap-6 lg:grid-cols-12">
        <Card className="lg:col-span-5">
          <CardHeader className="flex flex-row items-start justify-between gap-2">
            <div>
              <CardTitle className="flex items-center gap-2 text-base">
                <Smartphone className="h-4 w-4 text-primary" />
                Koneksi WhatsApp (Linked Device)
              </CardTitle>
              <CardDescription className="mt-1">
                Sesi lokal <code>data/session.db</code> · strictly read-only.
              </CardDescription>
            </div>
            <Button variant="ghost" size="sm" className="h-8 text-xs shrink-0" onClick={openLogs}>
              <ScrollText className="h-3.5 w-3.5" /> Lihat Log
            </Button>
          </CardHeader>
          <CardContent className="space-y-4">
            {waStatus.state === "qr_pending" && waStatus.qr_code ? (
              <div className="space-y-3">
                <div className="flex flex-col items-center gap-3 rounded-lg border bg-white p-5 text-zinc-900">
                  <QRCodeSVG value={waStatus.qr_code} size={210} includeMargin />
                  <div className="text-center text-xs text-zinc-600">
                    Buka WhatsApp di HP → <strong>Perangkat Tertaut</strong> → <strong>Tautkan Perangkat</strong>
                  </div>
                </div>
                <div className="flex justify-end">
                  <Button variant="ghost" size="sm" onClick={handleResetSession} disabled={busyAction !== null}>
                    <RotateCcw className="h-3.5 w-3.5" /> Reset Sesi / QR Baru
                  </Button>
                </div>
              </div>
            ) : waStatus.state === "connected" ? (
              <div className="space-y-4">
                <div className="flex items-center justify-between rounded-lg border bg-emerald-500/10 p-4">
                  <div className="flex items-center gap-3">
                    <div className="flex h-10 w-10 items-center justify-center rounded-full bg-emerald-500/20 text-emerald-500">
                      <Wifi className="h-5 w-5" />
                    </div>
                    <div>
                      <div className="font-semibold">+{waStatus.phone || "Connected"}</div>
                      <div className="text-xs text-muted-foreground">
                        {waStatus.push_name || "WhatsApp Linked Device"} · Terhubung{" "}
                        {formatRelativeTime(waStatus.connected_at)}
                      </div>
                    </div>
                  </div>
                  <Badge variant="success">Online</Badge>
                </div>

                <div className="flex flex-wrap gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={handleRefreshDirectory}
                    disabled={busyAction !== null}
                  >
                    <RefreshCw className={`h-3.5 w-3.5 ${busyAction === "refresh" ? "animate-spin" : ""}`} />
                    Refresh Grup & Kontak
                  </Button>
                  <Button variant="outline" size="sm" asChild>
                    <Link to="/ui/whitelist">Pilih Whitelist →</Link>
                  </Button>
                  <Button variant="outline" size="sm" asChild>
                    <Link to="/ui/privacy#danger-zone">Ganti Akun / Reset</Link>
                  </Button>
                  <Button
                    variant="destructive"
                    size="sm"
                    onClick={handleLogout}
                    disabled={busyAction !== null}
                  >
                    <LogOut className="h-3.5 w-3.5" />
                    Unlink / Logout
                  </Button>
                </div>
              </div>
            ) : (
              <div className="space-y-4">
                <div className="flex items-start gap-3 rounded-lg border border-dashed p-4">
                  <QrCode className="h-8 w-8 text-muted-foreground shrink-0 mt-0.5" />
                  <div className="space-y-1 text-sm min-w-0">
                    <div className="font-medium capitalize">Status: {waStatus.state.replace("_", " ")}</div>
                    <p className="text-xs text-muted-foreground break-words">
                      {waStatus.last_error || "Klik tombol di bawah untuk menghubungkan atau memunculkan QR Code baru."}
                    </p>
                  </div>
                </div>
                <div className="flex flex-wrap gap-2">
                  <Button onClick={handleConnect} disabled={busyAction !== null} className="flex-1">
                    <QrCode className="h-4 w-4" />
                    {busyAction === "connect" ? "Menghubungkan…" : "Connect / Munculkan QR"}
                  </Button>
                  <Button variant="outline" onClick={handleResetSession} disabled={busyAction !== null}>
                    <RotateCcw className="h-4 w-4" />
                    Reset Sesi WA
                  </Button>
                </div>
                <div className="text-xs text-muted-foreground text-right">
                  Mau ganti nomor / hapus DB?{" "}
                  <Link to="/ui/privacy#danger-zone" className="text-primary hover:underline">
                    Buka Menu Reset →
                  </Link>
                </div>
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="lg:col-span-7">
          <CardHeader>
            <CardTitle className="text-base">Aktivitas Query MCP & API (14 Hari Terakhir)</CardTitle>
            <CardDescription>
              Hanya mencatat jumlah akses & endpoint — tidak pernah menyimpan isi pesan.
            </CardDescription>
          </CardHeader>
          <CardContent className="h-64">
            {dailyData.length === 0 ? (
              <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
                Belum ada panggilan MCP / API dalam 14 hari terakhir.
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

      {/* Sync Jobs */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <div>
            <CardTitle className="text-base">Riwayat Penarikan Old Chat (On-Demand Backfill)</CardTitle>
            <CardDescription>
              Progress sinkronisasi pesan lama dari HP utama per chat whitelisted.
            </CardDescription>
          </div>
          <Button variant="ghost" size="sm" asChild>
            <Link to="/ui/whitelist">Kelola di Whitelist →</Link>
          </Button>
        </CardHeader>
        <CardContent>
          {jobs.length === 0 ? (
            <div className="py-6 text-center text-sm text-muted-foreground">
              Belum ada sync job. Buka halaman <Link to="/ui/whitelist" className="text-primary underline">Whitelist & Sync</Link> untuk menarik chat lama.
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
                      <div className="flex items-center gap-2">
                        <span className="font-medium text-sm">{job.chat_label || job.chat_jid}</span>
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
                          {job.status}
                        </Badge>
                      </div>
                      <div className="flex items-center gap-3 text-xs text-muted-foreground">
                        <span>+{job.messages_added} pesan</span>
                        <span>
                          Chunk {job.completed_chunks}/{job.requested_chunks}
                        </span>
                        {job.oldest_ts ? <span>Tertua: {formatUnixDate(job.oldest_ts)}</span> : null}
                        {(job.status === "running" || job.status === "queued") && (
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-6 px-2 text-destructive"
                            onClick={() => handleCancelJob(job.id)}
                          >
                            <XCircle className="h-3.5 w-3.5" /> Batal
                          </Button>
                        )}
                      </div>
                    </div>
                    {(job.status === "running" || job.status === "queued") && <Progress value={pct} />}
                    {job.error_msg && <div className="text-xs text-destructive">{job.error_msg}</div>}
                  </div>
                )
              })}
            </div>
          )}
        </CardContent>
      </Card>

      {/* Diagnostic Logs Dialog */}
      <Dialog open={logsOpen} onOpenChange={setLogsOpen}>
        <DialogContent className="max-w-3xl">
          <DialogHeader className="flex flex-row items-center justify-between pr-8">
            <div>
              <DialogTitle>Log Diagnostik Service (Live)</DialogTitle>
              <DialogDescription>
                Menampilkan 120 baris log terbaru tanpa isi pesan WhatsApp.
              </DialogDescription>
            </div>
            <Button variant="outline" size="sm" onClick={loadLogs} disabled={loadingLogs}>
              <RefreshCw className={`h-3.5 w-3.5 ${loadingLogs ? "animate-spin" : ""}`} /> Refresh
            </Button>
          </DialogHeader>
          <div className="max-h-[420px] overflow-y-auto rounded-md border bg-muted/40 p-3 font-mono text-xs space-y-1.5">
            {logs.length === 0 ? (
              <div className="text-center text-muted-foreground py-6">Belum ada log tercatat.</div>
            ) : (
              logs.map((entry, idx) => (
                <div key={idx} className="border-b border-border/50 pb-1 last:border-0 break-all">
                  <span className="text-muted-foreground">[{formatUnixDate(entry.ts)}]</span>{" "}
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
