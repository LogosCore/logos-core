import type { ReactNode } from "react"
import { BanIcon, CircleCheckIcon, DownloadIcon, ExternalLinkIcon, ListChecksIcon, PackageIcon, PencilIcon, PinIcon, RotateCcwIcon, Trash2Icon, TruckIcon, WorkflowIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Checkbox } from "@/components/ui/checkbox"
import {
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuSub,
  ContextMenuSubContent,
  ContextMenuSubTrigger,
} from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import type { BuildFieldsFragment, BuildRecipeFieldsFragment } from "@/graphql/gql/graphql"
import { isUnfinished } from "@/graphql/hooks/builds"
import { useNow } from "@/hooks/use-now"
import { useRecordModals } from "@/hooks/use-record-modals"
import { artifactUrl } from "@/lib/build-file-upload"
import { ModuleIcon, ModuleIconCell } from "@/components/modules/module-icon"
import { cn } from "@/lib/utils"
import { PipelineDots } from "./build-pipeline"
import { compatibleBundleTargets, currentStage, platformLabel, type FactoryKind } from "./build-values"
import {
  compatibleRecipesForBuild,
  runInitFromBuildSnapshot,
  runInitFromBundleWithRecipe,
  type RecipeRunInit,
} from "./recipe-values"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"

const GRID_COLS =
  "grid-cols-[minmax(0,1.3fr)_minmax(0,1.6fr)_minmax(0,1fr)_minmax(0,0.8fr)_minmax(0,0.8fr)_minmax(0,1fr)_48px]"
// While selecting: a checkbox column first (written out whole: Tailwind
// reads class names as they are in the source).
const GRID_COLS_SELECTING =
  "grid-cols-[16px_minmax(0,1.3fr)_minmax(0,1.6fr)_minmax(0,1fr)_minmax(0,0.8fr)_minmax(0,0.8fr)_minmax(0,1fr)_48px]"

/** The table's side of the page's selection for bulk actions. */
export interface BuildsTableSelection {
  /** Rows are being picked: a click picks one (shift: a range). */
  selecting: boolean
  picked: ReadonlySet<string>
  /** Every loaded row picked (or all matching). */
  allPicked: boolean
  onToggle: (id: string, shift: boolean) => void
  /** The header checkbox: every loaded row, or none. */
  onToggleAll: (on: boolean) => void
}

/**
 * An operation's builds, newest first. A row opens the build; its menu
 * (right-click, or ⋯) also downloads the artifact and starts a new build from
 * the same settings, as the build's page does, edits its description and
 * deletes the build. Select
 * there starts picking rows for bulk actions (selection, the page's).
 */
