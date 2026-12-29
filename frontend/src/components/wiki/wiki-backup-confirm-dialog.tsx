import { useState } from "react"
import { toast } from "sonner"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useWikiStore, type BackupConfirmTarget } from "@/stores/wiki"
import {
  useRestoreWikiDocumentBackup,
  useDeleteWikiDocumentBackup,
} from "@/graphql/hooks/wiki"
import { relativeTime } from "@/lib/relative-time"

// Single dialog that handles both restore and delete. The action + all
// display context are carried on the store target so the dialog can show
// a specific, contextful message without any extra fetches.
export function WikiBackupConfirmDialog() {
  const backupConfirmTarget = useWikiStore((s) => s.backupConfirmTarget)
  const closeBackupConfirm = useWikiStore((s) => s.closeBackupConfirm)
  const closeBackupPreview = useWikiStore((s) => s.closeBackupPreview)
  const restore = useRestoreWikiDocumentBackup()
  const del = useDeleteWikiDocumentBackup()
  const [error, setError] = useState<string | null>(null)

  const pending = restore.isPending || del.isPending
  const target = backupConfirmTarget
  const isRestore = target?.action === "restore"

  function close() {
    closeBackupConfirm()
    setError(null)
  }

  async function handleConfirm() {
    if (!target) return
    setError(null)
    try {
      if (target.action === "restore") {
        await restore.mutateAsync({ documentId: target.documentId, backupId: target.backupId })
        closeBackupPreview()
        toast.success("Backup restored")
      } else {
        await del.mutateAsync({ id: target.backupId, documentId: target.documentId })
        toast.success("Backup deleted")
      }
      close()
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : isRestore
            ? "Failed to restore backup"
            : "Failed to delete backup",
      )
    }
  }

  return (
    <ConfirmDialog
      open={!!target}
      onCancel={close}
      onConfirm={handleConfirm}
      title={isRestore ? "Restore from Backup" : "Delete Backup"}
      description={
        <>
          {isRestore
            ? "Replace the current content with the snapshot from"
            : "Permanently remove the snapshot from"}{" "}
          <BackupLabel target={target} />?
        </>
      }
      error={error}
      confirmLabel={isRestore ? "Restore" : "Delete"}
      pendingLabel={isRestore ? "Restoring…" : "Deleting…"}
      pending={pending}
      destructive={!isRestore}
    >
      <p className="text-xs text-muted-foreground">
        {isRestore
          ? "A safety snapshot of the current content will be created automatically before the restore, so you can roll back."
          : "This cannot be undone."}
      </p>
    </ConfirmDialog>
  )
}

function BackupLabel({ target }: { target: BackupConfirmTarget | null }) {
  if (!target) return null
  const triggerLabel = target.trigger === "MANUAL" ? "manual" : "auto"
  return (
    <span className="font-medium text-foreground">
      {relativeTime(target.createdAt)} ({triggerLabel}
      {target.description ? ` — "${target.description}"` : ""})
    </span>
  )
}
