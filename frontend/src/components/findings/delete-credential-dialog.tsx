import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useCredentialStore } from "@/stores/credentials"
import { useCredentialUsage, useDeleteCredential } from "@/graphql/hooks/credentials"
import { UsageWarning } from "@/components/findings/credential-usage"
import { liveUses, usesText } from "@/components/findings/credential-usage-text"

export function DeleteCredentialDialog() {
  const deleteDialogOpen = useCredentialStore((s) => s.deleteDialogOpen)
  const selected = useCredentialStore((s) => s.selected)
  const closeDeleteDialog = useCredentialStore((s) => s.closeDeleteDialog)
  const { data: usage } = useCredentialUsage(selected?.id ?? "", { enabled: deleteDialogOpen })
  const deleteCredential = useDeleteCredential()
  const [error, setError] = useState<string | null>(null)

  async function handleDelete() {
    if (!selected) return
    setError(null)
    try {
      await deleteCredential.mutateAsync(selected.id)
      closeDeleteDialog()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete credential")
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
      title="Delete credential"
      description={
        <>
          Are you sure you want to delete{" "}
          <span className="font-medium text-foreground">{selected?.name}</span>?
          This will remove all of its comments as well. This action cannot be undone.
        </>
      }
      error={error}
      confirmLabel="Delete"
      pendingLabel="Deleting…"
      pending={deleteCredential.isPending}
      destructive
    >
      {usage && liveUses(usage) > 0 && (
        <UsageWarning>
          Used by {usesText(usage)}: their channel gets nothing to log in with until they are given
          another.
        </UsageWarning>
      )}
    </ConfirmDialog>
  )
}
