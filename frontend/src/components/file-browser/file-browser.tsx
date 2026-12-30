import { useEffect, useMemo, useRef, useState } from "react"
import { setBrowserPath } from "@/lib/open-session"
import { createPortal } from "react-dom"
import { toast } from "sonner"
import { Virtuoso } from "react-virtuoso"
import {
  ArrowUpIcon,
  ChevronRightIcon,
  CircleHelpIcon,
  CopyIcon,
  DownloadIcon,
  FileIcon,
  FileSpreadsheetIcon,
  FolderDownIcon,
  FolderIcon,
  FolderLockIcon,
  FolderOpenIcon,
  FootprintsIcon,
  HardDriveIcon,
  Link2Icon,
  LoaderIcon,
  RadioTowerIcon,
  RefreshCwIcon,
  SearchIcon,
  Trash2Icon,
  UploadIcon,
  SquareTerminalIcon,
} from "lucide-react"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useCanBuild } from "@/components/builds/build-access"
import { Button } from "@/components/ui/button"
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
import { SearchInput } from "@/components/ui/search-input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { SortableHeader } from "@/components/ui/sortable-header"
import { SplitPane } from "@/components/ui/split-pane"
import { Switch } from "@/components/ui/switch"
import type { FsEntryFieldsFragment } from "@/graphql/gql/graphql"
import {
  samePath,
  useDeleteFileBrowserTree,
  useFileBrowser,
  useFileBrowserChanged,
  useFileBrowserEntries,
  useFileBrowserSearch,
  useSetFileBrowserShareCredential,
  type FsEntriesFilter,
} from "@/graphql/hooks/file-browser"
import { CredentialPickerDialog } from "@/components/findings/credential-picker-dialog"
import { useMinionSession, useMinionSessionsLayout } from "@/graphql/hooks/minion-sessions"
import { DEFAULT_FILES_SPLIT, MIN_SPLIT } from "@/components/minion-sessions/sessions-layout"
import { useMinionTaskSubscription, useMinionTasks, useQueueMinionTask } from "@/graphql/hooks/minion-tasks"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { startStreamUpload } from "@/lib/stream-upload"
import { ActionItem, type MenuCommand } from "@/components/minion-sessions/action-menu"
import { chooseActionCommand, commandsFor, readPicked } from "@/components/minion-sessions/action-commands"
import { useConsoleCommands } from "@/components/minion-sessions/console-commands"
import { crumbs } from "@/components/minion-sessions/dir-listing"
import { DeleteDialog, type DeleteTarget } from "@/components/minion-sessions/delete-dialog"
import { UploadDialog } from "@/components/minion-sessions/upload-dialog"
import type { UploadTarget } from "@/components/minion-sessions/upload-target"
import { UploadHereButton } from "@/components/minion-sessions/upload-here-button"
import { ActionButton } from "@/components/minion-sessions/action-button"
import { useWorkspaceActions } from "@/components/minion-sessions/workspace-tabs"
import { usePaneRow } from "@/components/minion-sessions/pane-text"
import { FileNameIcon } from "@/components/file-preview/file-type-icon"
import { DownloadedFileDialog } from "./downloaded-file-dialog"
import { ExportSyncDialog } from "./export-sync-dialog"
import { downloadCollectedZip, downloadSnapshotList, type SnapshotListFormat } from "./file-browser-export"
import { FolderTree } from "./file-browser-tree"
import {
  byWhom,
  inFlight,
  inFlightAt,
  isBareSmbRoot,
  DOWNLOADED_FILE,
  LISTED_FOLDER,
  listedSays,
  parentOf,
  pathsTo,
  resolveShareCredential,
  sepOf,
  smbHostOf,
  smbScopeOf,
  takenIn,
  spaceSays,
  UNLISTED_FOLDER,
  UNREADABLE_FOLDER,
  VOLUMES_PATH,
  volumeSays,
  volumesListed,
  when,
  type InFlight,
} from "./file-browser-model"
import { OpenNetworkShareDialog, ShareCredentialButton } from "./open-network-share-dialog"
import { VolumeKindIcon } from "@/components/minion-sessions/volume-parts"
import { volumeKind } from "@/components/minion-sessions/volumes"
import { ReasonDeleteDialog } from "@/components/minion-sessions/reason-delete-dialog"
import { useFileBrowserState } from "./file-browser-state"

// The file browser of a session's machine (docs: contracts/file-browser.md):
// what core's minions have seen of its files, read from core's snapshot, a
// folder at a time, with the folder tree beside it and a search of the
// whole machine above. Its actions are tasks of a session of the machine:
// the tab's own, or another the operator picks; each changes the snapshot
// as it ends, and the folders it changed are read again.

type Entry = FsEntryFieldsFragment

const ICONS = { dir: FolderIcon, file: FileIcon, link: Link2Icon, other: CircleHelpIcon } as const
// Columns as wide as the rows' text makes them (text-sm, pane-text.ts):
// 84, 154, 84 and 112px at 14px.
const GRID =
  "grid-cols-[minmax(0,1fr)_calc(var(--text-sm)*6)_calc(var(--text-sm)*11)_calc(var(--text-sm)*6)_minmax(0,calc(var(--text-sm)*8))]"

