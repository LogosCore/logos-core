import {
  useInfiniteAdminSessions,
  useSessionChangedSubscription,
} from "@/graphql/hooks/sessions"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { AdminSessionsTable } from "./admin-sessions-table"
import { RevokeSessionDialog } from "./revoke-session-dialog"

interface AdminSessionsViewProps {
  search: string
  activeOnly: boolean
}

export function AdminSessionsView({ search, activeOnly }: AdminSessionsViewProps) {
  const {
    data,
    isLoading,
    isError,
    error,
    isFetchingNextPage,
    hasNextPage,
    fetchNextPage,
  } = useInfiniteAdminSessions({
    search: search || null,
    activeOnly,
  })

  // Subscribe to real-time session changes
  useSessionChangedSubscription(null)

  const sessions = useConnectionNodes(data, (p) => p.sessions)

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2">
      {isError && (
        <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">
          {error instanceof Error ? error.message : "Failed to load sessions"}
        </div>
      )}
      <AdminSessionsTable
        sessions={sessions}
        isLoading={isLoading}
        isFetchingNextPage={isFetchingNextPage}
        hasNextPage={hasNextPage}
        fetchNextPage={fetchNextPage}
      />
      <RevokeSessionDialog />
    </div>
  )
}
