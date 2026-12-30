import {
  ChevronRightIcon,
  CopyIcon,
  FileSpreadsheetIcon,
  FolderDownIcon,
  FolderIcon,
  FolderLockIcon,
  FolderOpenIcon,
  FootprintsIcon,
  HardDriveIcon,
  KeyIcon,
  LoaderIcon,
  NetworkIcon,
  PlusIcon,
  Trash2Icon,
  UserRoundIcon,
} from "lucide-react"
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuSub,
  ContextMenuSubContent,
  ContextMenuSubTrigger,
  ContextMenuTrigger,
} from "@/components/ui/context-menu"
import { samePath, useFileBrowserEntries, type FsEntriesFilter } from "@/graphql/hooks/file-browser"
import type { FsEntryFieldsFragment } from "@/graphql/gql/graphql"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { cn } from "@/lib/utils"
import { VolumeKindIcon } from "@/components/minion-sessions/volume-parts"
import { volumeKind } from "@/components/minion-sessions/volumes"
import { ActionItem, type MenuCommand } from "@/components/minion-sessions/action-menu"
import type { SnapshotListFormat } from "./file-browser-export"
import {
  LISTED_FOLDER,
  listedSays,
  resolveShareCredential,
  smbScopeOf,
  takenIn,
  UNLISTED_FOLDER,
  UNREADABLE_FOLDER,
  volumeSays,
  type ShareCredentialLike,
} from "./file-browser-model"

// The file browser's folder tree: the machine's roots, and each folder's
// sub-folders as it is opened, read from core (foldersOnly) a page at a
// time. A deleted folder is struck through while Show deleted is on.

type Entry = FsEntryFieldsFragment

