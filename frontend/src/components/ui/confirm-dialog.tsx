import type { ReactNode } from "react"
import { Loader2Icon } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { cn } from "@/lib/utils"

export interface ConfirmDialogProps {
  open: boolean
  onOpenChange?: (open: boolean) => void
  /** Called when the dialog is dismissed via Cancel, Escape, or backdrop click. */
  onCancel?: () => void
  onConfirm: () => void | Promise<void>
  title: ReactNode
  description?: ReactNode
  /** Optional content between description and error/footer (warnings, paths, checkboxes, fields). */
  children?: ReactNode
  /** Error message shown in an alert banner above the footer. */
  error?: string | null
  confirmLabel?: ReactNode
  /** Label shown on the confirm button while `pending` is true. Falls back to `confirmLabel`. */
  pendingLabel?: ReactNode
  cancelLabel?: ReactNode
  /** Optional icon rendered inside the confirm button (replaced by a spinner while `pending`). */
  confirmIcon?: ReactNode
  /** Locks dismissal, disables both buttons, and displays a loading spinner on Confirm. */
  pending?: boolean
  /** Disables the confirm button without blocking Cancel/dismissal. */
  disabled?: boolean
  destructive?: boolean
  /** Extra classes for DialogContent (defaults to `sm:max-w-md`). */
  className?: string
  /** Wraps dialog body in a `<form>` so pressing Enter triggers confirmation. */
  asForm?: boolean
}

/**
 * Shared confirmation dialog for destructive and non-destructive actions.
 * Standardizes width, pending dismissal locking, alert error display, and
 * button states across all confirmation surfaces.
 */
export function ConfirmDialog({
  open,
  onOpenChange,
  onCancel,
  onConfirm,
  title,
  description,
  children,
  error,
  confirmLabel = "Confirm",
  pendingLabel,
  cancelLabel = "Cancel",
  confirmIcon,
  pending = false,
  disabled = false,
  destructive = false,
  className,
  asForm = false,
}: ConfirmDialogProps) {
  function handleClose() {
    if (pending) return
    onCancel?.()
    onOpenChange?.(false)
  }

  const body = (
    <>
      <DialogHeader>
        <DialogTitle>{title}</DialogTitle>
        {description != null && <DialogDescription>{description}</DialogDescription>}
      </DialogHeader>
      {children}
      {error && (
        <div
          role="alert"
          className="rounded-md bg-destructive/15 p-3 text-sm text-destructive"
        >
          {error}
        </div>
      )}
      <DialogFooter>
        <Button
          type="button"
          variant="outline"
          onClick={handleClose}
          disabled={pending}
        >
          {cancelLabel}
        </Button>
        <Button
          type={asForm ? "submit" : "button"}
          variant={destructive ? "destructive" : "default"}
          onClick={asForm ? undefined : () => void onConfirm()}
          disabled={pending || disabled}
        >
          {pending ? (
            <Loader2Icon className="size-4 animate-spin" />
          ) : (
            confirmIcon
          )}
          {pending && pendingLabel != null ? pendingLabel : confirmLabel}
        </Button>
      </DialogFooter>
    </>
  )

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) handleClose()
        else onOpenChange?.(true)
      }}
    >
      <DialogContent className={cn("sm:max-w-md", className)}>
        {asForm ? (
          <form
            className="flex min-w-0 flex-col gap-4"
            onSubmit={(e) => {
              e.preventDefault()
              if (!pending && !disabled) void onConfirm()
            }}
          >
            {body}
          </form>
        ) : (
          body
        )}
      </DialogContent>
    </Dialog>
  )
}
