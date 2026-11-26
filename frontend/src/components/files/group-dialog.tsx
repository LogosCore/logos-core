import { useEffect, useRef, useState } from "react"
import { CopyIcon, DownloadIcon, EyeIcon, FolderInputIcon, PencilIcon, Trash2Icon, UploadIcon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ContextMenuItem, ContextMenuSeparator } from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog"
import { SearchInput } from "@/components/ui/search-input"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import type { OperationFileFieldsFragment, OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import { useInfiniteOperationFiles, useOperationFileGroup } from "@/graphql/hooks/operation-files"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { downloadOperationFile } from "./download"
import { FileView } from "./file-view"
import { GroupIcon } from "./groups-table"

type Group = OperationFileGroupFieldsFragment
type FileRow = OperationFileFieldsFragment

const LIST_COLS = "grid-cols-[minmax(0,1fr)_64px_32px]"

/** What a group's dialog asks the page to do: the dialogs and the uploads are the page's. */
export interface GroupActions {
  onUpload: (g: Group) => void
  onRenameGroup: (g: Group) => void
  onDeleteGroup: (g: Group) => void
  onRenameFile: (f: FileRow) => void
  onMoveFile: (f: FileRow, g: Group) => void
  onDeleteFile: (f: FileRow, g: Group) => void
}

/**
 * A group opened: its files, newest first, and the one picked shown (its
 * preview, what it is, its bytes), the newest at first. Operators upload
 * more into it (or drop them on it), rename and delete it, and rename, move
 * and delete its files. Once the group is gone (deleted, by anyone, or gone
 * with its last file) onGone says so, once.
 */
export function GroupDialog({
  groupId,
  operationId,
  canWrite,
  dropping,
  onClose,
  onGone,
  ...actions
}: {
  /** The group open; null: closed. */
  groupId: string | null
  operationId: string
  canWrite: boolean
  /** Files dragged over the page: they would go into this group. */
  dropping: boolean
  onClose: () => void
  /** The group open is gone, or another operation's. */
  onGone: () => void
} & GroupActions) {
  const { data, isError } = useOperationFileGroup(groupId)
  const fetched = data?.operationFileGroup
  // Another operation's (its link opened in another): not this page's.
  const group = fetched && fetched.operationId === operationId ? fetched : null
  const gone = groupId !== null && data !== undefined && group === null
  // Once per group: a render before the URL has moved on says it again.
  const told = useRef<string | null>(null)
  useEffect(() => {
    if (gone && told.current !== groupId) {
      told.current = groupId
      onGone()
    }
  }, [gone, groupId, onGone])

  return (
    <Dialog open={groupId !== null} onOpenChange={(open) => !open && onClose()}>
      {/* The view fills the dialog to its edges; dim on the dark theme, as
          the file browser's file dialog (work-pad). */}
      <DialogContent showCloseButton={false} className="work-pad flex h-[85vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-6xl">
        {group ? (
          <GroupView key={group.id} group={group} canWrite={canWrite} dropping={dropping} onClose={onClose} {...actions} />
        ) : (
          <div className="flex items-center gap-2 border-b px-3 py-1.5">
            <DialogTitle className="flex-1 text-sm text-muted-foreground">{isError ? "The group did not load" : "Opening the group…"}</DialogTitle>
            <DialogDescription className="sr-only">A group of the operation's files</DialogDescription>
            <Button variant="ghost" size="icon-xs" title="Close" aria-label="Close" onClick={onClose}>
              <XIcon />
            </Button>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}

function GroupView({
  group,
  canWrite,
  dropping,
  onClose,
  onUpload,
  onRenameGroup,
  onDeleteGroup,
  onRenameFile,
  onMoveFile,
  onDeleteFile,
}: {
  group: Group
  canWrite: boolean
  dropping: boolean
  onClose: () => void
} & GroupActions) {
  // The server searches (the operationFiles query).
  const [search, setSearch] = useState("")
  const trimmed = search.trim()
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage, error } = useInfiniteOperationFiles({
    groupId: group.id,
    search: trimmed || null,
  })
  const files = useConnectionNodes(data, (p) => p.operationFiles)
  const [picked, setPicked] = useState<string | null>(null)
  // The file picked, or the newest: one is shown while the list has any.
  const shown = files.find((f) => f.id === picked) ?? files[0] ?? null

  return (
    <div className="relative flex min-h-0 flex-1 flex-col">
      <div className="flex min-h-10 flex-wrap items-center gap-x-2 gap-y-1 border-b px-3 py-1.5">
        <DialogTitle className="flex min-w-0 flex-1 items-baseline gap-2 text-sm" title={group.name}>
          <GroupIcon group={group} className="size-4 shrink-0 self-center text-muted-foreground" />
          <span className="truncate font-semibold">{group.name}</span>
          <span className="shrink-0 text-xs font-normal text-muted-foreground tabular-nums">
            {group.files.toLocaleString("en-US")} file{group.files === 1 ? "" : "s"} · {formatBytes(group.size)}
          </span>
        </DialogTitle>
        <DialogDescription className="sr-only">The group's files, and the one picked</DialogDescription>
        <div className="ml-auto flex items-center gap-1">
          {canWrite && (
            <>
              <Button size="xs" variant="outline" onClick={() => onUpload(group)} title="Upload files into the group; or drop them here">
                <UploadIcon />
                Upload
              </Button>
              <Button size="xs" variant="ghost" onClick={() => onRenameGroup(group)}>
                <PencilIcon />
                Rename…
              </Button>
              <Button size="xs" variant="ghost" className="text-destructive" onClick={() => onDeleteGroup(group)}>
                <Trash2Icon />
                Delete…
              </Button>
            </>
          )}
          <Button variant="ghost" size="icon-xs" title="Close" aria-label="Close" onClick={onClose}>
            <XIcon />
          </Button>
        </div>
      </div>

      <div className="flex min-h-0 flex-1 flex-col sm:flex-row">
        <div className="flex h-48 flex-none flex-col border-b sm:h-auto sm:w-72 sm:border-r sm:border-b-0">
          {(group.files > 1 || trimmed !== "") && (
            <div className="flex-none border-b p-2">
              <SearchInput value={search} onValueChange={setSearch} placeholder="Search the group..." className="w-full" inputClassName="w-full" />
            </div>
          )}
          {error ? (
            <div className="p-3 text-sm text-destructive">{error.message}</div>
          ) : (
            <VirtualizedDataTable
              bare
              items={files}
              isLoading={isLoading}
              isFetchingNextPage={isFetchingNextPage}
              hasNextPage={hasNextPage}
              fetchNextPage={fetchNextPage}
              gridCols={LIST_COLS}
              entityNoun="files"
              header={
                <>
                  <div>Name</div>
                  <div className="text-right">Size</div>
                  <div />
                </>
              }
              emptyState={<p className="text-sm">{trimmed === "" ? "No files." : "No file matches the search."}</p>}
              renderRow={(f) => (
                <ContextMenuRow
                  gridCols={LIST_COLS}
                  className={cn(shown?.id === f.id && "bg-accent")}
                  onOpen={() => setPicked(f.id)}
                  menuLabel="File actions"
                  menuButtonSize="icon-xs"
                  menu={
                    <>
                      <ContextMenuItem onClick={() => setPicked(f.id)}>
                        <EyeIcon className="size-4" />
                        Show
                      </ContextMenuItem>
                      <ContextMenuItem onClick={() => downloadOperationFile(f)}>
                        <DownloadIcon className="size-4" />
                        Download
                      </ContextMenuItem>
                      <ContextMenuItem onClick={() => void copyToClipboard(f.sha256, "SHA-256")}>
                        <CopyIcon className="size-4" />
                        Copy SHA-256
                      </ContextMenuItem>
                      {canWrite && (
                        <>
                          <ContextMenuItem onClick={() => onRenameFile(f)}>
                            <PencilIcon className="size-4" />
                            Rename…
                          </ContextMenuItem>
                          <ContextMenuItem onClick={() => onMoveFile(f, group)}>
                            <FolderInputIcon className="size-4" />
                            Move to group…
                          </ContextMenuItem>
                          <ContextMenuSeparator />
                          <ContextMenuItem variant="destructive" onClick={() => onDeleteFile(f, group)}>
                            <Trash2Icon className="size-4" />
                            Delete…
                          </ContextMenuItem>
                        </>
                      )}
                    </>
                  }
                >
                  {(menuButton) => (
                    <>
                      <div className="flex min-w-0 items-baseline gap-2" title={f.name}>
                        <FileTypeIcon contentType={f.contentType} filename={f.name} className="size-4 shrink-0 self-center text-muted-foreground" />
                        <span className="truncate text-sm">{f.name}</span>
                      </div>
                      <div className="text-right text-xs text-muted-foreground tabular-nums" title={`${f.size.toLocaleString("en-US")} bytes`}>
                        {formatBytes(f.size)}
                      </div>
                      <div>{menuButton}</div>
                    </>
                  )}
                </ContextMenuRow>
              )}
            />
          )}
        </div>
        <div className="flex min-h-0 min-w-0 flex-1 flex-col">
          {shown ? (
            <FileView
              key={shown.id}
              file={shown}
              canWrite={canWrite}
              onRename={() => onRenameFile(shown)}
              onMove={() => onMoveFile(shown, group)}
              onDelete={() => onDeleteFile(shown, group)}
            />
          ) : (
            !isLoading && <p className="m-auto p-4 text-sm text-muted-foreground">{trimmed === "" ? "No files." : "No file matches the search."}</p>
          )}
        </div>
      </div>

      {dropping && (
        <div className="pointer-events-none absolute inset-2 z-10 flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-primary bg-background/85 text-sm">
          <UploadIcon className="size-8 opacity-60" />
          <span>
            Drop to upload into <span className="font-medium">{group.name}</span>
          </span>
        </div>
      )}
    </div>
  )
}