export function FileBrowser({ tabId, sessionId }: { tabId: string; sessionId: string }) {
  const [state, set] = useFileBrowserState(tabId)
  // The folder open, for the focus beacon: an agent's "this folder".
  useEffect(() => setBrowserPath(sessionId, state.path), [sessionId, state.path])
  useEffect(() => () => setBrowserPath(sessionId, null), [sessionId])
  const { layout, setLayout } = useMinionSessionsLayout()
  const machineQ = useFileBrowser(sessionId)
  useFileBrowserChanged(sessionId)
  const own = useMinionSession(sessionId).data?.minionSession ?? null
  const access = useCanBuild(own?.operationId ?? "")
  const workspace = useWorkspaceActions()

  // The session actions run through: the tab's. Act as another turns the
  // tab into that session's (its label and mark), as it is.
  const currentSmbHost = smbHostOf(state.path)
  const sessions = machineQ.data?.fileBrowser.sessions ?? []
  const shareCredentials = machineQ.data?.fileBrowser.shareCredentials ?? []
  const currentShareCred = resolveShareCredential(state.path, shareCredentials)
  const setShareCred = useSetFileBrowserShareCredential(sessionId)
  const deleteSnapshotTree = useDeleteFileBrowserTree(sessionId)
  const [snapshotDeletePath, setSnapshotDeletePath] = useState<string | null>(null)
  const [snapshotDeleteErr, setSnapshotDeleteErr] = useState<string | null>(null)
  const networkHosts = useMemo(() => {
    const fromServer = machineQ.data?.fileBrowser.networkHosts ?? []
    if (!currentSmbHost || fromServer.includes(currentSmbHost)) return fromServer
    return [...fromServer, currentSmbHost].sort()
  }, [machineQ.data?.fileBrowser.networkHosts, currentSmbHost])
  const actingId = sessionId
  const acting = sessions.find((s) => s.id === actingId)
  const actingNumber = acting?.number ?? own?.number
  const closed = (acting?.state ?? own?.state) === "CLOSED"
  const writable = access.canWrite && !closed
  const why = access.loading
    ? undefined
    : !access.canWrite
      ? "Viewers see the files; operators act on them."
      : closed
        ? `Session #${actingNumber} is closed: pick an open one.`
        : undefined

  const { commands } = useConsoleCommands(actingId)
  const byId = useMemo(() => new Map(commands.map((c) => [c.id, c])), [commands])
  useMinionTaskSubscription(actingId)
  const tasksQ = useMinionTasks(actingId)
  const running = useMemo(
    () => inFlight((tasksQ.data?.pages ?? []).flatMap((p) => p.minionTasks.tasks), (c) => byId.get(c)?.action),
    [tasksQ.data, byId],
  )

  const listCommands = writable ? commandsFor(commands, "list_dir") : []
  const downloadCommands = writable ? commandsFor(commands, "download_file") : []
  const streamCommands = writable ? commandsFor(commands, "stream_file") : []
  const uploadCommands = writable ? [...commandsFor(commands, "upload_file"), ...commandsFor(commands, "upload_stream")] : []
  const deleteCommands = writable ? commandsFor(commands, "delete_path") : []
  const walkCommands = writable ? commandsFor(commands, "walk_dir") : []
  const refreshCommand = chooseActionCommand(listCommands, readPicked(actingId, "list_dir"))
  // At the machine's roots, Refresh lists its volumes: its drives.
  const volumesCommand = chooseActionCommand(writable ? commandsFor(commands, "list_volumes") : [], readPicked(actingId, "list_volumes"))
  const declaresCred = (cmdId: string | undefined) =>
    !!cmdId && !!byId.get(cmdId)?.params.some((p) => p.key === "credential")
  const supportsShareCredential = commands.some(
    (c) => !!c.action && c.params.some((p) => p.key === "credential"),
  )
  const withShareArgs = (commandId: string, targetPath: string, base: Record<string, unknown>, credOverride?: string | null) => {
    const resolved = resolveShareCredential(targetPath, shareCredentials)
    const cred = credOverride !== undefined ? credOverride : (resolved?.credentialId ?? null)
    if (cred && declaresCred(commandId)) return { ...base, credential: cred }
    return base
  }

  const queue = useQueueMinionTask()
  // quiet: a task the browser runs by itself (Auto-list) says nothing
  // unless it fails; its row and the folder's line show it going.
  const run = (commandId: string, args: Record<string, unknown>, what: string, quiet = false) =>
    queue.mutate(
      { sessionId: actingId, command: commandId, args },
      {
        onSuccess: () =>
          !quiet &&
          toast.success(`${what}: queued on #${actingNumber}`, {
            action: workspace ? { label: "Console", onClick: () => workspace.openConsole(actingId) } : undefined,
          }),
        onError: (err) => toast.error(errorMessage(err, `Could not queue it`)),
      },
    )

  const [uploadTo, setUploadTo] = useState<{ target: UploadTarget; commandId: string } | null>(null)
  // Read at render: the compiler reads what a handler uses there.
  const uploadCommand = uploadTo ? byId.get(uploadTo.commandId) : undefined
  const [deleting, setDeleting] = useState<{ target: DeleteTarget; commandId: string } | null>(null)
  const deleteCommandId = deleting?.commandId ?? null
  const [viewing, setViewing] = useState<string | null>(null)
  const [exportOpen, setExportOpen] = useState(false)
  const [connectShareOpen, setConnectShareOpen] = useState(false)
  const [pickingCredForPath, setPickingCredForPath] = useState<string | null>(null)
  const [query, setQuery] = useState("")
  // The entry a search opened its folder at: marked.
  const [marked, setMarked] = useState<string | null>(null)

  const open = (path: string | null, mark: string | null = null) => {
    setMarked(mark)
    if (path === null) return set({ path: null })
    // The tree opens on the way to it.
    const way = pathsTo(path).slice(0, -1)
    const expanded = [...state.expanded, ...way.filter((p) => !state.expanded.some((e) => samePath(e, p)))]
    set({ path, expanded })
  }

  const actions: EntryActions = {
    open: (e) => open(e.path),
    list:
      listCommands.length > 0
        ? (e, id) => {
            if (isBareSmbRoot(e.path) && !declaresCred(id)) {
              toast.error("This session's build lists share folders (\\\\host\\share), not bare \\\\host")
              return
            }
            run(id, withShareArgs(id, e.path, { path: e.path }), `List ${e.name}`)
          }
        : undefined,
    listCommands,
    download: (e, id) => run(id, withShareArgs(id, e.path, { path: e.path }), `Download ${e.name}`),
    downloadCommands,
    stream: (e, id) => run(id, withShareArgs(id, e.path, { path: e.path }), `Stream ${e.name}`),
    streamCommands,
    upload: (folder, id, names) => setUploadTo({ target: { folder, sep: sepOf(folder), names }, commandId: id }),
    uploadCommands,
    remove: (e, id) => setDeleting({ target: { path: e.path, name: e.name, type: e.type }, commandId: id }),
    deleteCommands,
    walk: (path, id) => {
      if (isBareSmbRoot(path) && !declaresCred(id)) {
        toast.error("This session's build walks share folders (\\\\host\\share), not bare \\\\host")
        return
      }
      run(id, withShareArgs(id, path, { path }), `Walk ${path}`)
    },
    walkCommands,
    view: (fileTaskId) => setViewing(fileTaskId),
    exportZip: (folderPath) => void downloadCollectedZip(sessionId, folderPath),
    exportList: (folderPath, format) => void downloadSnapshotList(sessionId, format, folderPath),
    deleteSnapshotTree: access.canAdmin
      ? (targetPath) => {
          setSnapshotDeleteErr(null)
          setSnapshotDeletePath(targetPath)
        }
      : undefined,
  }

  const saveShareCredential = (scopePath: string, credentialId: string | null) => {
    setShareCred.mutate(
      { path: scopePath, credentialId },
      {
        onSuccess: () =>
          toast.success(credentialId ? `Updated credential for ${scopePath}` : `${scopePath} now uses session identity`),
        onError: (err) => toast.error(errorMessage(err, `Could not update credential for ${scopePath}`)),
      },
    )
  }
  const bareSmb = isBareSmbRoot(state.path)
  const canRefreshCurrentPath =
    state.path !== null && !!refreshCommand && (!bareSmb || declaresCred(refreshCommand.id))

  const [toolsSlot, setToolsSlot] = useState<HTMLDivElement | null>(null)
  const searching = query.trim().length >= 2
  const machineKey = machineQ.data?.fileBrowser.key ?? ""

  return (
    <div className="flex min-h-0 flex-1 flex-col border-t">
      <div className="flex flex-wrap items-center gap-2 border-b px-2 py-1 text-xs">
        <span className="text-muted-foreground" title={machineKey.startsWith("session:") ? "The minion gave no lasting machine id: this session's own files" : `Machine ${machineKey}`}>
          Act as
        </span>
        <Select value={actingId} disabled={!workspace} onValueChange={(v) => v && v !== sessionId && workspace?.switchFileBrowser(sessionId, v)}>
          <SelectTrigger size="sm" className="h-6 min-w-40 text-xs" aria-label="The session actions run through">
            <SelectValue>
              {(v: string) => {
                const s = sessions.find((x) => x.id === v)
                return s ? sessionLabel(s) : actingNumber !== undefined ? `#${actingNumber}` : "…"
              }}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            {sessions
              .filter((s) => s.state !== "CLOSED" || s.id === sessionId)
              .map((s) => (
                <SelectItem key={s.id} value={s.id}>
                  {sessionLabel(s)}
                </SelectItem>
              ))}
          </SelectContent>
        </Select>
        <SearchInput
          value={query}
          onValueChange={setQuery}
          placeholder={currentSmbHost ? `Search \\\\${currentSmbHost}` : "Search the machine"}
          title="Every entry the snapshot has, by a part of the name or a glob (*.kdbx, id_rsa*), any case"
          className="relative w-56"
          inputClassName={cn("h-6 pl-8 text-xs", query && "pr-7")}
        />
        <label className="flex cursor-pointer items-center gap-1.5 text-muted-foreground">
          <Switch size="sm" checked={state.showDeleted} onCheckedChange={(v) => set({ showDeleted: v })} />
          Show deleted
        </label>
        <label
          className="flex cursor-pointer items-center gap-1.5 text-muted-foreground"
          title="Entering a folder never listed lists it (ls), through this tab's session"
        >
          <Switch size="sm" checked={state.autoList} onCheckedChange={(v) => set({ autoList: v })} />
          Auto-list
        </label>
        {/* The folder's status and tools, from the folder view (a portal):
            in this row, not one of their own. */}
        <div className="ml-auto flex min-w-0 items-center gap-2">
          {why && <span className="truncate text-muted-foreground">{why}</span>}
          <div ref={setToolsSlot} className="contents" />
        </div>
      </div>
      <SplitPane
        orientation="horizontal"
        label="Resize the folder tree and the folder beside it"
        // The divider is the operator's, kept with their sessions layout:
        // every file browser opens with it where they left it.
        split={layout.filesSplit ?? DEFAULT_FILES_SPLIT}
        defaultSplit={DEFAULT_FILES_SPLIT}
        min={MIN_SPLIT}
        max={0.6}
        onChange={(filesSplit) => setLayout({ ...layout, filesSplit })}
        first={
          <FolderTree
            sessionId={sessionId}
            networkHosts={networkHosts}
            shareCredentials={shareCredentials}
            showDeleted={state.showDeleted}
            current={searching ? null : state.path}
            expanded={state.expanded}
            onToggle={(p, isOpen) =>
              set({ expanded: isOpen ? [...state.expanded, p] : state.expanded.filter((e) => !samePath(e, p)) })
            }
            onOpen={(p) => {
              setQuery("")
              open(p)
            }}
            onOpenNetworkShare={() => setConnectShareOpen(true)}
            onPickShareCredential={access.canWrite ? (scopePath) => setPickingCredForPath(scopePath) : undefined}
            onClearShareCredential={access.canWrite ? (scopePath) => saveShareCredential(scopePath, null) : undefined}
            onExportZip={(p) => void downloadCollectedZip(sessionId, p)}
            onExportList={(p, format) => void downloadSnapshotList(sessionId, format, p)}
            walkCommands={walkCommands}
            onWalk={actions.walk}
            onDeleteSnapshotTree={actions.deleteSnapshotTree}
          />
        }
        second={
          <div className="flex min-h-0 flex-1 flex-col border-l">
            {searching ? (
              <SearchResults
                sessionId={sessionId}
                query={query.trim()}
                host={currentSmbHost}
                showDeleted={state.showDeleted}
                running={running}
                actions={actions}
                onOpenAt={(e) => {
                  setQuery("")
                  if (e.type === "dir") open(e.path)
                  else open(e.parent ?? null, e.path)
                }}
              />
            ) : (
              <FolderView
                sessionId={sessionId}
                path={state.path}
                filter={{ sort: state.sort, desc: state.desc, search: "", showDeleted: state.showDeleted }}
                onSort={(sort, desc) => set({ sort, desc })}
                marked={marked}
                running={running}
                actions={actions}
                onOpen={(p) => open(p)}
                onRefresh={
                  state.path
                    ? canRefreshCurrentPath && refreshCommand
                      ? (quiet) => run(refreshCommand.id, withShareArgs(refreshCommand.id, state.path!, { path: state.path }), "Refresh", quiet)
                      : undefined
                    : volumesCommand
                      ? (quiet) => run(volumesCommand.id, {}, "List volumes", quiet)
                      : undefined
                }
                autoList={state.autoList}
                toolsSlot={toolsSlot}
                pathAddon={
                  currentShareCred && (
                    <ShareCredentialButton
                      operationId={own?.operationId ?? ""}
                      targetPath={currentShareCred.scope}
                      credentialId={currentShareCred.credentialId}
                      credentialName={currentShareCred.credentialName}
                      inheritedFrom={currentShareCred.inheritedFrom}
                      supported={supportsShareCredential}
                      disabled={!access.canWrite || setShareCred.isPending}
                      onChange={(credId) => saveShareCredential(currentShareCred.scope, credId)}
                    />
                  )
                }
                onOpenExport={() => setExportOpen(true)}
              />
            )}
          </div>
        }
      />
      <DeleteDialog
        target={deleting?.target ?? null}
        commandId={deleteCommandId}
        onOpenChange={(isOpen) => !isOpen && setDeleting(null)}
        onDelete={async (args) => {
          if (!deleteCommandId) return
          const delPath = typeof args.path === "string" ? args.path : (deleting?.target.path ?? "")
          await queue.mutateAsync({ sessionId: actingId, command: deleteCommandId, args: withShareArgs(deleteCommandId, delPath, args) })
          toast.success(`Delete: queued on #${actingNumber}`)
        }}
      />
      <UploadDialog
        target={uploadTo?.target ?? null}
        command={uploadCommand}
        operationId={own?.operationId ?? ""}
        onOpenChange={(isOpen) => !isOpen && setUploadTo(null)}
        onSubmit={async (args, stream) => {
          if (!uploadCommand) return
          const upPath = typeof args.path === "string" ? args.path : (uploadTo?.target.folder ?? "")
          const data = await queue.mutateAsync({
            sessionId: actingId,
            command: uploadCommand.id,
            args: withShareArgs(uploadCommand.id, upPath, args),
          })
          if (stream) startStreamUpload(data.queueMinionTask.id, stream)
          toast.success(`Upload: queued on #${actingNumber}`)
        }}
      />
      <DownloadedFileDialog taskId={viewing} onClose={() => setViewing(null)} />
      <ExportSyncDialog
        open={exportOpen}
        onOpenChange={setExportOpen}
        sessionId={sessionId}
        currentPath={searching ? null : state.path}
      />
      <OpenNetworkShareDialog
        open={connectShareOpen}
        onOpenChange={setConnectShareOpen}
        operationId={own?.operationId ?? ""}
        shareCredentials={shareCredentials}
        supportsCredential={supportsShareCredential}
        canListServer={!!refreshCommand && declaresCred(refreshCommand.id)}
        canListShare={!!refreshCommand}
        onSubmit={(targetPath, credId, listNow) => {
          const scope = smbScopeOf(targetPath)
          if (scope) saveShareCredential(scope, credId)
          setQuery("")
          open(targetPath)
          if (listNow && refreshCommand) {
            run(refreshCommand.id, withShareArgs(refreshCommand.id, targetPath, { path: targetPath }, credId), `List ${targetPath}`)
          }
        }}
      />
      {own?.operationId && pickingCredForPath && (
        <CredentialPickerDialog
          open={true}
          onOpenChange={(isOpen) => !isOpen && setPickingCredForPath(null)}
          operationId={own.operationId}
          title={`Credential for ${pickingCredForPath}`}
          description={`Saved for this machine and used on tasks targeting ${pickingCredForPath} without changing the session's or host process's identity.`}
          createDescription={`Create a credential and use it for ${pickingCredForPath}.`}
          createSubmitLabel="Create & use"
          createIdPrefix={`fb-tree-share-cred-${pickingCredForPath.replace(/[^a-z0-9]/gi, "-")}`}
          types={["PLAINTEXT", "HASH", "TICKET"]}
          onPick={(c) => {
            saveShareCredential(pickingCredForPath, c.id)
            setPickingCredForPath(null)
          }}
        />
      )}
      <ReasonDeleteDialog
        open={snapshotDeletePath !== null}
        onOpenChange={(next) => {
          if (!next) {
            setSnapshotDeletePath(null)
            setSnapshotDeleteErr(null)
          }
        }}
        title="Delete tree from file system snapshot?"
        description="Permanently deletes this path and everything under it from Logos's file system snapshot (the target host is not touched). Any downloaded files kept under this subtree will also be removed, and who deleted it, when, and why will be logged on the operation timeline."
        target={snapshotDeletePath}
        confirmLabel="Delete from snapshot"
        pending={deleteSnapshotTree.isPending}
        error={snapshotDeleteErr}
        onConfirm={(reason) => {
          if (!snapshotDeletePath) return
          const target = snapshotDeletePath
          setSnapshotDeleteErr(null)
          deleteSnapshotTree.mutate(
            { path: target, reason },
            {
              onSuccess: ({ deleteFileBrowserTree: res }) => {
                const filesNote = res.deletedFiles > 0 ? ` and ${res.deletedFiles} downloaded ${res.deletedFiles === 1 ? "file" : "files"}` : ""
                toast.success(
                  `Deleted ${res.deletedEntries} ${res.deletedEntries === 1 ? "entry" : "entries"}${filesNote} from snapshot`,
                )
                if (
                  state.path !== null &&
                  (samePath(state.path, target) || pathsTo(state.path).some((p) => samePath(p, target)))
                ) {
                  open(parentOf(target))
                }
                setSnapshotDeletePath(null)
              },
              onError: (err) => setSnapshotDeleteErr(errorMessage(err, "Could not delete tree from snapshot")),
            },
          )
        }}
      />
    </div>
  )
}

