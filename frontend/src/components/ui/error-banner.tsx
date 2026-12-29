import type { ReactNode } from "react"
import { cn } from "@/lib/utils"

export interface ErrorBannerProps {
  children: ReactNode
  size?: "default" | "sm"
  className?: string
}

/**
 * Inline destructive alert banner for query, form, and action errors.
 * Always exposes `role="alert"` for screen readers.
 */
export function ErrorBanner({
  children,
  size = "default",
  className,
}: ErrorBannerProps) {
  if (children == null || children === false) return null

  return (
    <div
      role="alert"
      className={cn(
        "rounded-lg bg-destructive/15 text-destructive",
        size === "sm" ? "px-2.5 py-1.5 text-xs" : "p-3 text-sm",
        className,
      )}
    >
      {children}
    </div>
  )
}
