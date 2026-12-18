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
          <div className="py-8 text-center text-sm text-muted-foreground">
            {t("chats.calculatingStats")}
          </div>
        ) : stats ? (
          <div className="space-y-5">
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-2.5 sm:gap-3">
              <div className="rounded-lg border p-3">
                <div className="text-xs text-muted-foreground">{t("chats.totalMessages")}</div>
                <div className="text-xl font-bold">
                  {formatNumber(stats.total_messages, language)}
                </div>
              </div>
              <div className="rounded-lg border p-3">
                <div className="text-xs text-muted-foreground">{t("chats.oldestMessage")}</div>
                <div className="text-xs font-medium mt-1">
                  {formatUnixDate(stats.oldest_ts, language)}
                </div>
              </div>
              <div className="rounded-lg border p-3">
                <div className="text-xs text-muted-foreground">{t("chats.newestMessage")}</div>
                <div className="text-xs font-medium mt-1">
                  {formatUnixDate(stats.newest_ts, language)}
                </div>
              </div>
            </div>

            {stats.daily_counts.length > 0 && (
              <div>
                <div className="text-xs font-medium mb-2">{t("chats.dailyActivity30d")}</div>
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
                <div className="text-xs font-medium mb-2">{t("chats.topSenders")}</div>
                <div className="space-y-1.5 max-h-40 overflow-y-auto">
                  {stats.top_senders.map((s) => (
                    <div
                      key={s.sender}
                      className="flex items-center justify-between text-xs border-b pb-1"
                    >
                      <span className="truncate">{s.sender}</span>
                      <Badge variant="secondary">{formatNumber(s.count, language)}</Badge>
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
