import { useState } from "react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { errorMessage } from "@/components/modules/management/api-errors"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { useDeleteOperationFile, useRenameOperationFile } from "@/graphql/hooks/operation-files"
import { formatBytes } from "@/lib/format-bytes"

type File = Pick<OperationFileFieldsFragment, "id" | "name" | "size">

/** Renames a file kept in the operation: core refuses a name that is a path or holds control characters. */
export function RenameFileDialog({ file, onClose }: { file: File | null; onClose: () => void }) {
  return (
    <Dialog open={file !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">{file && <RenameForm key={file.id} file={file} onClose={onClose} />}</DialogContent>
    </Dialog>
  )
}

function RenameForm({ file, onClose }: { file: File; onClose: () => void }) {
  const rename = useRenameOperationFile()
  const [name, setName] = useState(file.name)
  const [error, setError] = useState<string | null>(null)
  const trimmed = name.trim()
  const changed = trimmed !== "" && trimmed !== file.name

  async function submit() {
    if (!changed || rename.isPending) return
    setError(null)
    try {
      await rename.mutateAsync({ id: file.id, name: trimmed })
      onClose()
    } catch (err) {
      setError(errorMessage(err, "Could not rename the file"))
    }
  }

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        void submit()
      }}
    >
      <DialogHeader>
        <DialogTitle>Rename the file</DialogTitle>
        <DialogDescription>Its bytes stay as they are; a download takes the new name.</DialogDescription>
      </DialogHeader>
      <div className="flex flex-col gap-2">
        <Label htmlFor="file-name">Name</Label>
        <Input
          id="file-name"
          value={name}
          autoFocus
          // The name without its extension selected, ready to type over.
          onFocus={(e) => {
            const dot = e.currentTarget.value.lastIndexOf(".")
            e.currentTarget.setSelectionRange(0, dot > 0 ? dot : e.currentTarget.value.length)
          }}
          disabled={rename.isPending}
          onChange={(e) => setName(e.target.value)}
        />
      </div>
      {error && <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error}</div>}
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose} disabled={rename.isPending}>
          Cancel
        </Button>
        <Button type="submit" disabled={!changed || rename.isPending}>
          {rename.isPending ? "Renaming…" : "Rename"}
        </Button>
      </DialogFooter>
    </form>
  )
}

/** Asks before deleting a file kept in the operation: its bytes are gone for good. onDeleted runs once it is. */
export function DeleteFileDialog({ file, onClose, onDeleted }: { file: File | null; onClose: () => void; onDeleted?: () => void }) {
  const del = useDeleteOperationFile()
  const [error, setError] = useState<string | null>(null)

  async function confirm() {
    if (!file) return
    setError(null)
    try {
      await del.mutateAsync(file.id)
      toast.success("File deleted")
      onClose()
      onDeleted?.()
    } catch (err) {
      setError(errorMessage(err, "Could not delete the file"))
    }
  }

  return (
    <Dialog
      open={file !== null}
      onOpenChange={(open) => {
        if (!open && !del.isPending) {
          setError(null)
          onClose()
        }
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="break-all">Delete {file?.name}?</DialogTitle>
          <DialogDescription>
            Its {file ? formatBytes(file.size) : ""} are removed from the operation for good, for the whole team.
          </DialogDescription>
        </DialogHeader>
        {error && <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error}</div>}
        <DialogFooter>
          <Button variant="outline" onClick={onClose} disabled={del.isPending}>
            Cancel
          </Button>
          <Button variant="destructive" onClick={() => void confirm()} disabled={del.isPending}>
            {del.isPending ? "Deleting…" : "Delete"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
