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
import type { OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import { useDeleteOperationFileGroup, useRenameOperationFileGroup } from "@/graphql/hooks/operation-files"
import { formatBytes } from "@/lib/format-bytes"
import { groupNameProblem } from "./dropped-files"

type Group = Pick<OperationFileGroupFieldsFragment, "id" | "name" | "files" | "size">

/** Files picked or dropped for a new group, and the name it is offered (the first file's, or a dropped folder's). */
export interface NewGroupUpload {
  files: File[]
  name: string
}

/**
 * Names the group an upload makes, before anything is sent: offered the
 * first file's name (a dropped folder's), the name the group keeps from
 * then on, its files' own aside.
 */
export function NewGroupDialog({
  upload,
  onClose,
  onUpload,
}: {
  upload: NewGroupUpload | null
  onClose: () => void
  onUpload: (files: File[], groupName: string) => void
}) {
  return (
    <Dialog open={upload !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        {upload && <NewGroupForm key={upload.name + upload.files.length} upload={upload} onClose={onClose} onUpload={onUpload} />}
      </DialogContent>
    </Dialog>
  )
}

function NewGroupForm({
  upload,
  onClose,
  onUpload,
}: {
  upload: NewGroupUpload
  onClose: () => void
  onUpload: (files: File[], groupName: string) => void
}) {
  const [name, setName] = useState(upload.name)
  const problem = groupNameProblem(name)
  const size = upload.files.reduce((n, f) => n + f.size, 0)
  const shown = upload.files.slice(0, 4)

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        if (problem !== null) return
        onUpload(upload.files, name.trim())
        onClose()
      }}
    >
      <DialogHeader>
        <DialogTitle>Upload to a new group</DialogTitle>
        <DialogDescription>
          {upload.files.length === 1 ? "The file goes" : `The ${upload.files.length.toLocaleString("en-US")} files go`} into a group of
          their own, {formatBytes(size)} in all. The group keeps this name; its files keep theirs.
        </DialogDescription>
      </DialogHeader>
      <div className="flex flex-col gap-2">
        <Label htmlFor="group-name">Group name</Label>
        <Input
          id="group-name"
          value={name}
          autoFocus
          onFocus={(e) => e.currentTarget.select()}
          aria-invalid={problem !== null}
          onChange={(e) => setName(e.target.value)}
        />
        {problem !== null && name !== "" && <p className="text-xs text-destructive">{problem}</p>}
      </div>
      <ul className="flex flex-col gap-0.5 text-xs text-muted-foreground">
        {shown.map((f, i) => (
          <li key={i} className="flex min-w-0 items-baseline gap-2">
            <span className="truncate">{f.name || "upload"}</span>
            <span className="shrink-0 tabular-nums">{formatBytes(f.size)}</span>
          </li>
        ))}
        {upload.files.length > shown.length && <li>and {(upload.files.length - shown.length).toLocaleString("en-US")} more</li>}
      </ul>
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" disabled={problem !== null}>
          Upload
        </Button>
      </DialogFooter>
    </form>
  )
}

/** Renames a group: its files keep their names. */
export function RenameGroupDialog({ group, onClose }: { group: Group | null; onClose: () => void }) {
  return (
    <Dialog open={group !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">{group && <RenameGroupForm key={group.id} group={group} onClose={onClose} />}</DialogContent>
    </Dialog>
  )
}

function RenameGroupForm({ group, onClose }: { group: Group; onClose: () => void }) {
  const rename = useRenameOperationFileGroup()
  const [name, setName] = useState(group.name)
  const [error, setError] = useState<string | null>(null)
  const problem = groupNameProblem(name)
  const changed = problem === null && name.trim() !== group.name

  async function submit() {
    if (!changed || rename.isPending) return
    setError(null)
    try {
      await rename.mutateAsync({ id: group.id, name: name.trim() })
      onClose()
    } catch (err) {
      setError(errorMessage(err, "Could not rename the group"))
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
        <DialogTitle>Rename the group</DialogTitle>
        <DialogDescription>Its files keep their names.</DialogDescription>
      </DialogHeader>
      <div className="flex flex-col gap-2">
        <Label htmlFor="group-rename">Name</Label>
        <Input
          id="group-rename"
          value={name}
          autoFocus
          onFocus={(e) => e.currentTarget.select()}
          disabled={rename.isPending}
          aria-invalid={problem !== null}
          onChange={(e) => setName(e.target.value)}
        />
        {problem !== null && name !== "" && <p className="text-xs text-destructive">{problem}</p>}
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

/** Asks before deleting a group: its files go with it, for good. onDeleted runs once it is. */
export function DeleteGroupDialog({ group, onClose, onDeleted }: { group: Group | null; onClose: () => void; onDeleted?: () => void }) {
  const del = useDeleteOperationFileGroup()
  const [error, setError] = useState<string | null>(null)

  async function confirm() {
    if (!group) return
    setError(null)
    try {
      await del.mutateAsync(group.id)
      toast.success("Group deleted")
      onClose()
      onDeleted?.()
    } catch (err) {
      setError(errorMessage(err, "Could not delete the group"))
    }
  }

  return (
    <Dialog
      open={group !== null}
      onOpenChange={(open) => {
        if (!open && !del.isPending) {
          setError(null)
          onClose()
        }
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="break-all">Delete {group?.name}?</DialogTitle>
          <DialogDescription>
            {group?.files === 1 ? "Its file goes" : `Its ${group?.files.toLocaleString("en-US") ?? ""} files go`} with it:{" "}
            {group ? formatBytes(group.size) : ""} removed from the operation for good, for the whole team.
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
