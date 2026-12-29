import { NetworkIcon, PlusIcon, TableIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { SearchInput } from "@/components/ui/search-input"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  useInfiniteHosts,
  useHostChangedSubscription,
} from "@/graphql/hooks/hosts"
import { useHostStore, type HostView } from "@/stores/hosts"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { HostsTable } from "@/components/findings/hosts-table"
import { TopologyView } from "@/components/findings/topology/topology-view"
import { HostFormDialog } from "@/components/findings/host-form-dialog"
import { DeleteHostDialog } from "@/components/findings/delete-host-dialog"

interface HostsTabProps {
  operationId: string
}

// Hosts are scoped-only — a cross-operation view would collide because
// different target networks reuse the same private IP ranges — so unlike
// HashesTab there is no scoped/global split and the tab takes the operation
// id directly. The toolbar is inlined too: with search as the only filter
// (no tags/statuses on hosts) a separate toolbar component would be a shell.
//
// Two views share this tab: the CRUD table and a derived network topology.
// Both keep the form/delete dialogs mounted so clicking a host node in the
// topology opens the same edit dialog as a table row.
export function HostsTab({ operationId }: HostsTabProps) {
  useHostChangedSubscription(operationId)

  const filters = useHostStore((s) => s.filters)
  const setSearch = useHostStore((s) => s.setSearch)
  const sort = useHostStore((s) => s.sort)
  const setSort = useHostStore((s) => s.setSort)
  const openCreate = useHostStore((s) => s.openCreateDialog)
  const view = useHostStore((s) => s.view)
  const setView = useHostStore((s) => s.setView)

  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage } =
    useInfiniteHosts({
      operationId,
      search: filters.search.trim() || null,
      sortBy: sort.field,
      sortDirection: sort.direction,
    })

  const hosts = useConnectionNodes(data, (p) => p.hosts)

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2">
      <div className="flex flex-wrap items-center gap-2">
        <Tabs value={view} onValueChange={(v) => setView(v as HostView)} className="gap-0">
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
            placeholder="Search hostname, OS, or address..."
            className="relative w-full max-w-md"
          />
        )}
        <div className="ms-auto">
          <Button onClick={openCreate}>
            <PlusIcon className="size-4" />
            Add host
          </Button>
        </div>
      </div>

      {view === "table" ? (
        <HostsTable
          hosts={hosts}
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

      <HostFormDialog operationId={operationId} />
      <DeleteHostDialog />
    </div>
  )
}
