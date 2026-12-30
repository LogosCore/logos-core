import { ChevronRightIcon, FolderIcon, FolderLockIcon, KeyRoundIcon, LoaderIcon } from "lucide-react"
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuSeparator, ContextMenuTrigger } from "@/components/ui/context-menu"
import { useRegistryBrowserKeys } from "@/graphql/hooks/registry-browser"
import type { RegKeyEntryFieldsFragment } from "@/graphql/gql/graphql"
import { cn } from "@/lib/utils"
import { ActionItem, type MenuCommand } from "@/components/minion-sessions/action-menu"
import { LISTED_FOLDER, listedSays, UNLISTED_FOLDER, UNREADABLE_FOLDER, when, byWhom } from "@/components/file-browser/file-browser-model"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { regNodeId } from "./registry-browser-state"

const SHARED_HIVES = ["HKCR", "HKLM", "HKU", "HKCC"] as const

export interface RegTreeActions {
  listCommands: readonly MenuCommand[]
  walkCommands: readonly MenuCommand[]
  searchCommands: readonly MenuCommand[]
  createKeyCommands: readonly MenuCommand[]
  deleteKeyCommands: readonly MenuCommand[]
  onList: (path: string, commandId: string, scopeKey?: string) => void
  onWalk: (path: string, commandId: string, scopeKey?: string) => void
  onSearch: (path: string, commandId: string, scopeKey?: string) => void
  onCreateKey: (parentPath: string, commandId: string, scopeKey?: string) => void
  onDeleteKey: (path: string, commandId: string, scopeKey?: string) => void
  onDeleteSnapshotTree?: (path: string, scopeKey: string) => void
}

export function RegKeyTree({
  sessionId,
  hkcuRoots,
  showDeleted,
  currentPath,
  currentScope,
  expanded,
  actions,
  onToggle,
  onOpen,
}: {
  sessionId: string
  hkcuRoots: readonly { scopeKey: string; label: string }[]
  showDeleted: boolean
  currentPath: string | null
  currentScope: string
  expanded: readonly string[]
  actions: RegTreeActions
  onToggle: (scopeKey: string, path: string, open: boolean) => void
  onOpen: (path: string, scopeKey: string) => void
}) {
  return (
    <nav aria-label="Registry keys" className="min-h-0 flex-1 overflow-auto py-1 text-sm [scrollbar-width:thin]">
      <div className="w-max min-w-full">
        {hkcuRoots.map((root) => (
          <RegTreeNode
            key={root.scopeKey}
            sessionId={sessionId}
            path="HKCU"
            label={root.label}
            scopeKey={root.scopeKey}
            depth={0}
            isHive
            showDeleted={showDeleted}
            currentPath={currentPath}
            currentScope={currentScope}
            expanded={expanded}
            actions={actions}
            onToggle={onToggle}
            onOpen={onOpen}
          />
        ))}
        {SHARED_HIVES.map((hive) => (
          <RegTreeNode
            key={hive}
            sessionId={sessionId}
            path={hive}
            label={hive}
            scopeKey=""
            depth={0}
            isHive
            showDeleted={showDeleted}
            currentPath={currentPath}
            currentScope={currentScope}
            expanded={expanded}
            actions={actions}
            onToggle={onToggle}
            onOpen={onOpen}
          />
        ))}
      </div>
    </nav>
  )
}

