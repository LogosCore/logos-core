import { PlusIcon, SwordsIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ErrorBanner } from "@/components/ui/error-banner"
import { CreateOperationDialog } from "@/components/operations/create-operation-dialog"
import { DeleteOperationDialog } from "@/components/operations/delete-operation-dialog"
import { EditOperationDialog } from "@/components/operations/edit-operation-dialog"
import { MembersDialog } from "@/components/operations/members-dialog"
import { OperationsTable } from "@/components/operations/operations-table"
import { OperationsToolbar } from "@/components/operations/operations-toolbar"
import { Permissions } from "@/constants/permissions"
import { useInfiniteOperations } from "@/graphql/hooks/operations"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { useAuthStore } from "@/stores/auth"
import { useOperationStore } from "@/stores/operations"

export function OperationsPage() {
  usePageMetadata({
    title: "Operations",
    icon: { kind: "lucide", component: SwordsIcon },
  })

  // Live operation and membership updates are subscribed in AppLayout, which
  // invalidates the list this table reads.

  const hasPermission = useAuthStore((s) => s.hasPermission)
  const isAppAdmin = hasPermission(Permissions.OPERATION_DELETE)
  const canCreate = hasPermission(Permissions.OPERATION_CREATE)

  const search = useOperationStore((s) => s.search)
  const scopeFilter = useOperationStore((s) => s.scopeFilter)
  const sort = useOperationStore((s) => s.sort)
  const setSort = useOperationStore((s) => s.setSort)
  const openCreateDialog = useOperationStore((s) => s.openCreateDialog)

  const trimmedSearch = search.trim()
  const memberOnly = isAppAdmin && scopeFilter === "mine"
  const {
    data,
    isLoading,
    isFetchingNextPage,
    hasNextPage,
    fetchNextPage,
    error,
  } = useInfiniteOperations({
    search: trimmedSearch || null,
    sortBy: sort.field,
    sortDirection: sort.direction,
    member: memberOnly ? true : null,
  })

  const operations = useConnectionNodes(data, (p) => p.operations)
  const totalCount = data?.pages[0]?.operations.totalCount
  const filtered = trimmedSearch !== "" || memberOnly

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2 p-2">
      <OperationsToolbar totalCount={totalCount} />
      {error ? (
        <ErrorBanner>{error.message}</ErrorBanner>
      ) : (
        <OperationsTable
          operations={operations}
          isLoading={isLoading}
          isFetchingNextPage={isFetchingNextPage}
          hasNextPage={hasNextPage}
          fetchNextPage={fetchNextPage}
          sort={sort}
          onSortChange={setSort}
          emptyState={
            !filtered ? (
              <>
                <SwordsIcon className="size-8 opacity-50" />
                <p className="text-sm">No operations yet.</p>
                <p className="max-w-md text-center text-xs">
                  {canCreate
                    ? "An operation groups an engagement's sessions, tasks, findings, builds, distributions, and wiki together."
                    : "You are not a member of any operation yet. Ask an operation admin to add your account."}
                </p>
                {canCreate && (
                  <Button
                    variant="outline"
                    size="sm"
                    className="mt-1"
                    onClick={openCreateDialog}
                  >
                    <PlusIcon className="size-3.5" />
                    Create first operation
                  </Button>
                )}
              </>
            ) : memberOnly && trimmedSearch === "" ? (
              <>
                <SwordsIcon className="size-8 opacity-50" />
                <p className="text-sm">You are not a member of any operation.</p>
                <p className="max-w-md text-center text-xs">
                  Switch to All to see every operation on this server, or join one as Admin from its menu.
                </p>
              </>
            ) : (
              <p className="text-sm">No operations match the search.</p>
            )
          }
        />
      )}
      <CreateOperationDialog />
      <EditOperationDialog />
      <DeleteOperationDialog />
      <MembersDialog />
    </div>
  )
}
