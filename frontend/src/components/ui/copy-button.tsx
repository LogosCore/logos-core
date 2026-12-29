import { useCallback, useEffect, useRef, useState } from "react"
import { CheckIcon, CopyIcon } from "lucide-react"
import { toast } from "sonner"
import type { VariantProps } from "class-variance-authority"
import { Button, type buttonVariants } from "@/components/ui/button"
import { cn } from "@/lib/utils"

const DEFAULT_RESET_MS = 1500

export interface UseCopyFeedbackOptions {
  /** Label used in toast notifications (e.g. "token", "command"). */
  label?: string
  /** Show a success toast when copied (error toasts are always shown unless silent). */
  showToast?: boolean
  /** Suppress error toasts as well (e.g. best-effort editor hint copy). */
  silentError?: boolean
  resetMs?: number
}

/**
 * Shared clipboard-copy hook with timed check-icon feedback and unmount
 * timer cleanup.
 */
export function useCopyFeedback({
  label,
  showToast = false,
  silentError = false,
  resetMs = DEFAULT_RESET_MS,
}: UseCopyFeedbackOptions = {}) {
  const [copied, setCopied] = useState(false)
  const timerRef = useRef<number | null>(null)

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) window.clearTimeout(timerRef.current)
    }
  }, [])

  const copy = useCallback(
    async (text: string) => {
      if (!text) {
        if (showToast && label) toast.info(`No ${label} to copy`)
        return false
      }
      if (!navigator.clipboard) {
        if (!silentError) toast.error(label ? `Failed to copy ${label}` : "Failed to copy to clipboard")
        return false
      }
      try {
        await navigator.clipboard.writeText(text)
        setCopied(true)
        if (showToast && label) toast.success(`Copied ${label}`)
        if (timerRef.current !== null) window.clearTimeout(timerRef.current)
        timerRef.current = window.setTimeout(() => {
          setCopied(false)
          timerRef.current = null
        }, resetMs)
        return true
      } catch {
        if (!silentError) {
          toast.error(label ? `Failed to copy ${label}` : "Failed to copy to clipboard")
        }
        return false
      }
    },
    [label, showToast, silentError, resetMs],
  )

  return { copied, copy }
}

export interface CopyButtonProps
  extends Omit<React.ComponentProps<typeof Button>, "onClick" | "children" | "value">,
    VariantProps<typeof buttonVariants> {
  /** Text (or lazy getter) to copy to the clipboard. */
  value: string | (() => string)
  /** Human-readable name for aria-label, title, and toast (e.g. "token", "WebDAV URL"). */
  label: string
  /** Whether to show a success toast in addition to the check-icon swap. Defaults to true. */
  showToast?: boolean
  iconClassName?: string
}

/**
 * Icon button that copies `value` to the clipboard and briefly swaps its
 * CopyIcon for a green CheckIcon.
 */
export function CopyButton({
  value,
  label,
  showToast = true,
  variant = "ghost",
  size = "icon-sm",
  iconClassName = "size-3.5",
  className,
  title,
  "aria-label": ariaLabel,
  ...props
}: CopyButtonProps) {
  const { copied, copy } = useCopyFeedback({ label, showToast })

  return (
    <Button
      type="button"
      variant={variant}
      size={size}
      onClick={() => void copy(typeof value === "function" ? value() : value)}
      aria-label={ariaLabel ?? `Copy ${label}`}
      title={title ?? (copied ? "Copied" : `Copy ${label}`)}
      className={className}
      {...props}
    >
      {copied ? (
        <CheckIcon className={cn(iconClassName, "text-emerald-600 dark:text-emerald-400")} />
      ) : (
        <CopyIcon className={iconClassName} />
      )}
    </Button>
  )
}
