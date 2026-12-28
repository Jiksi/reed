import { useState } from "react"
import { useNavigate } from "@tanstack/react-router"
import { Check, Copy, Fingerprint, Moon, Sun } from "lucide-react"
import { toast } from "sonner"
import { api, type AuthStatus } from "@/lib/api"
import { isWebAuthnSupported, runPasskeyLogin } from "@/lib/webauthn"
import { useLanguage } from "@/components/LanguageProvider"
import { ReedLogo } from "@/components/ReedLogo"
import { useTheme } from "@/components/ThemeProvider"
import { Button } from "@/components/ui/button"

interface LoginPageProps {
  authStatus: AuthStatus
  nextParam?: string
  onLoggedIn: () => Promise<void> | void
}

function sanitizeNext(raw?: string): string {
  if (!raw) return "/app"
  if (!raw.startsWith("/app") || raw.startsWith("//") || raw.startsWith("/app/login")) {
    return "/app"
  }
  return raw
}

export function LoginPage({ authStatus, nextParam, onLoggedIn }: LoginPageProps) {
  const navigate = useNavigate()
  const { theme, toggleTheme } = useTheme()
  const { t } = useLanguage()

  const [busy, setBusy] = useState(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [copiedCmd, setCopiedCmd] = useState(false)

  const inviteCmd = authStatus.invite_command || "reed owner invite"
  const nextPath = sanitizeNext(nextParam)

  const handlePasskeyLogin = async () => {
    setErrorMsg(null)
    if (!isWebAuthnSupported()) {
      setErrorMsg(t("auth.webauthnUnsupported"))
      return
    }
    setBusy(true)
    try {
      const { challenge_id, options } = await api.authLoginBegin()
      const response = await runPasskeyLogin(options)
      await api.authLoginFinish(challenge_id, response)
      await onLoggedIn()
      await navigate({ href: nextPath, replace: true })
    } catch (err: any) {
      if (err?.code === "no_passkeys") {
        setErrorMsg(t("auth.noPasskeysYet"))
      } else {
        setErrorMsg(err?.message || t("auth.loginFailed"))
      }
    } finally {
      setBusy(false)
    }
  }

  const handleCopyCommand = async () => {
    try {
      await navigator.clipboard.writeText(inviteCmd)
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

      <div className="w-full max-w-[400px] flex flex-col items-center">
        <ReedLogo className="h-14 w-14 rounded-xl shadow-sm" />
        <h1 className="mt-5 text-center font-brand text-2xl font-bold tracking-tight text-foreground">
          {t("auth.loginTitle")}
        </h1>

        <div className="mt-6 w-full rounded-xl border border-border bg-card p-6 shadow-xs">
          <Button
            type="button"
            size="lg"
            disabled={busy}
            onClick={handlePasskeyLogin}
            className="w-full font-semibold"
          >
            <Fingerprint className="h-4 w-4" />
            {busy ? t("auth.signingIn") : t("auth.signInWithPasskey")}
          </Button>

          {errorMsg && (
            <div className="mt-4 rounded-lg border border-destructive/35 bg-destructive/10 px-3.5 py-2.5 text-center text-xs text-destructive">
              {errorMsg}
            </div>
          )}

          <div className="mt-5 flex flex-col items-center border-t border-border-subtle pt-4 text-center text-xs leading-relaxed text-muted-foreground">
            <p>
              {t("auth.lockedOutBefore")}{" "}
              <code className="rounded-md bg-surface-subtle px-1.5 py-0.5 font-mono text-[11px] text-foreground">
                {inviteCmd}
              </code>{" "}
              {t("auth.lockedOutAfter")}
            </p>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={handleCopyCommand}
              className="mt-2 h-8 text-xs text-muted-foreground hover:text-foreground"
            >
              {copiedCmd ? (
                <Check className="h-3.5 w-3.5 text-primary" />
              ) : (
                <Copy className="h-3.5 w-3.5" />
              )}
              {copiedCmd ? t("common.copied") : t("auth.copyCommand")}
            </Button>
          </div>
        </div>
      </div>
    </div>
  )
}
