import { Suspense, lazy, useEffect, useMemo, useState } from "react"
import {
  BanIcon,
  ChevronDownIcon,
  CircleCheckIcon,
  CrosshairIcon,
  DownloadIcon,
  EllipsisIcon,
  PackageIcon,
  PencilIcon,
  HammerIcon,
  RotateCcwIcon,
  SquareIcon,
  Trash2Icon,
  TriangleAlertIcon,
  TruckIcon,
  WorkflowIcon,
} from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  RECORD_TABS_LIST,
  RECORD_TABS_TRIGGER,
  RecordModalBody,
  RecordModalHeader,
  RecordModalMessage,
  RecordModalTitle,
} from "@/components/ui/record-modal"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { preloadJsonEditor } from "@/components/ui/lazy-json-editor"
import { formatAbsolute } from "@/lib/relative-time"
import { useNow } from "@/hooks/use-now"
import { whenIdle } from "@/lib/preloadable"
import type { BuildTab } from "@/lib/record-modals"
import { artifactUrl } from "@/lib/build-file-upload"
import { useRecordModals } from "@/hooks/use-record-modals"
import {
  isUnfinished,
  useBuild,
  useBuildChangedSubscription,
  useBuildRecipes,
  useCancelBuild,
  useDeleteBuildArtifact,
  useFactoryIcons,
  useFactoryKinds,
  useSetBuildAllowNewSessions,
} from "@/graphql/hooks/builds"
import { errorMessage } from "@/components/modules/management/api-errors"
import { formatElapsed } from "@/components/modules/management/field-values"
import { useCanBuild } from "@/components/builds/build-access"
import { BuildOverview } from "@/components/builds/build-overview"
import { BuildCommands } from "@/components/builds/build-commands"
import { BuildConnections } from "@/components/builds/build-connections"
import { BuildSidecars } from "@/components/builds/build-sidecars"
import { BuildRun } from "@/components/builds/build-run"
import { StageIcon } from "@/components/builds/build-pipeline"
import { BuildStateBadge } from "@/components/builds/build-state-badge"
import {
  buildElapsed,
  compatibleBundleTargets,
  factoryKindsByName,
  platformLabel,
  recordedConnections,
} from "@/components/builds/build-values"
import {
  buildSessionsFilter,
  defaultBuildTab,
  resolveBuildTab,
  type BuildRecord as Build,
} from "@/components/builds/build-record"
import { BuildJsonTab, type BuildJsonView } from "@/components/builds/build-json-tab"
import { ModuleIcon } from "@/components/modules/module-icon"
import { DeleteBuildDialog } from "@/components/builds/delete-build-dialog"
import { EditDescriptionDialog } from "@/components/builds/edit-description-dialog"
import {
  compatibleRecipesForBuild,
  runInitFromBuildSnapshot,
  runInitFromBundleWithRecipe,
  type RecipeRunInit,
} from "@/components/builds/recipe-values"
import { BuildTargets } from "@/components/targets/build-targets"
import { BuildSessions } from "@/components/builds/build-sessions"
import { useInfiniteMinionSessions, useMinionSessionChangedSubscription } from "@/graphql/hooks/minion-sessions"
import { useBindConnections } from "@/graphql/hooks/minion-targets"

import { ErrorBanner } from "@/components/ui/error-banner"
const LazySendToDistributionDialog = lazy(() =>
  import("@/components/builds/send-to-distribution-dialog").then((m) => ({
    default: m.SendToDistributionDialog,
  })),
)
const LazyRunRecipeDialog = lazy(() =>
  import("@/components/builds/run-recipe-dialog").then((m) => ({
    default: m.RunRecipeDialog,
  })),
)

/**
 * One build (the build modal, ?build=<id>[&buildTab=]). Its header says what
 * it is (its description) and how it went, from every tab; the tabs under it:
 * Overview, what it is; Pipeline, how it went; Connections, how its minion
 * reaches its channels; Commands, what it can do (where its factory has
 * commands); Targets, for a build with a bind connection, where its pages
 * are; JSON, the build to build again or the request its factory got. Without
 * a tab in the URL it opens on its pipeline while that is where to look, on
 * its overview once it has succeeded.
 */
