import { useSearchParams } from "react-router"
import { BlocksIcon } from "lucide-react"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useInfiniteModules, useModuleChangedSubscription } from "@/graphql/hooks/modules"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useModuleStore } from "@/stores/modules"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { ModulesToolbar } from "@/components/modules/modules-toolbar"
import { ModulesTable } from "@/components/modules/modules-table"
import { ModuleAdminDialogs } from "@/components/modules/module-admin-dialogs"
import { ModuleCredentialsPanel } from "@/components/modules/module-credentials-panel"

const TABS = ["instances", "credentials"] as const
type Tab = (typeof TABS)[number]

export function ModulesPage() {
  usePageMetadata({
    title: "Modules",
    icon: { kind: "lucide", component: BlocksIcon },
  })

  const [searchParams, setSearchParams] = useSearchParams()
  const tabParam = searchParams.get("tab")
  const tab: Tab = (TABS as readonly string[]).includes(tabParam ?? "") ? (tabParam as Tab) : "instances"

  // Real-time: a module registering, deregistering, dying, being blocked or
  // deleted refetches the list.
  useModuleChangedSubscription()

  // The server searches and filters (see the modules query).
  const search = useModuleStore((s) => s.search)
  const statusFilter = useModuleStore((s) => s.statusFilter)
  const typeFilter = useModuleStore((s) => s.typeFilter)
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage } = useInfiniteModules({
    search: search.trim() || null,
    status: statusFilter ? [statusFilter] : null,
    type: typeFilter ? [typeFilter] : null,
  })
  const modules = useConnectionNodes(data, (p) => p.modules)

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2 p-2">
      <Tabs
        value={tab}
        onValueChange={(v) => {
          const next = new URLSearchParams(searchParams)
          if (v === "instances") next.delete("tab")
          else next.set("tab", String(v))
          setSearchParams(next, { replace: true })
        }}
        className="flex min-h-0 flex-1 flex-col gap-2"
      >
        <TabsList className="w-fit">
          <TabsTrigger value="instances">Instances</TabsTrigger>
          <TabsTrigger value="credentials">Credentials</TabsTrigger>
        </TabsList>

        <TabsContent value="instances" className="flex min-h-0 flex-1 flex-col gap-2">
          <ModulesToolbar />
          <ModulesTable
            modules={modules}
            isLoading={isLoading}
            isFetchingNextPage={isFetchingNextPage}
            hasNextPage={hasNextPage}
            fetchNextPage={fetchNextPage}
            filtered={search.trim() !== "" || statusFilter !== null || typeFilter !== null}
          />
          <ModuleAdminDialogs />
        </TabsContent>

        <TabsContent value="credentials" className="flex min-h-0 flex-1 flex-col gap-2">
          <ModuleCredentialsPanel />
        </TabsContent>
      </Tabs>
    </div>
  )
}
