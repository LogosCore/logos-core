import { PlusIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { SearchInput } from "@/components/ui/search-input"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Permissions } from "@/constants/permissions"
import { useAuthStore } from "@/stores/auth"
import { useOperationStore, type OperationScopeFilter } from "@/stores/operations"

export function OperationsToolbar({ totalCount }: { totalCount?: number }) {
  const hasPermission = useAuthStore((s) => s.hasPermission)
  const isAppAdmin = hasPermission(Permissions.OPERATION_DELETE)
  const canCreate = hasPermission(Permissions.OPERATION_CREATE)

  const search = useOperationStore((s) => s.search)
  const setSearch = useOperationStore((s) => s.setSearch)
  const scopeFilter = useOperationStore((s) => s.scopeFilter)
  const setScopeFilter = useOperationStore((s) => s.setScopeFilter)
  const openCreateDialog = useOperationStore((s) => s.openCreateDialog)

  return (
    <div className="flex flex-wrap items-center gap-2">
      {isAppAdmin && (
        <Tabs
          value={scopeFilter}
          onValueChange={(v) => setScopeFilter(v as OperationScopeFilter)}
          className="gap-0"
        >
          <TabsList aria-label="Operations membership filter">
            <TabsTrigger value="all">All</TabsTrigger>
            <TabsTrigger value="mine">Mine</TabsTrigger>
          </TabsList>
        </Tabs>
      )}
      <SearchInput
        value={search}
        onValueChange={setSearch}
        placeholder="Search operations..."
      />
      {totalCount !== undefined && (
        <span className="px-1 text-xs text-muted-foreground tabular-nums">
          {totalCount.toLocaleString("en-US")}{" "}
          {totalCount === 1 ? "operation" : "operations"}
        </span>
      )}
      {canCreate && (
        <Button className="ml-auto" onClick={openCreateDialog}>
          <PlusIcon className="size-4" />
          Create Operation
        </Button>
      )}
    </div>
  )
}
