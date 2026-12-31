import React, { useEffect, useState } from "react"
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip as RechartsTooltip, XAxis, YAxis } from "recharts"
import { Activity, Eye, RefreshCw } from "lucide-react"
import { toast } from "sonner"
import { api, type AuditEntry, type AuditSummary } from "@/lib/api"
import { formatAuditTooltipParams, getAuditStatusVariant } from "@/lib/audit-params"
import { formatNumber, formatUnixDate } from "@/lib/utils"
import { AuditDetailDialog } from "@/components/AuditDetailDialog"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { EmptyState } from "@/components/ui/empty-state"
import { Input } from "@/components/ui/input"
import { PageHeader } from "@/components/ui/page-header"
import { SearchInput } from "@/components/ui/search-input"
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "@/components/ui/tooltip"

export function AuditPage() {
  const { language, t } = useLanguage()
  const [entries, setEntries] = useState<AuditEntry[]>([])
  const [total, setTotal] = useState(0)
  const [summary, setSummary] = useState<AuditSummary | null>(null)
  const [tokenFilter, setTokenFilter] = useState("")
  const [endpointFilter, setEndpointFilter] = useState("")
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(true)
  const [selectedEntry, setSelectedEntry] = useState<AuditEntry | null>(null)

  const limit = 40

  const load = async (nextOffset = offset) => {
    setLoading(true)
    try {
      const res = await api.audit({
        token: tokenFilter.trim() || undefined,
        endpoint: endpointFilter.trim() || undefined,
        limit,
        offset: nextOffset,
      })
      setEntries(res.entries)
      setTotal(res.total)
      setSummary(res.summary)
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load(0)
  }, [])

  const handleFilter = (e: React.FormEvent) => {
    e.preventDefault()
    setOffset(0)
    load(0)
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title={t("audit.title")}
        description={t("audit.subtitle")}
        actions={
          <Button variant="outline" size="sm" onClick={() => load(offset)} disabled={loading}>
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />{" "}
            {t("common.refresh")}
          </Button>
        }
      />

      <div className="grid gap-4 lg:grid-cols-12">
        <Card className="lg:col-span-8">
          <CardHeader>
            <CardTitle>{t("audit.dailyVolumeTitle")}</CardTitle>
          </CardHeader>
          <CardContent className="h-56">
            {summary && summary.daily.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={summary.daily}>
                  <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
                  <XAxis dataKey="date" tick={{ fontSize: 11 }} />
                  <YAxis allowDecimals={false} tick={{ fontSize: 11 }} />
                  <RechartsTooltip
                    contentStyle={{
                      backgroundColor: "hsl(var(--card))",
                      borderColor: "hsl(var(--border))",
                      borderRadius: "8px",
                    }}
                  />
                  <Bar dataKey="count" fill="hsl(var(--primary))" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            ) : (
              <EmptyState icon={Activity} description={t("audit.noActivityData")} compact className="h-full" />
            )}
          </CardContent>
        </Card>

        <Card className="lg:col-span-4">
          <CardHeader>
            <CardTitle>{t("audit.topEndpointsTitle")}</CardTitle>
            <CardDescription className="tabular-nums">
              {t("audit.last24hTotal", {
                count: formatNumber(summary?.last_24h ?? 0, language),
              })}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-2">
            {summary?.top_endpoints.length ? (
              <div className="divide-y divide-border-subtle">
                {summary.top_endpoints.map((ep) => (
                  <div key={ep.endpoint} className="flex items-center justify-between gap-2 py-2 first:pt-0 last:pb-0 text-xs min-w-0">
                    <span className="font-mono truncate">{ep.endpoint}</span>
                    <Badge variant="secondary" className="tabular-nums shrink-0">{formatNumber(ep.count, language)}</Badge>
                  </div>
                ))}
              </div>
            ) : (
              <EmptyState icon={Activity} description={t("audit.noRecords")} compact />
            )}
          </CardContent>
        </Card>
      </div>

      <Card className="overflow-hidden">
        <CardHeader>
          <form onSubmit={handleFilter} className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <SearchInput
              placeholder={t("audit.endpointFilterPlaceholder")}
              value={endpointFilter}
              onChange={setEndpointFilter}
              clearLabel={t("common.clearSearch")}
              containerClassName="flex-1"
            />
            <Input
              placeholder={t("audit.tokenFilterPlaceholder")}
              value={tokenFilter}
              onChange={(e) => setTokenFilter(e.target.value)}
              className="sm:w-52"
            />
            <Button type="submit" className="w-full sm:w-auto">
              {t("common.filter")}
            </Button>
          </form>
        </CardHeader>
        <CardContent className="p-0">
          <div className="md:hidden divide-y divide-border-subtle border-t border-border">
            {entries.length === 0 ? (
              <EmptyState icon={Activity} description={t("audit.emptyEntries")} />
            ) : (
              entries.map((entry) => (
                <div key={entry.id} className="p-4 space-y-2 text-xs">
                  <div className="flex items-start justify-between gap-2">
                    <span className="font-mono font-medium break-all">{entry.endpoint}</span>
                    <Badge
                      className="shrink-0 tabular-nums"
                      variant={getAuditStatusVariant(entry.status)}
                    >
                      {entry.status}
                    </Badge>
                  </div>
                  <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-muted-foreground tabular-nums">
                    <Badge variant="outline">{entry.token}</Badge>
                    <span>{formatUnixDate(entry.ts, language)}</span>
                    <span>
                      · {formatNumber(entry.n_results, language)} {t("audit.colResults").toLowerCase()}
                    </span>
                  </div>
                  {entry.params && (
                    <div className="font-mono text-[11px] text-muted-foreground break-all line-clamp-2 rounded-md bg-surface-subtle px-2.5 py-1.5">
                      {entry.params}
                    </div>
                  )}
                  <div className="pt-0.5 flex justify-end">
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="w-full sm:w-auto"
                      onClick={() => setSelectedEntry(entry)}
                      aria-label={t("audit.inspectEntryAria", { endpoint: entry.endpoint })}
                    >
                      <Eye className="h-3.5 w-3.5" />
                      <span>{t("audit.viewDetailsBtn")}</span>
                    </Button>
                  </div>
                </div>
              ))
            )}
          </div>

          <TooltipProvider delayDuration={200}>
            <div className="hidden md:block overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-y border-border bg-surface-subtle text-left text-xs font-medium text-muted-foreground">
                    <th className="px-4 py-3 first:pl-5">{t("audit.colTime")}</th>
                    <th className="px-4 py-3">{t("audit.colToken")}</th>
                    <th className="px-4 py-3">{t("audit.colEndpoint")}</th>
                    <th className="px-4 py-3">{t("audit.colParams")}</th>
                    <th className="px-4 py-3">{t("audit.colResults")}</th>
                    <th className="px-4 py-3">{t("audit.colStatus")}</th>
                    <th className="px-4 py-3 last:pr-5 text-right">
                      <span className="sr-only">{t("audit.colDetails")}</span>
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border-subtle">
                  {entries.length === 0 ? (
                    <tr>
                      <td colSpan={7} className="p-4">
                        <EmptyState icon={Activity} description={t("audit.emptyEntries")} />
                      </td>
                    </tr>
                  ) : (
                    entries.map((entry) => (
                      <tr key={entry.id} className="text-xs hover:bg-surface-subtle/50 transition-colors">
                        <td className="px-4 py-3 first:pl-5 whitespace-nowrap text-muted-foreground tabular-nums">
                          {formatUnixDate(entry.ts, language)}
                        </td>
                        <td className="px-4 py-3">
                          <Badge variant="outline">{entry.token}</Badge>
                        </td>
                        <td className="px-4 py-3 font-mono font-medium">{entry.endpoint}</td>
                        <td className="px-4 py-3 max-w-[280px]">
                          {entry.params ? (
                            <Tooltip>
                              <TooltipTrigger asChild>
                                <button
                                  type="button"
                                  onClick={() => setSelectedEntry(entry)}
                                  className="block w-full cursor-pointer truncate rounded-xs text-left font-mono text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60 focus-visible:ring-offset-1 focus-visible:ring-offset-background"
                                  aria-label={t("audit.inspectParamsAria", { endpoint: entry.endpoint })}
                                >
                                  {entry.params}
                                </button>
                              </TooltipTrigger>
                              <TooltipContent
                                side="top"
                                align="start"
                                collisionPadding={12}
                                className="max-w-md max-h-60 overflow-y-auto border border-border bg-popover px-3 py-2 text-popover-foreground shadow-lg"
                              >
                                <pre className="whitespace-pre-wrap break-all font-mono text-[11px] leading-relaxed">
                                  {formatAuditTooltipParams(entry.params, entry.endpoint)}
                                </pre>
                              </TooltipContent>
                            </Tooltip>
                          ) : (
                            <span className="font-mono text-muted-foreground">—</span>
                          )}
                        </td>
                        <td className="px-4 py-3 tabular-nums">
                          {formatNumber(entry.n_results, language)}
                        </td>
                        <td className="px-4 py-3">
                          <Badge
                            className="tabular-nums"
                            variant={getAuditStatusVariant(entry.status)}
                          >
                            {entry.status}
                          </Badge>
                        </td>
                        <td className="px-4 py-3 last:pr-5 text-right whitespace-nowrap">
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="h-7 px-2 text-xs text-muted-foreground hover:text-foreground"
                            onClick={() => setSelectedEntry(entry)}
                            aria-label={t("audit.inspectEntryAria", { endpoint: entry.endpoint })}
                          >
                            <Eye className="h-3.5 w-3.5" />
                            <span>{t("audit.detailsBtn")}</span>
                          </Button>
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </TooltipProvider>

          {total > limit && (
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between border-t border-border px-5 py-3 text-xs text-muted-foreground">
              <span className="tabular-nums">
                {t("audit.showingRange", {
                  start: offset + 1,
                  end: Math.min(offset + limit, total),
                  total: formatNumber(total, language),
                })}
              </span>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={offset === 0}
                  onClick={() => {
                    const next = Math.max(0, offset - limit)
                    setOffset(next)
                    load(next)
                  }}
                >
                  {t("common.previous")}
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={offset + limit >= total}
                  onClick={() => {
                    const next = offset + limit
                    setOffset(next)
                    load(next)
                  }}
                >
                  {t("common.next")}
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      <AuditDetailDialog
        entry={selectedEntry}
        open={selectedEntry !== null}
        onOpenChange={(open) => {
          if (!open) setSelectedEntry(null)
        }}
      />
    </div>
  )
}
