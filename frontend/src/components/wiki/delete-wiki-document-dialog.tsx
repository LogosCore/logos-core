import { useState } from "react"
import { useNavigate } from "react-router"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useWikiStore } from "@/stores/wiki"
import { useDeleteWikiDocument } from "@/graphql/hooks/wiki"

interface DeleteWikiDocumentDialogProps {
  /** Currently selected document ID from URL. */
  documentId: string | null
}

export function DeleteWikiDocumentDialog({ documentId }: DeleteWikiDocumentDialogProps) {
  const deleteDialogOpen = useWikiStore((s) => s.deleteDialogOpen)
  const deleteTarget = useWikiStore((s) => s.deleteTarget)
  const closeDeleteDialog = useWikiStore((s) => s.closeDeleteDialog)
  const deleteDocument = useDeleteWikiDocument()
  const navigate = useNavigate()
  const [error, setError] = useState<string | null>(null)

  async function handleDelete() {
    if (!deleteTarget) return
    setError(null)

    try {
      await deleteDocument.mutateAsync(deleteTarget.id)
      // If the deleted doc was the one open in the editor, clear the selection.
      if (deleteTarget.id === documentId) {
        navigate("/wiki", { replace: true })
      }
      closeDeleteDialog()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete document")
    }
  }

  return (
    <ConfirmDialog
      open={deleteDialogOpen}
      onCancel={() => {
        closeDeleteDialog()
        setError(null)
      }}
      onConfirm={handleDelete}
      title="Delete Document"
      description={
        <>
          Are you sure you want to delete{" "}
          <span className="font-medium text-foreground">
            {deleteTarget?.title}
          </span>
          ? This moves the document and its children to trash.
        </>
      }
      error={error}
      confirmLabel="Move to Trash"
      pendingLabel="Deleting…"
      pending={deleteDocument.isPending}
      destructive
    />
  )
}
