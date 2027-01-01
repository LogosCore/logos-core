import { useEffect, useMemo, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { toast } from "sonner"
import { Virtuoso } from "react-virtuoso"
import {
  ArrowUpIcon,
  ChevronRightIcon,
  CopyIcon,
  DatabaseIcon,
  FolderIcon,
  FolderLockIcon,
  FolderOpenIcon,
  FolderSearchIcon,
  FootprintsIcon,
  KeyRoundIcon,
  LoaderIcon,
  PencilIcon,
  PlusIcon,
  RefreshCwIcon,
  SearchIcon,
  SquareTerminalIcon,
  Trash2Icon,
} from "lucide-react"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useCanBuild } from "@/components/builds/build-access"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuSeparator, ContextMenuTrigger } from "@/components/ui/context-menu"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { SearchInput } from "@/components/ui/search-input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { SortableHeader } from "@/components/ui/sortable-header"
import { SplitPane } from "@/components/ui/split-pane"
import { Switch } from "@/components/ui/switch"
import {
  useDeleteRegistryBrowserTree,
  useRegistryBrowser,
  useRegistryBrowserChanges,
  useRegistryBrowserKeys,
  useRegistryBrowserSearch,
  useRegistryBrowserValues,
  type RegValuesFilter,
} from "@/graphql/hooks/registry-browser"
import { useMinionSession, useMinionSessionsLayout } from "@/graphql/hooks/minion-sessions"
import { useMinionTasks, useQueueMinionTask } from "@/graphql/hooks/minion-tasks"
import type { RegKeyEntryFieldsFragment, RegSearchHit, RegValueEntryFieldsFragment } from "@/graphql/gql/graphql"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { ActionButton } from "@/components/minion-sessions/action-button"
import { ActionItem } from "@/components/minion-sessions/action-menu"
import { commandsFor } from "@/components/minion-sessions/action-commands"
import { useConsoleCommands } from "@/components/minion-sessions/console-commands"
import { usePaneRow } from "@/components/minion-sessions/pane-text"
import { DEFAULT_FILES_SPLIT, MIN_SPLIT } from "@/components/minion-sessions/sessions-layout"
import { useWorkspaceActions } from "@/components/minion-sessions/workspace-tabs"
import { regCrumbs, regTypeLabel, regValueToEditable } from "@/components/minion-sessions/reg-key"
import { RegValueDataCell, RegValueDialog, RegValueMenuItems, type RegValueSummary } from "@/components/minion-sessions/reg-value-view"
import RegValueField from "@/components/minion-sessions/reg-value-field"
import { byWhom, LISTED_FOLDER, listedSays, UNLISTED_FOLDER, UNREADABLE_FOLDER, when } from "@/components/file-browser/file-browser-model"
import { ReasonDeleteDialog } from "@/components/minion-sessions/reason-delete-dialog"
import { RegKeyTree, type RegTreeActions } from "./registry-browser-tree"
import { isHKCUPath, regNodeId, useRegistryBrowserState } from "./registry-browser-state"

const GRID = "grid-cols-[minmax(14rem,2fr)_11rem_minmax(18rem,3fr)_5.5rem]"

const HIVE_FULL_NAMES: Record<string, string> = {
  HKCR: "HKEY_CLASSES_ROOT",
  HKCU: "HKEY_CURRENT_USER",
  HKLM: "HKEY_LOCAL_MACHINE",
  HKU: "HKEY_USERS",
  HKCC: "HKEY_CURRENT_CONFIG",
}

const REG_LABELS: Record<string, string> = {
  list_reg_users: "listing users…",
  list_reg_key: "listing…",
  walk_reg: "walking…",
  search_reg: "searching…",
  create_reg_key: "creating…",
  delete_reg_key: "deleting…",
  set_reg_value: "setting…",
  delete_reg_value: "deleting…",
}
const FINISHED = new Set(["DONE", "FAILED", "CANCELLED"])

interface RegInFlight {
  path: string
  action: string
  label: string
}

interface RootHiveItem {
  path: string
  scopeKey: string
  label: string
  note: string
  title?: string
}

type KeyTableItem =
  | { kind: "subkey"; id: string; key: RegKeyEntryFieldsFragment }
  | { kind: "value"; id: string; value: RegValueEntryFieldsFragment; synthetic?: boolean }

function sessionLabel(s: { number: number; host?: string | null; user?: string | null; actingUser?: string | null; state: string }): string {
  const who = [s.actingUser || s.user, s.host].filter(Boolean).join("@")
  return `#${s.number}${who ? ` ${who}` : ""}${s.state === "CLOSED" ? " (closed)" : ""}`
}

function parentRegPath(path: string): string | null {
  const idx = path.lastIndexOf("\\")
  return idx >= 0 ? path.slice(0, idx) : null
}

function regGoneSays(goneAt?: string | null, goneHow?: string | null, goneBy?: { number: number; user?: string | null } | null): string {
  if (!goneAt) return ""
  const how = goneHow === "deleted" ? "Deleted" : "Not in the key's listing"
  return `${how} ${when(goneAt)}${goneBy ? ` (${byWhom(goneBy)})` : ""}`
}

