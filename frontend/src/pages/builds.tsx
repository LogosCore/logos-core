import { Suspense, lazy, useEffect, useMemo, useRef, useState } from "react"
import { ChevronDownIcon, FileUpIcon, HammerIcon, PlusIcon, WorkflowIcon } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { FilterMultiSelect } from "@/components/ui/filter-multi-select"
import { pickedOffered } from "@/components/ui/filter-multi-select-state"
import { SearchInput } from "@/components/ui/search-input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useScopedOperation } from "@/hooks/use-scoped-operation"
import {
  useBuildChangedSubscription,
  useBuildRecipes,
  useFactoryIcons,
  useFactoryKinds,
  useInfiniteBuilds,
  useSetBuildAllowNewSessions,
} from "@/graphql/hooks/builds"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useAuthStore } from "@/stores/auth"
import { useBuildStore, type BuildKindFilter, type BuildsPageView } from "@/stores/builds"
import { GettingStartedPanel } from "@/components/onboarding/getting-started-panel"
import { useCanBuild } from "@/components/builds/build-access"
import { BuildsTable } from "@/components/builds/builds-table"
import { RecipesTable } from "@/components/builds/recipes-table"
import { RecipeEditorDialog, type RecipeEditorTarget } from "@/components/builds/recipe-editor-dialog"
import { DeleteBuildDialog, type DeletableBuild } from "@/components/builds/delete-build-dialog"
import { EditDescriptionDialog, type DescribedBuild } from "@/components/builds/edit-description-dialog"
import { DeleteBuildsBar } from "@/components/builds/delete-builds-bar"
import type { SendableBuild } from "@/components/builds/send-to-distribution-dialog"

const LazyImportRecipeDialog = lazy(() =>
  import("@/components/builds/import-recipe-dialog").then((m) => ({
    default: m.ImportRecipeDialog,
  })),
)
const LazyRunRecipeDialog = lazy(() =>
  import("@/components/builds/run-recipe-dialog").then((m) => ({
    default: m.RunRecipeDialog,
  })),
)
const LazySendToDistributionDialog = lazy(() =>
  import("@/components/builds/send-to-distribution-dialog").then((m) => ({
    default: m.SendToDistributionDialog,
  })),
)
import {
  emptySelection,
  selectedIds,
  selectionIn,
  selectLoaded,
  toggleSelected,
  type SessionSelection,
} from "@/components/minion-sessions/session-selection"
import { KindName } from "@/components/modules/module-icon"
import {
  buildPlatformFilterOptions,
  buildTargetFilterOptions,
  factoryKindsByName,
  STATE_LABEL,
  type FactoryKind,
} from "@/components/builds/build-values"
import {
  canModifyRecipe,
  draftsFromSavedRecipe,
  runInitFromSavedRecipe,
  type RecipeRunInit,
} from "@/components/builds/recipe-values"
import type { BuildRecipeFieldsFragment, BuildState } from "@/graphql/gql/graphql"

import { ErrorBanner } from "@/components/ui/error-banner"
/**
 * Minion builds and multi-step build recipes of the scoped operation, live
 * while builds run.
 */
export function BuildsPage() {
  const scopedOperation = useScopedOperation()

  usePageMetadata({
    title: scopedOperation ? `Builds · ${scopedOperation.name}` : "Builds",
    icon: { kind: "lucide", component: HammerIcon },
  })

  if (!scopedOperation) return <GettingStartedPanel />
  return <BuildsPageInner operationId={scopedOperation.id} />
}

