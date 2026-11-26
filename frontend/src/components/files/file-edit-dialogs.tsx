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
import { SearchInput } from "@/components/ui/search-input"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import { errorMessage } from "@/components/modules/management/api-errors"
import type { OperationFileFieldsFragment, OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import {
  useDeleteOperationFile,
  useInfiniteOperationFileGroups,
  useMoveOperationFile,
  useRenameOperationFile,
} from "@/graphql/hooks/operation-files"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { GroupIcon } from "./groups-table"

type FileRow = Pick<OperationFileFieldsFragment, "id" | "name" | "size" | "groupId">
type Group = OperationFileGroupFieldsFragment

/** A file and the group it is in: what a move or a delete acts on. */
export interface FileInGroup {
  file: FileRow
  group: Pick<Group, "id" | "name" | "files">
}

/** Renames a file kept in the operation: core refuses a name that is a path or holds control characters. Its group keeps its name. */
export function RenameFileDialog({ file, onClose }: { file: FileRow | null; onClose: () => void }) {
  return (
    <Dialog open={file !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">{file && <RenameForm key={file.id} file={file} onClose={onClose} />}</DialogContent>
    </Dialog>
  )
}

function RenameForm({ file, onClose }: { file: FileRow; onClose: () => void }) {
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
        <DialogDescription>Its bytes stay as they are, and its group keeps its name; a download takes the new name.</DialogDescription>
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

/**
 * Asks before deleting a file kept in the operation: its bytes are gone for
 * good, and its group with it when it was the group's only file. onDeleted
 * runs once it is, and says whether the group went too.
 */
export function DeleteFileDialog({
  target,
  onClose,
  onDeleted,
}: {
  target: FileInGroup | null
  onClose: () => void
  onDeleted?: (groupGone: boolean) => void
}) {
  const del = useDeleteOperationFile()
  const [error, setError] = useState<string | null>(null)
  const only = target !== null && target.group.files <= 1

  async function confirm() {
    if (!target) return
    setError(null)
    try {
      await del.mutateAsync(target.file.id)
      toast.success(only ? "File and its group deleted" : "File deleted")
      onClose()
      onDeleted?.(only)
    } catch (err) {
      setError(errorMessage(err, "Could not delete the file"))
    }
  }

  return (
    <Dialog
      open={target !== null}
      onOpenChange={(open) => {
        if (!open && !del.isPending) {
          setError(null)
          onClose()
        }
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="break-all">Delete {target?.file.name}?</DialogTitle>
          <DialogDescription>
            Its {target ? formatBytes(target.file.size) : ""} are removed from the operation for good, for the whole team.
            {only && (
              <>
                {" "}
                It is the only file in <span className="font-medium break-all text-foreground">{target.group.name}</span>: the group goes with it.
              </>
            )}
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

/**
 * Moves a file to another group of the operation, picked from a list the
 * server searches (an operation can hold many). The group it leaves goes
 * when it was its only file. onMoved runs once it is moved: where to, and
 * whether the group it left went.
 */
export function MoveFileDialog({
  target,
  operationId,
  onClose,
  onMoved,
}: {
  target: FileInGroup | null
  operationId: string
  onClose: () => void
  onMoved?: (to: Group, groupGone: boolean) => void
}) {
  return (
    <Dialog open={target !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-lg">
        {target && <MoveForm key={target.file.id} target={target} operationId={operationId} onClose={onClose} onMoved={onMoved} />}
      </DialogContent>
    </Dialog>
  )
}

const PICK_COLS = "grid-cols-[minmax(0,1fr)_56px_80px]"

function MoveForm({
  target,
  operationId,
  onClose,
  onMoved,
}: {
  target: FileInGroup
  operationId: string
  onClose: () => void
  onMoved?: (to: Group, groupGone: boolean) => void
}) {
  const { file, group } = target
  const [search, setSearch] = useState("")
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage } = useInfiniteOperationFileGroups({
    operationId,
    search: search.trim() || null,
  })
  // Not the group it is in.
  const groups = useConnectionNodes(data, (p) => p.operationFileGroups).filter((g) => g.id !== file.groupId)
  const [to, setTo] = useState<Group | null>(null)
  const move = useMoveOperationFile()
  const [error, setError] = useState<string | null>(null)

  async function submit() {
    if (to === null || move.isPending) return
    setError(null)
    try {
      await move.mutateAsync({ id: file.id, groupId: to.id })
      toast.success(group.files <= 1 ? `Moved to ${to.name}; ${group.name} went with its last file` : `Moved to ${to.name}`)
      onClose()
      onMoved?.(to, group.files <= 1)
    } catch (err) {
      setError(errorMessage(err, "Could not move the file"))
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
        <DialogTitle className="break-all">Move {file.name}</DialogTitle>
        <DialogDescription>
          To another group of the operation. {group.files <= 1 ? `It is the only file in ${group.name}: the group goes when it leaves.` : `It leaves ${group.name}.`}
        </DialogDescription>
      </DialogHeader>
      <SearchInput value={search} onValueChange={setSearch} placeholder="Search groups..." className="relative w-full" />
      {/* A height of its own: the list is virtualized. */}
      <div className="flex h-72 flex-none flex-col">
        <VirtualizedDataTable
          items={groups}
          isLoading={isLoading}
          isFetchingNextPage={isFetchingNextPage}
          hasNextPage={hasNextPage}
          fetchNextPage={fetchNextPage}
          gridCols={PICK_COLS}
          entityNoun="groups"
          header={
            <>
              <div>Group</div>
              <div className="text-right">Files</div>
              <div className="text-right">Size</div>
            </>
          }
          emptyState={<p className="text-sm">{search.trim() === "" ? "No other group to move it to." : "No group matches the search."}</p>}
          renderRow={(g) => (
            <button
              type="button"
              onClick={() => setTo(g)}
              aria-pressed={to?.id === g.id}
              className={cn(
                `grid w-full ${PICK_COLS} items-center gap-3 border-b px-4 py-1.5 text-left text-sm hover:bg-muted/50`,
                to?.id === g.id && "bg-accent hover:bg-accent",
              )}
            >
              <span className="flex min-w-0 items-baseline gap-2" title={g.name}>
                <GroupIcon group={g} className="size-4 shrink-0 self-center text-muted-foreground" />
                <span className="truncate">{g.name}</span>
              </span>
              <span className="text-right tabular-nums">{g.files.toLocaleString("en-US")}</span>
              <span className="text-right text-muted-foreground tabular-nums">{formatBytes(g.size)}</span>
            </button>
          )}
        />
      </div>
      {error && <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error}</div>}
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose} disabled={move.isPending}>
          Cancel
        </Button>
        <Button type="submit" disabled={to === null || move.isPending}>
          <span className="max-w-56 truncate">{move.isPending ? "Moving…" : to ? `Move to ${to.name}` : "Move"}</span>
        </Button>
      </DialogFooter>
    </form>
  )
}
