import * as React from "react"
import { cn } from "@/lib/utils"

interface PageHeaderProps {
  title: string
  description?: React.ReactNode
  meta?: React.ReactNode
  actions?: React.ReactNode
  className?: string
}

export function PageHeader({ title, description, meta, actions, className }: PageHeaderProps) {
  return (
    <div
      className={cn(
        "flex flex-wrap items-end justify-between gap-x-6 gap-y-3 border-b border-border-subtle pb-4",
        className
      )}
    >
      <div className="min-w-[240px] flex-1 space-y-1">
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="font-brand text-xl font-bold tracking-tight text-foreground sm:text-2xl">
            {title}
          </h2>
          {meta}
        </div>
        {description && (
          <p className="max-w-2xl text-sm leading-relaxed text-muted-foreground">{description}</p>
        )}
      </div>
      {actions && (
        <div className="flex flex-wrap items-center gap-2 max-w-full">{actions}</div>
      )}
    </div>
  )
}
