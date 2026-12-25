import { useState } from "react"
import { Loader2Icon, Trash2Icon } from "lucide-react"
import { toast } from "sonner"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import type { MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import { useDeleteScreenshot } from "@/graphql/hooks/minion-tasks"
import { formatBytes } from "@/lib/format-bytes"

export function DeleteScreenshotButton({ file: f, onDeleted }: { file: NonNullable<MinionTaskFieldsFragment["file"]>; onDeleted?: () => void }) {
  const del = useDeleteScreenshot()
  const [open, setOpen] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  if (f.kind !== "screenshot" || f.state !== "COMPLETE") return null
  return (
    <>
      <Button variant="ghost" size="icon-xs" title={`Delete screenshot ${f.name}`} aria-label="Delete screenshot" onClick={() => setOpen(true)}>
        <Trash2Icon />
      </Button>
      <Dialog
        open={open}
        onOpenChange={(next) => {
          setOpen(next)
          if (!next) setFailure(null)
        }}
      >
        <DialogContent className="sm:max-w-md">
          <form
            className="flex min-w-0 flex-col gap-4"
            onSubmit={(e) => {
              e.preventDefault()
              setFailure(null)
              del.mutate(f, {
                onSuccess: () => {
                  toast.success("Screenshot deleted")
                  setOpen(false)
                  onDeleted?.()
                },
                onError: (err) => setFailure(errorMessage(err, "Could not delete the screenshot")),
              })
            }}
          >
            <DialogHeader>
              <DialogTitle>Delete screenshot?</DialogTitle>
              <DialogDescription>
                {f.name} ({formatBytes(f.size)}): its picture, thumbnail and record will be deleted. Its task and result stay. This cannot be undone.
              </DialogDescription>
            </DialogHeader>
            {failure && <p className="text-sm text-destructive">{failure}</p>}
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                Cancel
              </Button>
              <Button type="submit" variant="destructive" disabled={del.isPending}>
                {del.isPending ? <Loader2Icon className="animate-spin" /> : <Trash2Icon />}
                Delete
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </>
  )
}
