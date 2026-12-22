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
  const { language, t } = useLanguage()
  const { accounts, selectedAccountId, refreshAccounts } = useReedWorkspace()
  const [targetAccountId, setTargetAccountId] = useState<string>("default")
  const [settings, setSettings] = useState<AppSettings | null>(null)
  const [newKeyword, setNewKeyword] = useState("")
  const [saving, setSaving] = useState(false)
  const [resetBusy, setResetBusy] = useState<string | null>(null)
  const [factoryDialogOpen, setFactoryDialogOpen] = useState(false)
  const [confirmText, setConfirmText] = useState("")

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
      .then(setSettings)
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

  const handleResetSession = async () => {
    if (!confirm(t("privacy.resetSessionConfirm"))) {
      return
    }
    setResetBusy("session")
    try {
      await api.resetSession(targetAccountId)
      await refreshAccounts()
      toast.success(t("privacy.resetSessionSuccess"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setResetBusy(null)
    }
  }

  const handleSwitchAccount = async () => {
    if (!confirm(t("privacy.switchAccountConfirm"))) {
      return
    }
    setResetBusy("account")
    try {
      await api.resetAccount(targetAccountId)
      await refreshAccounts()
      toast.success(t("privacy.switchAccountSuccess"))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setResetBusy(null)
    }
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

  const handleRenamePasskey = async (pk: PasskeyRecord) => {
    const nextLabel = prompt(t("passkeys.renamePrompt"), pk.label)
    if (!nextLabel || !nextLabel.trim() || nextLabel.trim() === pk.label) return
    try {
      await api.renamePasskey(pk.id, nextLabel.trim())
      toast.success(t("passkeys.renamedToast"))
      loadPasskeys()
    } catch (err: any) {
      toast.error(err?.message)
    }
  }

  const handleDeletePasskey = async (pk: PasskeyRecord) => {
    if (!confirm(t("passkeys.deleteConfirm", { name: pk.label }))) return
    try {
      await api.deletePasskey(pk.id)
      toast.success(t("passkeys.deletedToast"))
      loadPasskeys()
    } catch (err: any) {
      toast.error(err?.message)
    }
  }

  if (!settings) {
    return (
      <div className="py-12 text-center text-sm text-muted-foreground">
        {t("privacy.loadingSettings")}
      </div>
    )
  }

  return (
    <div className="space-y-4">

      <form onSubmit={handleSave} className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base flex items-center gap-2">
              <ShieldCheck className="h-4 w-4 text-primary" /> {t("privacy.redactionCardTitle")}
            </CardTitle>
            <CardDescription>{t("privacy.redactionCardDesc")}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-5">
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

            <div className="space-y-2">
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
                <Button type="button" variant="outline" className="shrink-0" onClick={addKeyword}>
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
            <CardTitle className="text-base">{t("privacy.retentionCardTitle")}</CardTitle>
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

            <div className="flex items-center justify-between gap-4 pt-2">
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

            <div className="flex items-center justify-between gap-4 pt-2">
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

            <div className="flex items-center justify-between gap-4 pt-2">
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
          <CardTitle className="text-base flex items-center gap-2">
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
            <div className="min-h-[116px] rounded-md border bg-muted/50 p-3 text-sm whitespace-pre-wrap break-words">
              {testResult?.redacted ?? "…"}
            </div>
          </div>
        </CardContent>
      </Card>

      <Card id="passkeys">
        <CardHeader>
          <CardTitle className="text-base flex items-center gap-2">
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
              size="sm"
              disabled={addingPasskey}
              onClick={handleAddPasskey}
            >
              <Plus className="h-4 w-4" /> {t("passkeys.addThisDevice")}
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={creatingInvite}
              onClick={handleCreateInvite}
            >
              <Link2 className="h-4 w-4" /> {t("passkeys.createInvite")}
            </Button>
          </div>

          {inviteUrl && (
            <div className="rounded-lg border border-primary/30 bg-primary/5 p-3.5 space-y-2">
              <div className="text-xs font-semibold text-foreground">
                {t("passkeys.inviteCreatedTitle")}
              </div>
              <p className="text-xs text-muted-foreground">{t("passkeys.inviteCreatedDesc")}</p>
              <div className="flex items-center gap-2">
                <Input readOnly value={inviteUrl} className="font-mono text-xs" />
                <Button type="button" variant="outline" size="sm" onClick={handleCopyInvite}>
                  {copiedInvite ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
                  {t("common.copy")}
                </Button>
              </div>
            </div>
          )}

          {passkeys.length === 0 ? (
            <div className="rounded-lg border border-dashed p-4 text-xs text-muted-foreground">
              {t("passkeys.empty")}
            </div>
          ) : (
            <div className="divide-y rounded-lg border">
              {passkeys.map((pk) => (
                <div
                  key={pk.id}
                  className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 p-3"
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
                    <div className="mt-0.5 flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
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
                      className="h-8 px-2 text-xs"
                      onClick={() => handleRenamePasskey(pk)}
                    >
                      <Pencil className="h-3.5 w-3.5" /> {t("passkeys.renameBtn")}
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      disabled={passkeys.length <= 1}
                      className="h-8 px-2 text-xs text-destructive hover:text-destructive"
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
            <CardTitle className="text-base flex items-center gap-2 text-destructive">
              <AlertTriangle className="h-4 w-4" /> {t("privacy.dangerZoneTitle")}
            </CardTitle>
            <CardDescription>{t("privacy.dangerZoneDesc")}</CardDescription>
          </div>
          {accounts.length > 1 && (
            <div className="flex items-center gap-2 text-xs shrink-0">
              <Label htmlFor="danger-account-select" className="text-xs text-muted-foreground">
                {t("accounts.targetAccountLabel")}
              </Label>
              <select
                id="danger-account-select"
                value={targetAccountId}
                onChange={(e) => setTargetAccountId(e.target.value)}
                className="h-8 rounded-md border border-input bg-background px-2 text-xs focus:outline-none focus:ring-1 focus:ring-ring"
              >
                {accounts.map((acc) => (
                  <option key={acc.id} value={acc.id}>
                    {acc.name}
                    {acc.phone ? ` (+${acc.phone})` : ""}
                  </option>
                ))}
              </select>
            </div>
          )}
        </CardHeader>
        <CardContent className="grid gap-4 md:grid-cols-3">
          <div className="rounded-lg border p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1">
              <div className="font-medium text-sm">
                {t("privacy.resetSessionTitle")}
                {accounts.length > 1 && targetAccount ? ` (${targetAccount.name})` : ""}
              </div>
              <p className="text-xs text-muted-foreground">{t("privacy.resetSessionDesc")}</p>
            </div>
            <Button variant="outline" size="sm" disabled={resetBusy !== null} onClick={handleResetSession}>
              <RotateCcw className="h-3.5 w-3.5" />
              {resetBusy === "session" ? t("privacy.processing") : t("privacy.resetSessionBtn")}
            </Button>
          </div>

          <div className="rounded-lg border border-amber-500/40 p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1">
              <div className="font-medium text-sm">
                {t("privacy.switchAccountTitle")}
                {accounts.length > 1 && targetAccount ? ` (${targetAccount.name})` : ""}
              </div>
              <p className="text-xs text-muted-foreground">{t("privacy.switchAccountDesc")}</p>
            </div>
            <Button
              variant="outline"
              size="sm"
              className="border-amber-500/50 text-amber-600 dark:text-amber-400 hover:bg-amber-500/10"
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
              <p className="text-xs text-muted-foreground">{t("privacy.factoryResetDesc")}</p>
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
                <code>RESET</code>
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
    </div>
  )
}
