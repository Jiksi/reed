import React, { useEffect, useState } from "react"
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip as RechartsTooltip, XAxis, YAxis } from "recharts"
import { Activity, RefreshCw, Search } from "lucide-react"
import { toast } from "sonner"
import { api, AuditEntry, AuditSummary } from "@/lib/api"
import { formatUnixDate } from "@/lib/utils"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"

export function AuditPage() {
  const [entries, setEntries] = useState<AuditEntry[]>([])
  const [total, setTotal] = useState(0)
  const [summary, setSummary] = useState<AuditSummary | null>(null)
  const [tokenFilter, setTokenFilter] = useState("")
  const [endpointFilter, setEndpointFilter] = useState("")
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(true)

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
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Audit Log & Analytics</h1>
          <p className="text-sm text-muted-foreground">
            Jejak akses MCP & REST API. Isi pesan WhatsApp tidak pernah dicatat di audit log.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={() => load(offset)} disabled={loading}>
          <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} /> Refresh
        </Button>
      </div>

      {/* Analytics */}
      <div className="grid gap-6 lg:grid-cols-12">
        <Card className="lg:col-span-8">
          <CardHeader>
            <CardTitle className="text-base">Volume Panggilan Harian (14 Hari)</CardTitle>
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
              <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
                Belum ada data aktivitas.
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="lg:col-span-4">
          <CardHeader>
            <CardTitle className="text-base">Top Tools / Endpoints</CardTitle>
            <CardDescription>Total 24 jam terakhir: {summary?.last_24h ?? 0}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2">
            {summary?.top_endpoints.length ? (
              summary.top_endpoints.map((ep) => (
                <div key={ep.endpoint} className="flex items-center justify-between text-xs border-b pb-1.5">
                  <span className="font-mono truncate">{ep.endpoint}</span>
                  <Badge variant="secondary">{ep.count}</Badge>
                </div>
              ))
            ) : (
              <div className="text-xs text-muted-foreground">Belum ada catatan.</div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Filter + Table */}
      <Card>
        <CardHeader>
          <form onSubmit={handleFilter} className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <div className="relative flex-1">
              <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
              <Input
                placeholder="Filter endpoint / tool (mis. mcp:search_messages, /search)…"
                value={endpointFilter}
                onChange={(e) => setEndpointFilter(e.target.value)}
                className="pl-8"
              />
            </div>
            <Input
              placeholder="Filter nama token…"
              value={tokenFilter}
              onChange={(e) => setTokenFilter(e.target.value)}
              className="sm:w-52"
            />
            <Button type="submit" size="sm">
              Filter
            </Button>
          </form>
        </CardHeader>
        <CardContent className="p-0">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-y bg-muted/40 text-left text-xs font-medium text-muted-foreground">
                  <th className="p-3">Waktu</th>
                  <th className="p-3">Token</th>
                  <th className="p-3">Endpoint / Tool</th>
                  <th className="p-3">Parameter</th>
                  <th className="p-3">Hasil</th>
                  <th className="p-3">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {entries.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="p-8 text-center text-muted-foreground">
                      <Activity className="h-6 w-6 mx-auto mb-2 opacity-40" />
                      Belum ada entri audit log yang cocok.
                    </td>
                  </tr>
                ) : (
                  entries.map((entry) => (
                    <tr key={entry.id} className="text-xs">
                      <td className="p-3 whitespace-nowrap text-muted-foreground">
                        {formatUnixDate(entry.ts)}
                      </td>
                      <td className="p-3">
                        <Badge variant="outline">{entry.token}</Badge>
                      </td>
                      <td className="p-3 font-mono font-medium">{entry.endpoint}</td>
                      <td className="p-3 font-mono text-muted-foreground max-w-[280px] truncate">
                        {entry.params || "—"}
                      </td>
                      <td className="p-3">{entry.n_results}</td>
                      <td className="p-3">
                        <Badge
                          variant={
                            entry.status >= 200 && entry.status < 300
                              ? "success"
                              : entry.status >= 400
                              ? "destructive"
                              : "secondary"
                          }
                        >
                          {entry.status}
                        </Badge>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>

          {total > limit && (
            <div className="flex items-center justify-between border-t px-4 py-3 text-xs text-muted-foreground">
              <span>
                Menampilkan {offset + 1}–{Math.min(offset + limit, total)} dari {total}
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
                  Sebelumnya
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
                  Berikutnya
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
