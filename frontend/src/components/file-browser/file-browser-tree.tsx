import { ChevronRightIcon, CopyIcon, FolderDownIcon, FolderIcon, FolderLockIcon, FolderOpenIcon, HardDriveIcon, LoaderIcon, NetworkIcon, PlusIcon } from "lucide-react"
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuSeparator, ContextMenuTrigger } from "@/components/ui/context-menu"
import { samePath, useFileBrowserEntries, type FsEntriesFilter } from "@/graphql/hooks/file-browser"
import type { FsEntryFieldsFragment } from "@/graphql/gql/graphql"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { cn } from "@/lib/utils"
import { VolumeKindIcon } from "@/components/minion-sessions/volume-parts"
import { volumeKind } from "@/components/minion-sessions/volumes"
import { LISTED_FOLDER, listedSays, takenIn, UNLISTED_FOLDER, UNREADABLE_FOLDER, volumeSays } from "./file-browser-model"

// The file browser's folder tree: the machine's roots, and each folder's
// sub-folders as it is opened, read from core (foldersOnly) a page at a
// time. A deleted folder is struck through while Show deleted is on.

type Entry = FsEntryFieldsFragment

export function FolderTree({
  sessionId,
  networkHosts = [],
  showDeleted,
  current,
  expanded,
  onToggle,
  onOpen,
  onOpenNetworkShare,
  onExportZip,
}: {
  sessionId: string
  networkHosts?: readonly string[]
  showDeleted: boolean
  /** The folder shown beside it: marked. */
  current: string | null
  expanded: readonly string[]
  onToggle: (path: string, open: boolean) => void
  onOpen: (path: string) => void
  onOpenNetworkShare?: () => void
  onExportZip?: (path: string) => void
}) {
  return (
    <nav aria-label="Folders" className="min-h-0 flex-1 overflow-auto py-1 text-sm [scrollbar-width:thin]">
      {/* As wide as its widest row: a deep or long name scrolls sideways
          rather than being cut. */}
      <div className="w-max min-w-full">
        <Folders
          sessionId={sessionId}
          path={null}
          depth={0}
          showDeleted={showDeleted}
          current={current}
          expanded={expanded}
          onToggle={onToggle}
          onOpen={onOpen}
          onExportZip={onExportZip}
        />
        {(networkHosts.length > 0 || onOpenNetworkShare) && (
          <div className="mt-2 border-t pt-1">
            <div className="flex items-center justify-between px-2 py-0.5 text-xs font-medium text-muted-foreground">
              <span>Network shares</span>
              {onOpenNetworkShare && (
                <button
                  type="button"
                  onClick={onOpenNetworkShare}
                  title="Open network share (\\host or \\host\share)"
                  aria-label="Open network share"
                  className="cursor-pointer rounded p-0.5 text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                  <PlusIcon className="size-3.5" />
                </button>
              )}
            </div>
            {networkHosts.map((host) => (
              <NetworkHostNode
                key={host}
                host={host}
                sessionId={sessionId}
                showDeleted={showDeleted}
                current={current}
                expanded={expanded}
                onToggle={onToggle}
                onOpen={onOpen}
                onExportZip={onExportZip}
              />
            ))}
          </div>
        )}
      </div>
    </nav>
  )
}

function NetworkHostNode({
  host,
  sessionId,
  showDeleted,
  current,
  expanded,
  onToggle,
  onOpen,
  onExportZip,
}: {
  host: string
  sessionId: string
  showDeleted: boolean
  current: string | null
  expanded: readonly string[]
  onToggle: (path: string, open: boolean) => void
  onOpen: (path: string) => void
  onExportZip?: (path: string) => void
}) {
  const rootPath = `\\\\${host}`
  const open = expanded.some((p) => samePath(p, rootPath))
  const here = current !== null && samePath(current, rootPath)
  return (
    <>
      <ContextMenu>
        <ContextMenuTrigger
          render={
            <div
              className={cn("flex cursor-pointer items-center gap-1 py-0.5 pr-2 hover:bg-muted/60", here && "bg-muted font-medium")}
              style={{ paddingLeft: 6 }}
              title={`Network host ${rootPath}`}
              onClick={() => onOpen(rootPath)}
            />
          }
        >
          <button
            type="button"
            aria-label={open ? `Close ${rootPath}` : `Open ${rootPath}`}
            className="cursor-pointer rounded p-0.5 text-muted-foreground hover:bg-muted hover:text-foreground"
            onClick={(e) => {
              e.stopPropagation()
              onToggle(rootPath, !open)
            }}
          >
            <ChevronRightIcon className={cn("size-3 transition-transform", open && "rotate-90")} />
          </button>
          <NetworkIcon className="size-3.5 shrink-0 text-muted-foreground" />
          <span className="font-mono text-xs whitespace-nowrap text-foreground">{rootPath}</span>
        </ContextMenuTrigger>
        <ContextMenuContent>
          <ContextMenuItem onClick={() => onOpen(rootPath)}>
            <FolderOpenIcon />
            Open
          </ContextMenuItem>
          {onExportZip && (
            <ContextMenuItem onClick={() => onExportZip(rootPath)}>
              <FolderDownIcon />
              Download collected files (.zip)
            </ContextMenuItem>
          )}
          <ContextMenuSeparator />
          <ContextMenuItem onClick={() => void copyToClipboard(rootPath, "path")}>
            <CopyIcon />
            Copy path
          </ContextMenuItem>
        </ContextMenuContent>
      </ContextMenu>
      {open && (
        <Folders
          sessionId={sessionId}
          path={rootPath}
          depth={1}
          showDeleted={showDeleted}
          current={current}
          expanded={expanded}
          onToggle={onToggle}
          onOpen={onOpen}
          onExportZip={onExportZip}
        />
      )}
    </>
  )
}

