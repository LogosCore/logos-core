import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useTaskStore } from "@/stores/tasks"
import { useDeleteTask } from "@/graphql/hooks/tasks"

export function DeleteTaskDialog() {
  const deleteDialogOpen = useTaskStore((s) => s.deleteDialogOpen)
  const closeDeleteDialog = useTaskStore((s) => s.closeDeleteDialog)
  const closeEditDialog = useTaskStore((s) => s.closeEditDialog)
  const selected = useTaskStore((s) => s.selected)
  const deleteTask = useDeleteTask()
  const [error, setError] = useState<string | null>(null)

  async function handleConfirm() {
    if (!selected) return
    setError(null)
    try {
      await deleteTask.mutateAsync(selected.id)
      // The edit dialog may be stacked underneath (delete is reachable from
      // its footer); close it too so we don't leave a stale form bound to a
      // task that no longer exists.
      closeDeleteDialog()
      closeEditDialog()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete task")
    }
  }

  return (
    <ConfirmDialog
      open={deleteDialogOpen}
      onCancel={() => {
        setError(null)
        closeDeleteDialog()
      }}
      onConfirm={handleConfirm}
      title="Delete task"
      description={
        selected
          ? `“${selected.name}” will move to the trash. You can restore it later.`
          : "This task will move to the trash."
      }
      error={error}
      confirmLabel="Delete"
      pendingLabel="Deleting…"
      pending={deleteTask.isPending}
      destructive
    />
  )
}