function sessionLabel(s: { number: number; host?: string | null; user?: string | null; state: string }): string {
  const who = [s.user, s.host].filter(Boolean).join("@")
  return `#${s.number}${who ? ` ${who}` : ""}${s.state === "CLOSED" ? " (closed)" : ""}`
}

/** What an entry's menu can do; a missing one, or no commands, offers nothing. */
interface EntryActions {
  open: (e: Entry) => void
  list?: (e: Entry, commandId: string) => void
  listCommands: readonly MenuCommand[]
  download: (e: Entry, commandId: string) => void
  downloadCommands: readonly MenuCommand[]
  stream: (e: Entry, commandId: string) => void
  streamCommands: readonly MenuCommand[]
  upload: (folder: string, commandId: string, names?: string[]) => void
  uploadCommands: readonly MenuCommand[]
  remove: (e: Entry, commandId: string) => void
  deleteCommands: readonly MenuCommand[]
  /** Walks a folder and those under it (walk_dir), into the snapshot as it goes. */
  walk: (path: string, commandId: string) => void
  walkCommands: readonly MenuCommand[]
  /** Opens the kept file of a download task. */
  view: (taskId: string) => void
  /** Downloads all kept downloads under a folder subtree as a .zip archive. */
  exportZip: (folderPath: string) => void
  /** Exports a flat CSV/TSV list of files under a folder subtree from the snapshot. */
  exportList: (folderPath: string, format: SnapshotListFormat) => void
  /** Permanently removes a path and its subtree from the machine's file system snapshot (admin only). */
  deleteSnapshotTree?: (path: string) => void
}

