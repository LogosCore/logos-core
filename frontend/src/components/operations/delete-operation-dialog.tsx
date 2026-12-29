import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useOperationStore } from "@/stores/operations"
import { useDeleteOperation } from "@/graphql/hooks/operations"

export function DeleteOperationDialog() {
  const deleteDialogOpen = useOperationStore((s) => s.deleteDialogOpen)
  const selectedOperation = useOperationStore((s) => s.selectedOperation)
  const closeDialogs = useOperationStore((s) => s.closeDialogs)
  const deleteOperation = useDeleteOperation()
  const [error, setError] = useState<string | null>(null)

  async function handleDelete() {
    if (!selectedOperation) return
    setError(null)

    try {
      await deleteOperation.mutateAsync(selectedOperation.id)
      closeDialogs()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete operation")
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
