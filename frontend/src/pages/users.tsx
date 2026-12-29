import { useState } from "react"
import { MonitorIcon, UsersIcon } from "lucide-react"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useInfiniteUsers, useUserChangedSubscription } from "@/graphql/hooks/users"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useUserStore } from "@/stores/users"
import { useAuthStore } from "@/stores/auth"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { Permissions } from "@/constants/permissions"
import { UsersToolbar } from "@/components/users/users-toolbar"
import { UsersTable } from "@/components/users/users-table"
import { CreateUserDialog } from "@/components/users/create-user-dialog"
import { EditUserDialog } from "@/components/users/edit-user-dialog"
import { DeleteUserDialog } from "@/components/users/delete-user-dialog"
import { AdminSessionsView } from "@/components/sessions/admin-sessions-view"
import { AdminSessionsToolbar } from "@/components/sessions/admin-sessions-toolbar"

export function UsersPage() {
  usePageMetadata({
    title: "Users",
    icon: { kind: "lucide", component: UsersIcon },
  })

  const hasPermission = useAuthStore((s) => s.hasPermission)
  const canViewSessions = hasPermission(Permissions.SESSION_READ)
  const activeTab = useUserStore((s) => s.activeTab)
  const setActiveTab = useUserStore((s) => s.setActiveTab)

  const [sessionsSearch, setSessionsSearch] = useState("")
  const [sessionsActiveOnly, setSessionsActiveOnly] = useState(false)

  // Subscribe to real-time user changes via SSE.
  // When another admin creates/updates/deletes a user, the query cache is
  // invalidated and the table below refetches automatically.
  useUserChangedSubscription()

  const search = useUserStore((s) => s.search)
  const sort = useUserStore((s) => s.sort)
  const setSort = useUserStore((s) => s.setSort)
  const {
    data,
    isLoading,
    isFetchingNextPage,
    hasNextPage,
    fetchNextPage,
  } = useInfiniteUsers({
    search: search || null,
    sortBy: sort.field,
    sortDirection: sort.direction,
  })

  const users = useConnectionNodes(data, (p) => p.users)
  const effectiveTab = canViewSessions ? activeTab : "users"

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2 p-2">
      <Tabs
        value={effectiveTab}
        onValueChange={(value) => setActiveTab(value as "users" | "sessions")}
        className="flex min-h-0 flex-1 flex-col gap-2"
      >
        <div className="flex flex-wrap items-center gap-2">
          {canViewSessions && (
            <TabsList>
              <TabsTrigger value="users">
                <UsersIcon className="size-3.5" />
                Users
              </TabsTrigger>
              <TabsTrigger value="sessions">
                <MonitorIcon className="size-3.5" />
                Sessions
              </TabsTrigger>
            </TabsList>
          )}
          {effectiveTab === "users" ? (
            <UsersToolbar />
          ) : (
            <AdminSessionsToolbar
              search={sessionsSearch}
              onSearchChange={setSessionsSearch}
              activeOnly={sessionsActiveOnly}
              onActiveOnlyChange={setSessionsActiveOnly}
            />
          )}
        </div>

        <TabsContent value="users" className="flex min-h-0 flex-col">
          <UsersTable
            users={users}
            isLoading={isLoading}
            isFetchingNextPage={isFetchingNextPage}
            hasNextPage={hasNextPage}
            fetchNextPage={fetchNextPage}
            sort={sort}
            onSortChange={setSort}
          />
          <CreateUserDialog />
          <EditUserDialog />
          <DeleteUserDialog />
        </TabsContent>

        {canViewSessions && (
          <TabsContent value="sessions" className="flex min-h-0 flex-col">
            {effectiveTab === "sessions" && (
              <AdminSessionsView
                search={sessionsSearch}
                activeOnly={sessionsActiveOnly}
              />
            )}
          </TabsContent>
        )}
      </Tabs>
    </div>
  )
}
