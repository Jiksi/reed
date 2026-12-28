import {
  Bar,
  BarChart,
  ResponsiveContainer,
  Tooltip as RechartsTooltip,
  XAxis,
  YAxis,
} from "recharts"
import type { ChatStats } from "@/lib/api"
import { formatNumber, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Skeleton } from "@/components/ui/skeleton"

interface ChatStatsDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  selectedChat: string
  loading: boolean
  stats: ChatStats | null
}

export function ChatStatsDialog({
  open,
  onOpenChange,
  selectedChat,
  loading,
  stats,
}: ChatStatsDialogProps) {
  const { language, t } = useLanguage()

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>{t("chats.statsDialogTitle", { chat: selectedChat })}</DialogTitle>
          <DialogDescription>{t("chats.statsDialogDesc")}</DialogDescription>
        </DialogHeader>
        {loading ? (
          <div className="space-y-5" aria-label={t("chats.calculatingStats")}>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
              {[0, 1, 2].map((i) => (
                <div key={i} className="rounded-lg border border-border bg-surface-subtle/60 p-4 space-y-2">
                  <Skeleton className="h-3.5 w-24" />
                  <Skeleton className="h-6 w-20" />
                </div>
              ))}
            </div>
            <Skeleton className="h-44 w-full rounded-lg" />
            <div className="space-y-2">
              <Skeleton className="h-4 w-32" />
              <Skeleton className="h-9 w-full rounded-lg" />
              <Skeleton className="h-9 w-full rounded-lg" />
            </div>
          </div>
        ) : stats ? (
          <div className="space-y-5">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div className="rounded-lg border border-border bg-surface-subtle/60 p-4">
                <div className="text-xs text-muted-foreground">{t("chats.totalMessages")}</div>
                <div className="mt-1 font-brand text-2xl font-bold tabular-nums">
                  {formatNumber(stats.total_messages, language)}
                </div>
              </div>
              <div className="rounded-lg border border-border bg-surface-subtle/60 p-4">
                <div className="text-xs text-muted-foreground">{t("chats.oldestMessage")}</div>
                <div className="mt-1.5 text-xs font-medium tabular-nums">
                  {formatUnixDate(stats.oldest_ts, language)}
                </div>
              </div>
              <div className="rounded-lg border border-border bg-surface-subtle/60 p-4">
                <div className="text-xs text-muted-foreground">{t("chats.newestMessage")}</div>
                <div className="mt-1.5 text-xs font-medium tabular-nums">
                  {formatUnixDate(stats.newest_ts, language)}
                </div>
              </div>
            </div>

            {stats.daily_counts.length > 0 && (
              <div>
                <div className="mb-2.5 text-xs font-medium text-foreground">{t("chats.dailyActivity30d")}</div>
                <div className="h-44">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={stats.daily_counts}>
                      <XAxis dataKey="date" tick={{ fontSize: 10 }} />
                      <YAxis allowDecimals={false} tick={{ fontSize: 10 }} />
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
                </div>
              </div>
            )}

            {stats.top_senders.length > 0 && (
              <div>
                <div className="mb-2 text-xs font-medium text-foreground">{t("chats.topSenders")}</div>
                <div className="max-h-44 divide-y divide-border-subtle overflow-y-auto rounded-lg border border-border">
                  {stats.top_senders.map((s) => (
                    <div
                      key={s.sender}
                      className="flex items-center justify-between gap-2 px-3 py-2 text-xs"
                    >
                      <span className="truncate font-medium">{s.sender}</span>
                      <Badge variant="secondary" className="tabular-nums shrink-0">
                        {formatNumber(s.count, language)}
                      </Badge>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