function FolderView({
  sessionId,
  path,
  filter,
  onSort,
  marked,
  running,
  actions,
  onOpen,
  onRefresh,
  autoList,
  toolsSlot,
  pathAddon,
  onOpenExport,
}: {
  sessionId: string
  path: string | null
  filter: FsEntriesFilter
  onSort: (sort: FsEntriesFilter["sort"], desc: boolean) => void
  marked: string | null
  running: readonly InFlight[]
  actions: EntryActions
  onOpen: (path: string | null) => void
  /** Lists the folder (at the roots: the machine's volumes); quiet, when the browser does it by itself. */
  onRefresh?: (quiet?: boolean) => void
  /** Lists a folder never listed as it is entered, and the volumes of a machine whose roots never had them. */
  autoList: boolean
  /** Where the status and tools go: the browser's header. */
  toolsSlot: HTMLElement | null
  /** Optional control shown beside the path breadcrumbs (active SMB credential pill). */
  pathAddon?: React.ReactNode
  onOpenExport: () => void
}) {
  const [search, setSearch] = useState("")
  const workspace = useWorkspaceActions()
  const q = useFileBrowserEntries(sessionId, path, { ...filter, search })
  const pages = q.data?.pages ?? []
  const entries = pages.flatMap((p) => p.fileBrowserEntries.entries)
  const folder = pages[0]?.fileBrowserEntries.folder ?? null
  const sep = path ? sepOf(path) : "/"
  const way = path ? crumbs(path, sep) : []
  const here = path ? inFlightAt(running, path) : running.find((f) => f.action === "list_volumes")
  // At the roots: the newest volumes listing they hold, if any.
  const volumes = path === null ? volumesListed(entries) : null
  // Auto-list: a folder entered that was never listed (or is not in the
  // snapshot at all) is listed, once while the tab shows it: a listing
  // that fails is not run again and again. Its own entries, read, decide:
  // not the folder before's, still shown while they come. The roots, with
  // no volume among them, list the machine's volumes the same way.
  const autoListed = useRef(new Set<string>())
  const unlisted =
    !q.isLoading && !q.isPlaceholderData && !q.isError && (path !== null ? !folder?.listedAt : search === "" && volumes === null)
  useEffect(() => {
    const key = path ?? VOLUMES_PATH
    if (!autoList || !unlisted || !onRefresh || here || autoListed.current.has(key)) return
    autoListed.current.add(key)
    onRefresh(true)
  }, [autoList, unlisted, onRefresh, here, path])
  // Uploads on their way into this folder: their files may not be in it yet.
  const arriving = path ? running.filter((f) => f.action.startsWith("upload") && parentOf(f.path) !== null && samePath(parentOf(f.path)!, path)) : []
  const sort = { field: filter.sort, direction: filter.desc ? "DESC" : "ASC" } as const
  const names = entries.map((e) => e.name)

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex items-center gap-1 border-b px-2 py-1">
        <Button
          variant="ghost"
          size="icon-xs"
          aria-label="Up"
          title={path ? `Up: ${parentOf(path) ?? "the machine's roots"}` : "At the machine's roots"}
          disabled={!path}
          onClick={() => onOpen(path ? parentOf(path) : null)}
        >
          <ArrowUpIcon />
        </Button>
        <nav aria-label="Path" className="flex min-w-0 flex-1 items-center overflow-x-auto font-mono text-xs [scrollbar-width:thin]">
          <button type="button" className="shrink-0 cursor-pointer rounded px-1 py-0.5 hover:bg-muted" title="The machine's roots" onClick={() => onOpen(null)}>
            <HardDriveIcon className="size-3.5 text-muted-foreground" />
          </button>
          {way.map((c, i) => (
            <span key={c.path} className="flex shrink-0 items-center">
              {(i > 1 || (i === 1 && !way[0].label.endsWith(sep))) && <ChevronRightIcon className="size-3 text-muted-foreground" />}
              {i === way.length - 1 ? (
                <span className="px-1 py-0.5 font-semibold">{c.label}</span>
              ) : (
                <button type="button" className="cursor-pointer rounded px-1 py-0.5 hover:bg-muted" title={`Open ${c.path}`} onClick={() => onOpen(c.path)}>
                  {c.label}
                </button>
              )}
            </span>
          ))}
        </nav>
        {pathAddon}
        {toolsSlot &&
          createPortal(
            <>
              <span className="flex min-w-0 shrink items-center gap-3 px-1 text-xs whitespace-nowrap text-muted-foreground">
                {path === null &&
                  (volumes ? (
                    <span className="truncate" title={formatDateTime(volumes.seenAt)}>
                      Volumes listed {when(volumes.seenAt)} by {byWhom(volumes.seenBy)}
                    </span>
                  ) : (
                    <span className="truncate" title={onRefresh ? "Refresh lists the machine's volumes: its drives" : "Only the roots other tasks reached"}>
                      Volumes never listed
                    </span>
                  ))}
                {path !== null &&
                  (folder?.listedAt ? (
                    <span className="truncate" title={formatDateTime(folder.listedAt)}>
                      Listed {when(folder.listedAt)} by {byWhom(folder.listedBy)}
                    </span>
                  ) : (
                    <span className="truncate" title="Only what other tasks put here: Refresh lists it">
                      Never listed
                    </span>
                  ))}
                {folder?.listErr && (
                  <span className="truncate text-red-600 dark:text-red-400" title={listedSays(folder)}>
                    Could not be read{folder.listErrAt ? ` ${when(folder.listErrAt)}` : ""}: {folder.listErr}
                  </span>
                )}
                {folder?.goneAt && <span className="truncate text-red-600 dark:text-red-400">{goneSays(folder)}</span>}
                {here && (
                  <span className="flex shrink-0 items-center gap-1">
                    <LoaderIcon className="size-3 animate-spin" />
                    {here.label}
                  </span>
                )}
                {arriving.length > 0 && (
                  <span className="shrink-0">{arriving.length === 1 ? "1 upload" : `${arriving.length} uploads`} on the way</span>
                )}
                <span className="shrink-0 tabular-nums">
                  {entries.length.toLocaleString("en-US")}
                  {q.hasNextPage ? "+" : ""} {entries.length === 1 ? "entry" : "entries"}
                </span>
              </span>
              <SearchInput
                value={search}
                onValueChange={setSearch}
                placeholder="Filter"
                title="This folder's entries whose names hold it, any case"
                className="relative w-36"
                inputClassName={cn("h-6 pl-8 text-xs", search && "pr-7")}
              />
              {path && <UploadHereButton folder={path} commands={actions.uploadCommands} onRun={(id) => actions.upload(path, id, names)} />}
              {path && (
                <ActionButton
                  icon={<FootprintsIcon className={cn(here?.action === "walk_dir" && "animate-pulse")} />}
                  label="Walk from here"
                  title={`List ${path} and the folders under it, into the browser as it goes`}
                  commands={actions.walkCommands}
                  disabled={here?.action === "walk_dir"}
                  onRun={(id) => actions.walk(path, id)}
                />
              )}
              <Button
                variant="ghost"
                size="icon-xs"
                aria-label="Refresh"
                title={
                  onRefresh
                    ? path
                      ? `List ${path} again on the host`
                      : "List the machine's volumes (its drives) on the host"
                    : path
                      ? "No session that can list it"
                      : "No session that can list the machine's volumes"
                }
                disabled={!onRefresh || !!here}
                onClick={() => onRefresh?.()}
              >
                <RefreshCwIcon className={cn((here?.action === "list_dir" || here?.action === "list_volumes") && "animate-spin")} />
              </Button>
              <Button
                variant="ghost"
                size="icon-xs"
                aria-label="Export / Sync"
                title="Export or sync downloaded files (.zip, WebDAV, rclone)"
                onClick={onOpenExport}
              >
                <FolderDownIcon />
              </Button>
              {workspace && (
                <Button variant="ghost" size="icon-xs" aria-label="Interact" title="Interact: the session's console" onClick={() => workspace.openConsole(sessionId)}>
                  <SquareTerminalIcon />
                </Button>
              )}
            </>,
            toolsSlot,
          )}
      </div>
      <div className={`grid ${GRID} gap-3 border-b bg-muted/50 px-3 py-1.5 text-xs font-medium tracking-wide text-muted-foreground uppercase`}>
        <SortableHeader label="Name" field="name" sort={sort} onSortChange={(s) => onSort(s.field, s.direction === "DESC")} />
        <SortableHeader
          label="Size"
          field="size"
          sort={sort}
          initialDirection="DESC"
          className="justify-end"
          onSortChange={(s) => onSort(s.field, s.direction === "DESC")}
        />
        <SortableHeader
          label="Modified"
          field="modified"
          sort={sort}
          initialDirection="DESC"
          onSortChange={(s) => onSort(s.field, s.direction === "DESC")}
        />
        <div>Mode</div>
        <div>Owner</div>
      </div>
      <Rows
        entries={entries}
        loading={q.isLoading}
        error={q.isError ? (q.error instanceof Error ? q.error.message : "Couldn't read the folder.") : null}
        hasNextPage={!!q.hasNextPage}
        fetching={q.isFetchingNextPage}
        fetchNextPage={() => void q.fetchNextPage()}
        empty={
          search
            ? "No entry here holds that."
            : path === null
              ? onRefresh
                ? "Nothing seen yet: Refresh lists the machine's volumes."
                : "Nothing seen yet: list a folder (ls) in the session's console."
              : folder?.listedAt
                ? "The folder was empty when it was listed."
                : "Nothing known here yet: Refresh lists it."
        }
        marked={marked}
        running={running}
        actions={actions}
      />
    </div>
  )
}

