import { useState } from "react"
import { Loader2Icon, Trash2Icon } from "lucide-react"
import { toast } from "sonner"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import type { MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import { useDeleteScreenshots } from "@/graphql/hooks/minion-tasks"
import { formatBytes } from "@/lib/format-bytes"

export type DeletableScreenshot = Pick<
  NonNullable<MinionTaskFieldsFragment["file"]>,
  "id" | "name" | "kind" | "state" | "size"
> & {
  taskId?: string | null
  sessionId?: string | null
}

function canDeleteScreenshot(file: Pick<DeletableScreenshot, "kind" | "state">): boolean {
  return file.kind === "screenshot" && file.state === "COMPLETE"
}

export function DeleteScreenshotDialog({
  files,
  onOpenChange,
  onDeleted,
}: {
  files: readonly DeletableScreenshot[]
  onOpenChange: (open: boolean) => void
  onDeleted?: (deletedIds: string[]) => void
}) {
  const del = useDeleteScreenshots()
  const [failure, setFailure] = useState<string | null>(null)
  const [progress, setProgress] = useState<{ done: number; total: number } | null>(null)
  const open = files.length > 0
  const single = files.length === 1 ? files[0] : null
  const totalBytes = files.reduce((sum, f) => sum + f.size, 0)

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next && del.isPending) return
        if (!next) {
          setFailure(null)
          setProgress(null)
        }
        onOpenChange(next)
      }}
    >
      <DialogContent className="sm:max-w-md">
        {open && (
          <form
            className="flex min-w-0 flex-col gap-4"
            onSubmit={(e) => {
              e.preventDefault()
              setFailure(null)
              setProgress(files.length > 1 ? { done: 0, total: files.length } : null)
              del.mutate(
                {
                  files,
                  onProgress: files.length > 1 ? (done, total) => setProgress({ done, total }) : undefined,
                },
                {
                  onSuccess: ({ deleted, failed }) => {
                    setProgress(null)
                    const deletedIds = deleted.map((d) => d.id)
                    if (deletedIds.length > 0) onDeleted?.(deletedIds)
                    if (failed.length === 0) {
                      toast.success(deleted.length === 1 ? "Screenshot deleted" : `${deleted.length} screenshots deleted`)
                      onOpenChange(false)
                      return
                    }
                    const firstErr = errorMessage(failed[0].error, "Could not delete the screenshot")
                    if (deleted.length > 0) {
                      toast.warning(`${deleted.length} deleted, ${failed.length} failed`)
                      setFailure(`${failed.length} of ${files.length} could not be deleted: ${firstErr}`)
                    } else {
                      setFailure(firstErr)
                    }
                  },
                  onError: (err) => {
                    setProgress(null)
                    setFailure(errorMessage(err, "Could not delete the screenshot"))
                  },
                },
              )
            }}
          >
            <DialogHeader>
              <DialogTitle>{single ? "Delete screenshot?" : `Delete ${files.length} screenshots?`}</DialogTitle>
              <DialogDescription>
                {single
                  ? `${single.name} (${formatBytes(single.size)}): its picture, thumbnail and record will be deleted. Its task and result stay. This cannot be undone.`
                  : `${files.length} screenshots (${formatBytes(totalBytes)}): their pictures, thumbnails and records will be deleted. Their tasks and results stay. This cannot be undone.`}
              </DialogDescription>
            </DialogHeader>
            {failure && <p className="text-sm text-destructive">{failure}</p>}
            <DialogFooter>
              <Button type="button" variant="outline" disabled={del.isPending} onClick={() => onOpenChange(false)}>
                Cancel
              </Button>
              <Button type="submit" variant="destructive" disabled={del.isPending}>
                {del.isPending ? <Loader2Icon className="animate-spin" /> : <Trash2Icon />}
                {del.isPending && progress
                  ? `Deleting ${progress.done}/${progress.total}…`
                  : single
                    ? "Delete"
                    : `Delete ${files.length}`}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}

export function DeleteScreenshotButton({ file: f, onDeleted }: { file: DeletableScreenshot; onDeleted?: () => void }) {
  const [open, setOpen] = useState(false)
  if (!canDeleteScreenshot(f)) return null
  return (
    <>
      <Button variant="ghost" size="icon-xs" title={`Delete screenshot ${f.name}`} aria-label="Delete screenshot" onClick={() => setOpen(true)}>
        <Trash2Icon />
      </Button>
      <DeleteScreenshotDialog files={open ? [f] : []} onOpenChange={setOpen} onDeleted={onDeleted ? () => onDeleted() : undefined} />
    </>
  )
}
