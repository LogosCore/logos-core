import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useSessionStore } from "@/stores/sessions"
import { useRevokeSession, useAdminRevokeSession } from "@/graphql/hooks/sessions"

export function RevokeSessionDialog() {
  const revokeDialogOpen = useSessionStore((s) => s.revokeDialogOpen)
  const selectedSessionId = useSessionStore((s) => s.selectedSessionId)
  const revokeIsAdmin = useSessionStore((s) => s.revokeIsAdmin)
  const closeRevokeDialog = useSessionStore((s) => s.closeRevokeDialog)
  const revokeSession = useRevokeSession()
  const adminRevokeSession = useAdminRevokeSession()
  const [error, setError] = useState<string | null>(null)

  const mutation = revokeIsAdmin ? adminRevokeSession : revokeSession

  async function handleRevoke() {
    if (!selectedSessionId) return
    setError(null)

    try {
      await mutation.mutateAsync(selectedSessionId)
      closeRevokeDialog()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to revoke session")
    }
  }

  return (
    <ConfirmDialog
      open={revokeDialogOpen}
      onCancel={() => {
        closeRevokeDialog()
        setError(null)
      }}
      onConfirm={handleRevoke}
      title="Revoke Session"
      description="Are you sure you want to revoke this session? The user will be logged out on that device."
      error={error}
      confirmLabel="Revoke"
      pendingLabel="Revoking…"
      pending={mutation.isPending}
      destructive
    />
  )
}
