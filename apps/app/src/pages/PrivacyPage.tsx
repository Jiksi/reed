import React, { useCallback, useEffect, useState } from "react"
import {
  AlertTriangle,
  Check,
  Copy,
  Fingerprint,
  FlaskConical,
  Link2,
  Pencil,
  Plus,
  RefreshCw,
  RotateCcw,
  Save,
  ShieldCheck,
  Trash2,
  X,
} from "lucide-react"
import { toast } from "sonner"
import { api, type AppSettings, type PasskeyRecord } from "@/lib/api"
import { translate } from "@/lib/i18n"
import { formatUnixDate } from "@/lib/utils"
import {
  isWebAuthnSupported,
  runPasskeyRegistration,
  suggestDeviceLabel,
} from "@/lib/webauthn"
import { useLanguage } from "@/components/LanguageProvider"
import { useReedWorkspace } from "@/components/ReedAppContext"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { ConfirmDialog, PromptDialog } from "@/components/ui/confirm-dialog"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { EmptyState } from "@/components/ui/empty-state"
import { Input, Textarea } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { PageHeader } from "@/components/ui/page-header"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"

export function PrivacyPage() {
  const { language, t } = useLanguage()
  const { accounts, selectedAccountId, refreshAccounts } = useReedWorkspace()
  const [targetAccountId, setTargetAccountId] = useState<string>("default")
  const [settings, setSettings] = useState<AppSettings | null>(null)
  const [savedSettingsJson, setSavedSettingsJson] = useState("")
  const [newKeyword, setNewKeyword] = useState("")
  const [saving, setSaving] = useState(false)
  const [resetBusy, setResetBusy] = useState<string | null>(null)
  const [factoryDialogOpen, setFactoryDialogOpen] = useState(false)
  const [confirmText, setConfirmText] = useState("")
  const [pendingConfirm, setPendingConfirm] = useState<{
    title: string
    description: string
    confirmLabel: string
    destructive?: boolean
    onConfirm: () => Promise<void>
  } | null>(null)
  const [renamePasskeyTarget, setRenamePasskeyTarget] = useState<PasskeyRecord | null>(null)
  const [renamingPasskey, setRenamingPasskey] = useState(false)

  const [passkeys, setPasskeys] = useState<PasskeyRecord[]>([])
  const [passkeyLabel, setPasskeyLabel] = useState(() => suggestDeviceLabel())
  const [addingPasskey, setAddingPasskey] = useState(false)
  const [creatingInvite, setCreatingInvite] = useState(false)
  const [inviteUrl, setInviteUrl] = useState<string | null>(null)
  const [copiedInvite, setCopiedInvite] = useState(false)

  const [sampleText, setSampleText] = useState(() =>
    translate(language, "privacy.defaultSampleText")
  )
  const [testResult, setTestResult] = useState<{
    raw: string
    redacted: string
    changed: boolean
    truncated: boolean
  } | null>(null)

  useEffect(() => {
    const idSample = translate("id", "privacy.defaultSampleText")
    const enSample = translate("en", "privacy.defaultSampleText")
    setSampleText((prev) => {
      if (prev === idSample || prev === enSample) {
        return translate(language, "privacy.defaultSampleText")
      }
      return prev
    })
  }, [language])

  const loadPasskeys = useCallback(() => {
    api
      .listPasskeys()
      .then((res) => setPasskeys(res.passkeys || []))
      .catch(() => {})
  }, [])

  useEffect(() => {
    api
      .getSettings()
      .then((s) => {
        setSettings(s)
        setSavedSettingsJson(JSON.stringify(s))
      })
      .catch((err: any) => toast.error(err.message))
    loadPasskeys()
  }, [loadPasskeys])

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
      setSavedSettingsJson(JSON.stringify(updated))
      toast.success(t("privacy.savedToast"))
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

  useEffect(() => {
    if (selectedAccountId !== "all") {
      setTargetAccountId(selectedAccountId)
    } else if (accounts.length > 0 && !accounts.some((a) => a.id === targetAccountId)) {
      setTargetAccountId(accounts[0].id)
    }
  }, [accounts, selectedAccountId, targetAccountId])

  const targetAccount = accounts.find((a) => a.id === targetAccountId)

  const handleResetSession = () => {
    setPendingConfirm({
      title: t("privacy.resetSessionBtn"),
      description: t("privacy.resetSessionConfirm"),
      confirmLabel: t("privacy.resetSessionBtn"),
      destructive: false,
      onConfirm: async () => {
        setResetBusy("session")
        try {
          await api.resetSession(targetAccountId)
          await refreshAccounts()
          setPendingConfirm(null)
          toast.success(t("privacy.resetSessionSuccess"))
        } catch (err: any) {
          toast.error(err.message)
        } finally {
          setResetBusy(null)
        }
      },
    })
  }

  const handleSwitchAccount = () => {
    setPendingConfirm({
      title: t("privacy.switchAccountBtn"),
      description: t("privacy.switchAccountConfirm"),
      confirmLabel: t("privacy.switchAccountBtn"),
      destructive: true,
      onConfirm: async () => {
        setResetBusy("account")
        try {
          await api.resetAccount(targetAccountId)
          await refreshAccounts()
          setPendingConfirm(null)
          toast.success(t("privacy.switchAccountSuccess"))
        } catch (err: any) {
          toast.error(err.message)
        } finally {
          setResetBusy(null)
        }
      },
    })
  }

  const handleFactoryReset = async (e: React.FormEvent) => {
    e.preventDefault()
    if (confirmText.trim() !== "RESET") {
      toast.error(t("privacy.typeResetError"))
      return
    }
    setResetBusy("all")
    try {
      await api.resetAll("RESET")
      const fresh = await api.getSettings()
      setSettings(fresh)
      setSavedSettingsJson(JSON.stringify(fresh))
      setFactoryDialogOpen(false)
      setConfirmText("")
      toast.success(t("privacy.factoryResetSuccess"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setResetBusy(null)
    }
  }

  const handleAddPasskey = async () => {
    if (!isWebAuthnSupported()) {
      toast.error(t("auth.webauthnUnsupported"))
      return
    }
    setAddingPasskey(true)
    try {
      const { challenge_id, options } = await api.registerPasskeyBegin()
      const response = await runPasskeyRegistration(options)
      await api.registerPasskeyFinish(
        challenge_id,
        passkeyLabel.trim() || suggestDeviceLabel(),
        response
      )
      toast.success(t("passkeys.addedToast"))
      loadPasskeys()
    } catch (err: any) {
      toast.error(err?.message || t("auth.registerFailed"))
    } finally {
      setAddingPasskey(false)
    }
  }

  const handleCreateInvite = async () => {
    setCreatingInvite(true)
    try {
      const res = await api.createPasskeyInvite()
      setInviteUrl(res.invite_url)
    } catch (err: any) {
      toast.error(err?.message)
    } finally {
      setCreatingInvite(false)
    }
  }

  const handleCopyInvite = async () => {
    if (!inviteUrl) return
    try {
      await navigator.clipboard.writeText(inviteUrl)
      setCopiedInvite(true)
      toast.success(t("common.copied"))
      setTimeout(() => setCopiedInvite(false), 2000)
    } catch {
      toast.error(t("common.copyError"))
    }
  }

  const handleRenamePasskey = (pk: PasskeyRecord) => {
    setRenamePasskeyTarget(pk)
  }

  const submitRenamePasskey = async (nextLabel: string) => {
    if (!renamePasskeyTarget || nextLabel === renamePasskeyTarget.label) {
      setRenamePasskeyTarget(null)
      return
    }
    setRenamingPasskey(true)
    try {
      await api.renamePasskey(renamePasskeyTarget.id, nextLabel)
      toast.success(t("passkeys.renamedToast"))
      setRenamePasskeyTarget(null)
      loadPasskeys()
    } catch (err: any) {
      toast.error(err?.message)
    } finally {
      setRenamingPasskey(false)
    }
  }

  const handleDeletePasskey = (pk: PasskeyRecord) => {
    setPendingConfirm({
      title: t("common.delete"),
      description: t("passkeys.deleteConfirm", { name: pk.label }),
      confirmLabel: t("common.delete"),
      destructive: true,
      onConfirm: async () => {
        setResetBusy("passkey")
        try {
          await api.deletePasskey(pk.id)
          toast.success(t("passkeys.deletedToast"))
          setPendingConfirm(null)
          loadPasskeys()
        } catch (err: any) {
          toast.error(err?.message)
        } finally {
          setResetBusy(null)
        }
      },
    })
  }

  if (!settings) {
    return (
      <div className="space-y-6" aria-label={t("privacy.loadingSettings")}>
        <div className="space-y-2 border-b border-border-subtle pb-4">
          <Skeleton className="h-7 w-52" />
          <Skeleton className="h-4 w-96 max-w-full" />
        </div>
        <div className="grid gap-4 lg:grid-cols-2">
          {[0, 1].map((col) => (
            <Card key={col}>
              <CardHeader className="space-y-2">
                <Skeleton className="h-5 w-44" />
                <Skeleton className="h-4 w-72 max-w-full" />
              </CardHeader>
              <CardContent className="space-y-4">
                {[0, 1, 2, 3].map((row) => (
                  <div key={row} className="space-y-2">
                    <Skeleton className="h-4 w-40" />
                    <Skeleton className="h-9 w-full" />
                  </div>
                ))}
              </CardContent>
            </Card>
          ))}
        </div>
      </div>
    )
  }

  const settingsDirty =
    savedSettingsJson !== "" && JSON.stringify(settings) !== savedSettingsJson

  return (
    <div className="space-y-6">
      <PageHeader
        title={t("privacy.title")}
        description={t("privacy.subtitle")}
        actions={
          settingsDirty ? <Badge variant="warning">{t("common.unsavedChanges")}</Badge> : undefined
        }
      />

      <form onSubmit={handleSave} className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <ShieldCheck className="h-4 w-4 text-primary" /> {t("privacy.redactionCardTitle")}
            </CardTitle>
            <CardDescription>{t("privacy.redactionCardDesc")}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex items-center justify-between gap-4">
              <div className="min-w-0">
                <Label>{t("privacy.redactCardLabel")}</Label>
                <p className="text-xs text-muted-foreground">{t("privacy.redactCardDesc")}</p>
              </div>
              <Switch
                className="shrink-0"
                checked={settings.redact_card_numbers}
                onCheckedChange={(v) => setSettings({ ...settings, redact_card_numbers: v })}
              />
            </div>

            <div className="flex items-center justify-between gap-4">
              <div className="min-w-0">
                <Label>{t("privacy.redactOtpLabel")}</Label>
                <p className="text-xs text-muted-foreground">{t("privacy.redactOtpDesc")}</p>
              </div>
              <Switch
                className="shrink-0"
                checked={settings.redact_otp}
                onCheckedChange={(v) => setSettings({ ...settings, redact_otp: v })}
              />
            </div>

            <div className="space-y-1.5">
              <Label>{t("privacy.keywordsLabel")}</Label>
              <div className="flex gap-2">
                <Input
                  placeholder={t("privacy.keywordsPlaceholder")}
                  value={newKeyword}
                  onChange={(e) => setNewKeyword(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault()
                      addKeyword()
                    }
                  }}
                />
                <Button type="button" variant="outline" size="icon" className="shrink-0" onClick={addKeyword} aria-label="Add keyword">
                  <Plus className="h-4 w-4" />
                </Button>
              </div>
              <div className="flex flex-wrap gap-1.5 pt-1">
                {settings.redact_keywords.map((kw) => (
                  <Badge key={kw} variant="secondary" className="gap-1 pr-1 break-all">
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
              <Label>{t("privacy.maxTextLenLabel")}</Label>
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
            <CardTitle>{t("privacy.retentionCardTitle")}</CardTitle>
            <CardDescription>{t("privacy.retentionCardDesc")}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-1.5">
              <Label>{t("privacy.globalRetentionLabel")}</Label>
              <Input
                type="number"
                min={0}
                value={settings.max_age_days}
                onChange={(e) => setSettings({ ...settings, max_age_days: Number(e.target.value) })}
              />
              <p className="text-xs text-muted-foreground">{t("privacy.globalRetentionHint")}</p>
            </div>

            <div className="flex items-center justify-between gap-4">
              <div className="min-w-0">
                <Label>{t("privacy.autoWhitelistLabel")}</Label>
                <p className="text-xs text-muted-foreground">{t("privacy.autoWhitelistDesc")}</p>
              </div>
              <Switch
                className="shrink-0"
                checked={settings.auto_whitelist_group_members}
                onCheckedChange={(v) =>
                  setSettings({ ...settings, auto_whitelist_group_members: v })
                }
              />
            </div>

            <div className="flex items-center justify-between gap-4">
              <div className="min-w-0">
                <Label>{t("privacy.downloadMediaLabel")}</Label>
                <p className="text-xs text-muted-foreground">{t("privacy.downloadMediaDesc")}</p>
              </div>
              <Switch
                className="shrink-0"
                checked={settings.download_media_global}
                onCheckedChange={(v) => setSettings({ ...settings, download_media_global: v })}
              />
            </div>

            <div className="space-y-1.5">
              <Label>{t("privacy.mediaMaxMbLabel")}</Label>
              <Input
                type="number"
                min={1}
                max={100}
                value={settings.media_max_mb}
                onChange={(e) => setSettings({ ...settings, media_max_mb: Number(e.target.value) })}
              />
            </div>

            <div className="flex items-center justify-between gap-4">
              <div className="min-w-0">
                <Label>{t("privacy.auditEnabledLabel")}</Label>
                <p className="text-xs text-muted-foreground">{t("privacy.auditEnabledDesc")}</p>
              </div>
              <Switch
                className="shrink-0"
                checked={settings.audit_enabled}
                onCheckedChange={(v) => setSettings({ ...settings, audit_enabled: v })}
              />
            </div>

            <div className="space-y-1.5">
              <Label>{t("privacy.auditRetentionLabel")}</Label>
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
                {saving ? t("privacy.saving") : t("privacy.saveAndApply")}
              </Button>
            </div>
          </CardContent>
        </Card>
      </form>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <FlaskConical className="h-4 w-4 text-primary" /> {t("privacy.testerTitle")}
          </CardTitle>
          <CardDescription>{t("privacy.testerDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4 md:grid-cols-2">
          <div className="space-y-1.5">
            <Label>{t("privacy.rawInputLabel")}</Label>
            <Textarea
              rows={5}
              value={sampleText}
              onChange={(e) => setSampleText(e.target.value)}
            />
          </div>
          <div className="space-y-1.5">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <Label>{t("privacy.redactedOutputLabel")}</Label>
              {testResult?.changed && (
                <Badge variant="success">{t("privacy.sensitiveMaskedBadge")}</Badge>
              )}
            </div>
            <div className="min-h-[120px] rounded-lg border border-border bg-surface-subtle p-3 text-sm leading-relaxed whitespace-pre-wrap break-words">
              {testResult?.redacted ?? "…"}
            </div>
          </div>
        </CardContent>
      </Card>

      <Card id="passkeys">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Fingerprint className="h-4 w-4 text-primary" /> {t("passkeys.cardTitle")}
          </CardTitle>
          <CardDescription>{t("passkeys.cardDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-col sm:flex-row gap-2">
            <Input
              value={passkeyLabel}
              onChange={(e) => setPasskeyLabel(e.target.value)}
              placeholder={t("passkeys.labelPlaceholder")}
              className="sm:max-w-xs"
            />
            <Button
              type="button"
              disabled={addingPasskey}
              onClick={handleAddPasskey}
            >
              <Plus className="h-4 w-4" /> {t("passkeys.addThisDevice")}
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={creatingInvite}
              onClick={handleCreateInvite}
            >
              <Link2 className="h-4 w-4" /> {t("passkeys.createInvite")}
            </Button>
          </div>

          {inviteUrl && (
            <div className="rounded-lg border border-primary/30 bg-primary/5 p-4 space-y-2">
              <div className="text-xs font-semibold text-foreground">
                {t("passkeys.inviteCreatedTitle")}
              </div>
              <p className="text-xs text-muted-foreground">{t("passkeys.inviteCreatedDesc")}</p>
              <div className="flex items-center gap-2">
                <Input readOnly value={inviteUrl} className="font-mono text-xs" />
                <Button type="button" variant="outline" onClick={handleCopyInvite}>
                  {copiedInvite ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
                  {t("common.copy")}
                </Button>
              </div>
            </div>
          )}

          {passkeys.length === 0 ? (
            <div className="rounded-lg border border-dashed border-border">
              <EmptyState icon={Fingerprint} description={t("passkeys.empty")} compact />
            </div>
          ) : (
            <div className="divide-y divide-border-subtle rounded-lg border border-border">
              {passkeys.map((pk) => (
                <div
                  key={pk.id}
                  className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 p-4"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="font-medium text-sm truncate">{pk.label}</span>
                      {pk.is_current && (
                        <Badge variant="success" className="text-[11px]">
                          {t("passkeys.currentBadge")}
                        </Badge>
                      )}
                    </div>
                    <div className="mt-0.5 flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-muted-foreground tabular-nums">
                      <span>{t("passkeys.createdLabel", { time: formatUnixDate(pk.created_at, language) })}</span>
                      <span>
                        {pk.last_used_at
                          ? t("passkeys.lastUsed", { time: formatUnixDate(pk.last_used_at, language) })
                          : t("passkeys.neverUsed")}
                      </span>
                    </div>
                  </div>
                  <div className="flex items-center gap-1.5 shrink-0">
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={() => handleRenamePasskey(pk)}
                    >
                      <Pencil className="h-3.5 w-3.5" /> {t("passkeys.renameBtn")}
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      disabled={passkeys.length <= 1}
                      className="text-destructive hover:text-destructive"
                      onClick={() => handleDeletePasskey(pk)}
                    >
                      <Trash2 className="h-3.5 w-3.5" /> {t("common.delete")}
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <Card id="danger-zone" className="border-destructive/40">
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
          <div>
            <CardTitle className="flex items-center gap-2 text-destructive">
              <AlertTriangle className="h-4 w-4" /> {t("privacy.dangerZoneTitle")}
            </CardTitle>
            <CardDescription>{t("privacy.dangerZoneDesc")}</CardDescription>
          </div>
          {accounts.length > 1 && (
            <div className="flex items-center gap-2 text-xs shrink-0">
              <Label htmlFor="danger-account-select" className="text-xs text-muted-foreground">
                {t("accounts.targetAccountLabel")}
              </Label>
              <Select value={targetAccountId} onValueChange={setTargetAccountId}>
                <SelectTrigger id="danger-account-select" size="sm" className="w-[180px]">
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
        </CardHeader>
        <CardContent className="grid gap-4 md:grid-cols-3">
          <div className="rounded-lg border border-border p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1">
              <div className="font-medium text-sm">
                {t("privacy.resetSessionTitle")}
                {accounts.length > 1 && targetAccount ? ` (${targetAccount.name})` : ""}
              </div>
              <p className="text-xs leading-relaxed text-muted-foreground">{t("privacy.resetSessionDesc")}</p>
            </div>
            <Button variant="outline" size="sm" disabled={resetBusy !== null} onClick={handleResetSession}>
              <RotateCcw className="h-3.5 w-3.5" />
              {resetBusy === "session" ? t("privacy.processing") : t("privacy.resetSessionBtn")}
            </Button>
          </div>

          <div className="rounded-lg border border-warning-border bg-warning-subtle/30 p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1">
              <div className="font-medium text-sm">
                {t("privacy.switchAccountTitle")}
                {accounts.length > 1 && targetAccount ? ` (${targetAccount.name})` : ""}
              </div>
              <p className="text-xs leading-relaxed text-muted-foreground">{t("privacy.switchAccountDesc")}</p>
            </div>
            <Button
              variant="outline"
              size="sm"
              className="border-warning-border text-warning-foreground hover:bg-warning-subtle"
              disabled={resetBusy !== null}
              onClick={handleSwitchAccount}
            >
              <RefreshCw className="h-3.5 w-3.5" />
              {resetBusy === "account" ? t("privacy.cleaning") : t("privacy.switchAccountBtn")}
            </Button>
          </div>

          <div className="rounded-lg border border-destructive/40 bg-destructive/5 p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1">
              <div className="font-medium text-sm text-destructive">
                {t("privacy.factoryResetTitle")}
              </div>
              <p className="text-xs leading-relaxed text-muted-foreground">{t("privacy.factoryResetDesc")}</p>
            </div>
            <Button
              variant="destructive"
              size="sm"
              disabled={resetBusy !== null}
              onClick={() => setFactoryDialogOpen(true)}
            >
              <Trash2 className="h-3.5 w-3.5" /> {t("privacy.factoryResetBtn")}
            </Button>
          </div>
        </CardContent>
      </Card>

      <Dialog open={factoryDialogOpen} onOpenChange={setFactoryDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle className="text-destructive">{t("privacy.factoryDialogTitle")}</DialogTitle>
            <DialogDescription>{t("privacy.factoryDialogDesc")}</DialogDescription>
          </DialogHeader>
          <form onSubmit={handleFactoryReset} className="space-y-4">
            <div className="space-y-1.5">
              <Label>
                {t("privacy.typeResetBefore")}
                <code className="rounded-sm bg-surface-subtle px-1 py-0.5 text-xs">RESET</code>
                {t("privacy.typeResetAfter")}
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
                {t("common.cancel")}
              </Button>
              <Button type="submit" variant="destructive" disabled={resetBusy !== null}>
                {resetBusy === "all" ? t("privacy.deleting") : t("privacy.deleteAllPermanent")}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={pendingConfirm !== null}
        onOpenChange={(open) => {
          if (!open && resetBusy === null) setPendingConfirm(null)
        }}
        title={pendingConfirm?.title ?? ""}
        description={pendingConfirm?.description ?? ""}
        confirmLabel={pendingConfirm?.confirmLabel ?? t("common.confirm")}
        cancelLabel={t("common.cancel")}
        destructive={pendingConfirm?.destructive}
        busy={resetBusy !== null}
        onConfirm={() => pendingConfirm?.onConfirm()}
      />

      <PromptDialog
        open={renamePasskeyTarget !== null}
        onOpenChange={(open) => {
          if (!open && !renamingPasskey) setRenamePasskeyTarget(null)
        }}
        title={t("passkeys.renameTitle")}
        label={t("passkeys.renamePrompt")}
        initialValue={renamePasskeyTarget?.label ?? ""}
        confirmLabel={t("common.save")}
        cancelLabel={t("common.cancel")}
        busy={renamingPasskey}
        onSubmit={submitRenamePasskey}
      />
    </div>
  )
}