function SearchResults({
  sessionId,
  query,
  host,
  showDeleted,
  running,
  actions,
  onOpenAt,
}: {
  sessionId: string
  query: string
  host: string | null
  showDeleted: boolean
  running: readonly InFlight[]
  actions: EntryActions
  onOpenAt: (e: Entry) => void
}) {
  const q = useFileBrowserSearch(sessionId, query, showDeleted, host)
  const entries = (q.data?.pages ?? []).flatMap((p) => p.fileBrowserSearch.entries)
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex min-h-6 items-center gap-2 border-b px-3 py-1 text-xs text-muted-foreground">
        <SearchIcon className="size-3.5" />
        <span>
          Entries of {host ? <span className="font-mono text-foreground">\\{host}</span> : "the machine"} matching{" "}
          <span className="font-mono text-foreground">{query}</span>: a double click opens its folder at it.
        </span>
        <span className="ml-auto tabular-nums">
          {entries.length.toLocaleString("en-US")}
          {q.hasNextPage ? "+" : ""} found
        </span>
      </div>
      <div className={`grid ${GRID} gap-3 border-b bg-muted/50 px-3 py-1.5 text-xs font-medium tracking-wide text-muted-foreground uppercase`}>
        <div>Path</div>
        <div className="text-right">Size</div>
        <div>Modified</div>
        <div>Mode</div>
        <div>Owner</div>
      </div>
      <Rows
        entries={entries}
        loading={q.isLoading}
        error={q.isError ? (q.error instanceof Error ? q.error.message : "Couldn't search.") : null}
        hasNextPage={!!q.hasNextPage}
        fetching={q.isFetchingNextPage}
        fetchNextPage={() => void q.fetchNextPage()}
        empty="Nothing the machine was seen to have matches."
        marked={null}
        running={running}
        actions={actions}
        fullPaths
        onOpen={onOpenAt}
      />
    </div>
  )
}