export function BuildDetails({ id, tab }: { id: string; tab: BuildTab | null }) {
  const { data, isLoading, error } = useBuild(id)
  const build = data?.build ?? null
  // Live as core moves it on (a step, its end), wherever the modal opens.
  useBuildChangedSubscription(build?.operationId ?? "")

  // Empty while loading, as the tables are.
  if (isLoading) return null
  if (error || !build) {
    return (
      <RecordModalMessage
        icon={<HammerIcon className="size-8 opacity-50" />}
        title="Build"
        text={error ? error.message : "This build does not exist."}
      />
    )
  }
  return <BuildDetail build={build} tab={tab} />
}

/** The build's state as its pipeline's stages show theirs, for the Pipeline tab's label. */
const STAGE_OF_STATE: Record<string, string> = {
  QUEUED: "PENDING",
  BUILDING: "RUNNING",
  SUCCEEDED: "SUCCEEDED",
  FAILED: "FAILED",
  CANCELLED: "CANCELLED",
}

function BuildDetail({ build: b, tab: urlTab }: { build: Build; tab: BuildTab | null }) {
  const { open, close } = useRecordModals()
  const icons = useFactoryIcons()
  const kinds = useFactoryKinds()
  const allKinds = useMemo(() => factoryKindsByName(kinds.data?.factoryKinds ?? []), [kinds.data])
  const isBundle = b.kind === "bundle"
  const connections = isBundle ? 0 : recordedConnections(b).length
  // A tab for the minion's commands, unless it is a bundle or neither it nor its factory has any.
  const hasCommands = !isBundle && (b.commands.length > 0 || (allKinds.get(b.moduleName)?.commands.length ?? 0) > 0)
  const sidecarsCount = b.sidecars?.length ?? 0
  const { canWrite } = useCanBuild(b.operationId)
  const cancel = useCancelBuild()
  const setAllowNewSessions = useSetBuildAllowNewSessions()
  const [deleting, setDeleting] = useState(false)
  const [deletingBuild, setDeletingBuild] = useState(false)
  const [editingDescription, setEditingDescription] = useState(false)
  const [sendingToDist, setSendingToDist] = useState(false)
  const [runningRecipe, setRunningRecipe] = useState<RecipeRunInit | null>(null)
  const running = isUnfinished(b.state)
  const artifact = b.artifact && !b.artifact.deleted ? b.artifact : null
  const recipesQuery = useBuildRecipes(null, canWrite && !!artifact)
  const bundleOptions = useMemo(
    () => (artifact ? compatibleBundleTargets(b, allKinds) : []),
    [artifact, b, allKinds],
  )
  const recipeOptions = useMemo(
    () =>
      artifact && recipesQuery.data?.buildRecipes
        ? compatibleRecipesForBuild(b, recipesQuery.data.buildRecipes, allKinds)
        : [],
    [artifact, b, recipesQuery.data, allKinds],
  )
  // The tab the URL names; else the one for the state the build was in when
  // the modal opened, kept, so a build finishing does not move the reader.
  const [firstTab] = useState(() => defaultBuildTab(b.state))
  const tab = resolveBuildTab(urlTab, firstTab, isBundle)
  // The JSON tab's view, kept while the reader moves between tabs.
  const [jsonView, setJsonView] = useState<BuildJsonView>("build")
  // The title: the description's first line (the Overview shows a longer one whole).
  const title = b.description?.split("\n")[0].trim() ?? ""
  // A build whose minion only answers (a bind connection) has targets.
  const bind = useBindConnections(b.id)
  const bindConnections = bind.data ?? []
  const hasTargets = bindConnections.length > 0
  // Live session counts and list cache for non-bundle builds.
  const sessionFilters = useMemo(() => buildSessionsFilter(b.id), [b.id])
  useMinionSessionChangedSubscription(isBundle ? "" : b.operationId)
  const activeSessionsQ = useInfiniteMinionSessions(
    { operationId: b.operationId, archived: false, folderId: null, search: null, filters: sessionFilters, sort: null },
    { enabled: !isBundle },
  )
  const archivedSessionsQ = useInfiniteMinionSessions(
    { operationId: b.operationId, archived: true, folderId: null, search: null, filters: sessionFilters, sort: null },
    { enabled: !isBundle },
  )
  const activeSessionsCount = activeSessionsQ.data?.pages[0]?.minionSessions.totalCount
  const archivedSessionsCount = archivedSessionsQ.data?.pages[0]?.minionSessions.totalCount
  // Fetched once the modal has settled, so the JSON tab opens at once.
  useEffect(() => whenIdle(preloadJsonEditor), [])

  async function stop() {
    try {
      await cancel.mutateAsync(b.id)
      toast.success("Build cancelled")
    } catch (err) {
      toast.error("Could not cancel the build", { description: errorMessage(err, "Request failed") })
    }
  }

  async function toggleAllowNewSessions(allow: boolean) {
    try {
      await setAllowNewSessions.mutateAsync({ id: b.id, allow })
      toast.success(allow ? "New sessions from this build allowed" : "New sessions from this build turned off")
    } catch (err) {
      toast.error("Could not update build", { description: errorMessage(err, "Request failed") })
    }
  }

  return (
    <>
      <Tabs
        value={tab}
        onValueChange={(v) => {
          if (
            v === "overview" ||
            v === "json" ||
            v === "pipeline" ||
            v === "connections" ||
            v === "commands" ||
            v === "sidecars" ||
            v === "targets" ||
            v === "sessions"
          ) {
            open({ kind: "build", id: b.id, tab: v })
          }
        }}
        className="min-h-0 flex-1 gap-0"
      >
        <RecordModalHeader
          below={
            <TabsList className={RECORD_TABS_LIST}>
              <TabsTrigger value="overview" className={RECORD_TABS_TRIGGER}>
                Overview
                {/* The factory's warnings, flagged from every tab. */}
                {b.warnings.length > 0 && (
                  <span className="flex items-center gap-0.5 text-amber-600 tabular-nums dark:text-amber-400">
                    <TriangleAlertIcon aria-hidden className="size-3.5" />
                    {b.warnings.length}
                    <span className="sr-only">{b.warnings.length === 1 ? "warning" : "warnings"}</span>
                  </span>
                )}
              </TabsTrigger>
              <TabsTrigger value="pipeline" className={RECORD_TABS_TRIGGER}>
                {/* The build's state from every tab: spinning while it runs. */}
                <StageIcon state={STAGE_OF_STATE[b.state] ?? "PENDING"} className="size-3.5" />
                Pipeline
              </TabsTrigger>
              {connections > 0 && (
                <TabsTrigger value="connections" className={RECORD_TABS_TRIGGER}>
                  Connections
                  <span className="text-xs text-muted-foreground tabular-nums">{connections}</span>
                </TabsTrigger>
              )}
              {hasCommands && (
                <TabsTrigger value="commands" className={RECORD_TABS_TRIGGER}>
                  Commands
                  <span className="text-xs text-muted-foreground tabular-nums">{b.commands.length}</span>
                </TabsTrigger>
              )}
              {sidecarsCount > 0 && (
                <TabsTrigger value="sidecars" className={RECORD_TABS_TRIGGER}>
                  Sidecars
                  <span className="text-xs text-muted-foreground tabular-nums">{sidecarsCount}</span>
                </TabsTrigger>
              )}
              {hasTargets && (
                <TabsTrigger value="targets" className={RECORD_TABS_TRIGGER}>
                  <CrosshairIcon className="size-3.5" />
                  Targets
                </TabsTrigger>
              )}
              {!isBundle && (
                <TabsTrigger value="sessions" className={RECORD_TABS_TRIGGER}>
                  Sessions
                  {activeSessionsCount !== undefined && (
                    <span className="text-xs text-muted-foreground tabular-nums">{activeSessionsCount}</span>
                  )}
                </TabsTrigger>
              )}
              <TabsTrigger value="json" className={RECORD_TABS_TRIGGER}>
                JSON
              </TabsTrigger>
            </TabsList>
          }
        >
          {/* The factory's icon as large as in the builds table, beside the
              build's description and, under it, what built it and how it went. */}
          <div className="flex min-w-0 flex-1 items-center gap-3">
            <ModuleIcon type="factory" icon={icons.get(b.moduleName)} className="size-9" />
            <div className="flex min-w-0 flex-col">
              <RecordModalTitle>
                {title ? (
                  <span className="block truncate" title={b.description ?? undefined}>
                    {title}
                  </span>
                ) : (
                  <>
                    <span className="font-mono">{b.moduleName}</span> · {b.target}
                  </>
                )}
              </RecordModalTitle>
              <BuildHeadline build={b} />
            </div>
          </div>
          <div className="flex items-center gap-2">
            {canWrite && running && (
              <Button variant="outline" onClick={stop} disabled={cancel.isPending}>
                <SquareIcon />
                {cancel.isPending ? "Cancelling..." : "Cancel build"}
              </Button>
            )}
            {canWrite && !running && (
              <Button
                variant="outline"
                onClick={() => {
                  const snapRun = runInitFromBuildSnapshot(b, allKinds)
                  if (snapRun) setRunningRecipe(snapRun)
                  else open({ kind: "new-build", factory: b.moduleName, from: b.id })
                }}
              >
                <RotateCcwIcon />
                Build again
              </Button>
            )}
            {canWrite && artifact && bundleOptions.length === 1 && recipeOptions.length === 0 && (
              <Button
                variant="outline"
                onClick={() =>
                  open({
                    kind: "new-build",
                    factory: bundleOptions[0].factory.name,
                    from: null,
                    bundle: b.id,
                    target: bundleOptions[0].target.id,
                  })
                }
              >
                <PackageIcon />
                Bundle
              </Button>
            )}
            {canWrite && artifact && (bundleOptions.length > 1 || recipeOptions.length > 0) && (
              <DropdownMenu>
                <DropdownMenuTrigger
                  render={
                    <Button variant="outline">
                      <PackageIcon />
                      Bundle
                      <ChevronDownIcon />
                    </Button>
                  }
                />
                <DropdownMenuContent align="end" className="max-h-[min(18rem,var(--available-height))] w-max min-w-56 max-w-80 overflow-y-auto">
                  {bundleOptions.map((opt) => (
                    <DropdownMenuItem
                      key={`${opt.factory.name}:${opt.target.id}`}
                      onClick={() =>
                        open({
                          kind: "new-build",
                          factory: opt.factory.name,
                          from: null,
                          bundle: b.id,
                          target: opt.target.id,
                        })
                      }
                    >
                      <ModuleIcon type="factory" icon={opt.factory.icon} className="size-4" />
                      <span>
                        <span className="font-mono">{opt.factory.name}</span> · {opt.target.label}
                      </span>
                      <span className="ml-auto pl-3 font-mono text-xs text-muted-foreground">{opt.target.format}</span>
                    </DropdownMenuItem>
                  ))}
                  {bundleOptions.length > 0 && recipeOptions.length > 0 && <DropdownMenuSeparator />}
                  {recipeOptions.map((opt) => (
                    <DropdownMenuItem
                      key={`recipe:${opt.recipe.id}`}
                      onClick={() => setRunningRecipe(runInitFromBundleWithRecipe(b.operationId, b, opt))}
                    >
                      <WorkflowIcon className="size-4" />
                      <span className="truncate">{opt.recipe.name}</span>
                      <span className="ml-auto pl-3 font-mono text-xs text-muted-foreground">recipe</span>
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuContent>
              </DropdownMenu>
            )}
            {canWrite && artifact && (
              <Button nativeButton={false} render={<a href={artifactUrl(b.id)} download={artifact.filename} />}>
                <DownloadIcon />
                Download
              </Button>
            )}
            {canWrite && (
              <DropdownMenu>
                <DropdownMenuTrigger
                  render={
                    <Button variant="ghost" size="icon" title="More" aria-label="More for this build">
                      <EllipsisIcon />
                    </Button>
                  }
                />
                <DropdownMenuContent align="end" className="w-max min-w-48">
                  {artifact && (
                    <DropdownMenuItem onClick={() => setSendingToDist(true)}>
                      <TruckIcon />
                      Send to distribution…
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuItem onClick={() => setEditingDescription(true)}>
                    <PencilIcon />
                    Edit description…
                  </DropdownMenuItem>
                  {!isBundle && (
                    <DropdownMenuItem onClick={() => void toggleAllowNewSessions(!b.allowNewSessions)}>
                      {b.allowNewSessions ? <BanIcon /> : <CircleCheckIcon />}
                      {b.allowNewSessions ? "Disable new sessions" : "Allow new sessions"}
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuSeparator />
                  <DropdownMenuItem variant="destructive" onClick={() => setDeletingBuild(true)}>
                    <Trash2Icon />
                    Delete build…
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            )}
          </div>
        </RecordModalHeader>

        <TabsContent value="overview" className="flex min-h-0 flex-col">
          <RecordModalBody cards>
            <BuildOverview
              build={b}
              canWrite={canWrite}
              activeSessionsCount={activeSessionsCount}
              archivedSessionsCount={archivedSessionsCount}
              onEditDescription={() => setEditingDescription(true)}
              onAllowNewSessions={() => void toggleAllowNewSessions(true)}
              onDeleteArtifact={() => setDeleting(true)}
              onOpenSidecar={() => open({ kind: "build", id: b.id, tab: "sidecars" })}
              onOpenSessions={!isBundle ? () => open({ kind: "build", id: b.id, tab: "sessions" }) : undefined}
            />
          </RecordModalBody>
        </TabsContent>

        {connections > 0 && (
          <TabsContent value="connections" className="flex min-h-0 flex-col">
            <RecordModalBody cards>
              <BuildConnections build={b} />
            </RecordModalBody>
          </TabsContent>
        )}

        {hasCommands && (
          <TabsContent value="commands" className="flex min-h-0 flex-col">
            <RecordModalBody cards>
              <BuildCommands build={b} />
            </RecordModalBody>
          </TabsContent>
        )}

        {sidecarsCount > 0 && (
          <TabsContent value="sidecars" className="flex min-h-0 flex-col">
            <RecordModalBody cards>
              <BuildSidecars build={b} canWrite={canWrite} />
            </RecordModalBody>
          </TabsContent>
        )}

        <TabsContent value="json" className="flex min-h-0 flex-col px-4 py-4">
          <BuildJsonTab build={b} view={jsonView} onViewChange={setJsonView} />
        </TabsContent>

        <TabsContent value="pipeline" className="flex min-h-0 flex-col">
          {/* The modal's full width: a long pipeline fits on one line instead of scrolling. */}
          <RecordModalBody cards>
            <BuildRun build={b} />
          </RecordModalBody>
        </TabsContent>

        {hasTargets && (
          // Padded as the JSON tab is, and no scrolling body: the table
          // scrolls itself, filling the tab's height.
          <TabsContent value="targets" className="flex min-h-0 flex-col px-4 py-4">
            <BuildTargets operationId={b.operationId} buildId={b.id} connections={bindConnections} canWrite={canWrite} />
          </TabsContent>
        )}

        {!isBundle && (
          <TabsContent value="sessions" className="flex min-h-0 flex-col px-4 py-4">
            <BuildSessions
              build={b}
              canWrite={canWrite}
              activeCount={activeSessionsCount}
              archivedCount={archivedSessionsCount}
              onAllowNewSessions={() => void toggleAllowNewSessions(true)}
            />
          </TabsContent>
        )}
      </Tabs>

      <DeleteArtifactDialog build={deleting ? b : null} onClose={() => setDeleting(false)} />
      <DeleteBuildDialog build={deletingBuild ? b : null} onClose={() => setDeletingBuild(false)} onDeleted={close} />
      <EditDescriptionDialog build={editingDescription ? b : null} onClose={() => setEditingDescription(false)} />
      {sendingToDist && artifact && (
        <Suspense fallback={null}>
          <LazySendToDistributionDialog
            builds={[{ id: b.id, operationId: b.operationId, description: b.description, artifact }]}
            onClose={() => setSendingToDist(false)}
          />
        </Suspense>
      )}
      {runningRecipe !== null && (
        <Suspense fallback={null}>
          <LazyRunRecipeDialog
            request={runningRecipe}
            onClose={() => setRunningRecipe(null)}
            onStarted={(bundleBuildId) => open({ kind: "build", id: bundleBuildId })}
          />
        </Suspense>
      )}
    </>
  )
}

/**
 * Under the build's title: its factory, target and platform, its state, and
 * how long it took and when it ended (counting while it runs).
 */
function BuildHeadline({ build: b }: { build: Build }) {
  const kinds = useFactoryKinds()
  const now = useNow()
  const target = factoryKindsByName(kinds.data?.factoryKinds ?? [])
    .get(b.moduleName)
    ?.targets.find((t) => t.id === b.target)
  const running = isUnfinished(b.state)
  // Nothing to time while it waits in the queue.
  const elapsed = b.startedAt || !running ? formatElapsed(buildElapsed(b, now)) : null
  return (
    <div className="flex min-w-0 items-baseline gap-2 text-sm text-muted-foreground">
      {b.kind === "bundle" && (
        <Badge variant="secondary" className="shrink-0 font-mono text-[11px]">
          bundle
        </Badge>
      )}
      {b.recipeSnapshot && (
        <Badge
          variant="outline"
          className="shrink-0 font-mono text-[11px]"
          title={b.recipeSnapshot.recipeName ? `Recipe: ${b.recipeSnapshot.recipeName}` : "Produced by a build recipe"}
        >
          recipe{b.recipeSnapshot.recipeName ? ` · ${b.recipeSnapshot.recipeName}` : ""}
        </Badge>
      )}
      <span className="truncate">
        <span className="font-mono">{b.moduleName}</span> factory · {target?.label ?? b.target} · {platformLabel(b.platform)}
      </span>
      <BuildStateBadge build={b} />
      {(elapsed || b.finishedAt) && (
        <span className="shrink-0 tabular-nums">
          {elapsed && (running ? `${elapsed} so far` : `took ${elapsed}`)}
          {b.finishedAt && ` · ${formatAbsolute(b.finishedAt)}`}
        </span>
      )}
    </div>
  )
}

function DeleteArtifactDialog({ build, onClose }: { build: Build | null; onClose: () => void }) {
  const del = useDeleteBuildArtifact()
  const [error, setError] = useState<string | null>(null)

  async function confirm() {
    if (!build) return
    setError(null)
    try {
      await del.mutateAsync(build.id)
      toast.success("Artifact deleted")
      onClose()
    } catch (err) {
      setError(errorMessage(err, "Failed to delete the artifact"))
    }
  }

  return (
    <Dialog
      open={build !== null}
      onOpenChange={(o) => {
        if (!o && !del.isPending) {
          setError(null)
          onClose()
        }
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Delete the artifact?</DialogTitle>
          <DialogDescription>
            {build?.kind === "bundle"
              ? "Its bytes are removed and cannot be downloaded or bundled again; the bundle build record stays."
              : "Its bytes are removed and cannot be downloaded again; the build record and the minion stay. A minion already deployed keeps working."}
          </DialogDescription>
        </DialogHeader>
        {error && <ErrorBanner>{error}</ErrorBanner>}
        <DialogFooter>
          <Button variant="outline" onClick={onClose} disabled={del.isPending}>
            Cancel
          </Button>
          <Button variant="destructive" onClick={confirm} disabled={del.isPending}>
            {del.isPending ? "Deleting..." : "Delete"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
