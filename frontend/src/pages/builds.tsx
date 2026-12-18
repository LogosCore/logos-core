import { useEffect, useMemo, useState } from "react"
import { ChevronDownIcon, HammerIcon, PlusIcon } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { SearchInput } from "@/components/ui/search-input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useScopedOperation } from "@/hooks/use-scoped-operation"
import {
  useBuildChangedSubscription,
  useFactoryIcons,
  useFactoryKinds,
  useInfiniteBuilds,
  useSetBuildAllowNewSessions,
} from "@/graphql/hooks/builds"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useBuildStore, type BuildKindFilter } from "@/stores/builds"
import { GettingStartedPanel } from "@/components/onboarding/getting-started-panel"
import { useCanBuild } from "@/components/builds/build-access"
import { BuildsTable } from "@/components/builds/builds-table"
import { DeleteBuildDialog, type DeletableBuild } from "@/components/builds/delete-build-dialog"
import { EditDescriptionDialog, type DescribedBuild } from "@/components/builds/edit-description-dialog"
import { DeleteBuildsBar } from "@/components/builds/delete-builds-bar"
import { SendToDistributionDialog, type SendableBuild } from "@/components/builds/send-to-distribution-dialog"
import {
  emptySelection,
  selectedIds,
  selectionIn,
  selectLoaded,
  toggleSelected,
  type SessionSelection,
} from "@/components/minion-sessions/session-selection"
import { KindName } from "@/components/modules/module-icon"
import { factoryKindsByName, STATE_LABEL, type FactoryKind } from "@/components/builds/build-values"
import type { BuildState } from "@/graphql/gql/graphql"

/**
 * Minion builds of the scoped operation, live while builds run: each asks a
 * factory for one minion. An earlier build is the template for the next one
 * ("Build again" on its page).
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
  const setAllowNewSessions = useSetBuildAllowNewSessions()
  const { canWrite } = useCanBuild(operationId)
  const kindsQuery = useFactoryKinds()
  const kindsMap = useMemo(() => factoryKindsByName(kindsQuery.data?.factoryKinds ?? []), [kindsQuery.data])
  const kinds = useMemo(() => [...kindsMap.values()], [kindsMap])
  const icons = useFactoryIcons()
  // The server searches and filters (see the builds query).
  const search = useBuildStore((s) => s.search)
  const setSearch = useBuildStore((s) => s.setSearch)
  const stateFilter = useBuildStore((s) => s.stateFilter)
  const setStateFilter = useBuildStore((s) => s.setStateFilter)
  const factoryFilter = useBuildStore((s) => s.factoryFilter)
  const setFactoryFilter = useBuildStore((s) => s.setFactoryFilter)
  const kindFilter = useBuildStore((s) => s.kindFilter)
  const setKindFilter = useBuildStore((s) => s.setKindFilter)
  const matching = {
    search: search.trim() || null,
    states: stateFilter ? [stateFilter] : null,
    moduleNames: factoryFilter ? [factoryFilter] : null,
    kinds: kindFilter ? [kindFilter] : null,
  }
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage, error } = useInfiniteBuilds({
    operationId,
    ...matching,
  })
  useBuildChangedSubscription(operationId)
  const builds = useConnectionNodes(data, (p) => p.builds)
  const total = data?.pages[0]?.builds.totalCount ?? 0
  const filtered = search.trim() !== "" || stateFilter !== null || factoryFilter !== null || kindFilter !== null

  // The selection for bulk actions (as on Sessions: session-selection.ts),
  // made under this search and these filters: a change to either empties it.
  const scope = JSON.stringify([operationId, matching])
  const [selectionState, setSelection] = useState<SessionSelection>(() => emptySelection(scope))
  const selection = selectionIn(selectionState, scope)
  const order = useMemo(() => builds.map((b) => b.id), [builds])
  const picked = selectedIds(selection, order)
  const selecting = selection.all || picked.length > 0
  // Esc leaves selecting.
  useEffect(() => {
    if (!selecting) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setSelection(emptySelection(scope))
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [selecting, scope])

  return (
    <div className="flex flex-1 flex-col gap-2 p-2">
      {/* Toolbar, as on the other pages: search and filters on the left, actions right. */}
      <div className="flex flex-wrap items-center gap-2">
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
        <Select value={kindFilter ?? "all"} onValueChange={(v) => setKindFilter(v === "all" ? null : (v as BuildKindFilter))}>
          <SelectTrigger className="w-36" aria-label="Kind">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All kinds</SelectItem>
            <SelectItem value="minion">Minions</SelectItem>
            <SelectItem value="bundle">Bundles</SelectItem>
          </SelectContent>
        </Select>
        <Select value={factoryFilter ?? "all"} onValueChange={(v) => setFactoryFilter(v === "all" ? null : v)}>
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
            <NewBuildButton kinds={kinds} onPick={(k) => modals.open({ kind: "new-build", factory: k, from: null })} />
          </div>
        )}
      </div>
      {error ? (
        <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error.message}</div>
      ) : (
        <BuildsTable
          builds={builds}
          icons={icons}
          allKinds={kindsMap}
          isLoading={isLoading || kindsQuery.isLoading}
          isFetchingNextPage={isFetchingNextPage}
          hasNextPage={hasNextPage}
          fetchNextPage={fetchNextPage}
          canWrite={canWrite}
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
                  A build asks a factory for one minion: pick what to build and the connections it reaches its
                  channels through, and the factory builds it. Each build is a new minion with its own identity;
                  "Build again" on a build starts the next one from its settings.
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
      )}
      <DeleteBuildDialog build={deleting} onClose={() => setDeleting(null)} />
      <EditDescriptionDialog build={editing} onClose={() => setEditing(null)} />
      <SendToDistributionDialog
        builds={sendingToDist?.builds ?? null}
        onClose={() => setSendingToDist(null)}
        onSent={() => {
          if (sendingToDist?.clearSelection) {
            setSelection(emptySelection(scope))
          }
        }}
      />
    </div>
  )
}

/**
 * The factory kind to build with: straight to the form with one kind, a menu
 * with several. A build needs a running instance of the kind.
 */
function NewBuildButton({ kinds, onPick }: { kinds: FactoryKind[]; onPick: (kind: string) => void }) {
  if (kinds.length === 0) {
    return (
      <Button disabled title="No factory has declared what it builds yet">
        <PlusIcon />
        New build
      </Button>
    )
  }
  if (kinds.length === 1) {
    const k = kinds[0]
    return (
      <Button
        onClick={() => onPick(k.name)}
        disabled={k.instanceList.length === 0}
        title={k.instanceList.length > 0 ? undefined : `No "${k.name}" factory is running`}
      >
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
      <DropdownMenuContent align="end">
        {kinds.map((k) => (
          <DropdownMenuItem key={k.name} onClick={() => onPick(k.name)} disabled={k.instanceList.length === 0}>
            <KindName type="factory" name={k.name} icon={k.icon} />
            {k.instanceList.length === 0 && <span className="ml-2 text-xs text-muted-foreground">not running</span>}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