export function RegistryBrowser({ tabId, sessionId }: { tabId: string; sessionId: string }) {
  const [state, setState] = useRegistryBrowserState(tabId)
  const [query, setQuery] = useState("")
  const [marked, setMarked] = useState<string | null>(null)
  const [toolsSlot, setToolsSlot] = useState<HTMLDivElement | null>(null)
  const [newKeyDialog, setNewKeyDialog] = useState<{ parentPath: string; scopeKey?: string; commandId: string } | null>(null)
  const [newKeyName, setNewKeyName] = useState("")
  const [valueDialog, setValueDialog] = useState<{
    keyPath: string
    scopeKey?: string
    commandId: string
    name: string
    editing: boolean
    jsonText: string
  } | null>(null)
  const [searchDialog, setSearchDialog] = useState<{ path: string; scopeKey?: string; commandId: string } | null>(null)
  const [searchQuery, setSearchQuery] = useState("")
  const [deleteDialog, setDeleteDialog] = useState<{
    kind: "key" | "value"
    path: string
    scopeKey?: string
    name?: string
    commandId: string
    recursive?: boolean
  } | null>(null)
  const [viewingValue, setViewingValue] = useState<{ summary: RegValueSummary; entry?: RegValueEntryFieldsFragment } | null>(null)

  const workspace = useWorkspaceActions()
  const { layout, setLayout } = useMinionSessionsLayout()
  const machineQ = useRegistryBrowser(sessionId)
  const sessionQ = useMinionSession(sessionId)
  const tasksQ = useMinionTasks(sessionId)
  const queue = useQueueMinionTask()
  useRegistryBrowserChanges(sessionId)

  const own = sessionQ.data?.minionSession
  const access = useCanBuild(own?.operationId ?? "")
  const deleteSnapshotTree = useDeleteRegistryBrowserTree(sessionId)
  const [snapshotDeleteTarget, setSnapshotDeleteTarget] = useState<{ path: string; scopeKey: string } | null>(null)
  const [snapshotDeleteErr, setSnapshotDeleteErr] = useState<string | null>(null)
  const { commands } = useConsoleCommands(sessionId)
  const byId = useMemo(() => new Map(commands.map((c) => [c.id, c])), [commands])
  const machine = machineQ.data?.registryBrowser
  const sessions = useMemo(() => machine?.sessions ?? [], [machine?.sessions])
  const scopes = useMemo(() => machine?.scopes ?? [], [machine?.scopes])
  const machineKey = machine?.key ?? ""

  const actingId = own?.state === "CLOSED" ? (sessions.find((s) => s.state === "OPEN")?.id ?? sessionId) : sessionId
  const actingSession = sessions.find((s) => s.id === actingId)
  const actingUser = own?.acting?.user || actingSession?.actingUser || actingSession?.user || own?.user || ""

  const currentScopeKey = useMemo(() => {
    if (state.hkcuScope) return state.hkcuScope
    const match = scopes.find((sc) => sc.user && actingUser && sc.user.toLowerCase() === actingUser.toLowerCase())
    return match?.scopeKey ?? scopes[0]?.scopeKey ?? `user:${(actingUser || "unknown").toLowerCase()}`
  }, [state.hkcuScope, scopes, actingUser])

  const effectiveScopeForPath = isHKCUPath(state.path) ? currentScopeKey : ""
  const canAct = own?.state !== "CLOSED"

  const regUserArg = (targetPath: string, scopeKey?: string): string => {
    if (!isHKCUPath(targetPath)) return ""
    const sk = scopeKey ?? currentScopeKey
    const sc = scopes.find((x) => x.scopeKey === sk)
    if (!sc) return ""
    if (sc.sid) return sc.sid
    if (sc.user && actingUser && sc.user.toLowerCase() === actingUser.toLowerCase()) return ""
    return sc.user || ""
  }

  const listUsersCommands = canAct ? commandsFor(commands, "list_reg_users") : []
  const listCommands = canAct ? commandsFor(commands, "list_reg_key") : []
  const walkCommands = canAct ? commandsFor(commands, "walk_reg") : []
  const searchCommands = canAct ? commandsFor(commands, "search_reg") : []
  const createKeyCommands = canAct ? commandsFor(commands, "create_reg_key") : []
  const deleteKeyCommands = canAct ? commandsFor(commands, "delete_reg_key") : []
  const setValueCommands = canAct ? commandsFor(commands, "set_reg_value") : []
  const deleteValueCommands = canAct ? commandsFor(commands, "delete_reg_value") : []

  const running = useMemo<RegInFlight[]>(() => {
    const items = tasksQ.data?.pages.flatMap((p) => p.minionTasks.tasks) ?? []
    const out: RegInFlight[] = []
    for (const t of items) {
      if (FINISHED.has(t.state)) continue
      const action = byId.get(t.command)?.action
      if (!action || !(action in REG_LABELS)) continue
      if (action === "list_reg_users") {
        out.push({ path: "", action, label: REG_LABELS[action] })
        continue
      }
      const p = (t.args as Record<string, unknown> | null | undefined)?.path
      if (typeof p !== "string") continue
      out.push({ path: p, action, label: REG_LABELS[action] })
    }
    return out
  }, [tasksQ.data, byId])

  const run = (commandId: string, args: Record<string, unknown>, label: string, quiet = false) => {
    queue.mutate(
      { sessionId: actingId, command: commandId, args },
      {
        onSuccess: () => {
          if (!quiet) toast.success(`${label}: queued on #${actingSession?.number ?? own?.number ?? "?"}`)
        },
        onError: (err) => toast.error(errorMessage(err, "Could not queue the task.")),
      },
    )
  }

  const open = (path: string | null, hkcuScope?: string | null, markId: string | null = null) => {
    setMarked(markId)
    if (path === null) return setState({ path: null })
    const scope = isHKCUPath(path) ? hkcuScope ?? currentScopeKey : state.hkcuScope
    const targetScope = isHKCUPath(path) ? scope ?? currentScopeKey : ""
    const way = regCrumbs(path).slice(0, -1).map((c) => regNodeId(targetScope, c.path))
    const expanded = [...state.expanded, ...way.filter((id) => !state.expanded.includes(id))]
    setState({ path, hkcuScope: scope, expanded })
  }

  const treeActions: RegTreeActions = {
    listCommands,
    walkCommands,
    searchCommands,
    createKeyCommands,
    deleteKeyCommands,
    onList: (p, id, sk) => run(id, { path: p, user: regUserArg(p, sk) }, `List ${p}`),
    onWalk: (p, id, sk) => run(id, { path: p, user: regUserArg(p, sk) }, `Walk ${p}`),
    onSearch: (p, id, sk) => {
      setSearchQuery(query.trim())
      setSearchDialog({ path: p, scopeKey: sk, commandId: id })
    },
    onCreateKey: (p, id, sk) => {
      setNewKeyName("")
      setNewKeyDialog({ parentPath: p, scopeKey: sk, commandId: id })
    },
    onDeleteKey: (p, id, sk) => setDeleteDialog({ kind: "key", path: p, scopeKey: sk, commandId: id, recursive: false }),
    onDeleteSnapshotTree: access.canAdmin
      ? (p, sk) => {
          setSnapshotDeleteErr(null)
          setSnapshotDeleteTarget({ path: p, scopeKey: sk })
        }
      : undefined,
  }

  const hkcuRoots = useMemo(() => {
    const sorted = [...scopes].sort((a, b) => {
      const aOwn = !!actingUser && !!a.user && a.user.toLowerCase() === actingUser.toLowerCase() ? 0 : 1
      const bOwn = !!actingUser && !!b.user && b.user.toLowerCase() === actingUser.toLowerCase() ? 0 : 1
      if (aOwn !== bOwn) return aOwn - bOwn
      return (a.user || a.sid || a.scopeKey).localeCompare(b.user || b.sid || b.scopeKey, undefined, { sensitivity: "base" })
    })
    const list = sorted.map((sc) => {
      const stateLabel = sc.loaded === true ? "loaded" : sc.loaded === false ? (sc.profilePath ? `offline · ${sc.profilePath}` : "offline") : HIVE_FULL_NAMES.HKCU
      return {
        scopeKey: sc.scopeKey,
        label: sc.user ? `HKCU · ${sc.user}` : sc.sid ? `HKCU · ${sc.sid}` : "HKCU",
        note: stateLabel,
        title: [HIVE_FULL_NAMES.HKCU, sc.sid, sc.profilePath].filter(Boolean).join(" · "),
      }
    })
    if (list.length === 0) {
      list.push({
        scopeKey: currentScopeKey,
        label: actingUser ? `HKCU · ${actingUser}` : "HKCU",
        note: HIVE_FULL_NAMES.HKCU,
        title: HIVE_FULL_NAMES.HKCU,
      })
    }
    return list
  }, [scopes, currentScopeKey, actingUser])

  const rootHives = useMemo<RootHiveItem[]>(() => {
    const out: RootHiveItem[] = hkcuRoots.map((r) => ({
      path: "HKCU",
      scopeKey: r.scopeKey,
      label: r.label,
      note: r.note,
      title: r.title,
    }))
    for (const h of ["HKCR", "HKLM", "HKU", "HKCC"]) {
      out.push({ path: h, scopeKey: "", label: h, note: HIVE_FULL_NAMES[h], title: HIVE_FULL_NAMES[h] })
    }
    return out
  }, [hkcuRoots])

  const searching = query.trim().length >= 2

  return (
    <div className="flex min-h-0 flex-1 flex-col border-t">
      {/* Header matching FileBrowser */}
      <div className="flex flex-wrap items-center gap-2 border-b px-2 py-1 text-xs">
        <span
          className="text-muted-foreground"
          title={machineKey.startsWith("session:") ? "The minion gave no lasting machine id: this session's own registry" : `Machine ${machineKey}`}
        >
          Act as
        </span>
        <Select
          value={actingId}
          disabled={!workspace}
          onValueChange={(v) => v && v !== sessionId && workspace?.switchRegistryBrowser(sessionId, v)}
        >
          <SelectTrigger size="sm" className="h-6 min-w-40 text-xs" aria-label="The session actions run through">
            <SelectValue>
              {(v: string) => {
                const s = sessions.find((x) => x.id === v)
                return s ? sessionLabel(s) : own ? `#${own.number}` : "…"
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
          placeholder="Search the registry"
          title="Keys, value names and string data in the snapshot (substring or glob *Run*)"
          className="relative w-56"
          inputClassName={cn("h-6 pl-8 text-xs", query && "pr-7")}
        />
        {searchCommands.length > 0 && (
          <ActionButton
            icon={<FolderSearchIcon />}
            label="Search on host"
            title="Search the Windows registry on the host (streams matches into snapshot)"
            commands={searchCommands}
            onRun={(id) => {
              setSearchQuery(query.trim())
              setSearchDialog({ path: state.path ?? "HKLM", commandId: id })
            }}
          />
        )}
        <label className="flex cursor-pointer items-center gap-1.5 text-muted-foreground">
          <Switch size="sm" checked={state.showDeleted} onCheckedChange={(v) => setState({ showDeleted: v })} />
          Show deleted
        </label>
        <label
          className="flex cursor-pointer items-center gap-1.5 text-muted-foreground"
          title="Selecting a key never listed lists it, through this tab's session"
        >
          <Switch size="sm" checked={state.autoList} onCheckedChange={(v) => setState({ autoList: v })} />
          Auto-list
        </label>
        <div className="ml-auto flex min-w-0 items-center gap-2">
          <div ref={setToolsSlot} className="contents" />
        </div>
      </div>

      <SplitPane
        orientation="horizontal"
        label="Resize the key tree and the values beside it"
        split={layout.filesSplit ?? DEFAULT_FILES_SPLIT}
        defaultSplit={DEFAULT_FILES_SPLIT}
        min={MIN_SPLIT}
        max={0.6}
        onChange={(filesSplit) => setLayout({ ...layout, filesSplit })}
        first={
          <RegKeyTree
            sessionId={sessionId}
            hkcuRoots={hkcuRoots}
            showDeleted={state.showDeleted}
            currentPath={searching ? null : state.path}
            currentScope={effectiveScopeForPath}
            expanded={state.expanded}
            actions={treeActions}
            onToggle={(sc, p, isOpen) => {
              const id = regNodeId(sc, p)
              setState({
                expanded: isOpen ? [...state.expanded, id] : state.expanded.filter((x) => x !== id),
              })
            }}
            onOpen={(p, sc) => {
              setQuery("")
              open(p, sc)
            }}
          />
        }
        second={
          <div className="flex min-h-0 flex-1 flex-col border-l">
            {searching ? (
              <RegSearchResults
                sessionId={sessionId}
                query={query.trim()}
                showDeleted={state.showDeleted}
                onOpen={(p, sc, markId) => {
                  setQuery("")
                  open(p, sc, markId)
                }}
              />
            ) : (
              <RegKeyViewPane
                sessionId={sessionId}
                path={state.path}
                hkcuScope={effectiveScopeForPath}
                rootHives={rootHives}
                usersListedAt={machine?.usersListedAt}
                usersListedBy={machine?.usersListedBy}
                filter={{ sort: state.sort, desc: state.desc, search: "", showDeleted: state.showDeleted }}
                onSort={(sort, desc) => setState({ sort, desc })}
                marked={marked}
                running={running}
                autoList={state.autoList}
                toolsSlot={toolsSlot}
                treeActions={treeActions}
                onOpen={(p, sc) => open(p, sc)}
                onRefresh={
                  state.path === null
                    ? listUsersCommands[0]
                      ? (quiet) => run(listUsersCommands[0].id, {}, "List user hives", quiet)
                      : undefined
                    : listCommands[0]
                      ? (quiet) => run(listCommands[0].id, { path: state.path, user: regUserArg(state.path!) }, "Refresh", quiet)
                      : undefined
                }
                walkCommands={walkCommands}
                onWalk={(id) => state.path && run(id, { path: state.path, user: regUserArg(state.path) }, `Walk ${state.path}`)}
                createKeyCommands={createKeyCommands}
                onNewKey={(id) => {
                  if (!state.path) return
                  setNewKeyName("")
                  setNewKeyDialog({ parentPath: state.path, commandId: id })
                }}
                setValueCommands={setValueCommands}
                onNewValue={(id) =>
                  state.path &&
                  setValueDialog({
                    keyPath: state.path,
                    commandId: id,
                    name: "",
                    editing: false,
                    jsonText: JSON.stringify({ type: "sz", data: "" }, null, 2),
                  })
                }
                onViewValue={(v, synthetic) =>
                  setViewingValue({
                    summary: {
                      keyPath: v.keyPath,
                      name: v.name,
                      type: v.type,
                      rawType: v.rawType,
                      size: v.size,
                      data: v.data,
                      truncated: v.truncated,
                      synthetic,
                    },
                    entry: v,
                  })
                }
                onEditValue={(v, id) =>
                  setValueDialog({
                    keyPath: v.keyPath,
                    commandId: id,
                    name: v.name,
                    editing: true,
                    jsonText: JSON.stringify(regValueToEditable(v.type, v.data), null, 2),
                  })
                }
                deleteKeyCommands={deleteKeyCommands}
                onDeleteKey={(id) => state.path && setDeleteDialog({ kind: "key", path: state.path, commandId: id, recursive: false })}
                deleteValueCommands={deleteValueCommands}
                onDeleteValue={(v, id) => setDeleteDialog({ kind: "value", path: v.keyPath, name: v.name, commandId: id })}
              />
            )}
          </div>
        }
      />

      {/* New Key Dialog */}
      <Dialog open={!!newKeyDialog} onOpenChange={(o) => !o && setNewKeyDialog(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>New registry key</DialogTitle>
            <DialogDescription className="font-mono text-xs">{newKeyDialog?.parentPath}</DialogDescription>
          </DialogHeader>
          <Input value={newKeyName} onChange={(e) => setNewKeyName(e.target.value)} placeholder="Subkey name" autoFocus />
          <DialogFooter>
            <Button variant="ghost" onClick={() => setNewKeyDialog(null)}>Cancel</Button>
            <Button
              disabled={!newKeyName.trim()}
              onClick={() => {
                if (!newKeyDialog) return
                run(newKeyDialog.commandId, { path: `${newKeyDialog.parentPath}\\${newKeyName.trim()}`, user: regUserArg(newKeyDialog.parentPath, newKeyDialog.scopeKey) }, "New key")
                setNewKeyDialog(null)
              }}
            >
              Create
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* New / Edit Value Dialog */}
      <Dialog open={!!valueDialog} onOpenChange={(o) => !o && setValueDialog(null)}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>{valueDialog?.editing ? "Edit registry value" : "New registry value"}</DialogTitle>
            <DialogDescription className="font-mono text-xs">{valueDialog?.keyPath}</DialogDescription>
          </DialogHeader>
          {valueDialog && (
            <div className="flex flex-col gap-3">
              <div>
                <label className="mb-1 block text-xs font-medium">Value name (leave empty for (Default))</label>
                <Input
                  value={valueDialog.name}
                  disabled={valueDialog.editing}
                  onChange={(e) => setValueDialog({ ...valueDialog, name: e.target.value })}
                  placeholder="(Default)"
                />
              </div>
              <RegValueField
                text={valueDialog.jsonText}
                onChange={(t) => setValueDialog({ ...valueDialog, jsonText: t })}
                idPrefix="reg-browser-val"
                label="Value data"
              />
            </div>
          )}
          <DialogFooter>
            <Button variant="ghost" onClick={() => setValueDialog(null)}>Cancel</Button>
            <Button
              onClick={() => {
                if (!valueDialog) return
                let parsed: unknown
                try {
                  parsed = JSON.parse(valueDialog.jsonText)
                } catch {
                  return
                }
                run(
                  valueDialog.commandId,
                  { path: valueDialog.keyPath, name: valueDialog.name, value: parsed, user: regUserArg(valueDialog.keyPath, valueDialog.scopeKey) },
                  valueDialog.editing ? "Edit value" : "New value",
                )
                setValueDialog(null)
              }}
            >
              Save
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Search on Host Dialog */}
      <ReasonDeleteDialog
        open={snapshotDeleteTarget !== null}
        onOpenChange={(next) => {
          if (!next) {
            setSnapshotDeleteTarget(null)
            setSnapshotDeleteErr(null)
          }
        }}
        title="Delete tree from registry snapshot?"
        description="Permanently deletes this registry key and all subkeys and values under it from Logos's registry snapshot (the target host is not touched). Who deleted it, when, and why will be logged on the operation timeline."
        target={
          snapshotDeleteTarget
            ? snapshotDeleteTarget.scopeKey
              ? `${snapshotDeleteTarget.path} (${snapshotDeleteTarget.scopeKey})`
              : snapshotDeleteTarget.path
            : null
        }
        confirmLabel="Delete from snapshot"
        pending={deleteSnapshotTree.isPending}
        error={snapshotDeleteErr}
        onConfirm={(reason) => {
          if (!snapshotDeleteTarget) return
          const target = snapshotDeleteTarget
          setSnapshotDeleteErr(null)
          deleteSnapshotTree.mutate(
            { path: target.path, hkcuScope: target.scopeKey || null, reason },
            {
              onSuccess: ({ deleteRegistryBrowserTree: res }) => {
                toast.success(
                  `Deleted ${res.deletedKeys} ${res.deletedKeys === 1 ? "key" : "keys"} and ${res.deletedValues} ${res.deletedValues === 1 ? "value" : "values"} from registry snapshot`,
                )
                if (state.path !== null) {
                  const curLower = state.path.toLowerCase()
                  const tgtLower = target.path.toLowerCase()
                  const sameScope = !isHKCUPath(state.path) || effectiveScopeForPath === target.scopeKey
                  if (sameScope && (curLower === tgtLower || curLower.startsWith(`${tgtLower}\\`))) {
                    setState({ path: parentRegPath(target.path) })
                  }
                }
                setSnapshotDeleteTarget(null)
              },
              onError: (err) => setSnapshotDeleteErr(errorMessage(err, "Could not delete tree from registry snapshot")),
            },
          )
        }}
      />
      <Dialog open={!!searchDialog} onOpenChange={(o) => !o && setSearchDialog(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Search registry on host</DialogTitle>
            <DialogDescription className="font-mono text-xs">{searchDialog?.path}</DialogDescription>
          </DialogHeader>
          <Input
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Substring or glob (e.g. *Run*, *password*)"
            autoFocus
          />
          <DialogFooter>
            <Button variant="ghost" onClick={() => setSearchDialog(null)}>Cancel</Button>
            <Button
              disabled={!searchQuery.trim()}
              onClick={() => {
                if (!searchDialog) return
                run(searchDialog.commandId, { path: searchDialog.path, query: searchQuery.trim(), user: regUserArg(searchDialog.path, searchDialog.scopeKey) }, "Search registry")
                setSearchDialog(null)
              }}
            >
              Search
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* View Value Dialog */}
      <RegValueDialog
        value={viewingValue?.summary ?? null}
        onClose={() => setViewingValue(null)}
        onEdit={
          viewingValue?.entry && !viewingValue.entry.goneAt && !viewingValue.entry.truncated && setValueCommands[0]
            ? () => {
                const entry = viewingValue.entry!
                const cmdId = setValueCommands[0].id
                setViewingValue(null)
                setValueDialog({
                  keyPath: entry.keyPath,
                  commandId: cmdId,
                  name: entry.name,
                  editing: true,
                  jsonText: JSON.stringify(regValueToEditable(entry.type, entry.data), null, 2),
                })
              }
            : undefined
        }
      />

      {/* Delete Key / Value Dialog */}
      <Dialog open={!!deleteDialog} onOpenChange={(o) => !o && setDeleteDialog(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{deleteDialog?.kind === "key" ? "Delete registry key" : "Delete registry value"}</DialogTitle>
            <DialogDescription className="font-mono text-xs">
              {deleteDialog?.kind === "key"
                ? deleteDialog.path
                : `${deleteDialog?.path} → ${deleteDialog?.name || "(Default)"}`}
            </DialogDescription>
          </DialogHeader>
          {deleteDialog?.kind === "key" && (
            <label className="inline-flex items-center gap-2 text-xs">
              <Checkbox
                checked={deleteDialog.recursive === true}
                onCheckedChange={(v) => setDeleteDialog({ ...deleteDialog, recursive: v === true })}
              />
              <span>Recursive (delete subkeys and values under it)</span>
            </label>
          )}
          <DialogFooter>
            <Button variant="ghost" onClick={() => setDeleteDialog(null)}>Cancel</Button>
            <Button
              variant="destructive"
              onClick={() => {
                if (!deleteDialog) return
                if (deleteDialog.kind === "key") {
                  run(deleteDialog.commandId, { path: deleteDialog.path, recursive: !!deleteDialog.recursive, user: regUserArg(deleteDialog.path, deleteDialog.scopeKey) }, "Delete key")
                } else {
                  run(deleteDialog.commandId, { path: deleteDialog.path, name: deleteDialog.name ?? "", user: regUserArg(deleteDialog.path, deleteDialog.scopeKey) }, "Delete value")
                }
                setDeleteDialog(null)
              }}
            >
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

function RegKeyViewPane({
  sessionId,
  path,
  hkcuScope,
  rootHives,
  usersListedAt,
  usersListedBy,
  filter,
  onSort,
  marked,
  running,
  autoList,
  toolsSlot,
  treeActions,
  onOpen,
  onRefresh,
  walkCommands,
  onWalk,
  createKeyCommands,
  onNewKey,
  setValueCommands,
  onNewValue,
  onViewValue,
  onEditValue,
  deleteKeyCommands,
  onDeleteKey,
  deleteValueCommands,
  onDeleteValue,
}: {
  sessionId: string
  path: string | null
  hkcuScope: string
  rootHives: readonly RootHiveItem[]
  usersListedAt?: string | null
  usersListedBy?: { number: number; user?: string | null } | null
  filter: RegValuesFilter
  onSort: (sort: RegValuesFilter["sort"], desc: boolean) => void
  marked: string | null
  running: readonly RegInFlight[]
  autoList: boolean
  toolsSlot: HTMLElement | null
  treeActions: RegTreeActions
  onOpen: (path: string | null, scopeKey?: string | null) => void
  onRefresh?: (quiet?: boolean) => void
  walkCommands: readonly { id: string; label: string }[]
  onWalk: (id: string) => void
  createKeyCommands: readonly { id: string; label: string }[]
  onNewKey: (id: string) => void
  setValueCommands: readonly { id: string; label: string }[]
  onNewValue: (id: string) => void
  onViewValue: (v: RegValueEntryFieldsFragment, synthetic?: boolean) => void
  onEditValue: (v: RegValueEntryFieldsFragment, id: string) => void
  deleteKeyCommands: readonly { id: string; label: string }[]
  onDeleteKey: (id: string) => void
  deleteValueCommands: readonly { id: string; label: string }[]
  onDeleteValue: (v: RegValueEntryFieldsFragment, id: string) => void
}) {
  const [search, setSearch] = useState("")
  const [picked, setPicked] = useState<string | null>(null)
  const [menuFor, setMenuFor] = useState<string | null>(null)
  const rowH = usePaneRow(30)
  const workspace = useWorkspaceActions()

  const keysQ = useRegistryBrowserKeys(
    sessionId,
    path ?? "",
    hkcuScope || null,
    { search, showDeleted: filter.showDeleted, enabled: !!path },
  )
  const valuesQ = useRegistryBrowserValues(
    sessionId,
    path ?? "",
    hkcuScope || null,
    { ...filter, search },
    { enabled: !!path },
  )

  const subkeys = useMemo(
    () => (keysQ.data?.pages ?? []).flatMap((p) => p.registryBrowserKeys.nodes),
    [keysQ.data],
  )
  const values = useMemo(
    () => (valuesQ.data?.pages ?? []).flatMap((p) => p.registryBrowserValues.nodes),
    [valuesQ.data],
  )
  const keyEntry: RegKeyEntryFieldsFragment | null =
    valuesQ.data?.pages[0]?.registryBrowserValues.key ?? keysQ.data?.pages[0]?.registryBrowserKeys.key ?? null

  const items = useMemo<KeyTableItem[]>(() => {
    const out: KeyTableItem[] = subkeys.map((k) => ({ kind: "subkey", id: `k:${k.path.toLowerCase()}`, key: k }))
    const hasDefault = values.some((v) => v.name === "")
    const q = search.trim().toLowerCase()
    const matchesSynthetic =
      !q || "(default)".includes(q) || "(value not set)".includes(q) || "reg_sz".includes(q)
    if (path !== null && keyEntry?.listedAt && !keyEntry.goneAt && !valuesQ.isLoading && !hasDefault && matchesSynthetic) {
      out.push({
        kind: "value",
        id: "v:",
        synthetic: true,
        value: {
          scopeKey: keyEntry.scopeKey,
          keyPath: path,
          name: "",
          type: "sz",
          rawType: null,
          size: null,
          data: null,
          truncated: false,
          seenAt: keyEntry.listedAt,
          seenBy: keyEntry.listedBy,
          writtenAt: null,
          writtenBy: null,
          goneAt: null,
          goneHow: null,
          goneBy: null,
        },
      })
    }
    for (const v of values) {
      out.push({ kind: "value", id: `v:${v.name.toLowerCase()}`, value: v })
    }
    return out
  }, [subkeys, values, search, path, keyEntry, valuesQ.isLoading])

  const filteredHives = useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return rootHives
    return rootHives.filter((h) => h.label.toLowerCase().includes(q) || h.note.toLowerCase().includes(q))
  }, [rootHives, search])

  const way = path ? regCrumbs(path) : []
  const here =
    path === null
      ? running.find((f) => f.action === "list_reg_users")
      : running.find((f) => f.path.toLowerCase() === path.toLowerCase())

  const autoListed = useRef(new Set<string>())
  const unlisted = !!path && !valuesQ.isLoading && !valuesQ.isPlaceholderData && !valuesQ.isError && !keyEntry?.listedAt
  useEffect(() => {
    if (!autoList || !onRefresh || here) return
    if (path === null) {
      if (usersListedAt) return
      if (autoListed.current.has("__roots__")) return
      autoListed.current.add("__roots__")
      onRefresh(true)
      return
    }
    if (!unlisted) return
    const k = regNodeId(hkcuScope, path)
    if (autoListed.current.has(k)) return
    autoListed.current.add(k)
    onRefresh(true)
  }, [autoList, unlisted, usersListedAt, onRefresh, here, path, hkcuScope])

  const sort = { field: filter.sort, direction: filter.desc ? "DESC" : "ASC" } as const
  const parent = path ? parentRegPath(path) : null
  const totalShown = path === null ? filteredHives.length : items.length
  const hasMore = path !== null && (!!keysQ.hasNextPage || !!valuesQ.hasNextPage)

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {/* Breadcrumb bar matching FileBrowser */}
      <div className="flex items-center gap-1 border-b px-2 py-1">
        <Button
          variant="ghost"
          size="icon-xs"
          aria-label="Up"
          title={path ? `Up: ${parent ?? "the machine's registry hives"}` : "At the machine's registry hives"}
          disabled={!path}
          onClick={() => onOpen(parent)}
        >
          <ArrowUpIcon />
        </Button>
        <nav aria-label="Path" className="flex min-w-0 flex-1 items-center overflow-x-auto font-mono text-xs [scrollbar-width:thin]">
          <button
            type="button"
            className="shrink-0 cursor-pointer rounded px-1 py-0.5 hover:bg-muted"
            title="The machine's registry hives"
            onClick={() => onOpen(null)}
          >
            <DatabaseIcon className="size-3.5 text-muted-foreground" />
          </button>
          {way.map((c, i) => (
            <span key={c.path} className="flex shrink-0 items-center">
              <ChevronRightIcon className="size-3 text-muted-foreground" />
              {i === way.length - 1 ? (
                <span className="px-1 py-0.5 font-semibold">{c.label}</span>
              ) : (
                <button
                  type="button"
                  className="cursor-pointer rounded px-1 py-0.5 hover:bg-muted"
                  title={`Open ${c.path}`}
                  onClick={() => onOpen(c.path)}
                >
                  {c.label}
                </button>
              )}
            </span>
          ))}
        </nav>

        {toolsSlot &&
          createPortal(
            <>
              <span className="flex min-w-0 shrink items-center gap-3 px-1 text-xs whitespace-nowrap text-muted-foreground">
                {path === null &&
                  (usersListedAt ? (
                    <span className="truncate" title={formatDateTime(usersListedAt)}>
                      User hives listed {when(usersListedAt)} by {byWhom(usersListedBy)}
                    </span>
                  ) : (
                    <span className="truncate" title="Refresh discovers user profiles and their HKCU hives">
                      User hives never listed
                    </span>
                  ))}
                {path !== null &&
                  (keyEntry?.listedAt ? (
                    <span className="truncate" title={formatDateTime(keyEntry.listedAt)}>
                      Listed {when(keyEntry.listedAt)} by {byWhom(keyEntry.listedBy)}
                    </span>
                  ) : (
                    <span className="truncate" title="Only what other tasks put here: Refresh lists it">
                      Never listed
                    </span>
                  ))}
                {path !== null && keyEntry?.listErr && (
                  <span className="truncate text-red-600 dark:text-red-400" title={listedSays(keyEntry)}>
                    Could not be read{keyEntry.listErrAt ? ` ${when(keyEntry.listErrAt)}` : ""}: {keyEntry.listErr}
                  </span>
                )}
                {path !== null && keyEntry?.goneAt && (
                  <span className="truncate text-red-600 dark:text-red-400">
                    {regGoneSays(keyEntry.goneAt, keyEntry.goneHow, keyEntry.goneBy)}
                  </span>
                )}
                {here && (
                  <span className="flex shrink-0 items-center gap-1">
                    <LoaderIcon className="size-3 animate-spin" />
                    {here.label}
                  </span>
                )}
                <span className="shrink-0 tabular-nums">
                  {totalShown.toLocaleString("en-US")}
                  {hasMore ? "+" : ""}{" "}
                  {path === null ? (totalShown === 1 ? "hive" : "hives") : totalShown === 1 ? "entry" : "entries"}
                </span>
              </span>
              <SearchInput
                value={search}
                onValueChange={setSearch}
                placeholder="Filter"
                title={path === null ? "Filter hives" : "This key's subkeys and values holding it, any case"}
                className="relative w-36"
                inputClassName={cn("h-6 pl-8 text-xs", search && "pr-7")}
              />
              {path && <ActionButton icon={<PlusIcon />} label="New key…" title="Create a subkey under this key" commands={createKeyCommands} onRun={onNewKey} />}
              {path && <ActionButton icon={<KeyRoundIcon />} label="New value…" title="Set a value on this key" commands={setValueCommands} onRun={onNewValue} />}
              {path && way.length > 1 && (
                <ActionButton icon={<Trash2Icon />} label="Delete key…" title={`Delete ${path}`} commands={deleteKeyCommands} onRun={onDeleteKey} />
              )}
              {path && (
                <ActionButton
                  icon={<FootprintsIcon className={cn(here?.action === "walk_reg" && "animate-pulse")} />}
                  label="Walk from here"
                  title={`Walk ${path} and keys under it into the snapshot`}
                  commands={walkCommands}
                  disabled={here?.action === "walk_reg"}
                  onRun={onWalk}
                />
              )}
              {(path !== null || onRefresh) && (
                <Button
                  variant="ghost"
                  size="icon-xs"
                  aria-label="Refresh"
                  title={
                    !onRefresh
                      ? "No session that can list it"
                      : path === null
                        ? "List user profiles and their HKCU hives on the host"
                        : `List ${path} again on the host`
                  }
                  disabled={!onRefresh || !!here}
                  onClick={() => onRefresh?.()}
                >
                  <RefreshCwIcon className={cn((here?.action === "list_reg_key" || here?.action === "list_reg_users") && "animate-spin")} />
                </Button>
              )}
              {workspace && (
                <Button variant="ghost" size="icon-xs" aria-label="Interact" title="Interact: the session's console" onClick={() => workspace.openConsole(sessionId)}>
                  <SquareTerminalIcon />
                </Button>
              )}
            </>,
            toolsSlot,
          )}
      </div>

      {/* Table Header matching FileBrowser */}
      <div className={`grid ${GRID} gap-3 border-b bg-muted/50 px-3 py-1.5 text-xs font-medium tracking-wide text-muted-foreground uppercase`}>
        <SortableHeader label="Name" field="name" sort={sort} onSortChange={(s) => onSort(s.field, s.direction === "DESC")} />
        <SortableHeader label="Type" field="type" sort={sort} onSortChange={(s) => onSort(s.field, s.direction === "DESC")} />
        <div>Data</div>
        <SortableHeader
          label="Size"
          field="size"
          sort={sort}
          initialDirection="DESC"
          className="justify-end"
          onSortChange={(s) => onSort(s.field, s.direction === "DESC")}
        />
      </div>

      {/* Root Hives View (when path === null) */}
      {path === null ? (
        filteredHives.length === 0 ? (
          <p className="flex flex-1 items-center justify-center p-4 text-sm text-muted-foreground">No hive holds that.</p>
        ) : (
          <Virtuoso
            data={filteredHives}
            className="min-h-0 flex-1"
            style={{ height: "100%" }}
            fixedItemHeight={rowH}
            overscan={400}
            computeItemKey={(_, h) => `${h.scopeKey}\0${h.path}`}
            itemContent={(_, h) => {
              const rowId = `hive:${h.scopeKey}:${h.path}`
              const isMarked = picked === rowId || menuFor === rowId
              const inFlight = running.find((f) => f.path.toLowerCase() === h.path.toLowerCase())
              return (
                <ContextMenu onOpenChange={(o) => setMenuFor(o ? rowId : null)}>
                  <ContextMenuTrigger
                    render={
                      <div
                        className={cn(
                          `grid ${GRID} cursor-default items-center gap-3 border-b px-3 text-sm hover:bg-muted/40`,
                          isMarked && "bg-muted",
                        )}
                        style={{ height: rowH }}
                        onClick={() => setPicked(rowId)}
                        onDoubleClick={() => onOpen(h.path, h.scopeKey || null)}
                        onMouseDown={(ev) => {
                          if (ev.detail > 1) ev.preventDefault()
                        }}
                      />
                    }
                  >
                    <span className="flex min-w-0 items-baseline gap-1.5" title={h.title ?? `${h.label}\n${h.note}`}>
                      <KeyRoundIcon className="size-3.5 shrink-0 self-center text-muted-foreground" />
                      <span className="truncate text-foreground">{h.label}</span>
                      <span className="truncate text-xs text-muted-foreground">{h.note}</span>
                      {inFlight && (
                        <span className="flex shrink-0 items-center gap-1 self-center text-xs text-muted-foreground">
                          <LoaderIcon className="size-3 animate-spin" />
                          {inFlight.label}
                        </span>
                      )}
                    </span>
                    <span className="truncate font-mono text-xs text-muted-foreground">Hive</span>
                    <span />
                    <span />
                  </ContextMenuTrigger>
                  <ContextMenuContent>
                    <ContextMenuItem onClick={() => onOpen(h.path, h.scopeKey || null)}>
                      <FolderOpenIcon />
                      Open
                    </ContextMenuItem>
                    <ActionItem label="List key" icon={<RefreshCwIcon />} commands={treeActions.listCommands} onRun={(id) => treeActions.onList(h.path, id, h.scopeKey)} />
                    <ActionItem label="Walk from here" icon={<FootprintsIcon />} commands={treeActions.walkCommands} onRun={(id) => treeActions.onWalk(h.path, id, h.scopeKey)} />
                    <ActionItem label="Search from here…" icon={<FolderSearchIcon />} commands={treeActions.searchCommands} onRun={(id) => treeActions.onSearch(h.path, id, h.scopeKey)} />
                    <ContextMenuSeparator />
                    <ActionItem label="New key…" icon={<PlusIcon />} commands={treeActions.createKeyCommands} onRun={(id) => treeActions.onCreateKey(h.path, id, h.scopeKey)} />
                    <ContextMenuSeparator />
                    <ContextMenuItem onClick={() => void copyToClipboard(h.path, "key path")}>
                      <CopyIcon />
                      Copy key path
                    </ContextMenuItem>
                    {treeActions.onDeleteSnapshotTree && (
                      <>
                        <ContextMenuSeparator />
                        <ContextMenuItem variant="destructive" onClick={() => treeActions.onDeleteSnapshotTree!(h.path, h.scopeKey)}>
                          <Trash2Icon />
                          Delete from snapshot…
                        </ContextMenuItem>
                      </>
                    )}
                  </ContextMenuContent>
                </ContextMenu>
              )
            }}
          />
        )
      ) : (valuesQ.isLoading || keysQ.isLoading) && items.length === 0 ? (
        <div className="flex flex-1 items-center justify-center p-4 text-muted-foreground">
          <LoaderIcon className="size-4 animate-spin" />
        </div>
      ) : valuesQ.isError || keysQ.isError ? (
        <p className="p-4 text-sm text-red-600 dark:text-red-400">
          {(valuesQ.error ?? keysQ.error) instanceof Error ? (valuesQ.error ?? keysQ.error)!.message : "Couldn't read the key."}
        </p>
      ) : items.length === 0 ? (
        <p className="flex flex-1 items-center justify-center p-4 text-sm text-muted-foreground">
          {search
            ? "No subkey or value here holds that."
            : keyEntry?.listedAt
              ? "The key was empty when it was listed."
              : "Nothing known here yet: Refresh lists it."}
        </p>
      ) : (
        <Virtuoso
          className="min-h-0 flex-1"
          style={{ height: "100%" }}
          fixedItemHeight={rowH}
          overscan={400}
          data={items}
          initialTopMostItemIndex={marked ? Math.max(0, items.findIndex((it) => it.id === marked)) : 0}
          computeItemKey={(_, it) => it.id}
          endReached={() => {
            if (keysQ.hasNextPage && !keysQ.isFetchingNextPage) void keysQ.fetchNextPage()
            if (valuesQ.hasNextPage && !valuesQ.isFetchingNextPage) void valuesQ.fetchNextPage()
          }}
          itemContent={(_, it) => {
            const isMarked = marked === it.id || picked === it.id || menuFor === it.id
            if (it.kind === "subkey") {
              const k = it.key
              const gone = !!k.goneAt
              const inFlight = running.find((f) => f.path.toLowerCase() === k.path.toLowerCase())
              const title = [
                k.path,
                gone ? regGoneSays(k.goneAt, k.goneHow, k.goneBy) : null,
                listedSays(k),
                k.seenAt ? `Seen ${formatDateTime(k.seenAt)} by ${byWhom(k.seenBy)}` : null,
              ]
                .filter(Boolean)
                .join("\n")
              return (
                <ContextMenu onOpenChange={(o) => setMenuFor(o ? it.id : null)}>
                  <ContextMenuTrigger
                    render={
                      <div
                        className={cn(
                          `grid ${GRID} cursor-default items-center gap-3 border-b px-3 text-sm hover:bg-muted/40`,
                          isMarked && "bg-muted",
                        )}
                        style={{ height: rowH }}
                        onClick={() => setPicked(it.id)}
                        onDoubleClick={() => onOpen(k.path, k.scopeKey || null)}
                        onMouseDown={(ev) => {
                          if (ev.detail > 1) ev.preventDefault()
                        }}
                      />
                    }
                  >
                    <span className="flex min-w-0 items-baseline gap-1.5" title={title}>
                      {k.listErr ? (
                        <FolderLockIcon className={cn("size-3.5 shrink-0 self-center", UNREADABLE_FOLDER)} />
                      ) : (
                        <FolderIcon
                          className={cn(
                            "size-3.5 shrink-0 self-center",
                            !gone ? (k.listedAt ? LISTED_FOLDER : UNLISTED_FOLDER) : "text-muted-foreground",
                          )}
                        />
                      )}
                      <span
                        className={cn(
                          "truncate",
                          !gone && k.listedAt ? "text-foreground" : "text-muted-foreground",
                          gone && "line-through",
                          !k.known && "pr-1 italic",
                        )}
                      >
                        {k.name}
                      </span>
                      {inFlight && (
                        <span className="flex shrink-0 items-center gap-1 self-center text-xs text-muted-foreground">
                          <LoaderIcon className="size-3 animate-spin" />
                          {inFlight.label}
                        </span>
                      )}
                    </span>
                    <span className="truncate font-mono text-xs text-muted-foreground">Key</span>
                    <span className="truncate text-xs text-muted-foreground">
                      {k.modified != null ? formatDateTime(k.modified * 1000) : ""}
                    </span>
                    <span />
                  </ContextMenuTrigger>
                  <ContextMenuContent>
                    <ContextMenuItem onClick={() => onOpen(k.path, k.scopeKey || null)}>
                      <FolderOpenIcon />
                      Open
                    </ContextMenuItem>
                    <ActionItem label="List key" icon={<RefreshCwIcon />} commands={treeActions.listCommands} onRun={(id) => treeActions.onList(k.path, id)} />
                    <ActionItem label="Walk from here" icon={<FootprintsIcon />} commands={treeActions.walkCommands} onRun={(id) => treeActions.onWalk(k.path, id)} />
                    <ActionItem label="Search from here…" icon={<FolderSearchIcon />} commands={treeActions.searchCommands} onRun={(id) => treeActions.onSearch(k.path, id)} />
                    <ContextMenuSeparator />
                    <ActionItem label="New key…" icon={<PlusIcon />} commands={treeActions.createKeyCommands} onRun={(id) => treeActions.onCreateKey(k.path, id)} />
                    {!gone && (
                      <ActionItem
                        label="Delete key…"
                        icon={<Trash2Icon />}
                        variant="destructive"
                        commands={treeActions.deleteKeyCommands}
                        onRun={(id) => treeActions.onDeleteKey(k.path, id)}
                      />
                    )}
                    <ContextMenuSeparator />
                    <ContextMenuItem onClick={() => void copyToClipboard(k.path, "key path")}>
                      <CopyIcon />
                      Copy key path
                    </ContextMenuItem>
                    <ContextMenuItem onClick={() => void copyToClipboard(k.name, "name")}>
                      <CopyIcon />
                      Copy name
                    </ContextMenuItem>
                    {treeActions.onDeleteSnapshotTree && (
                      <>
                        <ContextMenuSeparator />
                        <ContextMenuItem
                          variant="destructive"
                          onClick={() => treeActions.onDeleteSnapshotTree!(k.path, k.scopeKey || hkcuScope)}
                        >
                          <Trash2Icon />
                          Delete from snapshot…
                        </ContextMenuItem>
                      </>
                    )}
                  </ContextMenuContent>
                </ContextMenu>
              )
            }
            return (
              <RegValueRow
                v={it.value}
                synthetic={it.synthetic}
                height={rowH}
                marked={isMarked}
                setValueCommands={setValueCommands}
                deleteValueCommands={deleteValueCommands}
                onMenu={(o) => setMenuFor(o ? it.id : null)}
                onPick={() => setPicked(it.id)}
                onView={() => onViewValue(it.value, it.synthetic)}
                onEdit={(id) => onEditValue(it.value, id)}
                onDelete={(id) => onDeleteValue(it.value, id)}
              />
            )
          }}
          components={{
            Footer: () =>
              keysQ.isFetchingNextPage || valuesQ.isFetchingNextPage ? (
                <div className="flex justify-center py-2">
                  <LoaderIcon className="size-4 animate-spin text-muted-foreground" />
                </div>
              ) : null,
          }}
        />
      )}
    </div>
  )
}

function RegValueRow({
  v,
  synthetic,
  height,
  marked,
  setValueCommands,
  deleteValueCommands,
  onMenu,
  onPick,
  onView,
  onEdit,
  onDelete,
}: {
  v: RegValueEntryFieldsFragment
  synthetic?: boolean
  height: number
  marked: boolean
  setValueCommands: readonly { id: string; label: string }[]
  deleteValueCommands: readonly { id: string; label: string }[]
  onMenu: (open: boolean) => void
  onPick: () => void
  onView: () => void
  onEdit: (commandId: string) => void
  onDelete: (commandId: string) => void
}) {
  const gone = !!v.goneAt
  const summary: RegValueSummary = {
    keyPath: v.keyPath,
    name: v.name,
    type: v.type,
    rawType: v.rawType,
    size: v.size,
    data: v.data,
    truncated: v.truncated,
    synthetic,
  }
  const title = [
    `${v.keyPath}\\${v.name || "(Default)"}`,
    gone ? regGoneSays(v.goneAt, v.goneHow, v.goneBy) : null,
    v.seenAt ? `Seen ${formatDateTime(v.seenAt)} by ${byWhom(v.seenBy)}` : null,
    v.writtenAt ? `Written ${formatDateTime(v.writtenAt)} by ${byWhom(v.writtenBy)}` : null,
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
            onDoubleClick={() => {
              if (!synthetic) {
                onView()
              } else if (!gone && !v.truncated && setValueCommands[0]) {
                onEdit(setValueCommands[0].id)
              }
            }}
            onMouseDown={(ev) => {
              if (ev.detail > 1) ev.preventDefault()
            }}
          />
        }
      >
        <span className="flex min-w-0 items-baseline gap-1.5" title={title}>
          <KeyRoundIcon className="size-3.5 shrink-0 self-center text-muted-foreground" />
          <span
            className={cn(
              "truncate",
              !gone ? "text-foreground" : "text-muted-foreground line-through",
              v.name === "" && "text-muted-foreground italic",
            )}
          >
            {v.name === "" ? "(Default)" : v.name}
          </span>
          {v.writtenAt && (
            <span
              className="shrink-0 self-center text-emerald-600 dark:text-emerald-400"
              title={`Written ${formatDateTime(v.writtenAt)}${v.writtenBy ? ` by ${byWhom(v.writtenBy)}` : ""}`}
            >
              <PencilIcon className="size-3" />
            </span>
          )}
        </span>
        <span className="truncate font-mono text-xs text-muted-foreground">{regTypeLabel(v.type, v.rawType)}</span>
        <RegValueDataCell value={summary} gone={gone} />
        <span className="text-right whitespace-nowrap text-muted-foreground tabular-nums">
          {v.size != null ? formatBytes(v.size) : ""}
        </span>
      </ContextMenuTrigger>
      <ContextMenuContent>
        {!gone && !v.truncated && (
          <ActionItem label="Edit value…" icon={<PencilIcon />} commands={setValueCommands} onRun={onEdit} />
        )}
        {!gone && !synthetic && (
          <ActionItem
            label="Delete value…"
            icon={<Trash2Icon />}
            variant="destructive"
            commands={deleteValueCommands}
            onRun={onDelete}
          />
        )}
        {(setValueCommands.length > 0 || deleteValueCommands.length > 0) && <ContextMenuSeparator />}
        <RegValueMenuItems value={summary} onView={onView} />
      </ContextMenuContent>
    </ContextMenu>
  )
}

function RegSearchResults({
  sessionId,
  query,
  showDeleted,
  onOpen,
}: {
  sessionId: string
  query: string
  showDeleted: boolean
  onOpen: (path: string, scopeKey: string, markId: string | null) => void
}) {
  const rowH = usePaneRow(30)
  const q = useRegistryBrowserSearch(sessionId, query, null, null, showDeleted)
  const hits: RegSearchHit[] = (q.data?.pages ?? []).flatMap((p) => p.registryBrowserSearch.nodes)
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex min-h-6 items-center gap-2 border-b px-3 py-1 text-xs text-muted-foreground">
        <SearchIcon className="size-3.5" />
        <span>
          Registry entries matching <span className="font-mono text-foreground">{query}</span>: a double click opens its key.
        </span>
        <span className="ml-auto tabular-nums">
          {hits.length.toLocaleString("en-US")}
          {q.hasNextPage ? "+" : ""} found
        </span>
      </div>
      <div className={`grid ${GRID} gap-3 border-b bg-muted/50 px-3 py-1.5 text-xs font-medium tracking-wide text-muted-foreground uppercase`}>
        <div>Path</div>
        <div>Type</div>
        <div>Data</div>
        <div className="text-right">Size</div>
      </div>
      {q.isLoading && hits.length === 0 ? (
        <div className="flex flex-1 items-center justify-center p-4 text-muted-foreground">
          <LoaderIcon className="size-4 animate-spin" />
        </div>
      ) : hits.length === 0 ? (
        <p className="flex flex-1 items-center justify-center p-4 text-sm text-muted-foreground">
          Nothing in the registry snapshot matches.
        </p>
      ) : (
        <Virtuoso
          className="min-h-0 flex-1"
          style={{ height: "100%" }}
          fixedItemHeight={rowH}
          overscan={400}
          data={hits}
          endReached={() => {
            if (q.hasNextPage && !q.isFetchingNextPage) void q.fetchNextPage()
          }}
          itemContent={(_, hit) => {
            if (hit.kind === "key" && hit.key) {
              const k = hit.key
              return (
                <div
                  className={cn(
                    `grid ${GRID} cursor-default items-center gap-3 border-b px-3 text-sm hover:bg-muted/40`,
                    k.goneAt && "text-muted-foreground line-through",
                  )}
                  style={{ height: rowH }}
                  onDoubleClick={() => onOpen(k.path, hit.scopeKey, null)}
                  onMouseDown={(ev) => {
                    if (ev.detail > 1) ev.preventDefault()
                  }}
                >
                  <span className="flex min-w-0 items-center gap-1.5 font-mono text-xs">
                    <FolderIcon className={cn("size-3.5 shrink-0", k.listedAt ? LISTED_FOLDER : UNLISTED_FOLDER)} />
                    <span className="truncate">{k.path}</span>
                  </span>
                  <span className="truncate font-mono text-xs text-muted-foreground">Key</span>
                  <span className="truncate text-xs text-muted-foreground">{hit.scopeKey}</span>
                  <span />
                </div>
              )
            }
            if (hit.kind === "value" && hit.value) {
              const v = hit.value
              return (
                <div
                  className={cn(
                    `grid ${GRID} cursor-default items-center gap-3 border-b px-3 text-sm hover:bg-muted/40`,
                    v.goneAt && "text-muted-foreground line-through",
                  )}
                  style={{ height: rowH }}
                  onDoubleClick={() => onOpen(v.keyPath, hit.scopeKey, `v:${v.name.toLowerCase()}`)}
                  onMouseDown={(ev) => {
                    if (ev.detail > 1) ev.preventDefault()
                  }}
                >
                  <span className="flex min-w-0 items-center gap-1.5 font-mono text-xs">
                    <KeyRoundIcon className="size-3.5 shrink-0 text-muted-foreground" />
                    <span className="truncate">
                      {v.keyPath}\{v.name || "(Default)"}
                    </span>
                  </span>
                  <span className="truncate font-mono text-xs text-muted-foreground">{regTypeLabel(v.type, v.rawType)}</span>
                  <RegValueDataCell
                    value={{
                      keyPath: v.keyPath,
                      name: v.name,
                      type: v.type,
                      rawType: v.rawType,
                      size: v.size,
                      data: v.data,
                      truncated: v.truncated,
                    }}
                    gone={!!v.goneAt}
                  />
                  <span className="text-right whitespace-nowrap text-muted-foreground tabular-nums">
                    {v.size != null ? formatBytes(v.size) : ""}
                  </span>
                </div>
              )
            }
            return null
          }}
        />
      )}
    </div>
  )
}
