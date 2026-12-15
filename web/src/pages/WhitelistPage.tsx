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
import { formatRelativeTime, formatUnixDate } from "@/lib/utils"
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
  const [entries, setEntries] = useState<DirectoryEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [query, setQuery] = useState("")
  const [filterTab, setFilterTab] = useState<"all" | "whitelisted" | "group" | "dm">("all")
  const [chunksPerSync, setChunksPerSync] = useState("10")
  const [editingLabels, setEditingLabels] = useState<Record<string, string>>({})
  const [refreshingDir, setRefreshingDir] = useState(false)
  const [syncingAll, setSyncingAll] = useState(false)
  const [settings, setSettings] = useState<AppSettings | null>(null)

  // Import dialog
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
      toast.error(err.message || "Gagal memuat direktori chat")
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
        toast.success(`"${next.label}" + ${res.added_members} anggota grup masuk whitelist`)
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
          ? `"${next.label}" aktif di whitelist`
          : `"${entry.label || entry.name}" dihapus dari whitelist`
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
        checked
          ? "Auto-whitelist anggota grup diaktifkan"
          : "Auto-whitelist anggota grup dimatikan"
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
        `${res.added_members} anggota baru dari "${entry.label || entry.name}" ditambahkan (total ${res.total_members} anggota)`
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
      toast.success(`${res.updated} chat/grup diperbarui dari WhatsApp`)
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
      toast.success(`Menarik old chat untuk "${entry.label || entry.name}"…`)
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
            ? `Sync pesan terbaru dimulai untuk ${res.count} chat`
            : `Sync All dimulai untuk ${res.count} chat whitelisted`
        )
      } else {
        toast.info(
          onlyGaps
            ? "Tidak ada chat dengan jeda pesan terbaru (atau masih sedang berjalan)."
            : "Semua chat sudah tersinkron atau antrean sync sedang berjalan."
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
        `Hapus permanen semua pesan yang tersimpan untuk "${entry.label || entry.name}" (${entry.message_count} pesan)?`
      )
    ) {
      return
    }
    try {
      const res = await api.purgeChat(entry.jid)
      toast.success(`Berhasil menghapus ${res.deleted} pesan`)
      loadDirectory()
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const handleImportSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!importFile || !importJID.trim()) {
      toast.error("Pilih file .txt/.zip dan chat target")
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
        `Import selesai: ${res.inserted_count} pesan baru ditambahkan (${res.skipped_duplicates} duplikat dilewati)`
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

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Whitelist & Old Chat Sync</h1>
          <p className="text-sm text-muted-foreground">
            Centang kontak atau grup yang boleh dibaca AI. Perubahan langsung aktif tanpa restart.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="flex items-center gap-1.5">
            <span className="text-xs text-muted-foreground">Kedalaman sync:</span>
            <Select value={chunksPerSync} onValueChange={setChunksPerSync}>
              <SelectTrigger className="h-8 w-[140px] text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="5">5 chunks (~250)</SelectItem>
                <SelectItem value="10">10 chunks (~500)</SelectItem>
                <SelectItem value="25">25 chunks (~1.2k)</SelectItem>
                <SelectItem value="50">50 chunks (~2.5k)</SelectItem>
                <SelectItem value="100">100 chunks (~5k)</SelectItem>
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
            Refresh WA
          </Button>

          <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
            <Upload className="h-3.5 w-3.5" />
            Import .txt / .zip
          </Button>

          {gapCount > 0 && (
            <Button
              size="sm"
              onClick={() => handleSyncAll(true)}
              disabled={syncingAll || waStatus.state !== "connected"}
            >
              <History className="h-3.5 w-3.5" />
              Sync Semua Terbaru ({gapCount})
            </Button>
          )}

          <Button
            variant={gapCount > 0 ? "outline" : "default"}
            size="sm"
            onClick={() => handleSyncAll(false)}
            disabled={syncingAll || waStatus.state !== "connected" || syncableCount === 0}
          >
            <History className="h-3.5 w-3.5" />
            Sync All ({syncableCount})
          </Button>
        </div>
      </div>

      {/* Filters & Group Member Option */}
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <Tabs value={filterTab} onValueChange={(v) => setFilterTab(v as any)}>
          <TabsList>
            <TabsTrigger value="all">Semua ({entries.length})</TabsTrigger>
            <TabsTrigger value="whitelisted">Whitelist ({whitelistedCount})</TabsTrigger>
            <TabsTrigger value="group">Grup ({entries.filter((e) => e.is_group).length})</TabsTrigger>
            <TabsTrigger value="dm">DM ({entries.filter((e) => !e.is_group).length})</TabsTrigger>
          </TabsList>
        </Tabs>

        <div className="flex flex-wrap items-center gap-3">
          {settings && (
            <label className="flex items-center gap-2 rounded-md border px-3 py-1.5 text-xs cursor-pointer bg-card">
              <Switch
                checked={settings.auto_whitelist_group_members}
                onCheckedChange={handleToggleAutoGroupMembers}
              />
              <span>Auto-whitelist anggota grup</span>
            </label>
          )}

          <div className="relative w-full sm:w-72">
            <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="Cari nama, label, nomor, JID…"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              className="pl-8"
            />
          </div>
        </div>
      </div>

      {/* Checklist Table */}
      <Card>
        <CardContent className="p-0">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b bg-muted/40 text-left text-xs font-medium text-muted-foreground">
                  <th className="p-3 w-12 text-center">Allow</th>
                  <th className="p-3">Chat / Grup</th>
                  <th className="p-3 min-w-[180px]">Label AI</th>
                  <th className="p-3">Pesan Tersimpan</th>
                  <th className="p-3">Retensi</th>
                  <th className="p-3 text-center">Media</th>
                  <th className="p-3 text-right">Aksi & Sync</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {loading ? (
                  <tr>
                    <td colSpan={7} className="p-8 text-center text-muted-foreground">
                      Memuat daftar chat…
                    </td>
                  </tr>
                ) : filtered.length === 0 ? (
                  <tr>
                    <td colSpan={7} className="p-8 text-center text-muted-foreground">
                      Tidak ada chat yang cocok. Klik <strong>Refresh WA</strong> saat terhubung untuk mengambil daftar grup & kontak.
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
                                  (e.target as HTMLInputElement).blur()
                                }
                              }}
                              className="h-8 text-xs"
                            />
                          ) : (
                            <span className="text-xs text-muted-foreground">Belum diizinkan</span>
                          )}
                        </td>

                        <td className="p-3">
                          <div className="flex flex-col gap-0.5">
                            <span className="font-medium">
                              {entry.message_count.toLocaleString("id-ID")} pesan
                            </span>
                            <span className="text-[11px] text-muted-foreground">
                              {entry.oldest_message_at
                                ? `Tertua: ${formatRelativeTime(entry.oldest_message_at)}${
                                    entry.newest_message_at
                                      ? ` · Terbaru: ${formatRelativeTime(entry.newest_message_at)}`
                                      : ""
                                  }`
                                : entry.last_message_at
                                ? `Aktif: ${formatRelativeTime(entry.last_message_at)}`
                                : "Belum ada pesan"}
                            </span>
                            {entry.whitelisted && entry.has_recent_gap && (
                              <Badge variant="warning" className="w-fit text-[10px] px-1.5 py-0 mt-0.5">
                                Ada pesan terbaru belum ditarik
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
                                <SelectItem value="0">Ikuti Global</SelectItem>
                                <SelectItem value="30">30 Hari</SelectItem>
                                <SelectItem value="90">90 Hari</SelectItem>
                                <SelectItem value="180">180 Hari</SelectItem>
                                <SelectItem value="365">365 Hari</SelectItem>
                                <SelectItem value="-1">Permanen</SelectItem>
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
                              title="Simpan lampiran media secara lokal"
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
                                  title="Batalkan sync"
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
                                  {entry.has_recent_gap ? "Sync Terbaru" : "Sync Old"}
                                </Button>
                              )
                            )}

                            <DropdownMenu>
                              <DropdownMenuTrigger asChild>
                                <Button variant="ghost" size="icon" className="h-8 w-8">
                                  <MoreHorizontal className="h-4 w-4" />
                                </Button>
                              </DropdownMenuTrigger>
                              <DropdownMenuContent align="end">
                                {entry.is_group && (
                                  <DropdownMenuItem onClick={() => handleWhitelistGroupMembers(entry)}>
                                    <Users className="h-3.5 w-3.5" /> Whitelist Semua Anggota Grup
                                  </DropdownMenuItem>
                                )}
                                {entry.whitelisted && (
                                  <>
                                    <DropdownMenuItem asChild>
                                      <Link to={`/ui/chats?chat=${encodeURIComponent(entry.label || entry.jid)}`}>
                                        <ExternalLink className="h-3.5 w-3.5" /> Buka di Chat Explorer
                                      </Link>
                                    </DropdownMenuItem>
                                    <DropdownMenuItem
                                      onClick={() => {
                                        setImportJID(entry.jid)
                                        setImportLabel(entry.label || entry.name)
                                        setImportOpen(true)
                                      }}
                                    >
                                      <FileArchive className="h-3.5 w-3.5" /> Import Export WA ke Chat Ini
                                    </DropdownMenuItem>
                                    <DropdownMenuSeparator />
                                    <DropdownMenuItem asChild>
                                      <a href={api.exportUrl(entry.jid, "json", true)} download>
                                        <Download className="h-3.5 w-3.5" /> Export JSON (Redacted)
                                      </a>
                                    </DropdownMenuItem>
                                    <DropdownMenuItem asChild>
                                      <a href={api.exportUrl(entry.jid, "md", false)} download>
                                        <Download className="h-3.5 w-3.5" /> Export Markdown (Raw)
                                      </a>
                                    </DropdownMenuItem>
                                    <DropdownMenuItem asChild>
                                      <a href={api.exportUrl(entry.jid, "csv", true)} download>
                                        <Download className="h-3.5 w-3.5" /> Export CSV
                                      </a>
                                    </DropdownMenuItem>
                                    <DropdownMenuSeparator />
                                  </>
                                )}
                                <DropdownMenuItem
                                  className="text-destructive focus:text-destructive"
                                  onClick={() => handlePurge(entry)}
                                >
                                  <Trash2 className="h-3.5 w-3.5" /> Purge Semua Pesan
                                </DropdownMenuItem>
                              </DropdownMenuContent>
                            </DropdownMenu>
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

      {/* Active & Recent Sync Queue */}
      {syncJobs.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Sync Queue & Riwayat</CardTitle>
            <CardDescription>Status penarikan pesan lama via WhatsApp On-Demand History Sync.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2">
            {syncJobs.slice(0, 10).map((job) => (
              <div
                key={job.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2 text-xs"
              >
                <div className="flex items-center gap-2">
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
                  <span className="font-medium">{job.chat_label || job.chat_jid}</span>
                </div>
                <div className="flex items-center gap-3 text-muted-foreground">
                  <span>+{job.messages_added} pesan</span>
                  <span>
                    {job.completed_chunks}/{job.requested_chunks} chunks
                  </span>
                  {job.oldest_ts ? <span>Tertua: {formatUnixDate(job.oldest_ts)}</span> : null}
                  {job.error_msg && <span className="text-destructive">{job.error_msg}</span>}
                </div>
              </div>
            ))}
          </CardContent>
        </Card>
      )}

      {/* Import WhatsApp Export Dialog */}
      <Dialog open={importOpen} onOpenChange={setImportOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Import WhatsApp Export (.txt / .zip)</DialogTitle>
            <DialogDescription>
              Fallback untuk arsip lama bertahun-tahun lalu yang sudah tidak dikirim WhatsApp ke linked device.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleImportSubmit} className="space-y-4">
            <div className="space-y-1.5">
              <Label>Pilih Chat Target (atau ketik JID)</Label>
              <Select
                value={entries.some((e) => e.jid === importJID) ? importJID : ""}
                onValueChange={(jid) => {
                  setImportJID(jid)
                  const found = entries.find((e) => e.jid === jid)
                  if (found) setImportLabel(found.label || found.name)
                }}
              >
                <SelectTrigger>
                  <SelectValue placeholder="Pilih dari daftar chat…" />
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
                placeholder="Atau ketik JID manual, mis: 628123456789@s.whatsapp.net"
                value={importJID}
                onChange={(e) => setImportJID(e.target.value)}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label>Label Chat</Label>
              <Input
                placeholder="Nama chat untuk AI"
                value={importLabel}
                onChange={(e) => setImportLabel(e.target.value)}
              />
            </div>

            <div className="space-y-1.5">
              <Label>File Export WhatsApp (.txt atau .zip)</Label>
              <Input
                type="file"
                accept=".txt,.zip"
                onChange={(e) => setImportFile(e.target.files?.[0] || null)}
                required
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setImportOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={importing}>
                {importing ? "Mengimport…" : "Import & Masukkan Whitelist"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