export function BuildsTable({
  builds,
  icons,
  allKinds,
  recipes = [],
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  canWrite,
  onRunRecipe,
  onSendToDistribution,
  onEditDescription,
  onToggleAllowNewSessions,
  onDelete,
  selection,
  emptyState,
}: {
  builds: BuildFieldsFragment[]
  icons: ReadonlyMap<string, ModuleIconSvgs>
  allKinds?: ReadonlyMap<string, FactoryKind>
  recipes?: readonly BuildRecipeFieldsFragment[]
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  canWrite: boolean
  onRunRecipe?: (req: RecipeRunInit) => void
  onSendToDistribution?: (build: BuildFieldsFragment) => void
  onEditDescription: (build: BuildFieldsFragment) => void
  onToggleAllowNewSessions: (build: BuildFieldsFragment, allow: boolean) => void
  onDelete: (build: BuildFieldsFragment) => void
  selection: BuildsTableSelection
  emptyState: ReactNode
}) {
  const modals = useRecordModals()
  const open = (b: BuildFieldsFragment) => modals.open({ kind: "build", id: b.id })
  const again = (b: BuildFieldsFragment) => {
    const snapRun = onRunRecipe ? runInitFromBuildSnapshot(b, allKinds) : null
    if (snapRun && onRunRecipe) {
      onRunRecipe(snapRun)
      return
    }
    modals.open({ kind: "new-build", factory: b.moduleName, from: b.id })
  }
  const download = (b: BuildFieldsFragment) => {
    const a = document.createElement("a")
    a.href = artifactUrl(b.id)
    a.download = b.artifact?.filename ?? ""
    a.click()
  }

  const { selecting, picked } = selection
  const cols = selecting ? GRID_COLS_SELECTING : GRID_COLS

  return (
    <VirtualizedDataTable
      items={builds}
      isLoading={isLoading}
      isFetchingNextPage={isFetchingNextPage}
      hasNextPage={hasNextPage}
      fetchNextPage={fetchNextPage}
      gridCols={cols}
      entityNoun="builds"
      header={
        <>
          {selecting && (
            <Checkbox
              aria-label="Select every loaded build"
              className="self-center"
              checked={selection.allPicked}
              indeterminate={!selection.allPicked && picked.size > 0}
              onCheckedChange={(on) => selection.onToggleAll(on)}
            />
          )}
          <div>Factory</div>
          <div>Description</div>
          <div>Pipeline</div>
          <div>Target</div>
          <div>Platform</div>
          <div>Date</div>
          <div />
        </>
      }
      emptyState={emptyState}
      renderRow={(b) => {
        const at = currentStage(b.stages)
        const isBundle = b.kind === "bundle"
        const bundleOptions =
          canWrite && allKinds && b.artifact && !b.artifact.deleted ? compatibleBundleTargets(b, allKinds) : []
        const recipeOptions =
          canWrite && onRunRecipe && allKinds && b.artifact && !b.artifact.deleted && recipes.length > 0
            ? compatibleRecipesForBuild(b, recipes, allKinds)
            : []
        return (
          <ContextMenuRow
            gridCols={cols}
            // While selecting, a click picks the row (shift: a range).
            onOpen={selecting ? (e) => selection.onToggle(b.id, e.shiftKey) : () => open(b)}
            className={cn(picked.has(b.id) && "bg-muted/60")}
            menuLabel="Build actions"
            menu={
              <>
                <ContextMenuItem onClick={() => open(b)}>
                  <ExternalLinkIcon className="size-4" />
                  Open
                </ContextMenuItem>
                {canWrite && (
                  <ContextMenuItem onClick={() => selection.onToggle(b.id, false)}>
                    <ListChecksIcon className="size-4" />
                    {picked.has(b.id) ? "Unselect" : "Select"}
                  </ContextMenuItem>
                )}
                {canWrite && b.artifact && !b.artifact.deleted && (
                  <ContextMenuItem onClick={() => download(b)}>
                    <DownloadIcon className="size-4" />
                    Download artifact
                  </ContextMenuItem>
                )}
                {canWrite && onSendToDistribution && b.artifact && !b.artifact.deleted && (
                  <ContextMenuItem onClick={() => onSendToDistribution(b)}>
                    <TruckIcon className="size-4" />
                    Send to distribution…
                  </ContextMenuItem>
                )}
                {bundleOptions.length === 1 && (
                  <ContextMenuItem
                    onClick={() =>
                      modals.open({
                        kind: "new-build",
                        factory: bundleOptions[0].factory.name,
                        from: null,
                        bundle: b.id,
                        target: bundleOptions[0].target.id,
                      })
                    }
                  >
                    <PackageIcon className="size-4" />
                    Bundle ({bundleOptions[0].factory.name} · {bundleOptions[0].target.label})
                  </ContextMenuItem>
                )}
                {bundleOptions.length > 1 && (
                  <ContextMenuSub>
                    <ContextMenuSubTrigger>
                      <PackageIcon className="size-4" />
                      Bundle
                    </ContextMenuSubTrigger>
                    <ContextMenuSubContent className="max-h-[min(18rem,var(--available-height))] w-max min-w-56 max-w-80 overflow-x-hidden overflow-y-auto">
                      {bundleOptions.map((opt) => (
                        <ContextMenuItem
                          key={`${opt.factory.name}:${opt.target.id}`}
                          onClick={() =>
                            modals.open({
                              kind: "new-build",
                              factory: opt.factory.name,
                              from: null,
                              bundle: b.id,
                              target: opt.target.id,
                            })
                          }
                        >
                          <ModuleIcon type="factory" icon={opt.factory.icon} className="size-4" />
                          <span className="truncate">
                            <span className="font-mono">{opt.factory.name}</span> · {opt.target.label}
                          </span>
                          <span className="ml-auto pl-3 font-mono text-xs text-muted-foreground">{opt.target.format}</span>
                        </ContextMenuItem>
                      ))}
                    </ContextMenuSubContent>
                  </ContextMenuSub>
                )}
                {recipeOptions.length === 1 && onRunRecipe && (
                  <ContextMenuItem
                    onClick={() => onRunRecipe(runInitFromBundleWithRecipe(b.operationId, b, recipeOptions[0]))}
                  >
                    <WorkflowIcon className="size-4" />
                    Bundle with recipe ({recipeOptions[0].recipe.name})
                  </ContextMenuItem>
                )}
                {recipeOptions.length > 1 && onRunRecipe && (
                  <ContextMenuSub>
                    <ContextMenuSubTrigger>
                      <WorkflowIcon className="size-4" />
                      Bundle with recipe
                    </ContextMenuSubTrigger>
                    <ContextMenuSubContent className="max-h-[min(18rem,var(--available-height))] w-max min-w-56 max-w-80 overflow-x-hidden overflow-y-auto">
                      {recipeOptions.map((opt) => (
                        <ContextMenuItem
                          key={opt.recipe.id}
                          onClick={() => onRunRecipe(runInitFromBundleWithRecipe(b.operationId, b, opt))}
                        >
                          <WorkflowIcon className="size-4" />
                          <span className="truncate">{opt.recipe.name}</span>
                        </ContextMenuItem>
                      ))}
                    </ContextMenuSubContent>
                  </ContextMenuSub>
                )}
                {canWrite && !isUnfinished(b.state) && (
                  <ContextMenuItem onClick={() => again(b)}>
                    <RotateCcwIcon className="size-4" />
                    Build again
                  </ContextMenuItem>
                )}
                {canWrite && (
                  <ContextMenuItem onClick={() => onEditDescription(b)}>
                    <PencilIcon className="size-4" />
                    Edit description…
                  </ContextMenuItem>
                )}
                {canWrite && !isBundle && (
                  <ContextMenuItem onClick={() => onToggleAllowNewSessions(b, !b.allowNewSessions)}>
                    {b.allowNewSessions ? <BanIcon className="size-4" /> : <CircleCheckIcon className="size-4" />}
                    {b.allowNewSessions ? "Disable new sessions" : "Allow new sessions"}
                  </ContextMenuItem>
                )}
                {canWrite && (
                  <>
                    <ContextMenuSeparator />
                    <ContextMenuItem variant="destructive" onClick={() => onDelete(b)}>
                      <Trash2Icon className="size-4" />
                      Delete
                    </ContextMenuItem>
                  </>
                )}
              </>
            }
          >
            {(menuButton) => (
              <>
                {selecting && (
                  <Checkbox
                    aria-label={`Select build ${b.id}`}
                    className="pointer-events-none self-center bg-background"
                    checked={picked.has(b.id)}
                    tabIndex={-1}
                  />
                )}
                <ModuleIconCell
                  type="factory"
                  icon={icons.get(b.moduleName)}
                  title={
                    <>
                      <span className="truncate font-mono font-medium">{b.moduleName}</span>
                      {b.persistedSession && (
                        <span
                          className="ml-1.5 shrink-0 self-center text-muted-foreground"
                          title="Persists a session: its minions come back to it when they restart"
                        >
                          <PinIcon className="size-3" aria-label="Persists a session" />
                        </span>
                      )}
                      {!isBundle && !b.allowNewSessions && (
                        <span
                          className="ml-1.5 shrink-0 self-center text-amber-600 dark:text-amber-400"
                          title="New sessions turned off: deployed minions cannot open new sessions"
                        >
                          <BanIcon className="size-3" aria-label="New sessions turned off" />
                        </span>
                      )}
                    </>
                  }
                  subtitle={<span className="font-mono">{b.id}</span>}
                  subtitleTitle="Build id"
                />
                <div className="truncate text-sm" title={b.description || undefined}>
                  {b.description || <span className="text-muted-foreground">—</span>}
                </div>
                <div className="flex min-w-0 flex-col gap-0.5">
                  <LivePipelineDots buildId={b.id} stages={b.stages} />
                  {/* Where the build is, or where it stopped and why. */}
                  {(at || b.error) && (
                    <span
                      className={cn("truncate text-xs", b.error || at?.state === "FAILED" ? "text-destructive" : "text-muted-foreground")}
                      title={b.error ? `${b.error.code}: ${b.error.message}` : undefined}
                    >
                      {[at?.label, b.error && `${b.error.code}: ${b.error.message}`].filter(Boolean).join(" · ")}
                    </span>
                  )}
                </div>
                <div className="flex min-w-0 items-center gap-1.5 truncate font-mono text-sm" title={b.target}>
                  <span className="truncate">{b.target}</span>
                  {isBundle && (
                    <Badge variant="secondary" className="shrink-0 font-mono text-[10px]">
                      bundle
                    </Badge>
                  )}
                  {b.recipeSnapshot && (
                    <Badge
                      variant="outline"
                      className="shrink-0 font-mono text-[10px]"
                      title={b.recipeSnapshot.recipeName ? `Recipe: ${b.recipeSnapshot.recipeName}` : "Produced by a build recipe"}
                    >
                      recipe
                    </Badge>
                  )}
                </div>
                <div className="truncate text-sm">{platformLabel(b.platform)}</div>
                <div className="truncate text-sm text-muted-foreground">
                  <FormattedDateTimeText date={b.createdAt} />
                  {b.createdBy.name && <span> by {b.createdBy.name}</span>}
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

/** A build's pipeline dots, timing a running stage on the shared clock: a tick re-renders them, not the table. */
function LivePipelineDots({ buildId, stages }: { buildId: string; stages: Parameters<typeof PipelineDots>[0]["stages"] }) {
  const now = useNow()
  return <PipelineDots buildId={buildId} stages={stages} now={now} />
}
