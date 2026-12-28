import * as React from "react"
import { cn } from "@/lib/utils"

interface EmptyStateProps {
  icon?: React.ComponentType<{ className?: string }>
  title?: string
  description: React.ReactNode
  action?: React.ReactNode
  compact?: boolean
  className?: string
}

export function EmptyState({
  icon: Icon,
  title,
  description,
  action,
  compact = false,
  className,
}: EmptyStateProps) {
  return (
    <div
      className={cn(
        "flex flex-col items-center justify-center text-center",
        compact ? "py-6 px-4 gap-2" : "py-10 px-6 gap-3",
        className
      )}
    >
      {Icon && (
        <div className="flex h-10 w-10 items-center justify-center rounded-xl border border-border-subtle bg-surface-subtle text-muted-foreground">
          <Icon className="h-5 w-5" />
        </div>
      )}
      <div className="max-w-md space-y-1">
        {title && (
          <div className="font-brand text-sm font-semibold text-foreground">{title}</div>
        )}
        <p className="text-sm leading-relaxed text-muted-foreground">{description}</p>
      </div>
      {action && <div className="pt-1">{action}</div>}
    </div>
  )
}
