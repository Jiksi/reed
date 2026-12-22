export const GROUP_COLORS = [
  {
    id: "emerald",
    dot: "bg-emerald-500",
    pill: "border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300",
    pillActive: "border-emerald-600 bg-emerald-600 text-white dark:border-emerald-500 dark:bg-emerald-500 dark:text-emerald-950",
  },
  {
    id: "blue",
    dot: "bg-blue-500",
    pill: "border-blue-500/30 bg-blue-500/10 text-blue-700 dark:text-blue-300",
    pillActive: "border-blue-600 bg-blue-600 text-white dark:border-blue-500 dark:bg-blue-500 dark:text-blue-950",
  },
  {
    id: "violet",
    dot: "bg-violet-500",
    pill: "border-violet-500/30 bg-violet-500/10 text-violet-700 dark:text-violet-300",
    pillActive: "border-violet-600 bg-violet-600 text-white dark:border-violet-500 dark:bg-violet-500 dark:text-violet-950",
  },
  {
    id: "amber",
    dot: "bg-amber-500",
    pill: "border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300",
    pillActive: "border-amber-600 bg-amber-600 text-white dark:border-amber-500 dark:bg-amber-500 dark:text-amber-950",
  },
  {
    id: "rose",
    dot: "bg-rose-500",
    pill: "border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300",
    pillActive: "border-rose-600 bg-rose-600 text-white dark:border-rose-500 dark:bg-rose-500 dark:text-rose-950",
  },
  {
    id: "cyan",
    dot: "bg-cyan-500",
    pill: "border-cyan-500/30 bg-cyan-500/10 text-cyan-700 dark:text-cyan-300",
    pillActive: "border-cyan-600 bg-cyan-600 text-white dark:border-cyan-500 dark:bg-cyan-500 dark:text-cyan-950",
  },
  {
    id: "slate",
    dot: "bg-slate-500",
    pill: "border-slate-500/30 bg-slate-500/10 text-slate-700 dark:text-slate-300",
    pillActive: "border-slate-600 bg-slate-600 text-white dark:border-slate-400 dark:bg-slate-400 dark:text-slate-950",
  },
] as const

export type GroupColorId = (typeof GROUP_COLORS)[number]["id"]

const DEFAULT_STYLE = GROUP_COLORS[0]

export function getGroupColorStyle(color?: string) {
  if (!color) return DEFAULT_STYLE
  return GROUP_COLORS.find((c) => c.id === color) ?? DEFAULT_STYLE
}
