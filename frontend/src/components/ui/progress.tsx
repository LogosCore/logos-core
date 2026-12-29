import { cn } from "@/lib/utils"

export interface ProgressProps {
  /** Percentage from 0 to 100. Omit or pass null for indeterminate state. */
  value?: number | null
  role?: "progressbar" | "meter"
  "aria-label"?: string
  "aria-hidden"?: boolean
  className?: string
  indicatorClassName?: string
}

/**
 * Horizontal progress / meter bar with consistent track radius, clamping,
 * and ARIA attributes.
 */
export function Progress({
  value,
  role = "progressbar",
  "aria-label": ariaLabel,
  "aria-hidden": ariaHidden,
  className,
  indicatorClassName,
}: ProgressProps) {
  const determinate = typeof value === "number" && Number.isFinite(value)
  const clamped = determinate ? Math.max(0, Math.min(100, value)) : undefined

  return (
    <div
      role={ariaHidden ? undefined : role}
      aria-label={ariaHidden ? undefined : ariaLabel}
      aria-hidden={ariaHidden || undefined}
      aria-valuemin={ariaHidden ? undefined : 0}
      aria-valuemax={ariaHidden ? undefined : 100}
      aria-valuenow={ariaHidden || !determinate ? undefined : Math.round(clamped!)}
      className={cn(
        "h-1.5 w-full overflow-hidden rounded-full bg-muted",
        className,
      )}
    >
      <div
        className={cn(
          "h-full rounded-full bg-primary transition-[width]",
          !determinate && "w-1/3 animate-pulse",
          indicatorClassName,
        )}
        style={determinate ? { width: `${clamped}%` } : undefined}
      />
    </div>
  )
}
