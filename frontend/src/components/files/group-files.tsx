import { useSearchParams } from "react-router"
import { CopyIcon, DownloadIcon, EyeIcon, FolderInputIcon, PencilIcon, Trash2Icon } from "lucide-react"
import { ContextMenuItem, ContextMenuSeparator } from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { SearchInput } from "@/components/ui/search-input"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import type { OperationFileFieldsFragment, OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { downloadOperationFile } from "./download"
import { FileView, type FileViewName } from "./file-view"

type Group = OperationFileGroupFieldsFragment
type FileRow = OperationFileFieldsFragment

const LIST_COLS = "grid-cols-[minmax(0,1fr)_64px_32px]"

/**
 * A group's files beside the one picked: the list (newest first, searched
 * by the server) on the left, the file on the right (its preview, what it
 * is, its bytes). The file picked is in the URL (?file=<id>), so a link
 * shows it; with none, or one the list has not (yet), the newest.
 */
export function GroupFiles({
  group,
  files,
  search,
  onSearch,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  error,
  canWrite,
  onRenameFile,
  onMoveFile,
  onDeleteFile,
}: {
  group: Group
  files: FileRow[]
  search: string
  onSearch: (search: string) => void
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  error: Error | null
  canWrite: boolean
  onRenameFile: (f: FileRow) => void
  onMoveFile: (f: FileRow) => void
  onDeleteFile: (f: FileRow) => void
}) {
  const [params, setParams] = useSearchParams()
  const picked = params.get("file")
  const shown = files.find((f) => f.id === picked) ?? files[0] ?? null
  // In place of the entry: a click through the list, or its views, is not
  // history.
  const setParam = (name: string, value: string) =>
    setParams(
      (p) => {
        const next = new URLSearchParams(p)
        next.set(name, value)
        return next
      },
      { replace: true },
    )
  const pick = (id: string) => setParam("file", id)
  // The view picked (?view=) stays from one file to the next.
  const pickView = (view: FileViewName) => setParam("view", view)
  const searching = search.trim() !== ""

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg border bg-card md:flex-row">
      <div className="flex h-56 flex-none flex-col border-b md:h-auto md:w-80 md:border-r md:border-b-0 lg:w-96">
        {(group.files > 1 || searching) && (
          <div className="flex-none border-b p-2">
            <SearchInput value={search} onValueChange={onSearch} placeholder="Search the group..." className="relative w-full" />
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
            emptyState={<p className="text-sm">{searching ? "No file matches the search." : "No files."}</p>}
            renderRow={(f) => (
              <ContextMenuRow
                gridCols={LIST_COLS}
                className={cn(shown?.id === f.id && "bg-accent")}
                onOpen={() => pick(f.id)}
                menuLabel="File actions"
                menuButtonSize="icon-xs"
                menu={
                  <>
                    <ContextMenuItem onClick={() => pick(f.id)}>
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
                        <ContextMenuItem onClick={() => onMoveFile(f)}>
                          <FolderInputIcon className="size-4" />
                          Move to group…
                        </ContextMenuItem>
                        <ContextMenuSeparator />
                        <ContextMenuItem variant="destructive" onClick={() => onDeleteFile(f)}>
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
      {/* Dim on the dark theme, as the file browser's file view (work-pad). */}
      <div className="work-pad flex min-h-0 min-w-0 flex-1 flex-col">
        {shown ? (
          <FileView
            key={shown.id}
            file={shown}
            canWrite={canWrite}
            onRename={() => onRenameFile(shown)}
            onMove={() => onMoveFile(shown)}
            onDelete={() => onDeleteFile(shown)}
            view={params.get("view")}
            onView={pickView}
          />
        ) : (
          !isLoading && <p className="m-auto p-4 text-sm text-muted-foreground">{searching ? "No file matches the search." : "No files."}</p>
        )}
      </div>
    </div>
  )
}
