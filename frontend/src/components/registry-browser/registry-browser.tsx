import { useEffect, useMemo, useRef, useState } from "react"
import {
  ChevronDownIcon,
  ChevronRightIcon,
  DatabaseIcon,
  EyeIcon,
  FolderIcon,
  FolderSearchIcon,
  KeyRoundIcon,
  LockIcon,
  PencilIcon,
  PlusIcon,
  RefreshCwIcon,
  SearchIcon,
  Trash2Icon,
  ZapIcon,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import {
  useRegistryBrowser,
  useRegistryBrowserChanges,
  useRegistryBrowserKeys,
  useRegistryBrowserSearch,
  useRegistryBrowserValues,
} from "@/graphql/hooks/registry-browser"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { useMinionTasks, useQueueMinionTask } from "@/graphql/hooks/minion-tasks"
import type { RegKeyEntryFieldsFragment, RegValueEntryFieldsFragment } from "@/graphql/gql/graphql"
import { useWorkspaceActions } from "@/components/minion-sessions/workspace-tabs"
import { commandsFor } from "@/components/minion-sessions/action-commands"
import { useConsoleCommands } from "@/components/minion-sessions/console-commands"
import { formatAgo, formatAgoExact } from "@/components/minion-sessions/sessions-layout"
import { formatRegValueData, regCrumbs, regTypeLabel, regValueToEditable } from "@/components/minion-sessions/reg-key"
import RegValueField from "@/components/minion-sessions/reg-value-field"
import { useRegistryBrowserState } from "./registry-browser-state"

const SHARED_HIVES = ["HKCR", "HKLM", "HKU", "HKCC"] as const

function nodeId(scopeKey: string, path: string): string {
  return `${scopeKey}\0${path.toLowerCase()}`
}

function isHKCUPath(path: string | null): boolean {
  if (!path) return false
  const upper = path.toUpperCase()
  return upper === "HKCU" || upper.startsWith("HKCU\\")
}

export function RegistryBrowser({ tabId, sessionId }: { tabId: string; sessionId: string }) {
  const [state, setState] = useRegistryBrowserState(tabId)
  const [searchInput, setSearchInput] = useState("")
  const [valueFilter, setValueFilter] = useState("")
  const [newKeyDialog, setNewKeyDialog] = useState<{ parentPath: string; commandId: string } | null>(null)
  const [newKeyName, setNewKeyName] = useState("")
  const [valueDialog, setValueDialog] = useState<{
    keyPath: string
    commandId: string
    name: string
    editing: boolean
    jsonText: string
  } | null>(null)
  const [searchDialog, setSearchDialog] = useState<{ path: string; commandId: string } | null>(null)
  const [searchQuery, setSearchQuery] = useState("")
  const [deleteDialog, setDeleteDialog] = useState<{
    kind: "key" | "value"
    path: string
    name?: string
    commandId: string
    recursive?: boolean
  } | null>(null)

  const workspace = useWorkspaceActions()
  const machineQ = useRegistryBrowser(sessionId)
  const sessionQ = useMinionSession(sessionId)
  const tasksQ = useMinionTasks(sessionId)
  const queue = useQueueMinionTask()
  useRegistryBrowserChanges(sessionId)

  const session = sessionQ.data?.minionSession
  const { commands } = useConsoleCommands(sessionId)
  const machine = machineQ.data?.registryBrowser
  const sessions = machine?.sessions ?? []
  const scopes = machine?.scopes ?? []

  const actingUser = session?.acting?.user || session?.user || ""
  const currentScopeKey = useMemo(() => {
    if (state.hkcuScope) return state.hkcuScope
    const match = scopes.find((sc) => sc.user && actingUser && sc.user.toLowerCase() === actingUser.toLowerCase())
    return match?.scopeKey ?? scopes[0]?.scopeKey ?? `user:${(actingUser || "unknown").toLowerCase()}`
  }, [state.hkcuScope, scopes, actingUser])

  const effectiveScopeForPath = isHKCUPath(state.path) ? currentScopeKey : ""

  const listCmds = commandsFor(commands, "list_reg_key")
  const walkCmds = commandsFor(commands, "walk_reg")
  const searchCmds = commandsFor(commands, "search_reg")
  const createKeyCmds = commandsFor(commands, "create_reg_key")
  const deleteKeyCmds = commandsFor(commands, "delete_reg_key")
  const setValCmds = commandsFor(commands, "set_reg_value")
  const deleteValCmds = commandsFor(commands, "delete_reg_value")

  const canAct = session?.state !== "CLOSED"
  const activeScopeRecord = scopes.find((sc) => sc.scopeKey === currentScopeKey)
  const hkcuMatchesSession =
    !isHKCUPath(state.path) ||
    !activeScopeRecord?.user ||
    !actingUser ||
    activeScopeRecord.user.toLowerCase() === actingUser.toLowerCase()
  const canRunHere = canAct && hkcuMatchesSession

  const matchingSessionForScope = useMemo(() => {
    if (!activeScopeRecord?.user) return null
    return (
      sessions.find(
        (s) =>
          s.state === "OPEN" &&
          ((s.actingUser || s.user || "").toLowerCase() === activeScopeRecord.user!.toLowerCase()),
      ) ?? null
    )
  }, [sessions, activeScopeRecord])

  const runTask = (commandId: string, args: Record<string, unknown>) => {
    if (!canRunHere) return
    queue.mutate({ sessionId, command: commandId, args })
  }

  const valuesQ = useRegistryBrowserValues(
    sessionId,
    state.path ?? "",
    effectiveScopeForPath || null,
    { sort: state.sort, desc: state.desc, search: valueFilter, showDeleted: state.showDeleted },
    { enabled: !!state.path },
  )
  const currentKey = valuesQ.data?.pages[0]?.registryBrowserValues.key ?? null
  const values = useMemo(
    () => valuesQ.data?.pages.flatMap((p) => p.registryBrowserValues.nodes) ?? [],
    [valuesQ.data],
  )

  const searchQ = useRegistryBrowserSearch(
    sessionId,
    searchInput.trim(),
    null,
    null,
    state.showDeleted,
    searchInput.trim().length >= 2,
  )
  const searchHits = useMemo(
    () => searchQ.data?.pages.flatMap((p) => p.registryBrowserSearch.nodes) ?? [],
    [searchQ.data],
  )

  // Auto-list when entering an unlisted key.
  const autoListedRef = useRef(new Set<string>())
  useEffect(() => {
    if (!state.autoList || !state.path || !canRunHere || listCmds.length === 0) return
    if (valuesQ.isLoading || !valuesQ.data) return
    if (currentKey?.listedAt) return
    const k = nodeId(effectiveScopeForPath, state.path)
    if (autoListedRef.current.has(k)) return
    autoListedRef.current.add(k)
    queue.mutate({ sessionId, command: listCmds[0].id, args: { path: state.path } })
  }, [state.autoList, state.path, effectiveScopeForPath, canRunHere, listCmds, valuesQ.isLoading, valuesQ.data, currentKey?.listedAt, queue, sessionId])

  const openKey = (path: string, hkcuScope?: string | null) => {
    const scope = isHKCUPath(path) ? hkcuScope ?? currentScopeKey : state.hkcuScope
    const ancestors = regCrumbs(path).slice(0, -1).map((c) => nodeId(isHKCUPath(path) ? scope ?? currentScopeKey : "", c.path))
    const expanded = Array.from(new Set([...state.expanded, ...ancestors]))
    setState({ path, hkcuScope: scope, expanded })
  }

  const toggleExpand = (scopeKey: string, path: string) => {
    const id = nodeId(scopeKey, path)
    const has = state.expanded.includes(id)
    setState({
      expanded: has ? state.expanded.filter((x) => x !== id) : [...state.expanded, id],
    })
  }

  // Track in-flight tasks for the acting session.
  const runningTasks = useMemo(() => {
    const items = tasksQ.data?.pages.flatMap((p) => p.minionTasks.tasks) ?? []
    return items.filter((t) => ["QUEUED", "SENT", "RUNNING", "PREPROCESSING", "POSTPROCESSING"].includes(t.state))
  }, [tasksQ.data])

  const keyInFlight = (path: string) => {
    const lower = path.toLowerCase()
    return runningTasks.find((t) => {
      const p = typeof (t.args as Record<string, unknown> | null)?.path === "string"
        ? ((t.args as Record<string, unknown>).path as string).toLowerCase()
        : ""
      return p === lower
    })
  }

  const selectedInFlight = state.path ? keyInFlight(state.path) : undefined
  const crumbs = state.path ? regCrumbs(state.path) : []

  const hkcuRoots = useMemo(() => {
    const list = scopes.map((sc) => ({
      scopeKey: sc.scopeKey,
      label: sc.user ? `HKCU · ${sc.user}` : sc.sid ? `HKCU · ${sc.sid}` : "HKCU",
    }))
    if (list.length === 0) {
      list.push({
        scopeKey: currentScopeKey,
        label: actingUser ? `HKCU · ${actingUser}` : "HKCU",
      })
    }
    return list
  }, [scopes, currentScopeKey, actingUser])

  const openSessionChoices = sessions.filter((s) => s.state === "OPEN")

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {/* Header */}
      <div className="flex flex-wrap items-center gap-2 border-b px-2.5 py-1.5 text-xs">
        <div className="flex items-center gap-1.5">
          <span className="text-muted-foreground">Act as</span>
          <Select
            value={sessionId}
            onValueChange={(nextId) => nextId && nextId !== sessionId && workspace?.switchRegistryBrowser(sessionId, nextId)}
          >
            <SelectTrigger className="h-7 w-56 text-xs" aria-label="Act as session">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {sessions.map((s) => (
                <SelectItem key={s.id} value={s.id} disabled={s.state === "CLOSED" && s.id !== sessionId}>
                  #{s.number} {s.actingUser || s.user || "session"} ({s.state === "OPEN" ? "open" : "closed"})
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {openSessionChoices.length === 0 && (
            <span className="text-muted-foreground">Read-only (all sessions closed)</span>
          )}
        </div>

        <div className="relative flex min-w-48 flex-1 items-center gap-1">
          <SearchIcon className="pointer-events-none absolute top-2 left-2 size-3.5 text-muted-foreground" />
          <Input
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
            placeholder="Search snapshot (keys, value names, strings)…"
            className="h-7 pl-7 text-xs"
          />
          {searchCmds.length > 0 && (
            <Button
              variant="outline"
              size="xs"
              disabled={!canRunHere}
              title="Search on Windows host (streams matches into snapshot)"
              onClick={() => {
                setSearchQuery(searchInput.trim())
                setSearchDialog({ path: state.path ?? "HKLM", commandId: searchCmds[0].id })
              }}
            >
              <FolderSearchIcon className="size-3.5" />
              Search on host
            </Button>
          )}
        </div>

        <label className="inline-flex cursor-pointer items-center gap-1.5 select-none">
          <Checkbox checked={state.showDeleted} onCheckedChange={(v) => setState({ showDeleted: v === true })} />
          <EyeIcon className="size-3.5 text-muted-foreground" />
          <span>Show deleted</span>
        </label>

        <label className="inline-flex cursor-pointer items-center gap-1.5 select-none">
          <Checkbox checked={state.autoList} onCheckedChange={(v) => setState({ autoList: v === true })} />
          <ZapIcon className="size-3.5 text-muted-foreground" />
          <span>Auto-list</span>
        </label>
      </div>

      {/* Snapshot search results overlay when typing >= 2 chars */}
      {searchInput.trim().length >= 2 ? (
        <div className="flex min-h-0 flex-1 flex-col overflow-auto p-2 text-xs">
          <div className="mb-1.5 flex items-center justify-between text-muted-foreground">
            <span>
              Snapshot matches for <span className="font-mono text-foreground">{searchInput.trim()}</span> ({searchHits.length})
            </span>
            <Button variant="ghost" size="xs" onClick={() => setSearchInput("")}>
              Clear search
            </Button>
          </div>
          {searchHits.length === 0 ? (
            <p className="py-6 text-center text-muted-foreground">
              {searchQ.isLoading ? "Searching…" : "No matches in snapshot."}
            </p>
          ) : (
            <div className="divide-y rounded border">
              {searchHits.map((hit, idx) => {
                if (hit.kind === "key" && hit.key) {
                  return (
                    <button
                      key={`k-${hit.scopeKey}-${hit.key.path}-${idx}`}
                      type="button"
                      onClick={() => {
                        openKey(hit.key!.path, hit.scopeKey || null)
                        setSearchInput("")
                      }}
                      className="flex w-full items-center gap-2 px-2.5 py-1.5 text-left hover:bg-muted/50"
                    >
                      <FolderIcon className="size-3.5 shrink-0 text-amber-500" />
                      <span className="truncate font-mono">{hit.key.path}</span>
                      {hit.scopeKey && <span className="ml-auto text-muted-foreground">{hit.scopeKey}</span>}
                    </button>
                  )
                }
                if (hit.kind === "value" && hit.value) {
                  return (
                    <button
                      key={`v-${hit.scopeKey}-${hit.value.keyPath}-${hit.value.name}-${idx}`}
                      type="button"
                      onClick={() => {
                        openKey(hit.value!.keyPath, hit.scopeKey || null)
                        setSearchInput("")
                      }}
                      className="flex w-full items-center gap-2 px-2.5 py-1.5 text-left hover:bg-muted/50"
                    >
                      <KeyRoundIcon className="size-3.5 shrink-0 text-muted-foreground" />
                      <span className="truncate font-mono">
                        {hit.value.keyPath} → {hit.value.name || "(Default)"}
                      </span>
                      <span className="ml-auto truncate font-mono text-muted-foreground">
                        {formatRegValueData(hit.value.type, hit.value.data)}
                      </span>
                    </button>
                  )
                }
                return null
              })}
            </div>
          )}
        </div>
      ) : (
        /* Split: Key tree on left, values pane on right */
        <div className="flex min-h-0 flex-1">
          {/* Key Tree */}
          <div className="w-72 shrink-0 overflow-auto border-r p-1.5 text-xs">
            {hkcuRoots.map((root) => (
              <RegTreeNode
                key={root.scopeKey}
                sessionId={sessionId}
                path="HKCU"
                label={root.label}
                scopeKey={root.scopeKey}
                selectedPath={state.path}
                selectedScope={effectiveScopeForPath}
                expanded={state.expanded}
                showDeleted={state.showDeleted}
                onSelect={(p, sc) => openKey(p, sc)}
                onToggle={(sc, p) => toggleExpand(sc, p)}
              />
            ))}
            {SHARED_HIVES.map((hive) => (
              <RegTreeNode
                key={hive}
                sessionId={sessionId}
                path={hive}
                label={hive}
                scopeKey=""
                selectedPath={state.path}
                selectedScope={effectiveScopeForPath}
                expanded={state.expanded}
                showDeleted={state.showDeleted}
                onSelect={(p) => openKey(p, state.hkcuScope)}
                onToggle={(sc, p) => toggleExpand(sc, p)}
              />
            ))}
          </div>

          {/* Right Pane */}
          <div className="flex min-w-0 flex-1 flex-col">
            {!state.path ? (
              <div className="flex flex-1 flex-col items-center justify-center gap-2 p-6 text-center text-xs text-muted-foreground">
                <DatabaseIcon className="size-6 opacity-50" />
                <p>Select a registry hive or key on the left to inspect its values or list it from the host.</p>
              </div>
            ) : (
              <>
                {/* Key toolbar & crumbs */}
                <div className="flex flex-wrap items-center gap-1.5 border-b px-2.5 py-1.5 text-xs">
                  <div className="flex min-w-0 flex-wrap items-center gap-0.5 font-mono">
                    {crumbs.map((c, i) => (
                      <span key={c.path} className="inline-flex items-center gap-0.5">
                        {i > 0 && <span className="text-muted-foreground">\</span>}
                        <button
                          type="button"
                          onClick={() => openKey(c.path)}
                          className="rounded px-1 py-0.5 hover:bg-muted"
                        >
                          {c.label}
                        </button>
                      </span>
                    ))}
                  </div>
                  <div className="ml-auto flex flex-wrap items-center gap-1">
                    {listCmds.length > 0 && (
                      <Button
                        variant="ghost"
                        size="xs"
                        disabled={!canRunHere}
                        onClick={() => runTask(listCmds[0].id, { path: state.path })}
                      >
                        <RefreshCwIcon className={selectedInFlight ? "size-3.5 animate-spin" : "size-3.5"} />
                        Refresh
                      </Button>
                    )}
                    {walkCmds.length > 0 && (
                      <Button
                        variant="ghost"
                        size="xs"
                        disabled={!canRunHere}
                        onClick={() => runTask(walkCmds[0].id, { path: state.path })}
                      >
                        <FolderSearchIcon className="size-3.5" />
                        Walk from here
                      </Button>
                    )}
                    {createKeyCmds.length > 0 && (
                      <Button
                        variant="ghost"
                        size="xs"
                        disabled={!canRunHere}
                        onClick={() => {
                          setNewKeyName("")
                          setNewKeyDialog({ parentPath: state.path!, commandId: createKeyCmds[0].id })
                        }}
                      >
                        <PlusIcon className="size-3.5" />
                        New key
                      </Button>
                    )}
                    {setValCmds.length > 0 && (
                      <Button
                        variant="ghost"
                        size="xs"
                        disabled={!canRunHere}
                        onClick={() =>
                          setValueDialog({
                            keyPath: state.path!,
                            commandId: setValCmds[0].id,
                            name: "",
                            editing: false,
                            jsonText: JSON.stringify({ type: "sz", data: "" }, null, 2),
                          })
                        }
                      >
                        <PlusIcon className="size-3.5" />
                        New value
                      </Button>
                    )}
                    {deleteKeyCmds.length > 0 && crumbs.length > 1 && (
                      <Button
                        variant="ghost"
                        size="xs"
                        disabled={!canRunHere}
                        onClick={() =>
                          setDeleteDialog({
                            kind: "key",
                            path: state.path!,
                            commandId: deleteKeyCmds[0].id,
                            recursive: false,
                          })
                        }
                      >
                        <Trash2Icon className="size-3.5" />
                        Delete key
                      </Button>
                    )}
                  </div>
                </div>

                {/* Freshness & HKCU scope banner */}
                <div className="flex flex-wrap items-center gap-2 border-b bg-muted/20 px-2.5 py-1 text-[11px] text-muted-foreground">
                  {currentKey?.listErr ? (
                    <span className="inline-flex items-center gap-1 text-red-600 dark:text-red-400">
                      <LockIcon className="size-3" />
                      {currentKey.listErr}
                    </span>
                  ) : currentKey?.listedAt ? (
                    <span title={formatAgoExact(Date.parse(currentKey.listedAt))}>
                      listed {formatAgo(Date.parse(currentKey.listedAt))}
                      {currentKey.listedBy ? ` by #${currentKey.listedBy.number} (${currentKey.listedBy.user || "session"})` : ""}
                    </span>
                  ) : (
                    <span>never listed: only what other tasks put here</span>
                  )}
                  {selectedInFlight && (
                    <span className="text-amber-600 dark:text-amber-400">({selectedInFlight.command} running…)</span>
                  )}
                  {!hkcuMatchesSession && activeScopeRecord && (
                    <span className="ml-auto flex items-center gap-1.5 text-amber-600 dark:text-amber-400">
                      <span>
                        Viewing HKCU of {activeScopeRecord.user || activeScopeRecord.sid} (acting as {actingUser || "unknown"})
                      </span>
                      {matchingSessionForScope && (
                        <Button
                          variant="outline"
                          size="xs"
                          onClick={() => workspace?.switchRegistryBrowser(sessionId, matchingSessionForScope.id)}
                        >
                          Act as #{matchingSessionForScope.number}
                        </Button>
                      )}
                    </span>
                  )}
                  <div className="ml-auto">
                    <Input
                      value={valueFilter}
                      onChange={(e) => setValueFilter(e.target.value)}
                      placeholder="Filter values…"
                      className="h-6 w-40 text-xs"
                    />
                  </div>
                </div>

                {/* Values table */}
                <div className="min-h-0 flex-1 overflow-auto">
                  {values.length === 0 ? (
                    <p className="px-3 py-4 text-xs text-muted-foreground">
                      {valuesQ.isLoading ? "Loading values…" : "No values in snapshot."}
                    </p>
                  ) : (
                    <table className="w-full text-xs">
                      <thead>
                        <tr className="border-b text-left text-muted-foreground">
                          <th className="px-3 py-1 font-medium">
                            <button
                              type="button"
                              onClick={() => setState({ sort: "name", desc: state.sort === "name" ? !state.desc : false })}
                              className="hover:text-foreground"
                            >
                              Name
                            </button>
                          </th>
                          <th className="px-3 py-1 font-medium">
                            <button
                              type="button"
                              onClick={() => setState({ sort: "type", desc: state.sort === "type" ? !state.desc : false })}
                              className="hover:text-foreground"
                            >
                              Type
                            </button>
                          </th>
                          <th className="px-3 py-1 font-medium">Data</th>
                          <th className="px-3 py-1 text-right font-medium">Actions</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y font-mono">
                        {values.map((v) => (
                          <RegValueRow
                            key={`${v.keyPath}\0${v.name}`}
                            v={v}
                            canRun={canRunHere}
                            canEdit={setValCmds.length > 0}
                            canDelete={deleteValCmds.length > 0}
                            onEdit={() =>
                              setValueDialog({
                                keyPath: v.keyPath,
                                commandId: setValCmds[0].id,
                                name: v.name,
                                editing: true,
                                jsonText: JSON.stringify(regValueToEditable(v.type, v.data), null, 2),
                              })
                            }
                            onDelete={() =>
                              setDeleteDialog({
                                kind: "value",
                                path: v.keyPath,
                                name: v.name,
                                commandId: deleteValCmds[0].id,
                              })
                            }
                          />
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </>
            )}
          </div>
        </div>
      )}

      {/* New Key Dialog */}
      <Dialog open={!!newKeyDialog} onOpenChange={(o) => !o && setNewKeyDialog(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>New registry key</DialogTitle>
            <DialogDescription className="font-mono text-xs">{newKeyDialog?.parentPath}</DialogDescription>
          </DialogHeader>
          <Input
            value={newKeyName}
            onChange={(e) => setNewKeyName(e.target.value)}
            placeholder="Subkey name"
            autoFocus
          />
          <DialogFooter>
            <Button variant="ghost" onClick={() => setNewKeyDialog(null)}>Cancel</Button>
            <Button
              disabled={!newKeyName.trim()}
              onClick={() => {
                if (!newKeyDialog) return
                runTask(newKeyDialog.commandId, { path: `${newKeyDialog.parentPath}\\${newKeyName.trim()}` })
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
                runTask(valueDialog.commandId, {
                  path: valueDialog.keyPath,
                  name: valueDialog.name,
                  value: parsed,
                })
                setValueDialog(null)
              }}
            >
              Save
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Search on host Dialog */}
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
                runTask(searchDialog.commandId, { path: searchDialog.path, query: searchQuery.trim() })
                setSearchDialog(null)
              }}
            >
              Search
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Delete Key / Value Dialog */}
      <Dialog open={!!deleteDialog} onOpenChange={(o) => !o && setDeleteDialog(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {deleteDialog?.kind === "key" ? "Delete registry key" : "Delete registry value"}
            </DialogTitle>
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
                  runTask(deleteDialog.commandId, { path: deleteDialog.path, recursive: !!deleteDialog.recursive })
                } else {
                  runTask(deleteDialog.commandId, { path: deleteDialog.path, name: deleteDialog.name ?? "" })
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

function RegTreeNode({
  sessionId,
  path,
  label,
  scopeKey,
  selectedPath,
  selectedScope,
  expanded,
  showDeleted,
  entry,
  onSelect,
  onToggle,
}: {
  sessionId: string
  path: string
  label: string
  scopeKey: string
  selectedPath: string | null
  selectedScope: string
  expanded: string[]
  showDeleted: boolean
  entry?: RegKeyEntryFieldsFragment
  onSelect: (path: string, scopeKey: string) => void
  onToggle: (scopeKey: string, path: string) => void
}) {
  const id = nodeId(scopeKey, path)
  const isExpanded = expanded.includes(id)
  const isSelected =
    selectedPath !== null &&
    selectedPath.toLowerCase() === path.toLowerCase() &&
    (scopeKey === "" || scopeKey === selectedScope)

  const childrenQ = useRegistryBrowserKeys(
    sessionId,
    path,
    scopeKey || null,
    { showDeleted, enabled: isExpanded },
  )
  const children = childrenQ.data?.pages.flatMap((p) => p.registryBrowserKeys.nodes) ?? []
  const deleted = !!entry?.goneAt
  const unlisted = entry ? !entry.listedAt && !entry.listErr : false

  return (
    <div>
      <div
        className={`flex items-center gap-1 rounded px-1 py-0.5 cursor-pointer hover:bg-muted/60 ${
          isSelected ? "bg-muted font-medium" : ""
        } ${deleted ? "line-through opacity-50" : ""}`}
        onClick={() => onSelect(path, scopeKey)}
      >
        <button
          type="button"
          className="flex size-4 shrink-0 items-center justify-center rounded hover:bg-muted"
          onClick={(e) => {
            e.stopPropagation()
            onToggle(scopeKey, path)
          }}
        >
          {isExpanded ? <ChevronDownIcon className="size-3" /> : <ChevronRightIcon className="size-3" />}
        </button>
        {entry?.listErr ? (
          <LockIcon className="size-3.5 shrink-0 text-red-500" />
        ) : (
          <FolderIcon className={`size-3.5 shrink-0 ${unlisted ? "text-muted-foreground opacity-60" : "text-amber-500"}`} />
        )}
        <span className={`truncate font-mono ${unlisted ? "text-muted-foreground" : ""}`}>{label}</span>
      </div>
      {isExpanded && (
        <div className="ml-3 border-l pl-1">
          {children.map((ch) => (
            <RegTreeNode
              key={`${scopeKey}\0${ch.path}`}
              sessionId={sessionId}
              path={ch.path}
              label={ch.name}
              scopeKey={scopeKey}
              selectedPath={selectedPath}
              selectedScope={selectedScope}
              expanded={expanded}
              showDeleted={showDeleted}
              entry={ch}
              onSelect={onSelect}
              onToggle={onToggle}
            />
          ))}
        </div>
      )}
    </div>
  )
}

function RegValueRow({
  v,
  canRun,
  canEdit,
  canDelete,
  onEdit,
  onDelete,
}: {
  v: RegValueEntryFieldsFragment
  canRun: boolean
  canEdit: boolean
  canDelete: boolean
  onEdit: () => void
  onDelete: () => void
}) {
  const deleted = !!v.goneAt
  return (
    <tr
      className={`hover:bg-muted/40 ${deleted ? "line-through opacity-50" : ""}`}
      onDoubleClick={() => canRun && canEdit && !v.truncated && onEdit()}
    >
      <td className="px-3 py-1 align-top">
        {v.name === "" ? <span className="text-muted-foreground italic">(Default)</span> : v.name}
        {v.writtenAt && (
          <span className="ml-1.5 rounded bg-blue-500/15 px-1 py-0.5 text-[10px] text-blue-600 dark:text-blue-400">
            written
          </span>
        )}
      </td>
      <td className="px-3 py-1 align-top text-muted-foreground">{regTypeLabel(v.type, v.rawType)}</td>
      <td className="px-3 py-1 align-top break-all">
        {formatRegValueData(v.type, v.data)}
        {v.truncated && (
          <span className="ml-1.5 rounded bg-amber-500/15 px-1 py-0.5 text-[10px] text-amber-600 dark:text-amber-400">
            16 KiB of {v.size ?? "?"} B
          </span>
        )}
      </td>
      <td className="px-3 py-1 text-right align-top">
        <div className="inline-flex items-center gap-1">
          {canEdit && (
            <Button variant="ghost" size="icon-xs" disabled={!canRun || v.truncated} title="Edit value" onClick={onEdit}>
              <PencilIcon className="size-3" />
            </Button>
          )}
          {canDelete && (
            <Button variant="ghost" size="icon-xs" disabled={!canRun} title="Delete value" onClick={onDelete}>
              <Trash2Icon className="size-3" />
            </Button>
          )}
        </div>
      </td>
    </tr>
  )
}
