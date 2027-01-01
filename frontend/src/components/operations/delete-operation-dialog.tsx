import { useState } from "react"
import { toast } from "sonner"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useDeleteOperation } from "@/graphql/hooks/operations"
import { useOperationStore } from "@/stores/operations"

export function DeleteOperationDialog() {
  const deleteDialogOpen = useOperationStore((s) => s.deleteDialogOpen)
  const selectedOperation = useOperationStore((s) => s.selectedOperation)
  const closeDialogs = useOperationStore((s) => s.closeDialogs)
  const deleteOperation = useDeleteOperation()
  const [error, setError] = useState<string | null>(null)

  async function handleDelete() {
    if (!selectedOperation) return
    const { id, name } = selectedOperation
    setError(null)

    try {
      await deleteOperation.mutateAsync(id)
      toast.success(`Operation "${name}" deleted`)
      closeDialogs()
    } catch (err) {
      setError(errorMessage(err, "Failed to delete operation"))
    }
  }

  return (
    <ConfirmDialog
      open={deleteDialogOpen}
      onCancel={() => {
        closeDialogs()
        setError(null)
      }}
      onConfirm={handleDelete}
      title="Delete Operation"
      description={
        <>
          Are you sure you want to delete{" "}
          <span className="font-medium text-foreground">
            {selectedOperation?.name}
          </span>
          ? This will remove all members and associated data. This action cannot be undone.
        </>
      }
      error={error}
      confirmLabel="Delete"
      pendingLabel="Deleting…"
      pending={deleteOperation.isPending}
      destructive
    />
  )
}
