import type { ReactNode } from "react"
import { cn } from "@/lib/utils"

export type StatusTone = "success" | "warning" | "danger" | "info" | "muted"

const TONE_TEXT: Record<StatusTone, string> = {
  success: "text-emerald-600 dark:text-emerald-400",
  warning: "text-amber-600 dark:text-amber-400",
  danger: "text-destructive",
  info: "text-sky-600 dark:text-sky-400",
  muted: "text-muted-foreground",
}

const TONE_DOT: Record<StatusTone, string> = {
  success: "bg-emerald-600 dark:bg-emerald-400",
  warning: "bg-amber-600 dark:bg-amber-400",
  danger: "bg-destructive",
  info: "bg-sky-600 dark:bg-sky-400",
  muted: "bg-muted-foreground/50",
}

export interface StatusDotProps {
  tone: StatusTone
  size?: "default" | "sm"
  children: ReactNode
  className?: string
}

/**
 * Compact colored status dot paired with a text label (e.g. Active / Inactive,
 * installed version state). Keeps dot size, spacing, and semantic colors
 * consistent across tables and lists.
 */
export function StatusDot({
  tone,
  size = "default",
  children,
  className,
}: StatusDotProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center whitespace-nowrap",
        size === "sm" ? "gap-1 text-xs" : "gap-1.5 text-sm",
        TONE_TEXT[tone],
        className,
      )}
    >
      <span
        aria-hidden="true"
        className={cn(
          "shrink-0 rounded-full",
          size === "sm" ? "size-1.5" : "size-2",
          TONE_DOT[tone],
        )}
      />
      {children}
    </span>
  )
}
