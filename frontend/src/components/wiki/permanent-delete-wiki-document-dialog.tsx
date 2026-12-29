import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useWikiStore } from "@/stores/wiki"
import { usePermanentlyDeleteWikiDocument } from "@/graphql/hooks/wiki"

export function PermanentDeleteWikiDocumentDialog() {
  const permanentDeleteDialogOpen = useWikiStore((s) => s.permanentDeleteDialogOpen)
  const permanentDeleteTarget = useWikiStore((s) => s.permanentDeleteTarget)
  const closePermanentDeleteDialog = useWikiStore((s) => s.closePermanentDeleteDialog)
  const permanentlyDelete = usePermanentlyDeleteWikiDocument()
  const [error, setError] = useState<string | null>(null)

  async function handleDelete() {
    if (!permanentDeleteTarget) return
    setError(null)

    try {
      await permanentlyDelete.mutateAsync(permanentDeleteTarget.id)
      closePermanentDeleteDialog()
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to permanently delete document",
      )
    }
  }

  return (
    <ConfirmDialog
      open={permanentDeleteDialogOpen}
      onCancel={() => {
        closePermanentDeleteDialog()
        setError(null)
      }}
      onConfirm={handleDelete}
      title="Permanently Delete"
      description={
        <>
          Are you sure you want to permanently delete{" "}
          <span className="font-medium text-foreground">
            {permanentDeleteTarget?.title}
          </span>
          ? This action cannot be undone.
        </>
      }
      error={error}
      confirmLabel="Delete Forever"
      pendingLabel="Deleting…"
      pending={permanentlyDelete.isPending}
      destructive
    />
  )
}
