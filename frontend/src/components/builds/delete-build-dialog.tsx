import { useState } from "react"
import { toast } from "sonner"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { errorMessage } from "@/components/modules/management/api-errors"
import { isUnfinished, useDeleteBuild } from "@/graphql/hooks/builds"

/** What the dialog needs of a build: the table's rows and the build page's record both have it. */
export interface DeletableBuild {
  id: string
  moduleName: string
  target: string
  state: string
}

/**
 * Asks before deleting a build, whatever its state. The build, its artifact
 * and its minion go; a running build is cancelled first. onDeleted runs after
 * the build is gone (the build page closes itself there).
 */
export function DeleteBuildDialog({
  build,
  onClose,
  onDeleted,
}: {
  build: DeletableBuild | null
  onClose: () => void
  onDeleted?: () => void
}) {
  const del = useDeleteBuild()
  const [error, setError] = useState<string | null>(null)

  async function confirm() {
    if (!build) return
    setError(null)
    try {
      await del.mutateAsync(build.id)
      toast.success("Build deleted")
      onClose()
      onDeleted?.()
    } catch (err) {
      setError(errorMessage(err, "Failed to delete the build"))
    }
  }

  return (
    <ConfirmDialog
      open={build !== null}
      onCancel={() => {
        setError(null)
        onClose()
      }}
      onConfirm={confirm}
      title={
        <>
          Delete the build of{" "}
          <span className="font-mono">
            {build?.moduleName} · {build?.target}
          </span>
          ?
        </>
      }
      description={
        <>
          {build && isUnfinished(build.state) && "It is still running and is cancelled first. "}
          The build record, its artifact and its minion are removed for good. Open sessions keep running; an unopened
          minion of this build can no longer open a new session.
        </>
      }
      error={error}
      confirmLabel="Delete"
      pendingLabel="Deleting…"
      pending={del.isPending}
      destructive
    />
  )
}
