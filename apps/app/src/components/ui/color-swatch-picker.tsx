import { Check } from "lucide-react"
import { GROUP_COLORS } from "@/lib/groups"
import { cn } from "@/lib/utils"

interface ColorSwatchPickerProps {
  value: string
  onChange: (colorId: string) => void
  size?: "sm" | "default"
  className?: string
}

export function ColorSwatchPicker({
  value,
  onChange,
  size = "default",
  className,
}: ColorSwatchPickerProps) {
  const swatchSize = size === "sm" ? "h-6 w-6" : "h-7 w-7"
  const checkSize = size === "sm" ? "h-3 w-3" : "h-3.5 w-3.5"

  return (
    <div role="radiogroup" className={cn("flex flex-wrap items-center gap-2", className)}>
      {GROUP_COLORS.map((c) => {
        const selected = value === c.id
        return (
          <button
            key={c.id}
            type="button"
            role="radio"
            aria-checked={selected}
            aria-label={c.id}
            onClick={() => onChange(c.id)}
            className={cn(
              "inline-flex items-center justify-center rounded-full transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60 focus-visible:ring-offset-2 focus-visible:ring-offset-background",
              swatchSize,
              c.dot,
              selected
                ? "ring-2 ring-foreground ring-offset-2 ring-offset-background scale-105"
                : "opacity-80 hover:opacity-100 hover:scale-105"
            )}
          >
            {selected && <Check className={cn(checkSize, "text-white stroke-[2.5]")} />}
          </button>
        )
      })}
    </div>
  )
}