function BuildsPageInner({ operationId }: { operationId: string }) {
  const modals = useRecordModals()
  const [deleting, setDeleting] = useState<DeletableBuild | null>(null)
  const [editing, setEditing] = useState<DescribedBuild | null>(null)
  const [sendingToDist, setSendingToDist] = useState<{ builds: SendableBuild[]; clearSelection: boolean } | null>(null)
  const [editingRecipe, setEditingRecipe] = useState<RecipeEditorTarget | null>(null)
  const [importingRecipe, setImportingRecipe] = useState(false)
  const [runningRecipe, setRunningRecipe] = useState<RecipeRunInit | null>(null)
  const editorKeyRef = useRef(1)

  const setAllowNewSessions = useSetBuildAllowNewSessions()
  const { canWrite } = useCanBuild(operationId)
  const user = useAuthStore((s) => s.user)
  const kindsQuery = useFactoryKinds()
  const kindsMap = useMemo(() => factoryKindsByName(kindsQuery.data?.factoryKinds ?? []), [kindsQuery.data])
  const kinds = useMemo(() => [...kindsMap.values()], [kindsMap])
  const icons = useFactoryIcons()

  const view = useBuildStore((s) => s.view)
  const setView = useBuildStore((s) => s.setView)
  const search = useBuildStore((s) => s.search)
  const setSearch = useBuildStore((s) => s.setSearch)
  const recipeSearch = useBuildStore((s) => s.recipeSearch)
  const setRecipeSearch = useBuildStore((s) => s.setRecipeSearch)
  const stateFilter = useBuildStore((s) => s.stateFilter)
  const setStateFilter = useBuildStore((s) => s.setStateFilter)
  const factoryFilter = useBuildStore((s) => s.factoryFilter)
  const setFactoryFilter = useBuildStore((s) => s.setFactoryFilter)
  const kindFilter = useBuildStore((s) => s.kindFilter)
  const setKindFilter = useBuildStore((s) => s.setKindFilter)
  const targetFilter = useBuildStore((s) => s.targetFilter)
  const setTargetFilter = useBuildStore((s) => s.setTargetFilter)
  const platformFilter = useBuildStore((s) => s.platformFilter)
  const setPlatformFilter = useBuildStore((s) => s.setPlatformFilter)

  const matching = {
    search: search.trim() || null,
    states: stateFilter ? [stateFilter] : null,
    moduleNames: factoryFilter ? [factoryFilter] : null,
    targets: targetFilter.length > 0 ? targetFilter : null,
    platforms: platformFilter.length > 0 ? platformFilter : null,
    kinds: kindFilter ? [kindFilter] : null,
  }
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage, error } = useInfiniteBuilds({
    operationId,
    ...matching,
  })
  const recipesQuery = useBuildRecipes(view === "recipes" ? recipeSearch : null)
  const allRecipesQuery = useBuildRecipes(null)
  const visibleRecipes = recipesQuery.data?.buildRecipes ?? []
  const allRecipes = allRecipesQuery.data?.buildRecipes ?? []

  useBuildChangedSubscription(operationId)
  const builds = useConnectionNodes(data, (p) => p.builds)
  const total = data?.pages[0]?.builds.totalCount ?? 0
  const filtered =
    search.trim() !== "" ||
    stateFilter !== null ||
    factoryFilter !== null ||
    kindFilter !== null ||
    targetFilter.length > 0 ||
    platformFilter.length > 0

  const targetOptions = useMemo(
    () => buildTargetFilterOptions(kinds, factoryFilter, kindFilter, [...builds.map((b) => b.target), ...targetFilter]),
    [kinds, factoryFilter, kindFilter, builds, targetFilter],
  )
  const platformOptions = useMemo(
    () =>
      buildPlatformFilterOptions(kinds, factoryFilter, kindFilter, targetFilter, [
        ...builds.map((b) => b.platform),
        ...platformFilter,
      ]),
    [kinds, factoryFilter, kindFilter, targetFilter, builds, platformFilter],
  )

  const scope = JSON.stringify([operationId, matching])
  const [selectionState, setSelection] = useState<SessionSelection>(() => emptySelection(scope))
  const selection = selectionIn(selectionState, scope)
  const order = useMemo(() => builds.map((b) => b.id), [builds])
  const picked = selectedIds(selection, order)
  const selecting = selection.all || picked.length > 0

  useEffect(() => {
    if (!selecting) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setSelection(emptySelection(scope))
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [selecting, scope])

  function openNewRecipe() {
    setEditingRecipe({
      id: null,
      openKey: editorKeyRef.current++,
      readOnly: false,
      name: "",
      description: "",
      nodes: [],
      edges: [],
    })
  }

  function openSavedRecipe(rec: BuildRecipeFieldsFragment, forceReadOnly = false) {
    const d = draftsFromSavedRecipe(rec)
    const editable = !forceReadOnly && canWrite && canModifyRecipe(rec, user)
    setEditingRecipe({
      id: rec.id,
      openKey: editorKeyRef.current++,
      readOnly: !editable,
      name: d.name,
      description: d.description,
      nodes: d.nodes,
      edges: d.edges,
    })
  }

  function openDuplicateRecipe(rec: BuildRecipeFieldsFragment) {
    const d = draftsFromSavedRecipe(rec)
    setEditingRecipe({
      id: null,
      openKey: editorKeyRef.current++,
      readOnly: false,
      name: `${d.name} (copy)`,
      description: d.description,
      nodes: d.nodes,
      edges: d.edges,
    })
  }

  if (editingRecipe) {
    return (
      <div className="flex min-h-0 flex-1 flex-col p-2">
        <RecipeEditorDialog
          target={editingRecipe}
          allKinds={kindsMap}
          icons={icons}
          canSave={!editingRecipe.readOnly && canWrite}
          canRun={canWrite}
          canDuplicate={canWrite}
          onClose={() => setEditingRecipe(null)}
          onDuplicate={(name, description, nodes, edges) =>
            setEditingRecipe({
              id: null,
              openKey: editorKeyRef.current++,
              readOnly: false,
              name: `${name} (copy)`,
              description,
              nodes,
              edges,
            })
          }
          onRunGraph={(graph) => {
            setRunningRecipe({
              operationId,
              graph,
              inlineGraph: true,
            })
          }}
        />
        {runningRecipe !== null && (
          <Suspense fallback={null}>
            <LazyRunRecipeDialog
              request={runningRecipe}
              onClose={() => setRunningRecipe(null)}
              onStarted={(bundleBuildId) => {
                setEditingRecipe(null)
                modals.open({ kind: "build", id: bundleBuildId })
              }}
            />
          </Suspense>
        )}
      </div>
    )
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2 p-2">
      {/* Toolbar: view toggle, search and filters on the left, actions right. */}
      <div className="flex flex-wrap items-center gap-2">
        <ViewSwitch view={view} onChange={setView} recipeCount={allRecipes.length} />

        {view === "builds" ? (
          <>
            <SearchInput value={search} onValueChange={setSearch} placeholder="Search builds..." />
            <Select value={stateFilter ?? "all"} onValueChange={(v) => setStateFilter(v === "all" ? null : (v as BuildState))}>
              <SelectTrigger className="w-40" aria-label="State">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All states</SelectItem>
                {Object.entries(STATE_LABEL).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              value={kindFilter ?? "all"}
              onValueChange={(v) => {
                const nextKind = v === "all" ? null : (v as BuildKindFilter)
                setKindFilter(nextKind)
                if (kinds.length > 0) {
                  const nextTargets = pickedOffered(targetFilter, buildTargetFilterOptions(kinds, factoryFilter, nextKind))
                  setTargetFilter(nextTargets)
                  setPlatformFilter(
                    pickedOffered(platformFilter, buildPlatformFilterOptions(kinds, factoryFilter, nextKind, nextTargets)),
                  )
                }
              }}
            >
              <SelectTrigger className="w-36" aria-label="Kind">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All kinds</SelectItem>
                <SelectItem value="minion">Minions</SelectItem>
                <SelectItem value="bundle">Bundles</SelectItem>
              </SelectContent>
            </Select>
            <Select
              value={factoryFilter ?? "all"}
              onValueChange={(v) => {
                const nextFactory = v === "all" ? null : v
                setFactoryFilter(nextFactory)
                if (kinds.length > 0) {
                  const nextTargets = pickedOffered(targetFilter, buildTargetFilterOptions(kinds, nextFactory, kindFilter))
                  setTargetFilter(nextTargets)
                  setPlatformFilter(
                    pickedOffered(platformFilter, buildPlatformFilterOptions(kinds, nextFactory, kindFilter, nextTargets)),
                  )
                }
              }}
            >
              <SelectTrigger className="w-40" aria-label="Factory">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All factories</SelectItem>
                {kinds.map((k) => (
                  <SelectItem key={k.name} value={k.name}>
                    <KindName type="factory" name={k.name} icon={k.icon} />
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <FilterMultiSelect
              noun={{ one: "target", many: "targets" }}
              options={targetOptions}
              value={targetFilter}
              onChange={(nextTargets) => {
                setTargetFilter(nextTargets)
                if (kinds.length > 0 && nextTargets.length > 0) {
                  setPlatformFilter(
                    pickedOffered(platformFilter, buildPlatformFilterOptions(kinds, factoryFilter, kindFilter, nextTargets)),
                  )
                }
              }}
              loading={kindsQuery.isLoading}
              align="start"
              className="max-w-48"
            />
            <FilterMultiSelect
              noun={{ one: "platform", many: "platforms" }}
              options={platformOptions}
              value={platformFilter}
              onChange={setPlatformFilter}
              loading={kindsQuery.isLoading}
              align="start"
              className="max-w-48"
            />
            {selecting && (() => {
              const pickedSet = new Set(picked)
              const sendable: SendableBuild[] = builds.flatMap((b) =>
                (selection.all || pickedSet.has(b.id)) && b.artifact && !b.artifact.deleted
                  ? [{ id: b.id, operationId: b.operationId, description: b.description, artifact: b.artifact }]
                  : [],
              )
              return (
                <DeleteBuildsBar
                  operationId={operationId}
                  all={selection.all}
                  picked={picked}
                  loaded={order.length}
                  total={total}
                  matching={matching}
                  sendableCount={sendable.length}
                  onSendToDistribution={() => setSendingToDist({ builds: sendable, clearSelection: true })}
                  onSelectAll={() => setSelection({ ...selection, all: true })}
                  onDone={() => setSelection(emptySelection(scope))}
                />
              )
            })()}
            {canWrite && (
              <div className="ml-auto">
                <NewBuildButton
                  kinds={kinds}
                  recipes={allRecipes}
                  onPickFactory={(k) => modals.open({ kind: "new-build", factory: k, from: null })}
                  onPickRecipe={(rec) => setRunningRecipe(runInitFromSavedRecipe(operationId, rec))}
                  onNewRecipe={openNewRecipe}
                />
              </div>
            )}
          </>
        ) : (
          <>
            <SearchInput value={recipeSearch} onValueChange={setRecipeSearch} placeholder="Search recipes..." />
            {canWrite && (
              <div className="ml-auto flex items-center gap-2">
                <Button variant="outline" onClick={() => setImportingRecipe(true)}>
                  <FileUpIcon />
                  Import
                </Button>
                <Button onClick={openNewRecipe}>
                  <PlusIcon />
                  New recipe
                </Button>
              </div>
            )}
          </>
        )}
      </div>

      {view === "builds" ? (
        error ? (
          <ErrorBanner>{error.message}</ErrorBanner>
        ) : (
          <BuildsTable
            builds={builds}
            icons={icons}
            allKinds={kindsMap}
            recipes={allRecipes}
            isLoading={isLoading || kindsQuery.isLoading}
            isFetchingNextPage={isFetchingNextPage}
            hasNextPage={hasNextPage}
            fetchNextPage={fetchNextPage}
            canWrite={canWrite}
            onRunRecipe={setRunningRecipe}
            onSendToDistribution={(b) => {
              if (b.artifact && !b.artifact.deleted) {
                setSendingToDist({
                  builds: [{ id: b.id, operationId: b.operationId, description: b.description, artifact: b.artifact }],
                  clearSelection: false,
                })
              }
            }}
            onEditDescription={setEditing}
            onToggleAllowNewSessions={async (b, allow) => {
              try {
                await setAllowNewSessions.mutateAsync({ id: b.id, allow })
                toast.success(allow ? "New sessions from this build allowed" : "New sessions from this build turned off")
              } catch (err) {
                toast.error("Could not update build", { description: errorMessage(err, "Request failed") })
              }
            }}
            onDelete={setDeleting}
            selection={{
              selecting,
              picked: new Set(picked),
              allPicked: selection.all || (order.length > 0 && picked.length === order.length),
              onToggle: (id, shift) => setSelection(toggleSelected(selection, order, id, shift)),
              onToggleAll: (on) => setSelection(selectLoaded(selection, order, on)),
            }}
            emptyState={
              !filtered ? (
                <>
                  <HammerIcon className="size-8 opacity-50" />
                  <p className="text-sm">No builds in this operation yet.</p>
                  <p className="max-w-md text-center text-xs">
                    A build asks a factory for one minion or runs a multi-step bundle recipe. Each minion build has its
                    own identity; &ldquo;Build again&rdquo; on any build starts the next one from its settings.
                  </p>
                  {kinds.length === 0 && (
                    <p className="max-w-md text-center text-xs">No factory has declared what it builds yet.</p>
                  )}
                </>
              ) : (
                <p className="text-sm">No builds match the search and filters.</p>
              )
            }
          />
        )
      ) : recipesQuery.error ? (
        <ErrorBanner>{recipesQuery.error.message}</ErrorBanner>
      ) : (
        <RecipesTable
          recipes={visibleRecipes}
          allKinds={kindsMap}
          isLoading={recipesQuery.isLoading || kindsQuery.isLoading}
          canRun={canWrite}
          canCreate={canWrite}
          onRun={(rec) => setRunningRecipe(runInitFromSavedRecipe(operationId, rec))}
          onOpen={openSavedRecipe}
          onDuplicate={openDuplicateRecipe}
          emptyState={
            recipeSearch.trim() === "" ? (
              <>
                <WorkflowIcon className="size-8 opacity-50" />
                <p className="text-sm">No build recipes saved yet.</p>
                <p className="max-w-md text-center text-xs">
                  Build an interactive multi-step pipeline — such as compiling a minion, archiving it to ZIP, and
                  packaging it into an ISO or HTML container — and save only the final artifact.
                </p>
                {canWrite && (
                  <div className="mt-1 flex items-center gap-2">
                    <Button variant="outline" size="sm" onClick={() => setImportingRecipe(true)}>
                      <FileUpIcon className="size-3.5" />
                      Import
                    </Button>
                    <Button variant="outline" size="sm" onClick={openNewRecipe}>
                      <PlusIcon className="size-3.5" />
                      Create first recipe
                    </Button>
                  </div>
                )}
              </>
            ) : (
              <p className="text-sm">No recipes match the search.</p>
            )
          }
        />
      )}

      <DeleteBuildDialog build={deleting} onClose={() => setDeleting(null)} />
      <EditDescriptionDialog build={editing} onClose={() => setEditing(null)} />
      {sendingToDist !== null && (
        <Suspense fallback={null}>
          <LazySendToDistributionDialog
            builds={sendingToDist.builds}
            onClose={() => setSendingToDist(null)}
            onSent={() => {
              if (sendingToDist.clearSelection) {
                setSelection(emptySelection(scope))
              }
            }}
          />
        </Suspense>
      )}
      {importingRecipe && (
        <Suspense fallback={null}>
          <LazyImportRecipeDialog
            open={importingRecipe}
            onClose={() => setImportingRecipe(false)}
            allKinds={kindsMap}
            onImported={(imp) =>
              setEditingRecipe({
                id: null,
                openKey: editorKeyRef.current++,
                readOnly: false,
                name: imp.name,
                description: imp.description,
                nodes: imp.nodes,
                edges: imp.edges,
                notes: imp.notes,
              })
            }
          />
        </Suspense>
      )}
      {runningRecipe !== null && (
        <Suspense fallback={null}>
          <LazyRunRecipeDialog
            request={runningRecipe}
            onClose={() => setRunningRecipe(null)}
            onStarted={(bundleBuildId) => {
              modals.open({ kind: "build", id: bundleBuildId })
            }}
          />
        </Suspense>
      )}
    </div>
  )
}

function ViewSwitch({
  view,
  onChange,
  recipeCount,
}: {
  view: BuildsPageView
  onChange: (v: BuildsPageView) => void
  recipeCount: number
}) {
  return (
    <Tabs value={view} onValueChange={(v) => onChange(v as BuildsPageView)} className="gap-0">
      <TabsList aria-label="Builds view">
        <TabsTrigger value="builds">
          <HammerIcon className="size-3.5" />
          Builds
        </TabsTrigger>
        <TabsTrigger value="recipes">
          <WorkflowIcon className="size-3.5" />
          Recipes
          {recipeCount > 0 && (
            <span className="text-muted-foreground tabular-nums">{recipeCount}</span>
          )}
        </TabsTrigger>
      </TabsList>
    </Tabs>
  )
}

function NewBuildButton({
  kinds,
  recipes,
  onPickFactory,
  onPickRecipe,
  onNewRecipe,
}: {
  kinds: FactoryKind[]
  recipes: readonly BuildRecipeFieldsFragment[]
  onPickFactory: (kind: string) => void
  onPickRecipe: (recipe: BuildRecipeFieldsFragment) => void
  onNewRecipe: () => void
}) {
  if (kinds.length === 0 && recipes.length === 0) {
    return (
      <Button disabled title="No factory has declared what it builds yet">
        <PlusIcon />
        New build
      </Button>
    )
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button>
            <PlusIcon />
            New build
            <ChevronDownIcon />
          </Button>
        }
      />
      <DropdownMenuContent align="end" className="w-max min-w-48 max-w-80">
        {kinds.map((k) => (
          <DropdownMenuItem key={k.name} onClick={() => onPickFactory(k.name)} disabled={k.instanceList.length === 0}>
            <KindName type="factory" name={k.name} icon={k.icon} />
            {k.instanceList.length === 0 && <span className="ml-2 text-xs text-muted-foreground">not running</span>}
          </DropdownMenuItem>
        ))}
        <DropdownMenuSeparator />
        {recipes.length > 0 && (
          <DropdownMenuSub>
            <DropdownMenuSubTrigger>
              <WorkflowIcon className="size-4" />
              From recipe
            </DropdownMenuSubTrigger>
            <DropdownMenuSubContent className="max-h-64 w-max min-w-56 max-w-80 overflow-y-auto">
              {recipes.map((rec) => (
                <DropdownMenuItem key={rec.id} onClick={() => onPickRecipe(rec)}>
                  <WorkflowIcon className="size-4" />
                  <span className="truncate">{rec.name}</span>
                </DropdownMenuItem>
              ))}
            </DropdownMenuSubContent>
          </DropdownMenuSub>
        )}
        <DropdownMenuItem onClick={onNewRecipe}>
          <WorkflowIcon className="size-4" />
          New recipe…
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