function Folders({
  sessionId,
  path,
  depth,
  showDeleted,
  current,
  expanded,
  onToggle,
  onOpen,
  onExportZip,
}: {
  sessionId: string
  path: string | null
  depth: number
  showDeleted: boolean
  current: string | null
  expanded: readonly string[]
  onToggle: (path: string, open: boolean) => void
  onOpen: (path: string) => void
  onExportZip?: (path: string) => void
}) {
  const filter: FsEntriesFilter = { sort: "name", desc: false, search: "", showDeleted }
  const q = useFileBrowserEntries(sessionId, path, filter, { foldersOnly: true })
  const folders = (q.data?.pages ?? []).flatMap((p) => p.fileBrowserEntries.entries)
  const pad = { paddingLeft: 6 + depth * 12 }
  if (q.isLoading)
    return (
      <div className="py-0.5 text-muted-foreground" style={pad}>
        <LoaderIcon className="inline size-3 animate-spin" />
      </div>
    )
  if (q.isError)
    return (
      <div className="py-0.5 text-red-600 dark:text-red-400" style={pad}>
        {q.error instanceof Error ? q.error.message : "Couldn't read the folders."}
      </div>
    )
  if (path === null && folders.length === 0)
    return <p className="max-w-xs px-3 py-2 text-muted-foreground">Nothing seen yet: list a folder (ls) in the session&apos;s console, or Refresh here.</p>
  return (
    <>
      {folders.map((f) => (
        <FolderNode
          key={f.path}
          folder={f}
          sessionId={sessionId}
          depth={depth}
          showDeleted={showDeleted}
          current={current}
          expanded={expanded}
          onToggle={onToggle}
          onOpen={onOpen}
          onExportZip={onExportZip}
        />
      ))}
      {q.hasNextPage && (
        <button
          type="button"
          className="w-full cursor-pointer py-0.5 text-left text-muted-foreground hover:text-foreground"
          style={{ paddingLeft: 6 + depth * 12 + 16 }}
          disabled={q.isFetchingNextPage}
          onClick={() => void q.fetchNextPage()}
        >
          {q.isFetchingNextPage ? "…" : "more folders"}
        </button>
      )}
    </>
  )
}

function FolderNode({
  folder: f,
  sessionId,
  depth,
  showDeleted,
  current,
  expanded,
  onToggle,
  onOpen,
  onExportZip,
}: {
  folder: Entry
  sessionId: string
  depth: number
  showDeleted: boolean
  current: string | null
  expanded: readonly string[]
  onToggle: (path: string, open: boolean) => void
  onOpen: (path: string) => void
  onExportZip?: (path: string) => void
}) {
  const open = expanded.some((p) => samePath(p, f.path))
  const here = current !== null && samePath(current, f.path)
  const Icon = !f.parent ? HardDriveIcon : f.listErr ? FolderLockIcon : FolderIcon
  const iconClass = !f.parent ? "text-muted-foreground" : f.listErr ? UNREADABLE_FOLDER : f.listedAt ? LISTED_FOLDER : UNLISTED_FOLDER
  return (
    <>
      <ContextMenu>
        <ContextMenuTrigger
          render={
            <div
              className={cn(
                "flex cursor-pointer items-center gap-1 py-0.5 pr-2 hover:bg-muted/60",
                here && "bg-muted font-medium",
                f.goneAt && "text-muted-foreground line-through",
              )}
              style={{ paddingLeft: 6 + depth * 12 }}
              title={[f.path, listedSays(f), f.volume ? volumeSays(f.volume) : null].filter(Boolean).join("\n")}
              onClick={() => onOpen(f.path)}
            />
          }
        >
          <button
            type="button"
            aria-label={open ? `Close ${f.name}` : `Open ${f.name}`}
            className="cursor-pointer rounded p-0.5 text-muted-foreground hover:bg-muted hover:text-foreground"
            onClick={(e) => {
              e.stopPropagation()
              onToggle(f.path, !open)
            }}
          >
            <ChevronRightIcon className={cn("size-3 transition-transform", open && "rotate-90")} />
          </button>
          {/* A volume's path (a drive, a mount point) by its kind. */}
          {f.volume ? (
            <VolumeKindIcon kind={volumeKind(f.volume.kind)} className={iconClass} />
          ) : (
            <Icon className={cn("size-3.5 shrink-0", iconClass)} />
          )}
          <span className={cn("whitespace-nowrap", !f.goneAt && takenIn(f) ? "text-foreground" : "text-muted-foreground")}>{f.name}</span>
        </ContextMenuTrigger>
        <ContextMenuContent>
          <ContextMenuItem onClick={() => onOpen(f.path)}>
            <FolderOpenIcon />
            Open
          </ContextMenuItem>
          {onExportZip && (
            <ContextMenuItem onClick={() => onExportZip(f.path)}>
              <FolderDownIcon />
              Download collected files (.zip)
            </ContextMenuItem>
          )}
          <ContextMenuSeparator />
          <ContextMenuItem onClick={() => void copyToClipboard(f.path, "path")}>
            <CopyIcon />
            Copy path
          </ContextMenuItem>
        </ContextMenuContent>
      </ContextMenu>
      {open && (
        <Folders
          sessionId={sessionId}
          path={f.path}
          depth={depth + 1}
          showDeleted={showDeleted}
          current={current}
          expanded={expanded}
          onToggle={onToggle}
          onOpen={onOpen}
          onExportZip={onExportZip}
        />
      )}
    </>
  )
}
