import type { ReactNode } from "react"
import { CopyIcon, DownloadIcon, ExternalLinkIcon, PencilIcon, Trash2Icon } from "lucide-react"
import { ContextMenuItem, ContextMenuSeparator } from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import { fileTypeName } from "@/components/file-preview/type-name"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { operationFileUrl } from "@/lib/build-file-upload"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"

const GRID_COLS = "grid-cols-[minmax(0,2.4fr)_88px_minmax(0,1fr)_minmax(0,1.3fr)_48px]"

/** Saves a file under the name it has now (a click on a link the browser downloads). */
function downloadOperationFile(f: Pick<OperationFileFieldsFragment, "id" | "name">) {
  const a = document.createElement("a")
  a.href = operationFileUrl(f.id)
  a.download = f.name
  a.click()
}

/**
 * An operation's files, newest first. A row opens the file (its preview,
 * details and bytes); its menu (right-click, or ⋯) also downloads it, copies
 * its SHA-256, and for operators renames and deletes it.
 */
export function FilesTable({
  files,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  canWrite,
  onOpen,
  onRename,
  onDelete,
  emptyState,
}: {
  files: OperationFileFieldsFragment[]
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  canWrite: boolean
  onOpen: (f: OperationFileFieldsFragment) => void
  onRename: (f: OperationFileFieldsFragment) => void
  onDelete: (f: OperationFileFieldsFragment) => void
  emptyState: ReactNode
}) {
  return (
    <VirtualizedDataTable
      items={files}
      isLoading={isLoading}
      isFetchingNextPage={isFetchingNextPage}
      hasNextPage={hasNextPage}
      fetchNextPage={fetchNextPage}
      gridCols={GRID_COLS}
      entityNoun="files"
      header={
        <>
          <div>Name</div>
          <div className="text-right">Size</div>
          <div>Type</div>
          <div>Uploaded</div>
          <div />
        </>
      }
      emptyState={emptyState}
      renderRow={(f) => {
        const type = fileTypeName(f.contentType, f.name)
        const mime = f.contentType.split(";")[0].trim()
        return (
          <ContextMenuRow
            gridCols={GRID_COLS}
            onOpen={() => onOpen(f)}
            menuLabel="File actions"
            menu={
              <>
                <ContextMenuItem onClick={() => onOpen(f)}>
                  <ExternalLinkIcon className="size-4" />
                  Open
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
                    <ContextMenuItem onClick={() => onRename(f)}>
                      <PencilIcon className="size-4" />
                      Rename…
                    </ContextMenuItem>
                    <ContextMenuSeparator />
                    <ContextMenuItem variant="destructive" onClick={() => onDelete(f)}>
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
                  <span className="truncate font-medium">{f.name}</span>
                </div>
                <div className="text-right text-sm tabular-nums" title={`${f.size.toLocaleString("en-US")} bytes`}>
                  {formatBytes(f.size)}
                </div>
                <div className="truncate text-sm text-muted-foreground" title={mime || undefined}>
                  {type ?? (mime || "—")}
                </div>
                <div className="truncate text-sm text-muted-foreground">
                  <FormattedDateTimeText date={f.createdAt} />
                  {f.uploadedBy.name && <span> by {f.uploadedBy.name}</span>}
                </div>
                <div>{menuButton}</div>
              </>
            )}
          </ContextMenuRow>
        )
      }}
    />
  )
}
