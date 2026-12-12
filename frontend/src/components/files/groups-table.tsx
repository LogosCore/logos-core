import type { ReactNode } from "react"
import { DownloadIcon, ExternalLinkIcon, FilesIcon, PencilIcon, PinIcon, PinOffIcon, Trash2Icon, UploadIcon } from "lucide-react"
import { ContextMenuItem, ContextMenuSeparator } from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import { GroupRetentionBadge } from "./group-retention-badge"
import type { OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import { downloadOperationFile } from "./download"
import { formatBytes } from "@/lib/format-bytes"

const GRID_COLS = "grid-cols-[minmax(0,2.6fr)_64px_88px_minmax(0,1.3fr)_48px]"

type Group = OperationFileGroupFieldsFragment

/** A group's icon: its one file's type, or a stack of files for a group of several. */
export function GroupIcon({ group, className }: { group: Pick<Group, "soleFile">; className?: string }) {
  if (group.soleFile) {
    return <FileTypeIcon contentType={group.soleFile.contentType} filename={group.soleFile.name} className={className} />
  }
  return <FilesIcon className={className} aria-hidden />
}

/**
 * An operation's groups of files, newest first. A row opens the group (its
 * files, and the one picked shown); its menu (right-click, or ⋯) also
 * downloads a group's one file, and for operators uploads more into it,
 * renames and deletes it. A group of one file shows that file: its type,
 * and its name beside the group's when they differ.
 */
export function GroupsTable({
  groups,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  canWrite,
  onOpen,
  onUpload,
  onRename,
  onToggleKeep,
  onDelete,
  emptyState,
}: {
  groups: Group[]
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  canWrite: boolean
  onOpen: (g: Group) => void
  onUpload: (g: Group) => void
  onRename: (g: Group) => void
  onToggleKeep: (g: Group) => void
  onDelete: (g: Group) => void
  emptyState: ReactNode
}) {
  return (
    <VirtualizedDataTable
      items={groups}
      isLoading={isLoading}
      isFetchingNextPage={isFetchingNextPage}
      hasNextPage={hasNextPage}
      fetchNextPage={fetchNextPage}
      gridCols={GRID_COLS}
      entityNoun="groups"
      header={
        <>
          <div>Name</div>
          <div className="text-right">Files</div>
          <div className="text-right">Size</div>
          <div>Created</div>
          <div />
        </>
      }
      emptyState={emptyState}
      renderRow={(g) => {
        const sole = g.soleFile
        return (
          <ContextMenuRow
            gridCols={GRID_COLS}
            onOpen={() => onOpen(g)}
            menuLabel="Group actions"
            menu={
              <>
                <ContextMenuItem onClick={() => onOpen(g)}>
                  <ExternalLinkIcon className="size-4" />
                  Open
                </ContextMenuItem>
                {sole && (
                  <ContextMenuItem onClick={() => downloadOperationFile(sole)}>
                    <DownloadIcon className="size-4" />
                    Download {sole.name}
                  </ContextMenuItem>
                )}
                {canWrite && (
                  <>
                    <ContextMenuItem onClick={() => onUpload(g)}>
                      <UploadIcon className="size-4" />
                      Upload files…
                    </ContextMenuItem>
                    <ContextMenuItem onClick={() => onRename(g)}>
                      <PencilIcon className="size-4" />
                      Rename…
                    </ContextMenuItem>
                    <ContextMenuItem onClick={() => onToggleKeep(g)}>
                      {g.keep ? <PinOffIcon className="size-4" /> : <PinIcon className="size-4" />}
                      {g.keep ? "Allow auto-delete" : "Keep (exempt from auto-delete)"}
                    </ContextMenuItem>
                    <ContextMenuSeparator />
                    <ContextMenuItem variant="destructive" onClick={() => onDelete(g)}>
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
                <div className="flex min-w-0 items-baseline gap-2" title={sole && sole.name !== g.name ? `${g.name} · ${sole.name}` : g.name}>
                  <GroupIcon group={g} className="size-4 shrink-0 self-center text-muted-foreground" />
                  <span className="truncate font-medium">{g.name}</span>
                  {sole && sole.name !== g.name && <span className="min-w-0 truncate text-sm text-muted-foreground">{sole.name}</span>}
                  <GroupRetentionBadge group={g} />
                </div>
                <div className="text-right text-sm tabular-nums">{g.files.toLocaleString("en-US")}</div>
                <div className="text-right text-sm tabular-nums" title={`${g.size.toLocaleString("en-US")} bytes`}>
                  {formatBytes(g.size)}
                </div>
                <div className="truncate text-sm text-muted-foreground">
                  <FormattedDateTimeText date={g.createdAt} />
                  {g.createdBy.name && <span> by {g.createdBy.name}</span>}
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