function Rows({
  entries,
  loading,
  error,
  hasNextPage,
  fetching,
  fetchNextPage,
  empty,
  marked,
  running,
  actions,
  fullPaths = false,
  onOpen,
}: {
  entries: Entry[]
  loading: boolean
  error: string | null
  hasNextPage: boolean
  fetching: boolean
  fetchNextPage: () => void
  empty: string
  marked: string | null
  running: readonly InFlight[]
  actions: EntryActions
  fullPaths?: boolean
  /** A double click on an entry; else openOf's. */
  onOpen?: (e: Entry) => void
}) {
  // The entry whose menu is open, marked while it is.
  const [menuFor, setMenuFor] = useState<string | null>(null)
  // The entry last clicked, marked: a click picks, a double click opens.
  const [picked, setPicked] = useState<string | null>(null)
  // 30px at the app's size (14px rows): as tall as the pane's text makes it.
  const rowH = usePaneRow(30)
  if (error) return <p className="p-4 text-sm text-red-600 dark:text-red-400">{error}</p>
  if (loading)
    return (
      <div className="flex flex-1 items-center justify-center p-4 text-muted-foreground">
        <LoaderIcon className="size-4 animate-spin" />
      </div>
    )
  if (entries.length === 0) return <p className="flex flex-1 items-center justify-center p-4 text-sm text-muted-foreground">{empty}</p>
  return (
    <Virtuoso
      data={entries}
      className="min-h-0 flex-1"
      style={{ height: "100%" }}
      fixedItemHeight={rowH}
      overscan={400}
      // A marked entry (a search opened its folder at it) is scrolled to.
      initialTopMostItemIndex={marked ? Math.max(0, entries.findIndex((e) => samePath(e.path, marked))) : 0}
      endReached={() => hasNextPage && !fetching && fetchNextPage()}
      computeItemKey={(_, e) => e.path}
      itemContent={(_, e) => (
        <EntryRow
          entry={e}
          fullPath={fullPaths}
          marked={(marked !== null && samePath(marked, e.path)) || menuFor === e.path || picked === e.path}
          running={inFlightAt(running, e.path)}
          actions={actions}
          onMenu={(isOpen) => setMenuFor(isOpen ? e.path : null)}
          onPick={() => setPicked(e.path)}
          onOpen={onOpen ? () => onOpen(e) : openOf(e, actions)}
          height={rowH}
        />
      )}
      components={{
        Footer: () =>
          fetching ? (
            <div className="flex justify-center py-2">
              <LoaderIcon className="size-4 animate-spin text-muted-foreground" />
            </div>
          ) : null,
      }}
    />
  )
}

