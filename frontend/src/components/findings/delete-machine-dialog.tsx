import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useMachineStore } from "@/stores/machines"
import { useDeleteMachine } from "@/graphql/hooks/machines"

export function DeleteMachineDialog() {
  const deleteDialogOpen = useMachineStore((s) => s.deleteDialogOpen)
  const closeDeleteDialog = useMachineStore((s) => s.closeDeleteDialog)
  const selected = useMachineStore((s) => s.selected)
  const deleteMachine = useDeleteMachine()
  const [error, setError] = useState<string | null>(null)

  if (!selected) return null

  async function handleDelete() {
    if (!selected) return
    setError(null)
    try {
      await deleteMachine.mutateAsync(selected.id)
      closeDeleteDialog()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete machine")
    }
  }

  return (
    <ConfirmDialog
      open={deleteDialogOpen}
      onCancel={() => {
        setError(null)
        closeDeleteDialog()
      }}
      onConfirm={handleDelete}
      title="Delete machine"
      description={
        <>
          Delete <strong>{selected.hostname}</strong>? This cannot be undone.
        </>
      }
      error={error}
      confirmLabel="Delete"
      pendingLabel="Deleting…"
      pending={deleteMachine.isPending}
      destructive
    />
  )
}
