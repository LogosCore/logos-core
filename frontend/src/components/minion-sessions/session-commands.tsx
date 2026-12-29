import { useMemo, useState } from "react"
import { BlocksIcon, LoaderIcon, MinusIcon, PlusIcon } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { EmptyState } from "@/components/ui/empty-state"
import { Checkbox } from "@/components/ui/checkbox"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { SearchInput } from "@/components/ui/search-input"
import { useCanBuild } from "@/components/builds/build-access"
import { errorMessage } from "@/components/modules/management/api-errors"
import type { MinionSessionCatalogCommand, MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import {
  useLoadMinionSessionCommands,
  useMinionSessionCommandCatalog,
  useUnloadMinionSessionCommands,
} from "@/graphql/hooks/minion-tasks"
import { cn } from "@/lib/utils"

// A session's runtime command manager (both its Commands tab in SessionModal
// and the quick dialog opened from the console's CommandBar): shows the
// commands currently active on the minion alongside the target's remaining
// catalog commands, with one-click or multi-select Load and Unload tasks.

export function SessionCommandsView({
  sessionId,
  operationId,
  onQueued,
}: {
  sessionId: string
  operationId: string
  onQueued?: (task: MinionTaskFieldsFragment) => void
}) {
  const session = useMinionSession(sessionId).data?.minionSession
  const q = useMinionSessionCommandCatalog(sessionId)
  const catalog = q.data?.minionSessionCommandCatalog
  const { canWrite } = useCanBuild(operationId)
  const loadMut = useLoadMinionSessionCommands()
  const unloadMut = useUnloadMinionSessionCommands()

  const [search, setSearch] = useState("")
  const [pickedLoad, setPickedLoad] = useState<ReadonlySet<string>>(() => new Set())
  const [pickedUnload, setPickedUnload] = useState<ReadonlySet<string>>(() => new Set())

  const sessionOpen = !session || session.state === "OPEN"
  const canAct = canWrite && sessionOpen && Boolean(catalog?.commandLoader)
  const mutating = loadMut.isPending || unloadMut.isPending

  const loadedIds = useMemo(
    () => new Set((catalog?.commands ?? []).filter((c) => c.loaded).map((c) => c.id)),
    [catalog?.commands],
  )

  const needle = search.trim().toLowerCase()
  const matches = (c: MinionSessionCatalogCommand) =>
    needle === "" ||
    c.id.toLowerCase().includes(needle) ||
    c.label.toLowerCase().includes(needle) ||
    (c.description?.toLowerCase().includes(needle) ?? false)

  const loaded = useMemo(
    () => (catalog?.commands ?? []).filter((c) => c.loaded && matches(c)),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [catalog?.commands, needle],
  )
  const available = useMemo(
    () => (catalog?.commands ?? []).filter((c) => !c.loaded && matches(c)),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [catalog?.commands, needle],
  )

  // Keep selections pruned to commands that remain eligible right now.
  const validLoad = useMemo(() => {
    const eligible = new Set(
      (catalog?.commands ?? []).filter((c) => !c.loaded && c.canLoad && !c.pendingAction).map((c) => c.id),
    )
    return [...pickedLoad].filter((id) => eligible.has(id))
  }, [catalog?.commands, pickedLoad])

  const validUnload = useMemo(() => {
    const eligible = new Set(
      (catalog?.commands ?? [])
        .filter((c) => c.loaded && c.canUnload && c.unloadBlockedReason !== "busy" && !c.pendingAction)
        .map((c) => c.id),
    )
    return [...pickedUnload].filter((id) => eligible.has(id))
  }, [catalog?.commands, pickedUnload])

  const toggleLoad = (id: string) =>
    setPickedLoad((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })

  const toggleUnload = (id: string) =>
    setPickedUnload((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })

  const runLoad = (ids: string[]) => {
    if (ids.length === 0) return
    loadMut.mutate(
      { sessionId, commands: ids },
      {
        onSuccess: (data) => {
          setPickedLoad((prev) => {
            const next = new Set(prev)
            for (const id of ids) next.delete(id)
            return next
          })
          toast.success(`Queued load for ${ids.join(", ")}`)
          onQueued?.(data.loadMinionSessionCommands)
        },
        onError: (err) => toast.error(errorMessage(err, "Could not queue command load")),
      },
    )
  }

  const runUnload = (ids: string[]) => {
    if (ids.length === 0) return
    unloadMut.mutate(
      { sessionId, commands: ids },
      {
        onSuccess: (data) => {
          setPickedUnload((prev) => {
            const next = new Set(prev)
            for (const id of ids) next.delete(id)
            return next
          })
          toast.success(`Queued unload for ${ids.join(", ")}`)
          onQueued?.(data.unloadMinionSessionCommands)
        },
        onError: (err) => toast.error(errorMessage(err, "Could not queue command unload")),
      },
    )
  }

  if (q.isLoading) {
    return (
      <div className="flex flex-1 items-center justify-center p-6 text-muted-foreground">
        <LoaderIcon className="size-4 animate-spin" />
      </div>
    )
  }

  if (q.isError || !catalog) {
    return (
      <p className="p-6 text-sm text-red-600 dark:text-red-400">
        {q.error instanceof Error ? q.error.message : "Could not read this session's command catalog."}
      </p>
    )
  }

  const totalLoaded = catalog.commands.filter((c) => c.loaded).length
  const totalAvailable = catalog.commands.length - totalLoaded

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex flex-wrap items-center gap-2 border-b px-4 py-2">
        <SearchInput
          value={search}
          onValueChange={setSearch}
          placeholder="Search commands"
          className="relative w-64"
        />
        <div className="ml-auto flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          {!catalog.commandLoader ? (
            <span>Static command set (built without command loader)</span>
          ) : !sessionOpen ? (
            <span>Session is {session?.state.toLowerCase()}</span>
          ) : (
            <span>
              {totalLoaded} active · {totalAvailable} unloaded
            </span>
          )}
          {canAct && validUnload.length > 0 && (
            <Button
              variant="outline"
              size="xs"
              disabled={mutating}
              onClick={() => runUnload(validUnload)}
            >
              <MinusIcon />
              Unload {validUnload.length} selected
            </Button>
          )}
          {canAct && validLoad.length > 0 && (
            <Button
              size="xs"
              disabled={mutating}
              onClick={() => runLoad(validLoad)}
            >
              <PlusIcon />
              Load {validLoad.length} selected
            </Button>
          )}
        </div>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto p-4">
        <div className="flex flex-col gap-4">
          <section className="overflow-hidden rounded-xl border bg-card">
            <header className="flex items-baseline justify-between border-b px-4 py-2.5">
              <div className="flex items-baseline gap-2">
                <h3 className="text-sm font-medium">Active on minion</h3>
                <span className="text-xs text-muted-foreground tabular-nums">{loaded.length}</span>
              </div>
              {catalog.commandLoader && (
                <span className="text-xs text-muted-foreground">
                  Reported by the minion; unloading refuses commands with unfinished tasks
                </span>
              )}
            </header>
            {loaded.length === 0 ? (
              <div className="px-4 py-6 text-center text-sm text-muted-foreground">
                {needle ? "No active commands match the search." : "No commands are currently loaded on this minion."}
              </div>
            ) : (
              <div className="divide-y">
                {loaded.map((c) => {
                  const busy = c.unloadBlockedReason === "busy"
                  const isFactory = c.op === 0 && !c.composite
                  const checkable = canAct && c.canUnload && !busy && !c.pendingAction
                  const checked = validUnload.includes(c.id)
                  return (
                    <div key={c.id} className="flex items-start gap-3 px-4 py-2.5">
                      {canAct && (
                        <Checkbox
                          checked={checked}
                          disabled={!checkable || mutating}
                          onCheckedChange={() => checkable && toggleUnload(c.id)}
                          aria-label={`Select ${c.id} to unload`}
                          className="mt-0.5"
                        />
                      )}
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span className="text-sm font-medium">{c.label}</span>
                          <code className="font-mono text-xs text-muted-foreground">{c.id}</code>
                          {c.required && <Tag>Required</Tag>}
                          {!c.required && c.inBuild && <Tag>Built-in</Tag>}
                          {!c.inBuild && (
                            <Tag className="border-emerald-600/40 text-emerald-700 dark:text-emerald-400">
                              Loaded
                            </Tag>
                          )}
                          {c.composite && (
                            <Tag className="border-violet-500/40 text-violet-700 dark:text-violet-400">
                              Composite
                            </Tag>
                          )}
                          {isFactory && (
                            <Tag className="border-violet-400/40 text-violet-600 dark:text-violet-300">
                              Factory
                            </Tag>
                          )}
                          {busy && (
                            <Tag
                              className="border-amber-600/40 text-amber-700 dark:text-amber-400"
                              title="This command (or a composite command using it) has an unfinished task"
                            >
                              Busy
                            </Tag>
                          )}
                          {c.pendingAction === "remove" && (
                            <Tag className="border-amber-600/40 text-amber-700 dark:text-amber-400">
                              <LoaderIcon className="mr-1 inline size-3 animate-spin" />
                              Unloading
                            </Tag>
                          )}
                          {c.pendingAction === "add" && (
                            <Tag className="border-emerald-600/40 text-emerald-700 dark:text-emerald-400">
                              <LoaderIcon className="mr-1 inline size-3 animate-spin" />
                              Loading
                            </Tag>
                          )}
                        </div>
                        {c.description && (
                          <p className="mt-0.5 text-xs text-muted-foreground">{c.description}</p>
                        )}
                        {c.uses.length > 0 && (
                          <p className="mt-0.5 text-xs text-muted-foreground">
                            Uses:{" "}
                            <span className="font-mono">{c.uses.join(", ")}</span>
                          </p>
                        )}
                      </div>
                      {canAct && (c.canUnload || busy) ? (
                        <Button
                          type="button"
                          variant="outline"
                          size="xs"
                          disabled={!c.canUnload || busy || Boolean(c.pendingAction) || mutating}
                          title={
                            busy
                              ? "Finish or cancel running tasks of this command before unloading it"
                              : `Queue unload for ${c.id}`
                          }
                          onClick={() => runUnload([c.id])}
                        >
                          Unload
                        </Button>
                      ) : (
                        catalog.commandLoader &&
                        !c.required &&
                        !c.composite &&
                        !isFactory && (
                          <span
                            className="shrink-0 text-xs text-muted-foreground"
                            title="This command cannot be unloaded at runtime"
                          >
                            static
                          </span>
                        )
                      )}
                    </div>
                  )
                })}
              </div>
            )}
          </section>

          {(available.length > 0 || totalAvailable > 0) && (
            <section className="overflow-hidden rounded-xl border bg-card">
              <header className="flex items-baseline justify-between border-b px-4 py-2.5">
                <div className="flex items-baseline gap-2">
                  <h3 className="text-sm font-medium">Available in target catalog</h3>
                  <span className="text-xs text-muted-foreground tabular-nums">{available.length}</span>
                </div>
                {catalog.commandLoader && (
                  <span className="text-xs text-muted-foreground">
                    Composite commands automatically include any missing commands they use
                  </span>
                )}
              </header>
              {available.length === 0 ? (
                <div className="px-4 py-6 text-center text-sm text-muted-foreground">
                  No unloaded commands match the search.
                </div>
              ) : (
                <div className="divide-y">
                  {available.map((c) => {
                    const checkable = canAct && c.canLoad && !c.pendingAction
                    const checked = validLoad.includes(c.id)
                    const missingUses = c.uses.filter((u) => !loadedIds.has(u))
                    return (
                      <div key={c.id} className="flex items-start gap-3 px-4 py-2.5">
                        {canAct && (
                          <Checkbox
                            checked={checked}
                            disabled={!checkable || mutating}
                            onCheckedChange={() => checkable && toggleLoad(c.id)}
                            aria-label={`Select ${c.id} to load`}
                            className="mt-0.5"
                          />
                        )}
                        <div className="min-w-0 flex-1">
                          <div className="flex flex-wrap items-center gap-1.5">
                            <span className="text-sm font-medium">{c.label}</span>
                            <code className="font-mono text-xs text-muted-foreground">{c.id}</code>
                            {c.inBuild && <Tag>Unloaded from build</Tag>}
                            {c.composite && (
                              <Tag className="border-violet-500/40 text-violet-700 dark:text-violet-400">
                                Composite
                              </Tag>
                            )}
                            {c.pendingAction === "add" && (
                              <Tag className="border-emerald-600/40 text-emerald-700 dark:text-emerald-400">
                                <LoaderIcon className="mr-1 inline size-3 animate-spin" />
                                Loading
                              </Tag>
                            )}
                            {c.pendingAction === "remove" && (
                              <Tag className="border-amber-600/40 text-amber-700 dark:text-amber-400">
                                <LoaderIcon className="mr-1 inline size-3 animate-spin" />
                                Unloading
                              </Tag>
                            )}
                          </div>
                          {c.description && (
                            <p className="mt-0.5 text-xs text-muted-foreground">{c.description}</p>
                          )}
                          {missingUses.length > 0 && (
                            <p className="mt-0.5 text-xs text-muted-foreground">
                              Loads missing dependencies:{" "}
                              <span className="font-mono">{missingUses.join(", ")}</span>
                            </p>
                          )}
                        </div>
                        {canAct && c.canLoad ? (
                          <Button
                            type="button"
                            variant="outline"
                            size="xs"
                            disabled={Boolean(c.pendingAction) || mutating}
                            title={`Queue load for ${c.id}`}
                            onClick={() => runLoad([c.id])}
                          >
                            Load
                          </Button>
                        ) : (
                          catalog.commandLoader &&
                          !c.canLoad && (
                            <span
                              className="shrink-0 text-xs text-muted-foreground"
                              title="This command can only be included at build time"
                            >
                              build-time only
                            </span>
                          )
                        )}
                      </div>
                    )
                  })}
                </div>
              )}
            </section>
          )}

          {totalAvailable === 0 && !needle && (
            <EmptyState
              size="sm"
              icon={<BlocksIcon className="size-4" />}
              description="Every command of this target is already active on the minion."
              className="flex-row gap-2 py-5"
            />
          )}
        </div>
      </div>
    </div>
  )
}

export function SessionCommandsDialog({
  sessionId,
  operationId,
  open,
  onOpenChange,
  onQueued,
}: {
  sessionId: string
  operationId: string
  open: boolean
  onOpenChange: (open: boolean) => void
  onQueued?: (task: MinionTaskFieldsFragment) => void
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex h-[min(42rem,85vh)] flex-col gap-0 overflow-hidden p-0 sm:max-w-3xl">
        <DialogHeader className="border-b px-4 py-3">
          <DialogTitle className="flex items-center gap-2">
            <BlocksIcon className="size-4 text-muted-foreground" />
            Manage session commands
          </DialogTitle>
          <DialogDescription>
            Load commands from the factory target catalog onto this running minion or unload active commands.
          </DialogDescription>
        </DialogHeader>
        {open && (
          <SessionCommandsView
            sessionId={sessionId}
            operationId={operationId}
            onQueued={onQueued}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

function Tag({
  children,
  className,
  title,
}: {
  children: React.ReactNode
  className?: string
  title?: string
}) {
  return (
    <span
      title={title}
      className={cn("rounded-md border px-1.5 py-0.5 text-[11px] leading-none text-muted-foreground", className)}
    >
      {children}
    </span>
  )
}