/** What a double click on a folder's entry does: a folder opens; a file core keeps a download of opens that file. */
function openOf(e: Entry, actions: EntryActions): (() => void) | undefined {
  if (e.type === "dir") return () => actions.open(e)
  const kept = e.downloaded.findLast((d) => !!d.fileId)
  return kept ? () => actions.view(kept.taskId) : undefined
}

/** Why an entry is gone, and when. */
function goneSays(e: Entry): string {
  if (!e.goneAt) return ""
  const how = e.goneHow === "deleted" ? "Deleted" : "Not in the folder's listing"
  return `${how} ${when(e.goneAt)}${e.goneBy ? ` (${byWhom(e.goneBy)})` : ""}`
}

function EntryRow({
  entry: e,
  fullPath,
  marked,
  running,
  actions,
  onMenu,
  onPick,
  onOpen,
  height,
}: {
  entry: Entry
  /** The row's height: the list lays rows out by it. */
  height: number
  fullPath: boolean
  marked: boolean
  running?: InFlight
  actions: EntryActions
  onMenu: (open: boolean) => void
  /** A click: marks the entry. */
  onPick: () => void
  /** A double click, not on a button of the row's: opens the entry, where it opens. */
  onOpen?: () => void
}) {
  const Icon = !e.parent ? HardDriveIcon : e.type === "dir" && e.listErr ? FolderLockIcon : (ICONS[e.type as keyof typeof ICONS] ?? CircleHelpIcon)
  const gone = !!e.goneAt
  const kept = e.downloaded.findLast((d) => !!d.fileId)
  const lastDownload = e.downloaded.at(-1)
  const lastStream = e.streamed.at(-1)
  const lastUpload = e.uploaded.at(-1)
  const isDir = e.type === "dir"
  const isFile = e.type === "file"
  // A volume's path (a drive's root, a mount point): its kind's icon, its
  // label and space beside its name.
  const v = e.volume
  const volumeNote = v ? [v.label, spaceSays(v)].filter(Boolean).join(" · ") : ""
  const title = [
    e.path,
    gone ? goneSays(e) : null,
    !e.known ? "Known only as a folder on the way to another entry" : null,
    isDir ? listedSays(e) : null,
    e.seenAt ? `Seen ${formatDateTime(e.seenAt)} by ${byWhom(e.seenBy)}` : null,
    v ? volumeSays(v) : null,
  ]
    .filter(Boolean)
    .join("\n")
  return (
    <ContextMenu onOpenChange={onMenu}>
      <ContextMenuTrigger
        render={
          <div
            className={cn(
              `grid ${GRID} cursor-default items-center gap-3 border-b px-3 text-sm hover:bg-muted/40`,
              marked && "bg-muted",
            )}
            style={{ height }}
            onClick={onPick}
            onDoubleClick={
              onOpen &&
              ((ev) => {
                const hit = (ev.target as HTMLElement).closest("button, a, input")
                if (hit === null || !ev.currentTarget.contains(hit)) onOpen()
              })
            }
            // A double click opens: no word of the row stays selected under it.
            onMouseDown={(ev) => {
              if (ev.detail > 1) ev.preventDefault()
            }}
          />
        }
      >
        <span className="flex min-w-0 items-baseline gap-1.5" title={title}>
          {/* A file's icon says its kind, by its name: the snapshot has no content types. */}
          {isFile && e.parent ? (
            <FileNameIcon
              name={e.name}
              className={cn("size-3.5 shrink-0 self-center", !gone && e.downloaded.length > 0 ? DOWNLOADED_FILE : "text-muted-foreground")}
            />
          ) : v ? (
            <VolumeKindIcon
              kind={volumeKind(v.kind)}
              className={cn("self-center", gone ? "text-muted-foreground" : e.listErr ? UNREADABLE_FOLDER : e.listedAt ? LISTED_FOLDER : UNLISTED_FOLDER)}
            />
          ) : (
            <Icon
              className={cn(
                "size-3.5 shrink-0 self-center",
                isDir && !gone ? (e.listErr ? UNREADABLE_FOLDER : e.listedAt ? LISTED_FOLDER : UNLISTED_FOLDER) : "text-muted-foreground",
              )}
            />
          )}
          {/* A name as a name (the sessions table's hosts); a search's whole path as a path. */}
          {/* Bright: a folder listed, a file downloaded; dimmed: the rest, and the gone. */}
          <span
            className={cn(
              "truncate",
              fullPath && "font-mono text-xs",
              !gone && takenIn(e) ? "text-foreground" : "text-muted-foreground",
              gone && "line-through",
              !e.known && "italic",
            )}
          >
            {fullPath ? e.path : e.name}
          </span>
          {e.target && <span className="truncate text-muted-foreground">→ {e.target}</span>}
          {volumeNote && <span className="truncate text-xs text-muted-foreground">{volumeNote}</span>}
          {lastDownload && (
            <button
              type="button"
              className={cn("shrink-0 self-center text-sky-600 dark:text-sky-400", kept && "cursor-pointer hover:text-foreground")}
              title={`Downloaded ${formatDateTime(lastDownload.at)}${lastDownload.stream ? (lastDownload.fileId ? " (streamed; core kept a copy)" : " (streamed: core keeps no copy)") : ""}${e.downloaded.length > 1 ? `, ${e.downloaded.length} times` : ""}${kept ? ": open the file" : ""}`}
              aria-label="Downloaded"
              onClick={(ev) => {
                ev.stopPropagation()
                if (kept) actions.view(kept.taskId)
              }}
            >
              <DownloadIcon className="size-3" />
            </button>
          )}
          {lastStream && (
            // Streamed with no copy kept: the file went to its downloader
            // alone, so nothing here opens it.
            <span
              className="shrink-0 self-center text-muted-foreground"
              title={`Streamed ${formatDateTime(lastStream.at)}${e.streamed.length > 1 ? `, ${e.streamed.length} times` : ""}: core kept no copy (over its file size cap, or the stream did not pass through whole)${lastStream.sha256 ? `\nSHA-256 ${lastStream.sha256}` : ""}`}
              aria-label="Streamed, no copy kept"
            >
              <RadioTowerIcon className="size-3" />
            </span>
          )}
          {lastUpload && (
            <span
              className="shrink-0 self-center text-emerald-600 dark:text-emerald-400"
              title={`Uploaded ${formatDateTime(lastUpload.at)}${lastUpload.sha256 ? `\nSHA-256 ${lastUpload.sha256}` : ""}`}
            >
              <UploadIcon className="size-3" />
            </span>
          )}
          {running && (
            <span className="flex shrink-0 items-center gap-1 self-center text-xs text-muted-foreground">
              <LoaderIcon className="size-3 animate-spin" />
              {running.label}
            </span>
          )}
        </span>
        <span className="text-right whitespace-nowrap text-muted-foreground tabular-nums">{isFile && e.size != null ? formatBytes(e.size) : ""}</span>
        <span className="whitespace-nowrap text-muted-foreground tabular-nums">{e.modified != null ? formatDateTime(e.modified * 1000) : ""}</span>
        <span className="truncate font-mono text-xs text-muted-foreground">{e.mode}</span>
        <span className="truncate text-muted-foreground">{[e.owner, e.group].filter(Boolean).join(":")}</span>
      </ContextMenuTrigger>
      <ContextMenuContent>
        {(isDir || e.type === "link") && (
          <ContextMenuItem onClick={() => actions.open(e)}>
            <FolderOpenIcon />
            Open
          </ContextMenuItem>
        )}
        {(isDir || e.type === "link" || !e.parent) && actions.list && (
          <ActionItem label="List directory" icon={<RefreshCwIcon />} commands={actions.listCommands} onRun={(id) => actions.list!(e, id)} />
        )}
        {(isDir || !e.parent) && !gone && (
          <ActionItem label="Walk from here" icon={<FootprintsIcon />} commands={actions.walkCommands} onRun={(id) => actions.walk(e.path, id)} />
        )}
        {(isDir || e.type === "link" || !e.parent) && <ContextMenuSeparator />}
        {kept && (
          <ContextMenuItem onClick={() => actions.view(kept.taskId)}>
            <FileIcon />
            Open downloaded file
          </ContextMenuItem>
        )}
        {(isDir || !e.parent) && (
          <>
            <ContextMenuItem onClick={() => actions.exportZip(e.path)}>
              <FolderDownIcon />
              Download collected files (.zip)
            </ContextMenuItem>
            <ContextMenuSub>
              <ContextMenuSubTrigger>
                <FileSpreadsheetIcon />
                Export file list
              </ContextMenuSubTrigger>
              <ContextMenuSubContent>
                <ContextMenuItem onClick={() => actions.exportList(e.path, "csv")}>CSV (.csv)</ContextMenuItem>
                <ContextMenuItem onClick={() => actions.exportList(e.path, "tsv")}>TSV (.tsv)</ContextMenuItem>
              </ContextMenuSubContent>
            </ContextMenuSub>
          </>
        )}
        {isFile && !gone && (
          <>
            <ActionItem label="Download" icon={<DownloadIcon />} commands={actions.downloadCommands} onRun={(id) => actions.download(e, id)} />
            <ActionItem label="Stream" icon={<RadioTowerIcon />} commands={actions.streamCommands} onRun={(id) => actions.stream(e, id)} />
          </>
        )}
        {isDir && !gone && (
          <ActionItem label="Upload here…" icon={<UploadIcon />} commands={actions.uploadCommands} onRun={(id) => actions.upload(e.path, id)} />
        )}
        {!gone && e.parent && (
          <ActionItem
            label="Delete…"
            icon={<Trash2Icon />}
            variant="destructive"
            commands={actions.deleteCommands}
            onRun={(id) => actions.remove(e, id)}
          />
        )}
        <ContextMenuSeparator />
        <ContextMenuItem onClick={() => void copyToClipboard(e.path, "path")}>
          <CopyIcon />
          Copy path
        </ContextMenuItem>
        <ContextMenuItem onClick={() => void copyToClipboard(e.name, "name")}>
          <CopyIcon />
          Copy name
        </ContextMenuItem>
        {actions.deleteSnapshotTree && (
          <>
            <ContextMenuSeparator />
            <ContextMenuItem variant="destructive" onClick={() => actions.deleteSnapshotTree!(e.path)}>
              <Trash2Icon />
              Delete from snapshot…
            </ContextMenuItem>
          </>
        )}
      </ContextMenuContent>
    </ContextMenu>
  )
}
