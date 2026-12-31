import { useEffect, useMemo, useRef, useState } from "react"
import { Check, Copy } from "lucide-react"
import { toast } from "sonner"
import type { AuditEntry } from "@/lib/api"
import {
  getAuditStatusVariant,
  getCopyableAuditParams,
  parseAuditParams,
} from "@/lib/audit-params"
import { formatNumber, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

interface AuditDetailDialogProps {
  entry: AuditEntry | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function AuditDetailDialog({
  entry,
  open,
  onOpenChange,
}: AuditDetailDialogProps) {
  const { language, t } = useLanguage()
  const [copied, setCopied] = useState(false)
  const copyTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  const parsed = useMemo(
    () => (entry ? parseAuditParams(entry.params, entry.endpoint) : null),
    [entry]
  )

  useEffect(() => {
    setCopied(false)
    if (copyTimerRef.current) {
      clearTimeout(copyTimerRef.current)
      copyTimerRef.current = null
    }
  }, [entry?.id, open])

  useEffect(() => {
    return () => {
      if (copyTimerRef.current) {
        clearTimeout(copyTimerRef.current)
      }
    }
  }, [])

  const handleCopyParams = async () => {
    if (!parsed || parsed.kind === "empty") return
    const text = getCopyableAuditParams(parsed)
    try {
      await navigator.clipboard.writeText(text)
      setCopied(true)
      toast.success(t("common.copied"))
      if (copyTimerRef.current) {
        clearTimeout(copyTimerRef.current)
      }
      copyTimerRef.current = setTimeout(() => {
        setCopied(false)
        copyTimerRef.current = null
      }, 2000)
    } catch {
      toast.error(t("common.copyError"))
    }
  }

  const formatLabel =
    parsed?.kind === "json"
      ? t("audit.formatJson")
      : parsed?.kind === "query"
        ? t("audit.formatQuery")
        : parsed?.kind === "raw"
          ? t("audit.formatRaw")
          : null

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl">
        {entry && parsed && (
          <>
            <DialogHeader>
              <DialogTitle className="flex flex-wrap items-center gap-2">
                <span>{t("audit.detailDialogTitle")}</span>
                <span className="font-mono text-xs font-normal text-muted-foreground tabular-nums">
                  #{entry.id}
                </span>
              </DialogTitle>
              <DialogDescription className="font-mono text-xs break-all text-foreground/80">
                {entry.endpoint}
              </DialogDescription>
            </DialogHeader>

            <div className="space-y-4 min-w-0">
              <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                <div className="rounded-lg border border-border bg-surface-subtle/60 px-3.5 py-2.5 min-w-0">
                  <div className="text-[11px] font-medium text-muted-foreground">
                    {t("audit.colTime")}
                  </div>
                  <div className="mt-1 text-xs font-medium tabular-nums">
                    {formatUnixDate(entry.ts, language)}
                  </div>
                </div>

                <div className="rounded-lg border border-border bg-surface-subtle/60 px-3.5 py-2.5 min-w-0">
                  <div className="text-[11px] font-medium text-muted-foreground">
                    {t("audit.colToken")}
                  </div>
                  <div className="mt-1">
                    <Badge variant="outline" className="max-w-full truncate font-mono">
                      {entry.token}
                    </Badge>
                  </div>
                </div>

                <div className="rounded-lg border border-border bg-surface-subtle/60 px-3.5 py-2.5 min-w-0">
                  <div className="text-[11px] font-medium text-muted-foreground">
                    {t("audit.colStatus")}
                  </div>
                  <div className="mt-1">
                    <Badge
                      className="tabular-nums"
                      variant={getAuditStatusVariant(entry.status)}
                    >
                      {entry.status}
                    </Badge>
                  </div>
                </div>

                <div className="rounded-lg border border-border bg-surface-subtle/60 px-3.5 py-2.5 min-w-0">
                  <div className="text-[11px] font-medium text-muted-foreground">
                    {t("audit.colResults")}
                  </div>
                  <div className="mt-1 text-xs font-medium tabular-nums">
                    {formatNumber(entry.n_results, language)}
                  </div>
                </div>

                <div className="rounded-lg border border-border bg-surface-subtle/60 px-3.5 py-2.5 min-w-0 sm:col-span-2">
                  <div className="text-[11px] font-medium text-muted-foreground">
                    {t("audit.colEndpoint")}
                  </div>
                  <div className="mt-1 font-mono text-xs font-medium break-all">
                    {entry.endpoint}
                  </div>
                </div>
              </div>

              <div className="space-y-2 min-w-0">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-medium text-foreground">
                      {t("audit.detailParamsLabel")}
                    </span>
                    {formatLabel && (
                      <Badge variant="secondary" className="font-mono text-[10px]">
                        {formatLabel}
                      </Badge>
                    )}
                  </div>
                  {parsed.kind !== "empty" && (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={handleCopyParams}
                    >
                      {copied ? (
                        <>
                          <Check className="h-3.5 w-3.5 text-success" />
                          <span>{t("audit.copiedShort")}</span>
                        </>
                      ) : (
                        <>
                          <Copy className="h-3.5 w-3.5" />
                          <span>{t("audit.copyParams")}</span>
                        </>
                      )}
                    </Button>
                  )}
                </div>

                {parsed.kind === "empty" && (
                  <div className="rounded-lg border border-dashed border-border bg-surface-subtle/40 px-3.5 py-4 text-xs text-muted-foreground">
                    {t("audit.noParams")}
                  </div>
                )}

                {parsed.kind === "json" && (
                  <pre className="max-h-72 overflow-auto rounded-lg border border-border bg-surface-code p-3.5 font-mono text-xs leading-relaxed text-surface-code-foreground whitespace-pre-wrap break-words">
                    {parsed.formatted}
                  </pre>
                )}

                {parsed.kind === "query" && (
                  <div className="space-y-3">
                    <div className="overflow-hidden rounded-lg border border-border">
                      <dl className="divide-y divide-border-subtle">
                        {parsed.pairs.map((pair, idx) => (
                          <div
                            key={`${pair.key}-${idx}`}
                            className="grid grid-cols-1 gap-1 px-3 py-2 text-xs sm:grid-cols-[minmax(120px,auto)_1fr] sm:gap-3"
                          >
                            <dt className="font-mono font-medium text-muted-foreground break-all">
                              {pair.key}
                            </dt>
                            <dd className="font-mono text-foreground break-all">
                              {pair.value !== "" ? (
                                pair.value
                              ) : (
                                <span className="italic text-muted-foreground">
                                  {t("audit.emptyValue")}
                                </span>
                              )}
                            </dd>
                          </div>
                        ))}
                      </dl>
                    </div>

                    <div className="space-y-1.5">
                      <div className="text-[11px] font-medium text-muted-foreground">
                        {t("audit.rawParamsLabel")}
                      </div>
                      <pre className="max-h-32 overflow-auto rounded-lg border border-border bg-surface-subtle px-3 py-2 font-mono text-[11px] leading-relaxed text-muted-foreground whitespace-pre-wrap break-all">
                        {parsed.raw}
                      </pre>
                    </div>
                  </div>
                )}

                {parsed.kind === "raw" && (
                  <pre className="max-h-72 overflow-auto rounded-lg border border-border bg-surface-code p-3.5 font-mono text-xs leading-relaxed text-surface-code-foreground whitespace-pre-wrap break-all">
                    {parsed.raw}
                  </pre>
                )}
              </div>
            </div>

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
              >
                {t("common.close")}
              </Button>
            </DialogFooter>
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}
