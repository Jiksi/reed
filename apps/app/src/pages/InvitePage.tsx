import { useEffect, useState } from "react"
import { Link, useNavigate } from "@tanstack/react-router"
import { AlertCircle, Check, Copy, Fingerprint, Moon, Sun } from "lucide-react"
import { toast } from "sonner"
import { api } from "@/lib/api"
import {
  isWebAuthnSupported,
  runPasskeyRegistration,
  suggestDeviceLabel,
} from "@/lib/webauthn"
import { useLanguage } from "@/components/LanguageProvider"
import { ReedLogo } from "@/components/ReedLogo"
import { useTheme } from "@/components/ThemeProvider"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"

interface InvitePageProps {
  token: string
  onLoggedIn: () => Promise<void> | void
}

export function InvitePage({ token, onLoggedIn }: InvitePageProps) {
  const navigate = useNavigate()
  const { theme, toggleTheme } = useTheme()
  const { t } = useLanguage()

  const [checking, setChecking] = useState(true)
  const [valid, setValid] = useState(false)
  const [note, setNote] = useState("")
  const [invalidError, setInvalidError] = useState<string | null>(null)

  const [label, setLabel] = useState(() => suggestDeviceLabel())
  const [busy, setBusy] = useState(false)
  const [registerError, setRegisterError] = useState<string | null>(null)
  const [copiedCmd, setCopiedCmd] = useState(false)

  useEffect(() => {
    let active = true
    setChecking(true)
    setInvalidError(null)
    api
      .authInviteCheck(token)
      .then((res) => {
        if (!active) return
        setValid(res.valid)
        setNote(res.note || "")
      })
      .catch((err: any) => {
        if (!active) return
        setValid(false)
        setInvalidError(err?.message || t("auth.inviteInvalid"))
      })
      .finally(() => {
        if (active) setChecking(false)
      })
    return () => {
      active = false
    }
  }, [token, t])

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault()
    setRegisterError(null)
    if (!isWebAuthnSupported()) {
      setRegisterError(t("auth.webauthnUnsupported"))
      return
    }
    setBusy(true)
    try {
      const { challenge_id, options } = await api.authInviteBegin(token)
      const response = await runPasskeyRegistration(options)
      await api.authInviteFinish(token, challenge_id, label.trim() || suggestDeviceLabel(), response)
      await onLoggedIn()
      toast.success(t("auth.passkeyRegisteredToast"))
      await navigate({ to: "/app", replace: true })
    } catch (err: any) {
      setRegisterError(err?.message || t("auth.registerFailed"))
    } finally {
      setBusy(false)
    }
  }

  const handleCopyCommand = async () => {
    try {
      await navigator.clipboard.writeText("reed owner invite")
      setCopiedCmd(true)
      toast.success(t("common.copied"))
      setTimeout(() => setCopiedCmd(false), 2000)
    } catch {
      toast.error(t("common.copyError"))
    }
  }

  return (
    <div className="relative min-h-screen bg-background text-foreground flex flex-col items-center justify-center px-4 py-12">
      <div className="absolute right-4 top-4">
        <Button
          variant="ghost"
          size="icon"
          className="h-9 w-9"
          onClick={toggleTheme}
          title={t("nav.toggleTheme")}
          aria-label={t("nav.toggleTheme")}
        >
          {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
        </Button>
      </div>

      <div className="w-full max-w-[420px] flex flex-col items-center">
        <ReedLogo className="h-14 w-14 rounded-xl shadow-sm" />
        <h1 className="mt-5 text-center font-brand text-2xl font-bold tracking-tight text-foreground">
          {t("auth.inviteTitle")}
        </h1>

        <div className="mt-6 w-full rounded-xl border border-border bg-card p-6 shadow-xs">
          {checking ? (
            <div className="space-y-4 py-2" aria-label={t("common.loading")}>
              <Skeleton className="h-4 w-full" />
              <div className="space-y-1.5">
                <Skeleton className="h-4 w-32" />
                <Skeleton className="h-9 w-full" />
              </div>
              <Skeleton className="h-10 w-full" />
            </div>
          ) : !valid ? (
            <div className="space-y-4">
              <div className="flex items-start gap-2.5 rounded-lg border border-destructive/35 bg-destructive/10 p-3 text-xs text-destructive">
                <AlertCircle className="h-4 w-4 shrink-0 mt-0.5" />
                <span>{invalidError || t("auth.inviteInvalid")}</span>
              </div>
              <p className="text-xs leading-relaxed text-muted-foreground">
                {t("auth.lockedOutBefore")}{" "}
                <code className="rounded-md bg-surface-subtle px-1.5 py-0.5 font-mono text-[11px] text-foreground">
                  reed owner invite
                </code>{" "}
                {t("auth.lockedOutAfter")}
              </p>
              <div className="flex items-center justify-between gap-2 pt-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onClick={handleCopyCommand}
                  className="h-8 px-2 text-xs text-muted-foreground hover:text-foreground"
                >
                  {copiedCmd ? (
                    <Check className="h-3.5 w-3.5 text-primary" />
                  ) : (
                    <Copy className="h-3.5 w-3.5" />
                  )}
                  {copiedCmd ? t("common.copied") : t("auth.copyCommand")}
                </Button>
                <Link to="/app/login" className="text-xs font-medium text-primary hover:underline">
                  {t("auth.backToLogin")}
                </Link>
              </div>
            </div>
          ) : (
            <form onSubmit={handleRegister} className="space-y-4">
              <p className="text-xs leading-relaxed text-muted-foreground">
                {t("auth.inviteSubtitle")}
              </p>
              {note && (
                <div className="rounded-lg border border-border bg-surface-subtle px-3 py-2 text-xs text-muted-foreground">
                  {note}
                </div>
              )}

              <div className="space-y-1.5">
                <Label htmlFor="passkey-label">{t("auth.passkeyLabelField")}</Label>
                <Input
                  id="passkey-label"
                  value={label}
                  onChange={(e) => setLabel(e.target.value)}
                  placeholder="e.g. MacBook Touch ID"
                  required
                />
              </div>

              {registerError && (
                <div className="rounded-lg border border-destructive/35 bg-destructive/10 px-3.5 py-2.5 text-xs text-destructive">
                  {registerError}
                </div>
              )}

              <Button type="submit" size="lg" disabled={busy} className="w-full font-semibold">
                <Fingerprint className="h-4 w-4" />
                {busy ? t("auth.registering") : t("auth.registerPasskeyBtn")}
              </Button>
            </form>
          )}
        </div>
      </div>
    </div>
  )
}
