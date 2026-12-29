import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useHashStore } from "@/stores/hashes"
import { useDeleteHash } from "@/graphql/hooks/hashes"

export function DeleteHashDialog() {
  const deleteDialogOpen = useHashStore((s) => s.deleteDialogOpen)
  const closeDeleteDialog = useHashStore((s) => s.closeDeleteDialog)
  const selected = useHashStore((s) => s.selected)
  const deleteHash = useDeleteHash()
  const [error, setError] = useState<string | null>(null)

  if (!selected) return null

  async function handleDelete() {
    if (!selected) return
    setError(null)
    try {
      await deleteHash.mutateAsync(selected.id)
      closeDeleteDialog()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete hash")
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
      title="Delete hash"
      description={
        <>
          Delete <strong>{selected.label}</strong>? This cannot be undone. Any
          wiki references to it will become inert.
        </>
      }
      error={error}
      confirmLabel="Delete"
      pendingLabel="Deleting…"
      pending={deleteHash.isPending}
      destructive
    />
  )
}
