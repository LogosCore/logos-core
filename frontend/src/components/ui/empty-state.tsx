import type { ReactNode } from "react"
import { cn } from "@/lib/utils"

export interface EmptyStateProps {
  icon?: ReactNode
  title?: ReactNode
  description?: ReactNode
  /** Optional action buttons or custom content below the description. */
  children?: ReactNode
  size?: "default" | "sm"
  className?: string
}

/**
 * Dashed empty-state container used when a section, list, or card slot has no
 * items to display.
 */
export function EmptyState({
  icon,
  title,
  description,
  children,
  size = "default",
  className,
}: EmptyStateProps) {
  return (
    <div
      className={cn(
        "flex flex-col items-center justify-center rounded-lg border border-dashed text-center text-muted-foreground",
        size === "sm" ? "gap-1.5 p-4" : "gap-2 p-8",
        className,
      )}
    >
      {icon && (
        <div className="flex items-center justify-center text-muted-foreground/60">
          {icon}
        </div>
      )}
      {title && <p className="text-sm font-medium text-foreground/80">{title}</p>}
      {description && <p className="max-w-md text-xs text-muted-foreground">{description}</p>}
      {children}
    </div>
  )
}
