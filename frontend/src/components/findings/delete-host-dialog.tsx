import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useHostStore } from "@/stores/hosts"
import { useDeleteHost } from "@/graphql/hooks/hosts"

export function DeleteHostDialog() {
  const deleteDialogOpen = useHostStore((s) => s.deleteDialogOpen)
  const closeDeleteDialog = useHostStore((s) => s.closeDeleteDialog)
  const selected = useHostStore((s) => s.selected)
  const deleteHost = useDeleteHost()
  const [error, setError] = useState<string | null>(null)

  if (!selected) return null

  async function handleDelete() {
    if (!selected) return
    setError(null)
    try {
      await deleteHost.mutateAsync(selected.id)
      closeDeleteDialog()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete host")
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
      title="Delete host"
      description={
        <>
          Delete <strong>{selected.hostname}</strong>? This cannot be undone.
        </>
      }
      error={error}
      confirmLabel="Delete"
      pendingLabel="Deleting…"
      pending={deleteHost.isPending}
      destructive
    />
  )
}
