import { useState } from "react"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useUserStore } from "@/stores/users"
import { useDeleteUser } from "@/graphql/hooks/users"

export function DeleteUserDialog() {
  const deleteDialogOpen = useUserStore((s) => s.deleteDialogOpen)
  const selectedUser = useUserStore((s) => s.selectedUser)
  const closeDialogs = useUserStore((s) => s.closeDialogs)
  const deleteUser = useDeleteUser()
  const [error, setError] = useState<string | null>(null)

  async function handleDelete() {
    if (!selectedUser) return
    setError(null)

    try {
      await deleteUser.mutateAsync(selectedUser.id)
      closeDialogs()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete user")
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
      title="Delete User"
      description={
        <>
          Are you sure you want to delete{" "}
          <span className="font-medium text-foreground">
            {selectedUser?.username}
          </span>
          ? This action cannot be undone.
        </>
      }
      error={error}
      confirmLabel="Delete"
      pendingLabel="Deleting…"
      pending={deleteUser.isPending}
      destructive
    />
  )
}