function RegSubkeys({
  sessionId,
  parentPath,
  scopeKey,
  depth,
  showDeleted,
  currentPath,
  currentScope,
  expanded,
  actions,
  onToggle,
  onOpen,
}: {
  sessionId: string
  parentPath: string
  scopeKey: string
  depth: number
  showDeleted: boolean
  currentPath: string | null
  currentScope: string
  expanded: readonly string[]
  actions: RegTreeActions
  onToggle: (scopeKey: string, path: string, open: boolean) => void
  onOpen: (path: string, scopeKey: string) => void
}) {
  const q = useRegistryBrowserKeys(sessionId, parentPath, scopeKey || null, { showDeleted })
  const keys = (q.data?.pages ?? []).flatMap((p) => p.registryBrowserKeys.nodes)
  const pad = { paddingLeft: 6 + depth * 12 }
  if (q.isLoading) {
    return (
      <div className="py-0.5 text-muted-foreground" style={pad}>
        <LoaderIcon className="inline size-3 animate-spin" />
      </div>
    )
  }
  if (q.isError) {
    return (
      <div className="py-0.5 text-red-600 dark:text-red-400" style={pad}>
        {q.error instanceof Error ? q.error.message : "Couldn't read the keys."}
      </div>
    )
  }
  return (
    <>
      {keys.map((k) => (
        <RegTreeNode
          key={regNodeId(scopeKey, k.path)}
          sessionId={sessionId}
          path={k.path}
          label={k.name}
          scopeKey={scopeKey}
          depth={depth}
          entry={k}
          showDeleted={showDeleted}
          currentPath={currentPath}
          currentScope={currentScope}
          expanded={expanded}
          actions={actions}
          onToggle={onToggle}
          onOpen={onOpen}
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
          {q.isFetchingNextPage ? "…" : "more keys"}
        </button>
      )}
    </>
  )
}

function RegTreeNode({
  sessionId,
  path,
  label,
  scopeKey,
  depth,
  isHive = false,
  entry,
  showDeleted,
  currentPath,
  currentScope,
  expanded,
  actions,
  onToggle,
  onOpen,
}: {
  sessionId: string
  path: string
  label: string
  scopeKey: string
  depth: number
  isHive?: boolean
  entry?: RegKeyEntryFieldsFragment
  showDeleted: boolean
  currentPath: string | null
  currentScope: string
  expanded: readonly string[]
  actions: RegTreeActions
  onToggle: (scopeKey: string, path: string, open: boolean) => void
  onOpen: (path: string, scopeKey: string) => void
}) {
  const isOpen = expanded.includes(regNodeId(scopeKey, path))
  const active =
    currentPath !== null &&
    currentPath.toLowerCase() === path.toLowerCase() &&
    (scopeKey === "" || scopeKey === currentScope)
  const gone = !!entry?.goneAt
  const listed = !!entry?.listedAt
  const unreadable = !!entry?.listErr && !listed
  const iconTone = isHive
    ? entry
      ? unreadable
        ? UNREADABLE_FOLDER
        : listed
          ? LISTED_FOLDER
          : UNLISTED_FOLDER
      : "text-muted-foreground"
    : unreadable
      ? UNREADABLE_FOLDER
      : listed
        ? LISTED_FOLDER
        : UNLISTED_FOLDER

  const title = entry
    ? [
        entry.path,
        listedSays(entry),
        entry.goneAt ? `Deleted ${when(entry.goneAt)} by ${byWhom(entry.goneBy)}` : null,
      ]
        .filter(Boolean)
        .join("\n")
    : path

  return (
    <>
      <ContextMenu>
        <ContextMenuTrigger
          render={
            <div
              className={cn(
                "flex cursor-pointer items-center gap-1 py-0.5 pr-2 hover:bg-muted/60",
                active && "bg-muted font-medium",
                gone && "text-muted-foreground line-through",
              )}
              style={{ paddingLeft: 6 + depth * 12 }}
              title={title}
              onClick={() => onOpen(path, scopeKey)}
            />
          }
        >
          <button
            type="button"
            aria-label={isOpen ? `Close ${label}` : `Open ${label}`}
            className="cursor-pointer rounded p-0.5 text-muted-foreground hover:bg-muted hover:text-foreground"
            onClick={(e) => {
              e.stopPropagation()
              onToggle(scopeKey, path, !isOpen)
            }}
          >
            <ChevronRightIcon className={cn("size-3 transition-transform", isOpen && "rotate-90")} />
          </button>
          {isHive ? (
            <KeyRoundIcon className={cn("size-3.5 shrink-0", iconTone)} />
          ) : unreadable ? (
            <FolderLockIcon className={cn("size-3.5 shrink-0", UNREADABLE_FOLDER)} />
          ) : (
            <FolderIcon className={cn("size-3.5 shrink-0", iconTone)} />
          )}
          <span className={cn("whitespace-nowrap", !gone && (isHive || listed) ? "text-foreground" : "text-muted-foreground")}>
            {label}
          </span>
        </ContextMenuTrigger>
        <ContextMenuContent>
          <ActionItem label="List key" commands={actions.listCommands} onRun={(id) => actions.onList(path, id, scopeKey)} />
          <ActionItem label="Walk from here" commands={actions.walkCommands} onRun={(id) => actions.onWalk(path, id, scopeKey)} />
          <ActionItem label="Search from here…" commands={actions.searchCommands} onRun={(id) => actions.onSearch(path, id, scopeKey)} />
          <ContextMenuSeparator />
          <ActionItem label="New key…" commands={actions.createKeyCommands} onRun={(id) => actions.onCreateKey(path, id, scopeKey)} />
          {!isHive && !gone && (
            <ActionItem
              label="Delete key…"
              variant="destructive"
              commands={actions.deleteKeyCommands}
              onRun={(id) => actions.onDeleteKey(path, id, scopeKey)}
            />
          )}
          <ContextMenuSeparator />
          <ContextMenuItem onClick={() => void copyToClipboard(path, "key path")}>Copy key path</ContextMenuItem>
          {actions.onDeleteSnapshotTree && (
            <>
              <ContextMenuSeparator />
              <ContextMenuItem variant="destructive" onClick={() => actions.onDeleteSnapshotTree!(path, scopeKey)}>
                Delete from snapshot…
              </ContextMenuItem>
            </>
          )}
        </ContextMenuContent>
      </ContextMenu>
      {isOpen && (
        <RegSubkeys
          sessionId={sessionId}
          parentPath={path}
          scopeKey={scopeKey}
          depth={depth + 1}
          showDeleted={showDeleted}
          currentPath={currentPath}
          currentScope={currentScope}
          expanded={expanded}
          actions={actions}
          onToggle={onToggle}
          onOpen={onOpen}
        />
      )}
    </>
  )
}
