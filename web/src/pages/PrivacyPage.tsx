import React, { useEffect, useState } from "react"
import { AlertTriangle, FlaskConical, Plus, RefreshCw, RotateCcw, Save, ShieldCheck, Trash2, X } from "lucide-react"
import { toast } from "sonner"
import { api, AppSettings } from "@/lib/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input, Textarea } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"

export function PrivacyPage() {
  const [settings, setSettings] = useState<AppSettings | null>(null)
  const [newKeyword, setNewKeyword] = useState("")
  const [saving, setSaving] = useState(false)
  const [resetBusy, setResetBusy] = useState<string | null>(null)
  const [factoryDialogOpen, setFactoryDialogOpen] = useState(false)
  const [confirmText, setConfirmText] = useState("")

  // Live redaction tester
  const [sampleText, setSampleText] = useState(
    "Halo, OTP kamu 482910. Password: rahasia123. Kartu 4532-1122-3344-5566. Link: https://app.test/?token=abc123xyz"
  )
  const [testResult, setTestResult] = useState<{
    raw: string
    redacted: string
    changed: boolean
    truncated: boolean
  } | null>(null)

  useEffect(() => {
    api
      .getSettings()
      .then(setSettings)
      .catch((err: any) => toast.error(err.message))
  }, [])

  const runTester = async (cfg?: AppSettings) => {
    const s = cfg || settings
    try {
      const res = await api.testRedaction({
        sample: sampleText,
        ...(s
          ? {
              card_numbers: s.redact_card_numbers,
              otp: s.redact_otp,
              keywords: s.redact_keywords,
              max_text_len: s.max_text_len,
            }
          : {}),
      })
      setTestResult(res)
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  useEffect(() => {
    if (settings) {
      runTester(settings)
    }
  }, [settings, sampleText])

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!settings) return
    setSaving(true)
    try {
      const updated = await api.updateSettings(settings)
      setSettings(updated)
      toast.success("Pengaturan privasi & redaksi diperbarui secara live")
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSaving(false)
    }
  }

  const addKeyword = () => {
    if (!settings) return
    const kw = newKeyword.trim()
    if (!kw) return
    if (settings.redact_keywords.some((k) => k.toLowerCase() === kw.toLowerCase())) {
      setNewKeyword("")
      return
    }
    setSettings({ ...settings, redact_keywords: [...settings.redact_keywords, kw] })
    setNewKeyword("")
  }

  const handleResetSession = async () => {
    if (!confirm("Reset sesi WhatsApp (hapus session.db) dan scan QR ulang? Pesan, whitelist, & token MCP tetap tersimpan.")) {
      return
    }
    setResetBusy("session")
    try {
      await api.resetSession()
      toast.success("Sesi WhatsApp di-reset. Buka Dashboard untuk scan QR baru.")
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setResetBusy(null)
    }
  }

  const handleSwitchAccount = async () => {
    if (
      !confirm(
        "Ganti akun WhatsApp? Sesi WA, seluruh pesan tersimpan, direktori chat, dan whitelist akan dihapus. Token MCP & aturan redaksi tetap dipertahankan."
      )
    ) {
      return
    }
    setResetBusy("account")
    try {
      await api.resetAccount()
      toast.success("Data akun & pesan lama dibersihkan. Silakan scan QR akun WhatsApp baru di Dashboard.")
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setResetBusy(null)
    }
  }

  const handleFactoryReset = async (e: React.FormEvent) => {
    e.preventDefault()
    if (confirmText.trim() !== "RESET") {
      toast.error("Ketik RESET untuk konfirmasi")
      return
    }
    setResetBusy("all")
    try {
      await api.resetAll("RESET")
      const fresh = await api.getSettings()
      setSettings(fresh)
      setFactoryDialogOpen(false)
      setConfirmText("")
      toast.success("Factory reset selesai — semua database & sesi dikosongkan.")
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setResetBusy(null)
    }
  }

  if (!settings) {
    return <div className="py-12 text-center text-sm text-muted-foreground">Memuat pengaturan…</div>
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Privacy & Redaction</h1>
        <p className="text-sm text-muted-foreground">
          Atur retensi pesan, penyensoran data sensitif sebelum dikirim ke AI, dan penyimpanan media lokal.
        </p>
      </div>

      <form onSubmit={handleSave} className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base flex items-center gap-2">
              <ShieldCheck className="h-4 w-4 text-primary" /> Aturan Redaksi AI
            </CardTitle>
            <CardDescription>
              Diterapkan otomatis saat AI membaca pesan via REST API atau MCP.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-5">
            <div className="flex items-center justify-between">
              <div>
                <Label>Sensor Nomor Kartu (13–19 digit)</Label>
                <p className="text-xs text-muted-foreground">Diganti menjadi [REDACTED-CARD]</p>
              </div>
              <Switch
                checked={settings.redact_card_numbers}
                onCheckedChange={(v) => setSettings({ ...settings, redact_card_numbers: v })}
              />
            </div>

            <div className="flex items-center justify-between">
              <div>
                <Label>Sensor Kode OTP / Verifikasi</Label>
                <p className="text-xs text-muted-foreground">Diganti menjadi [REDACTED-OTP]</p>
              </div>
              <Switch
                checked={settings.redact_otp}
                onCheckedChange={(v) => setSettings({ ...settings, redact_otp: v })}
              />
            </div>

            <div className="space-y-2">
              <Label>Keyword Sensitif (nilai setelah keyword disensor)</Label>
              <div className="flex gap-2">
                <Input
                  placeholder="Tambah keyword, mis: token, secret, nik"
                  value={newKeyword}
                  onChange={(e) => setNewKeyword(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault()
                      addKeyword()
                    }
                  }}
                />
                <Button type="button" variant="outline" onClick={addKeyword}>
                  <Plus className="h-4 w-4" />
                </Button>
              </div>
              <div className="flex flex-wrap gap-1.5 pt-1">
                {settings.redact_keywords.map((kw) => (
                  <Badge key={kw} variant="secondary" className="gap-1 pr-1">
                    {kw}
                    <button
                      type="button"
                      className="rounded-full p-0.5 hover:bg-muted"
                      onClick={() =>
                        setSettings({
                          ...settings,
                          redact_keywords: settings.redact_keywords.filter((k) => k !== kw),
                        })
                      }
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </Badge>
                ))}
              </div>
            </div>

            <div className="space-y-1.5">
              <Label>Maksimal Panjang Teks per Pesan (karakter)</Label>
              <Input
                type="number"
                min={100}
                max={20000}
                value={settings.max_text_len}
                onChange={(e) => setSettings({ ...settings, max_text_len: Number(e.target.value) })}
              />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Retensi, Media & Audit</CardTitle>
            <CardDescription>Pengaturan global penyimpanan SQLite lokal.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-1.5">
              <Label>Retensi Global Pesan (hari, 0 = tanpa batas)</Label>
              <Input
                type="number"
                min={0}
                value={settings.max_age_days}
                onChange={(e) => setSettings({ ...settings, max_age_days: Number(e.target.value) })}
              />
              <p className="text-xs text-muted-foreground">
                Chat tertentu dapat meng-override nilai ini di halaman Whitelist.
              </p>
            </div>

            <div className="flex items-center justify-between pt-2">
              <div>
                <Label>Otomatis Whitelist Anggota Grup</Label>
                <p className="text-xs text-muted-foreground">
                  Saat mencentang grup di Whitelist, seluruh anggota grup otomatis ikut di-whitelist.
                </p>
              </div>
              <Switch
                checked={settings.auto_whitelist_group_members}
                onCheckedChange={(v) =>
                  setSettings({ ...settings, auto_whitelist_group_members: v })
                }
              />
            </div>

            <div className="flex items-center justify-between pt-2">
              <div>
                <Label>Unduh Media Global (Gambar / Dokumen)</Label>
                <p className="text-xs text-muted-foreground">
                  Jika mati, hanya metadata filename/mimetype yang disimpan.
                </p>
              </div>
              <Switch
                checked={settings.download_media_global}
                onCheckedChange={(v) => setSettings({ ...settings, download_media_global: v })}
              />
            </div>

            <div className="space-y-1.5">
              <Label>Batas Ukuran File Media (MB)</Label>
              <Input
                type="number"
                min={1}
                max={100}
                value={settings.media_max_mb}
                onChange={(e) => setSettings({ ...settings, media_max_mb: Number(e.target.value) })}
              />
            </div>

            <div className="flex items-center justify-between pt-2">
              <div>
                <Label>Aktifkan Audit Log MCP & API</Label>
                <p className="text-xs text-muted-foreground">Mencatat endpoint & query tanpa isi pesan.</p>
              </div>
              <Switch
                checked={settings.audit_enabled}
                onCheckedChange={(v) => setSettings({ ...settings, audit_enabled: v })}
              />
            </div>

            <div className="space-y-1.5">
              <Label>Retensi Audit Log (hari)</Label>
              <Input
                type="number"
                min={1}
                value={settings.audit_retention_days}
                onChange={(e) =>
                  setSettings({ ...settings, audit_retention_days: Number(e.target.value) })
                }
              />
            </div>

            <div className="pt-2">
              <Button type="submit" disabled={saving} className="w-full">
                <Save className="h-4 w-4" />
                {saving ? "Menyimpan…" : "Simpan & Terapkan Live"}
              </Button>
            </div>
          </CardContent>
        </Card>
      </form>

      {/* Live Redaction Tester */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base flex items-center gap-2">
            <FlaskConical className="h-4 w-4 text-primary" /> Live Redaction Preview
          </CardTitle>
          <CardDescription>
            Uji teks contoh untuk melihat persis apa yang diterima AI setelah aturan di atas diterapkan.
          </CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4 md:grid-cols-2">
          <div className="space-y-1.5">
            <Label>Teks Mentah (Raw Input)</Label>
            <Textarea
              rows={5}
              value={sampleText}
              onChange={(e) => setSampleText(e.target.value)}
            />
          </div>
          <div className="space-y-1.5">
            <div className="flex items-center justify-between">
              <Label>Output untuk AI (Redacted)</Label>
              {testResult?.changed && <Badge variant="success">Sensitive Data Masked</Badge>}
            </div>
            <div className="min-h-[116px] rounded-md border bg-muted/50 p-3 text-sm whitespace-pre-wrap break-words">
              {testResult?.redacted ?? "…"}
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Account & Database Management (Danger Zone) */}
      <Card id="danger-zone" className="border-destructive/40">
        <CardHeader>
          <CardTitle className="text-base flex items-center gap-2 text-destructive">
            <AlertTriangle className="h-4 w-4" /> Manajemen Akun & Reset Database
          </CardTitle>
          <CardDescription>
            Gunakan opsi ini jika ingin mengganti nomor WhatsApp tertaut, memperbaiki sesi rusak, atau mengosongkan database lokal.
          </CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4 md:grid-cols-3">
          <div className="rounded-lg border p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1">
              <div className="font-medium text-sm">1. Reset Sesi WA Saja</div>
              <p className="text-xs text-muted-foreground">
                Menghapus <code>session.db</code> dan memunculkan QR baru. Semua pesan, whitelist, dan token MCP tetap aman.
              </p>
            </div>
            <Button variant="outline" size="sm" disabled={resetBusy !== null} onClick={handleResetSession}>
              <RotateCcw className="h-3.5 w-3.5" />
              {resetBusy === "session" ? "Memproses…" : "Reset Sesi WA"}
            </Button>
          </div>

          <div className="rounded-lg border border-amber-500/40 p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1">
              <div className="font-medium text-sm">2. Ganti Akun WhatsApp</div>
              <p className="text-xs text-muted-foreground">
                Menghapus sesi WA, pesan, direktori chat, media, dan whitelist. Token MCP & aturan redaksi tetap disimpan.
              </p>
            </div>
            <Button
              variant="outline"
              size="sm"
              className="border-amber-500/50 text-amber-600 dark:text-amber-400 hover:bg-amber-500/10"
              disabled={resetBusy !== null}
              onClick={handleSwitchAccount}
            >
              <RefreshCw className="h-3.5 w-3.5" />
              {resetBusy === "account" ? "Membersihkan…" : "Ganti Akun WA"}
            </Button>
          </div>

          <div className="rounded-lg border border-destructive/40 bg-destructive/5 p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1">
              <div className="font-medium text-sm text-destructive">3. Factory Reset Total</div>
              <p className="text-xs text-muted-foreground">
                Menghapus permanen sesi WA, semua pesan, whitelist, audit log, dan seluruh token MCP.
              </p>
            </div>
            <Button
              variant="destructive"
              size="sm"
              disabled={resetBusy !== null}
              onClick={() => setFactoryDialogOpen(true)}
            >
              <Trash2 className="h-3.5 w-3.5" /> Hapus Semua Data
            </Button>
          </div>
        </CardContent>
      </Card>

      <Dialog open={factoryDialogOpen} onOpenChange={setFactoryDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle className="text-destructive">Konfirmasi Factory Reset Total</DialogTitle>
            <DialogDescription>
              Tindakan ini akan menghapus seluruh pesan, whitelist, media, token MCP, dan sesi WhatsApp secara permanen.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleFactoryReset} className="space-y-4">
            <div className="space-y-1.5">
              <Label>
                Ketik <code>RESET</code> untuk melanjutkan
              </Label>
              <Input
                placeholder="RESET"
                value={confirmText}
                onChange={(e) => setConfirmText(e.target.value)}
                required
              />
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setFactoryDialogOpen(false)}>
                Batal
              </Button>
              <Button type="submit" variant="destructive" disabled={resetBusy !== null}>
                {resetBusy === "all" ? "Menghapus…" : "Hapus Semua Permanen"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
