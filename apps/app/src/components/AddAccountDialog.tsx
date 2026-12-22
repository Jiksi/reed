import { useEffect, useState } from "react"
import { QRCodeSVG } from "qrcode.react"
import { AlertCircle, CheckCircle2, QrCode, RefreshCw, Smartphone } from "lucide-react"
import { toast } from "sonner"
import { api, type AccountWithStatus } from "@/lib/api"
import { GROUP_COLORS } from "@/lib/groups"
import { cn } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { useTheme } from "@/components/ThemeProvider"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"

interface AddAccountDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  accounts: AccountWithStatus[]
  onCreated: (account: AccountWithStatus) => void
}

export function AddAccountDialog({
  open,
  onOpenChange,
  accounts,
  onCreated,
}: AddAccountDialogProps) {
  const { t } = useLanguage()
  const { theme } = useTheme()
  const isDark = theme === "dark"
  const qrBg = isDark ? "#EFF7F2" : "#FFFFFF"
  const qrFg = isDark ? "#0B1E1A" : "#103D33"

  const [name, setName] = useState("")
  const [color, setColor] = useState<string>("blue")
  const [creating, setCreating] = useState(false)
  const [createdAccount, setCreatedAccount] = useState<AccountWithStatus | null>(null)
  const [reconnecting, setReconnecting] = useState(false)

  useEffect(() => {
    if (!open) {
      setName("")
      const nextColor = GROUP_COLORS[accounts.length % GROUP_COLORS.length]?.id ?? "blue"
      setColor(nextColor)
      setCreatedAccount(null)
      setCreating(false)
      setReconnecting(false)
    }
  }, [open, accounts.length])

  // Track live SSE updates for the newly created account
  const liveAccount = createdAccount
    ? accounts.find((a) => a.id === createdAccount.id) ?? createdAccount
    : null
  const liveStatus = liveAccount?.status

  const handleCreate = async () => {
    const trimmed = name.trim()
    if (!trimmed) {
      toast.error(t("accounts.nameRequired"))
      return
    }
    setCreating(true)
    try {
      const created = await api.createAccount({ name: trimmed, color })
      setCreatedAccount(created)
      onCreated(created)
      toast.success(t("accounts.createdToast", { name: created.name }))
    } catch (err: any) {
      toast.error(err.message || t("accounts.createError"))
    } finally {
      setCreating(false)
    }
  }

  const handleRetryQr = async () => {
    if (!liveAccount) return
    setReconnecting(true)
    try {
      const st = await api.accountConnect(liveAccount.id)
      setCreatedAccount((prev) => (prev ? { ...prev, status: st } : prev))
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setReconnecting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Smartphone className="h-4 w-4 text-primary" />
            {liveAccount ? t("accounts.pairTitle", { name: liveAccount.name }) : t("accounts.addTitle")}
          </DialogTitle>
          <DialogDescription>
            {liveAccount ? t("accounts.pairDesc") : t("accounts.addDesc")}
          </DialogDescription>
        </DialogHeader>

        {!liveAccount ? (
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="account-name">{t("accounts.nameLabel")}</Label>
              <Input
                id="account-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={t("accounts.namePlaceholder")}
                maxLength={64}
                onKeyDown={(e) => {
                  if (e.key === "Enter" && !creating) {
                    e.preventDefault()
                    void handleCreate()
                  }
                }}
              />
            </div>

            <div className="space-y-2">
              <Label>{t("accounts.colorLabel")}</Label>
              <div className="flex flex-wrap gap-2">
                {GROUP_COLORS.map((c) => (
                  <button
                    key={c.id}
                    type="button"
                    onClick={() => setColor(c.id)}
                    aria-label={c.id}
                    className={cn(
                      "flex h-7 w-7 items-center justify-center rounded-full border-2 transition-transform",
                      color === c.id ? "border-foreground scale-110" : "border-transparent hover:scale-105"
                    )}
                  >
                    <span className={cn("h-4 w-4 rounded-full", c.dot)} />
                  </button>
                ))}
              </div>
            </div>

            <DialogFooter>
              <Button variant="outline" onClick={() => onOpenChange(false)} disabled={creating}>
                {t("common.cancel")}
              </Button>
              <Button onClick={handleCreate} disabled={creating || !name.trim()}>
                {creating ? (
                  <>
                    <RefreshCw className="h-3.5 w-3.5 animate-spin" />
                    {t("accounts.creating")}
                  </>
                ) : (
                  <>
                    <QrCode className="h-3.5 w-3.5" />
                    {t("accounts.createAndShowQr")}
                  </>
                )}
              </Button>
            </DialogFooter>
          </div>
        ) : (
          <div className="space-y-4">
            {liveStatus?.state === "connected" ? (
              <div className="flex flex-col items-center gap-3 rounded-xl border border-[#103D33]/20 bg-[#8CF5BE]/20 p-5 text-center dark:border-[#8CF5BE]/25 dark:bg-[#103D33]/50">
                <CheckCircle2 className="h-10 w-10 text-emerald-600 dark:text-[#8CF5BE]" />
                <div className="space-y-1">
                  <div className="font-semibold">
                    {t("accounts.connectedSuccess", { name: liveAccount.name })}
                  </div>
                  <div className="text-xs text-muted-foreground">
                    {liveStatus.phone ? `+${liveStatus.phone}` : ""}
                    {liveStatus.push_name ? ` · ${liveStatus.push_name}` : ""}
                  </div>
                </div>
              </div>
            ) : liveStatus?.state === "qr_pending" && liveStatus.qr_code ? (
              <div className="flex flex-col items-center gap-3 rounded-xl border border-border bg-muted/40 p-4 dark:border-[#8CF5BE]/15 dark:bg-[#0B1E1A]/75">
                <div className="rounded-xl border border-border/80 bg-white p-2.5 shadow-xs dark:border-[#8CF5BE]/25 dark:bg-[#EFF7F2]">
                  <QRCodeSVG
                    value={liveStatus.qr_code}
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
            ) : liveStatus?.state === "error" || liveStatus?.state === "logged_out" ? (
              <div className="flex items-start gap-3 rounded-lg border border-destructive/30 bg-destructive/5 p-3.5 text-sm">
                <AlertCircle className="h-4 w-4 text-destructive shrink-0 mt-0.5" />
                <div className="space-y-1 min-w-0">
                  <div className="font-medium text-destructive">
                    {t(`waState.${liveStatus.state}` as any)}
                  </div>
                  {liveStatus.last_error && (
                    <p className="text-xs text-muted-foreground break-words">
                      {liveStatus.last_error}
                    </p>
                  )}
                </div>
              </div>
            ) : (
              <div className="flex flex-col items-center justify-center gap-2 rounded-xl border border-dashed p-8 text-center text-xs text-muted-foreground">
                <RefreshCw className="h-6 w-6 animate-spin text-primary" />
                <span>{t("accounts.waitingForQr")}</span>
              </div>
            )}

            <DialogFooter className="gap-2 sm:gap-0">
              {liveStatus?.state !== "connected" && (
                <Button variant="outline" onClick={handleRetryQr} disabled={reconnecting}>
                  <RefreshCw className={cn("h-3.5 w-3.5", reconnecting && "animate-spin")} />
                  {t("accounts.refreshQr")}
                </Button>
              )}
              <Button onClick={() => onOpenChange(false)}>
                {liveStatus?.state === "connected" ? t("common.done") : t("common.close")}
              </Button>
            </DialogFooter>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}