export function FolderTree({
  sessionId,
  networkHosts = [],
  shareCredentials = [],
  showDeleted,
  current,
  expanded,
  onToggle,
  onOpen,
  onOpenNetworkShare,
  onPickShareCredential,
  onClearShareCredential,
  onExportZip,
  onExportList,
  walkCommands = [],
  onWalk,
  onDeleteSnapshotTree,
}: {
  sessionId: string
  networkHosts?: readonly string[]
  shareCredentials?: readonly ShareCredentialLike[]
  showDeleted: boolean
  /** The folder shown beside it: marked. */
  current: string | null
  expanded: readonly string[]
  onToggle: (path: string, open: boolean) => void
  onOpen: (path: string) => void
  onOpenNetworkShare?: () => void
  onPickShareCredential?: (scopePath: string) => void
  onClearShareCredential?: (scopePath: string) => void
  onExportZip?: (path: string) => void
  onExportList?: (path: string, format: SnapshotListFormat) => void
  walkCommands?: readonly MenuCommand[]
  onWalk?: (path: string, commandId: string) => void
  onDeleteSnapshotTree?: (path: string) => void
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
          onExportList={onExportList}
          walkCommands={walkCommands}
          onWalk={onWalk}
          onDeleteSnapshotTree={onDeleteSnapshotTree}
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
                shareCredentials={shareCredentials}
                showDeleted={showDeleted}
                current={current}
                expanded={expanded}
                onToggle={onToggle}
                onOpen={onOpen}
                onPickShareCredential={onPickShareCredential}
                onClearShareCredential={onClearShareCredential}
                onExportZip={onExportZip}
                onExportList={onExportList}
                walkCommands={walkCommands}
                onWalk={onWalk}
                onDeleteSnapshotTree={onDeleteSnapshotTree}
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
  shareCredentials,
  showDeleted,
  current,
  expanded,
  onToggle,
  onOpen,
  onPickShareCredential,
  onClearShareCredential,
  onExportZip,
  onExportList,
  walkCommands = [],
  onWalk,
  onDeleteSnapshotTree,
}: {
  host: string
  sessionId: string
  shareCredentials: readonly ShareCredentialLike[]
  showDeleted: boolean
  current: string | null
  expanded: readonly string[]
  onToggle: (path: string, open: boolean) => void
  onOpen: (path: string) => void
  onPickShareCredential?: (scopePath: string) => void
  onClearShareCredential?: (scopePath: string) => void
  onExportZip?: (path: string) => void
  onExportList?: (path: string, format: SnapshotListFormat) => void
  walkCommands?: readonly MenuCommand[]
  onWalk?: (path: string, commandId: string) => void
  onDeleteSnapshotTree?: (path: string) => void
}) {
  const rootPath = `\\\\${host}`
  const open = expanded.some((p) => samePath(p, rootPath))
  const here = current !== null && samePath(current, rootPath)
  const resolved = resolveShareCredential(rootPath, shareCredentials)
  const credBadge = resolved?.credentialId ? (resolved.credentialName || "Credential") : null
  return (
    <>
      <ContextMenu>
        <ContextMenuTrigger
          render={
            <div
              className={cn("flex cursor-pointer items-center gap-1 py-0.5 pr-2 hover:bg-muted/60", here && "bg-muted font-medium")}
              style={{ paddingLeft: 6 }}
              title={
                credBadge
                  ? `Network host ${rootPath} — credential: ${credBadge} (right-click to change)`
                  : `Network host ${rootPath} — using session identity (right-click to set credential)`
              }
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
          {credBadge && (
            <span className="ml-1 inline-flex shrink-0 items-center gap-0.5 rounded bg-muted px-1 py-0 text-[10px] text-muted-foreground">
              <KeyIcon className="size-2.5 text-amber-600 dark:text-amber-400" />
              <span className="max-w-24 truncate">{credBadge}</span>
            </span>
          )}
        </ContextMenuTrigger>
        <ContextMenuContent>
          <ContextMenuItem onClick={() => onOpen(rootPath)}>
            <FolderOpenIcon />
            Open
          </ContextMenuItem>
          {onWalk && walkCommands.length > 0 && (
            <ActionItem label="Walk from here" icon={<FootprintsIcon />} commands={walkCommands} onRun={(id) => onWalk(rootPath, id)} />
          )}
          {onPickShareCredential && (
            <ContextMenuItem onClick={() => onPickShareCredential(rootPath)}>
              <KeyIcon />
              {credBadge ? "Change credential…" : "Set credential…"}
            </ContextMenuItem>
          )}
          {onClearShareCredential && resolved?.credentialId && (
            <ContextMenuItem onClick={() => onClearShareCredential(rootPath)}>
              <UserRoundIcon />
              Use session identity
            </ContextMenuItem>
          )}
          {onExportZip && (
            <ContextMenuItem onClick={() => onExportZip(rootPath)}>
              <FolderDownIcon />
              Download collected files (.zip)
            </ContextMenuItem>
          )}
          {onExportList && (
            <ContextMenuSub>
              <ContextMenuSubTrigger>
                <FileSpreadsheetIcon />
                Export file list
              </ContextMenuSubTrigger>
              <ContextMenuSubContent>
                <ContextMenuItem onClick={() => onExportList(rootPath, "csv")}>CSV (.csv)</ContextMenuItem>
                <ContextMenuItem onClick={() => onExportList(rootPath, "tsv")}>TSV (.tsv)</ContextMenuItem>
              </ContextMenuSubContent>
            </ContextMenuSub>
          )}
          <ContextMenuSeparator />
          <ContextMenuItem onClick={() => void copyToClipboard(rootPath, "path")}>
            <CopyIcon />
            Copy path
          </ContextMenuItem>
          {onDeleteSnapshotTree && (
            <>
              <ContextMenuSeparator />
              <ContextMenuItem variant="destructive" onClick={() => onDeleteSnapshotTree(rootPath)}>
                <Trash2Icon />
                Delete from snapshot…
              </ContextMenuItem>
            </>
          )}
        </ContextMenuContent>
      </ContextMenu>
      {open && (
        <Folders
          sessionId={sessionId}
          path={rootPath}
          depth={1}
          shareCredentials={shareCredentials}
          showDeleted={showDeleted}
          current={current}
          expanded={expanded}
          onToggle={onToggle}
          onOpen={onOpen}
          onPickShareCredential={onPickShareCredential}
          onClearShareCredential={onClearShareCredential}
          onExportZip={onExportZip}
          onExportList={onExportList}
          walkCommands={walkCommands}
          onWalk={onWalk}
          onDeleteSnapshotTree={onDeleteSnapshotTree}
        />
      )}
    </>
  )
}

function Folders({
  sessionId,
  path,
  depth,
  shareCredentials = [],
  showDeleted,
  current,
  expanded,
  onToggle,
  onOpen,
  onPickShareCredential,
  onClearShareCredential,
  onExportZip,
  onExportList,
  walkCommands = [],
  onWalk,
  onDeleteSnapshotTree,
}: {
  sessionId: string
  path: string | null
  depth: number
  shareCredentials?: readonly ShareCredentialLike[]
  showDeleted: boolean
  current: string | null
  expanded: readonly string[]
  onToggle: (path: string, open: boolean) => void
  onOpen: (path: string) => void
  onPickShareCredential?: (scopePath: string) => void
  onClearShareCredential?: (scopePath: string) => void
  onExportZip?: (path: string) => void
  onExportList?: (path: string, format: SnapshotListFormat) => void
  walkCommands?: readonly MenuCommand[]
  onWalk?: (path: string, commandId: string) => void
  onDeleteSnapshotTree?: (path: string) => void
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
          shareCredentials={shareCredentials}
          showDeleted={showDeleted}
          current={current}
          expanded={expanded}
          onToggle={onToggle}
          onOpen={onOpen}
          onPickShareCredential={onPickShareCredential}
          onClearShareCredential={onClearShareCredential}
          onExportZip={onExportZip}
          onExportList={onExportList}
          walkCommands={walkCommands}
          onWalk={onWalk}
          onDeleteSnapshotTree={onDeleteSnapshotTree}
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
  shareCredentials = [],
  showDeleted,
  current,
  expanded,
  onToggle,
  onOpen,
  onPickShareCredential,
  onClearShareCredential,
  onExportZip,
  onExportList,
  walkCommands = [],
  onWalk,
  onDeleteSnapshotTree,
}: {
  folder: Entry
  sessionId: string
  depth: number
  shareCredentials?: readonly ShareCredentialLike[]
  showDeleted: boolean
  current: string | null
  expanded: readonly string[]
  onToggle: (path: string, open: boolean) => void
  onOpen: (path: string) => void
  onPickShareCredential?: (scopePath: string) => void
  onClearShareCredential?: (scopePath: string) => void
  onExportZip?: (path: string) => void
  onExportList?: (path: string, format: SnapshotListFormat) => void
  walkCommands?: readonly MenuCommand[]
  onWalk?: (path: string, commandId: string) => void
  onDeleteSnapshotTree?: (path: string) => void
}) {
  const open = expanded.some((p) => samePath(p, f.path))
  const here = current !== null && samePath(current, f.path)
  const Icon = !f.parent ? HardDriveIcon : f.listErr ? FolderLockIcon : FolderIcon
  const iconClass = !f.parent ? "text-muted-foreground" : f.listErr ? UNREADABLE_FOLDER : f.listedAt ? LISTED_FOLDER : UNLISTED_FOLDER
  const shareScope = depth === 1 ? smbScopeOf(f.path) : null
  const shareCred = shareScope ? resolveShareCredential(shareScope, shareCredentials) : null
  const shareOverrideBadge = shareCred?.hasExact
    ? shareCred.credentialId
      ? shareCred.credentialName || "Credential"
      : "Session"
    : null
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
          {shareOverrideBadge && (
            <span className="ml-1 inline-flex shrink-0 items-center gap-0.5 rounded bg-muted px-1 py-0 text-[10px] text-muted-foreground">
              <KeyIcon className="size-2.5 text-amber-600 dark:text-amber-400" />
              <span className="max-w-20 truncate">{shareOverrideBadge}</span>
            </span>
          )}
        </ContextMenuTrigger>
        <ContextMenuContent>
          <ContextMenuItem onClick={() => onOpen(f.path)}>
            <FolderOpenIcon />
            Open
          </ContextMenuItem>
          {!f.goneAt && onWalk && walkCommands.length > 0 && (
            <ActionItem label="Walk from here" icon={<FootprintsIcon />} commands={walkCommands} onRun={(id) => onWalk(f.path, id)} />
          )}
          {shareScope && onPickShareCredential && (
            <ContextMenuItem onClick={() => onPickShareCredential(shareScope)}>
              <KeyIcon />
              {shareCred?.hasExact ? "Change share credential…" : "Override share credential…"}
            </ContextMenuItem>
          )}
          {shareScope && onClearShareCredential && shareCred?.credentialId && (
            <ContextMenuItem onClick={() => onClearShareCredential(shareScope)}>
              <UserRoundIcon />
              Use session identity
            </ContextMenuItem>
          )}
          {onExportZip && (
            <ContextMenuItem onClick={() => onExportZip(f.path)}>
              <FolderDownIcon />
              Download collected files (.zip)
            </ContextMenuItem>
          )}
          {onExportList && (
            <ContextMenuSub>
              <ContextMenuSubTrigger>
                <FileSpreadsheetIcon />
                Export file list
              </ContextMenuSubTrigger>
              <ContextMenuSubContent>
                <ContextMenuItem onClick={() => onExportList(f.path, "csv")}>CSV (.csv)</ContextMenuItem>
                <ContextMenuItem onClick={() => onExportList(f.path, "tsv")}>TSV (.tsv)</ContextMenuItem>
              </ContextMenuSubContent>
            </ContextMenuSub>
          )}
          <ContextMenuSeparator />
          <ContextMenuItem onClick={() => void copyToClipboard(f.path, "path")}>
            <CopyIcon />
            Copy path
          </ContextMenuItem>
          {onDeleteSnapshotTree && (
            <>
              <ContextMenuSeparator />
              <ContextMenuItem variant="destructive" onClick={() => onDeleteSnapshotTree(f.path)}>
                <Trash2Icon />
                Delete from snapshot…
              </ContextMenuItem>
            </>
          )}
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
          onExportList={onExportList}
          walkCommands={walkCommands}
          onWalk={onWalk}
          onDeleteSnapshotTree={onDeleteSnapshotTree}
        />
      )}
    </>
  )
}
