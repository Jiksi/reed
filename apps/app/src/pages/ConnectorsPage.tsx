import React, { useEffect, useState } from "react"
import {
  AlertTriangle,
  CheckCircle2,
  Database,
  HardDrive,
  Plug,
  Save,
  Sparkles,
  Wifi,
  XCircle,
} from "lucide-react"
import { toast } from "sonner"
import {
  api,
  type AppSettings,
  type ConnectorTestResult,
  type ConnectorsResponse,
  type CrateConnectorConfig,
} from "@/lib/api"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { PageHeader } from "@/components/ui/page-header"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"

const mediaTypeOptions = ["image", "video", "document", "audio"] as const

export function ConnectorsPage() {
  const { t } = useLanguage()
  const [data, setData] = useState<ConnectorsResponse | null>(null)
  const [form, setForm] = useState<CrateConnectorConfig | null>(null)
  const [savedFormJson, setSavedFormJson] = useState("")
  const [tokenInput, setTokenInput] = useState("")
  const [clearToken, setClearToken] = useState(false)
  const [settings, setSettings] = useState<AppSettings | null>(null)
  const [savedMediaJson, setSavedMediaJson] = useState("")

  const [saving, setSaving] = useState(false)
  const [savingMedia, setSavingMedia] = useState(false)
  const [testing, setTesting] = useState(false)
  const [testResult, setTestResult] = useState<ConnectorTestResult | null>(null)

  const load = async () => {
    try {
      const [connRes, setRes] = await Promise.all([api.getConnectors(), api.getSettings()])
      setData(connRes)
      setForm(connRes.crate)
      setSavedFormJson(JSON.stringify(connRes.crate))
      setSettings(setRes)
      setSavedMediaJson(
        JSON.stringify({
          download_media_global: setRes.download_media_global,
          media_max_mb: setRes.media_max_mb,
        })
      )
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const handleSaveConnector = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!form) return
    setSaving(true)
    try {
      const res = await api.updateCrateConnector({
        enabled: form.enabled,
        base_url: form.base_url,
        bucket: form.bucket,
        prefix: form.prefix,
        fallback_local: form.fallback_local,
        media_types: form.media_types,
        token: tokenInput.trim() || undefined,
        clear_token: clearToken,
      })
      setForm(res.crate)
      setSavedFormJson(JSON.stringify(res.crate))
      setData((prev) =>
        prev ? { ...prev, active_backend: res.active_backend, crate: res.crate } : prev
      )
      setTokenInput("")
      setClearToken(false)
      toast.success(t("connectors.savedToast"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSaving(false)
    }
  }

  const handleTest = async () => {
    if (!form) return
    setTesting(true)
    setTestResult(null)
    try {
      const res = await api.testCrateConnector({
        enabled: form.enabled,
        base_url: form.base_url,
        bucket: form.bucket,
        prefix: form.prefix,
        token: tokenInput.trim() || undefined,
        clear_token: clearToken,
      })
      setTestResult(res)
      if (res.ok) {
        toast.success(t("connectors.testSuccessToast"))
      } else {
        toast.error(res.message || t("connectors.testFailToast"))
      }
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setTesting(false)
    }
  }

  const handleSaveMediaSettings = async () => {
    if (!settings) return
    setSavingMedia(true)
    try {
      const saved = await api.updateSettings(settings)
      setSettings(saved)
      setSavedMediaJson(
        JSON.stringify({
          download_media_global: saved.download_media_global,
          media_max_mb: saved.media_max_mb,
        })
      )
      setData((prev) =>
        prev
          ? {
              ...prev,
              download_media_global: saved.download_media_global,
              media_max_mb: saved.media_max_mb,
            }
          : prev
      )
      toast.success(t("connectors.mediaSettingsSaved"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSavingMedia(false)
    }
  }

  const toggleMediaType = (mt: string, checked: boolean) => {
    if (!form) return
    const next = checked
      ? Array.from(new Set([...form.media_types, mt]))
      : form.media_types.filter((x) => x !== mt)
    setForm({ ...form, media_types: next })
  }

  if (!data || !form || !settings) {
    return (
      <div className="space-y-6" aria-label={t("connectors.loading")}>
        <div className="flex flex-col gap-3 border-b border-border-subtle pb-4 sm:flex-row sm:items-end sm:justify-between">
          <div className="space-y-2">
            <Skeleton className="h-7 w-52" />
            <Skeleton className="h-4 w-96 max-w-full" />
          </div>
          <Skeleton className="h-6 w-36" />
        </div>
        <Card>
          <CardContent className="p-5 flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
            <div className="space-y-2 flex-1">
              <Skeleton className="h-4 w-48" />
              <Skeleton className="h-3.5 w-80 max-w-full" />
            </div>
            <div className="flex items-center gap-3">
              <Skeleton className="h-9 w-36" />
              <Skeleton className="h-9 w-40" />
            </div>
          </CardContent>
        </Card>
        <div className="grid gap-4 lg:grid-cols-12">
          <Card className="lg:col-span-4">
            <CardHeader className="space-y-2">
              <Skeleton className="h-5 w-40" />
              <Skeleton className="h-4 w-full" />
            </CardHeader>
            <CardContent>
              <Skeleton className="h-16 w-full rounded-lg" />
            </CardContent>
          </Card>
          <Card className="lg:col-span-8">
            <CardHeader className="space-y-2">
              <Skeleton className="h-5 w-48" />
              <Skeleton className="h-4 w-80 max-w-full" />
            </CardHeader>
            <CardContent className="space-y-4">
              <Skeleton className="h-16 w-full rounded-lg" />
              <div className="grid gap-4 sm:grid-cols-2">
                <Skeleton className="h-9 w-full" />
                <Skeleton className="h-9 w-full" />
                <Skeleton className="h-9 w-full" />
                <Skeleton className="h-9 w-full" />
              </div>
            </CardContent>
          </Card>
        </div>
      </div>
    )
  }

  const mediaDisabledEverywhere = !settings.download_media_global && data.media_enabled_chats === 0
  const mediaDirty =
    savedMediaJson !== "" &&
    JSON.stringify({
      download_media_global: settings.download_media_global,
      media_max_mb: settings.media_max_mb,
    }) !== savedMediaJson
  const connectorDirty =
    (savedFormJson !== "" && JSON.stringify(form) !== savedFormJson) ||
    Boolean(tokenInput.trim()) ||
    clearToken

  return (
    <div className="space-y-6">
      <PageHeader
        title={t("connectors.title")}
        description={t("connectors.subtitle")}
        actions={
          <div className="flex items-center gap-2">
            <span className="text-xs text-muted-foreground">{t("connectors.activeBackend")}:</span>
            <Badge variant={data.active_backend === "crate" ? "success" : "secondary"}>
              {data.active_backend === "crate"
                ? t("connectors.backendCrate")
                : t("connectors.backendLocal")}
            </Badge>
          </div>
        }
      />

      <Card>
        <CardContent className="p-5 space-y-4">
          {mediaDisabledEverywhere && (
            <div className="flex items-start gap-2.5 rounded-lg border border-warning-border bg-warning-subtle p-3 text-xs text-warning-foreground">
              <AlertTriangle className="h-4 w-4 shrink-0 mt-0.5" />
              <span>{t("connectors.downloadMediaWarning")}</span>
            </div>
          )}

          <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
            <div className="flex items-center justify-between gap-4 lg:justify-start">
              <div className="min-w-0">
                <Label>{t("connectors.globalDownloadLabel")}</Label>
                <p className="text-xs text-muted-foreground">{t("connectors.globalDownloadDesc")}</p>
              </div>
              <Switch
                className="shrink-0"
                checked={settings.download_media_global}
                onCheckedChange={(v) => setSettings({ ...settings, download_media_global: v })}
              />
            </div>

            <div className="flex flex-wrap items-end gap-3">
              <div className="space-y-1.5 w-40">
                <Label className="text-xs">{t("connectors.maxMbLabel")}</Label>
                <Input
                  type="number"
                  min={1}
                  max={100}
                  value={settings.media_max_mb}
                  onChange={(e) =>
                    setSettings({ ...settings, media_max_mb: Number(e.target.value) || 20 })
                  }
                />
              </div>
              <Button
                type="button"
                variant={mediaDirty ? "default" : "outline"}
                disabled={savingMedia}
                onClick={handleSaveMediaSettings}
              >
                <Save className="h-4 w-4" />
                {savingMedia ? t("connectors.saving") : t("connectors.applyMediaSettings")}
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-4 lg:grid-cols-12">
        <Card className="lg:col-span-4 flex flex-col justify-between">
          <CardHeader>
            <div className="flex items-center justify-between gap-2">
              <CardTitle className="flex items-center gap-2">
                <HardDrive className="h-4 w-4 text-primary" /> {t("connectors.localCardTitle")}
              </CardTitle>
              <Badge variant={data.active_backend === "local" ? "success" : "outline"}>
                {data.active_backend === "local"
                  ? t("connectors.activeBadge")
                  : t("connectors.standbyBadge")}
              </Badge>
            </div>
            <CardDescription>{t("connectors.localCardDesc")}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="rounded-lg border border-border bg-surface-subtle p-4 space-y-1">
              <div className="text-xs text-muted-foreground">{t("connectors.localPathLabel")}</div>
              <div className="font-mono text-xs break-all">{data.media_dir || "data/media"}</div>
            </div>
          </CardContent>
        </Card>

        <Card className="lg:col-span-8">
          <CardHeader>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <CardTitle className="flex items-center gap-2">
                <Database className="h-4 w-4 text-primary" /> {t("connectors.crateCardTitle")}
              </CardTitle>
              <Badge variant={data.active_backend === "crate" ? "success" : "secondary"}>
                {data.active_backend === "crate"
                  ? t("connectors.connectedBadge")
                  : form.enabled
                    ? t("connectors.activeBadge")
                    : t("connectors.disabledBadge")}
              </Badge>
            </div>
            <CardDescription>{t("connectors.crateCardDesc")}</CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSaveConnector} className="space-y-4">
              <div className="flex items-center justify-between gap-4 rounded-lg border border-border bg-surface-subtle/60 p-4">
                <div className="min-w-0">
                  <Label>{t("connectors.enableLabel")}</Label>
                  <p className="text-xs text-muted-foreground">{t("connectors.enableDesc")}</p>
                </div>
                <Switch
                  className="shrink-0"
                  checked={form.enabled}
                  onCheckedChange={(v) => setForm({ ...form, enabled: v })}
                />
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label>{t("connectors.baseUrlLabel")}</Label>
                  <Input
                    placeholder="http://127.0.0.1:8788"
                    value={form.base_url}
                    onChange={(e) => setForm({ ...form, base_url: e.target.value })}
                    required={form.enabled}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label>{t("connectors.bucketLabel")}</Label>
                  <Input
                    placeholder="reed-media"
                    value={form.bucket}
                    onChange={(e) => setForm({ ...form, bucket: e.target.value })}
                    required={form.enabled}
                  />
                </div>
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label>{t("connectors.tokenLabel")}</Label>
                  <Input
                    type="password"
                    placeholder={
                      form.has_token && !clearToken
                        ? t("connectors.tokenPlaceholderSet")
                        : t("connectors.tokenPlaceholderEmpty")
                    }
                    value={tokenInput}
                    onChange={(e) => {
                      setTokenInput(e.target.value)
                      if (e.target.value) setClearToken(false)
                    }}
                  />
                  {form.has_token && !clearToken && (
                    <p className="text-xs text-muted-foreground">
                      {t("connectors.tokenSetHint", { hint: form.token_hint || "****" })}
                    </p>
                  )}
                  {form.has_token && (
                    <label className="flex items-center gap-2 text-xs text-muted-foreground cursor-pointer pt-0.5">
                      <Checkbox
                        checked={clearToken}
                        onCheckedChange={(v) => setClearToken(Boolean(v))}
                      />
                      <span>{t("connectors.clearTokenLabel")}</span>
                    </label>
                  )}
                </div>

                <div className="space-y-1.5">
                  <Label>{t("connectors.prefixLabel")}</Label>
                  <Input
                    placeholder={t("connectors.prefixPlaceholder")}
                    value={form.prefix}
                    onChange={(e) => setForm({ ...form, prefix: e.target.value })}
                  />
                </div>
              </div>

              <div className="space-y-1.5">
                <Label>{t("connectors.mediaTypesLabel")}</Label>
                <div className="flex flex-wrap gap-4 pt-1">
                  {mediaTypeOptions.map((mt) => (
                    <label key={mt} className="flex items-center gap-2 text-xs cursor-pointer">
                      <Checkbox
                        checked={form.media_types.includes(mt)}
                        onCheckedChange={(v) => toggleMediaType(mt, Boolean(v))}
                      />
                      <span className="uppercase font-medium">{mt}</span>
                    </label>
                  ))}
                </div>
              </div>

              <div className="flex items-center justify-between gap-4 pt-1">
                <div className="min-w-0">
                  <Label>{t("connectors.fallbackLabel")}</Label>
                  <p className="text-xs text-muted-foreground">{t("connectors.fallbackDesc")}</p>
                </div>
                <Switch
                  className="shrink-0"
                  checked={form.fallback_local}
                  onCheckedChange={(v) => setForm({ ...form, fallback_local: v })}
                />
              </div>

              {testResult && (
                <div
                  className={
                    testResult.ok
                      ? "rounded-lg border border-success-border bg-success-subtle p-3 text-xs space-y-1 text-success-foreground"
                      : "rounded-lg border border-destructive/40 bg-destructive/10 p-3 text-xs space-y-1"
                  }
                >
                  <div className="flex items-center gap-2 font-medium">
                    {testResult.ok ? (
                      <CheckCircle2 className="h-4 w-4 text-success shrink-0" />
                    ) : (
                      <XCircle className="h-4 w-4 text-destructive shrink-0" />
                    )}
                    <span>{testResult.message}</span>
                  </div>
                  {testResult.buckets && testResult.buckets.length > 0 && (
                    <div className="text-muted-foreground">
                      {t("connectors.availableBuckets")}:{" "}
                      <span className="font-mono">{testResult.buckets.join(", ")}</span>
                    </div>
                  )}
                </div>
              )}

              <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-border-subtle">
                <div className="flex flex-wrap items-center gap-2">
                  <Button type="button" variant="outline" disabled={testing} onClick={handleTest}>
                    <Wifi className="h-4 w-4" />
                    {testing ? t("connectors.testing") : t("connectors.testBtn")}
                  </Button>
                  <Button type="submit" disabled={saving}>
                    <Plug className="h-4 w-4" />
                    {saving ? t("connectors.saving") : t("connectors.saveBtn")}
                  </Button>
                </div>
                {connectorDirty && (
                  <Badge variant="warning">{t("common.unsavedChanges")}</Badge>
                )}
              </div>
            </form>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-primary" /> {t("connectors.aiTitle")}
          </CardTitle>
          <CardDescription>{t("connectors.aiDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4 md:grid-cols-2">
          <div className="rounded-lg border border-border bg-surface-subtle/40 p-4 space-y-1.5">
            <div className="text-sm font-medium">{t("connectors.aiReedPointTitle")}</div>
            <p className="text-xs text-muted-foreground leading-relaxed">
              {t("connectors.aiReedPointDesc")}
            </p>
          </div>
          <div className="rounded-lg border border-border bg-surface-subtle/40 p-4 space-y-1.5">
            <div className="text-sm font-medium">{t("connectors.aiCratePointTitle")}</div>
            <p className="text-xs text-muted-foreground leading-relaxed">
              {t("connectors.aiCratePointDesc")}
            </p>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
