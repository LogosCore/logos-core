import { useId, useState, type ReactNode } from "react"
import { Trash2Icon } from "lucide-react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { Field, FieldLabel } from "@/components/ui/field"
import { Textarea } from "@/components/ui/textarea"

export interface ReasonDeleteDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: ReactNode
  description: ReactNode
  /** Optional monospace command line or snapshot path shown above the reason field. */
  target?: string | null
  confirmLabel?: ReactNode
  pendingLabel?: ReactNode
  pending?: boolean
  error?: string | null
  onConfirm: (reason: string) => void | Promise<void>
}

export function ReasonDeleteDialog(props: ReasonDeleteDialogProps) {
  if (!props.open) return null
  return <ReasonDeleteForm {...props} />
}

function ReasonDeleteForm({
  onOpenChange,
  title,
  description,
  target,
  confirmLabel = "Delete",
  pendingLabel = "Deleting…",
  pending = false,
  error = null,
  onConfirm,
}: ReasonDeleteDialogProps) {
  const [reason, setReason] = useState("")
  const reasonId = useId()
  const trimmed = reason.trim()

  return (
    <ConfirmDialog
      open
      destructive
      pending={pending}
      disabled={trimmed.length === 0}
      title={title}
      description={description}
      error={error}
      confirmLabel={confirmLabel}
      pendingLabel={pendingLabel}
      confirmIcon={<Trash2Icon />}
      onOpenChange={onOpenChange}
      onConfirm={() => {
        if (!trimmed) return
        return onConfirm(trimmed)
      }}
    >
      {target && (
        <p className="rounded-md border bg-muted/40 px-3 py-2 font-mono text-xs break-all">
          {target}
        </p>
      )}
      <Field>
        <FieldLabel htmlFor={reasonId}>Reason</FieldLabel>
        <Textarea
          id={reasonId}
          rows={2}
          value={reason}
          onChange={(e) => setReason(e.target.value)}
          onKeyDown={(e) => {
            if ((e.metaKey || e.ctrlKey) && e.key === "Enter" && trimmed && !pending) {
              e.preventDefault()
              void onConfirm(trimmed)
            }
          }}
          maxLength={500}
          autoFocus
          disabled={pending}
          className="resize-none"
          placeholder="Why is this being deleted? Shown on the record and operation timeline."
        />
      </Field>
    </ConfirmDialog>
  )
}
