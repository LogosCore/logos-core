import { NetworkIcon, PlusIcon, TableIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { SearchInput } from "@/components/ui/search-input"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  useInfiniteMachines,
  useMachineChangedSubscription,
} from "@/graphql/hooks/machines"
import { useMachineStore, type MachineView } from "@/stores/machines"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { MachinesTable } from "@/components/findings/machines-table"
import { TopologyView } from "@/components/findings/topology/topology-view"

interface MachinesTabProps {
  operationId: string
}

// Machines are scoped-only — a cross-operation view would collide because
// different target networks reuse the same private IP ranges — so unlike
// HashesTab there is no scoped/global split and the tab takes the operation
// id directly. The toolbar is inlined too: with search as the only filter
// (no tags/statuses on machines) a separate toolbar component would be a shell.
//
// Two views share this tab: the CRUD table and a derived network topology.
// Both keep the form/delete dialogs mounted so clicking a machine node in the
// topology opens the same edit dialog as a table row.
export function MachinesTab({ operationId }: MachinesTabProps) {
  useMachineChangedSubscription(operationId)

  const filters = useMachineStore((s) => s.filters)
  const setSearch = useMachineStore((s) => s.setSearch)
  const sort = useMachineStore((s) => s.sort)
  const setSort = useMachineStore((s) => s.setSort)
  const openCreate = useMachineStore((s) => s.openCreateDialog)
  const view = useMachineStore((s) => s.view)
  const setView = useMachineStore((s) => s.setView)

  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage } =
    useInfiniteMachines({
      operationId,
      search: filters.search.trim() || null,
      sortBy: sort.field,
      sortDirection: sort.direction,
    })

  const machines = useConnectionNodes(data, (p) => p.machines)

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2">
      <div className="flex flex-wrap items-center gap-2">
        <Tabs value={view} onValueChange={(v) => setView(v as MachineView)} className="gap-0">
          <TabsList>
            <TabsTrigger value="table">
              <TableIcon className="size-3.5" />
              Table
            </TabsTrigger>
            <TabsTrigger value="topology">
              <NetworkIcon className="size-3.5" />
              Topology
            </TabsTrigger>
          </TabsList>
        </Tabs>
        {/* Search filters the table; the topology always derives from the whole
            operation (a filtered subset would produce false phantom nodes). */}
        {view === "table" && (
          <SearchInput
            value={filters.search}
            onValueChange={setSearch}
            placeholder="Search hostname, machine ID, OS, address, or user..."
            className="relative w-full max-w-md"
          />
        )}
        <div className="ms-auto">
          <Button onClick={openCreate}>
            <PlusIcon className="size-4" />
            Add machine
          </Button>
        </div>
      </div>

      {view === "table" ? (
        <MachinesTable
          machines={machines}
          isLoading={isLoading}
          isFetchingNextPage={isFetchingNextPage}
          hasNextPage={hasNextPage}
          fetchNextPage={fetchNextPage}
          sort={sort}
          onSortChange={setSort}
          hasActiveSearch={filters.search.trim().length > 0}
        />
      ) : (
        <TopologyView operationId={operationId} />
      )}
    </div>
  )
}
