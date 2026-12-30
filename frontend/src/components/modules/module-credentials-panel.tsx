import { useState } from "react"
import { useNavigate } from "react-router"
import {
  CopyIcon,
  KeyRoundIcon,
  PlusIcon,
  RefreshCwIcon,
  SlidersHorizontalIcon,
  TrashIcon,
} from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ContextMenuItem, ContextMenuSeparator } from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { CopyButton } from "@/components/ui/copy-button"
import { ErrorBanner } from "@/components/ui/error-banner"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { SearchInput } from "@/components/ui/search-input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import { useAuthStore } from "@/stores/auth"
import { Permissions } from "@/constants/permissions"
import {
  useModuleBrokerConfig,
  useModuleCredentials,
  useSyncModuleCredentials,
} from "@/graphql/hooks/modules"
import type { ModuleCredentialFieldsFragment } from "@/graphql/gql/graphql"
import { ModuleIconCell } from "./module-icon"
import { StateIndicator } from "./state-indicator"
import {
  CreateModuleCredentialDialog,
  RevokeModuleCredentialDialog,
  RotateModuleCredentialDialog,
} from "./module-credential-dialogs"
import { errorMessage } from "./management/api-errors"

const TYPE_OPTIONS: { value: string; label: string }[] = [
  { value: "all", label: "All types" },
  { value: "channel", label: "Channels" },
  { value: "factory", label: "Factories" },
]

const GRID_COLS = "grid-cols-[1.5fr_90px_1.5fr_110px_1fr_130px_48px]"

const NOOP = () => {}

export function ModuleCredentialsPanel() {
  const navigate = useNavigate()
  const hasPermission = useAuthStore((s) => s.hasPermission)
  const canManage = hasPermission(Permissions.MODULE_CREDENTIALS_MANAGE)

  const [search, setSearch] = useState("")
  const [typeFilter, setTypeFilter] = useState<string>("all")
  const [createOpen, setCreateOpen] = useState(false)
  const [rotateTarget, setRotateTarget] = useState<ModuleCredentialFieldsFragment | null>(null)
  const [revokeTarget, setRevokeTarget] = useState<ModuleCredentialFieldsFragment | null>(null)

  const brokerConfig = useModuleBrokerConfig()
  const { data, isLoading, error } = useModuleCredentials({
    moduleType: typeFilter === "all" ? null : typeFilter,
    search: search.trim() || null,
  })
  const sync = useSyncModuleCredentials()

  const credentials = data?.moduleCredentials ?? []
  const filtered = search.trim() !== "" || typeFilter !== "all"
  const authMode = brokerConfig.data?.moduleBrokerConfig.authMode
  const vhost = brokerConfig.data?.moduleBrokerConfig.vhost

  async function handleSync() {
    try {
      const res = await sync.mutateAsync()
      const r = res.syncModuleCredentials
      if (r.failed > 0) {
        toast.warning(`Synced ${r.synced}/${r.total} credentials (${r.failed} failed)`)
      } else {
        toast.success(`Synced ${r.synced} credential${r.synced === 1 ? "" : "s"} to RabbitMQ`)
      }
    } catch (err) {
      toast.error(errorMessage(err, "Failed to sync credentials to RabbitMQ"))
    }
  }

  async function copyUsername(username: string) {
    try {
      await navigator.clipboard.writeText(username)
      toast.success("Copied username")
    } catch {
      toast.error("Failed to copy username")
    }
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2">
      {/* Toolbar: mirrors ModulesToolbar, with auth mode and admin actions on the right */}
      <div className="flex flex-wrap items-center gap-2">
        <SearchInput
          value={search}
          onValueChange={setSearch}
          placeholder="Search credentials..."
        />
        <Select value={typeFilter} onValueChange={(v) => v && setTypeFilter(v)}>
          <SelectTrigger className="w-40" aria-label="Type">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {TYPE_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        <div className="flex flex-wrap items-center gap-3 sm:ml-auto">
          {authMode && (
            <StateIndicator
              tone={authMode === "STRICT" ? "ok" : "warn"}
              hint={
                authMode === "STRICT"
                  ? {
                      title: "Strict broker auth",
                      body: "Every module must authenticate with a per-instance RabbitMQ credential and a broker-validated AMQP user_id.",
                      detail: vhost ? `vhost: ${vhost}` : undefined,
                    }
                  : {
                      title: "Transitional broker auth",
                      body: "Legacy shared credentials and older module SDKs without AMQP user_id are still accepted. Set MODULE_BROKER_AUTH_MODE=strict once all instances show verified.",
                      detail: vhost ? `vhost: ${vhost}` : undefined,
                    }
              }
            >
              {authMode === "STRICT" ? "strict auth" : "transitional auth"}
            </StateIndicator>
          )}
          {canManage && (
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                onClick={handleSync}
                disabled={sync.isPending}
                title="Re-provision all credentials and ACLs into RabbitMQ"
              >
                <RefreshCwIcon className={sync.isPending ? "animate-spin" : undefined} />
                {sync.isPending ? "Syncing..." : "Sync to broker"}
              </Button>
              <Button size="sm" onClick={() => setCreateOpen(true)}>
                <PlusIcon />
                New credential
              </Button>
            </div>
          )}
        </div>
      </div>

      {error && <ErrorBanner>{error.message}</ErrorBanner>}

      <VirtualizedDataTable
        items={credentials}
        isLoading={isLoading}
        isFetchingNextPage={false}
        hasNextPage={false}
        fetchNextPage={NOOP}
        gridCols={GRID_COLS}
        entityNoun="credentials"
        header={
          <>
            <div>Instance</div>
            <div>Type</div>
            <div>RabbitMQ user</div>
            <div>Status</div>
            <div>Last used</div>
            <div>Broker sync</div>
            <div />
          </>
        }
        emptyState={
          filtered ? (
            <p className="text-sm">No credentials match the search and filters.</p>
          ) : (
            <>
              <KeyRoundIcon className="size-8 opacity-50" />
              <p className="text-sm">No per-module RabbitMQ credentials yet.</p>
            </>
          )
        }
        renderRow={(c) => {
          const openDetail = () => navigate(`/modules/${encodeURIComponent(c.instance)}`)
          return (
            <ContextMenuRow
              key={c.instance}
              gridCols={GRID_COLS}
              onOpen={openDetail}
              menuLabel="Credential actions"
              menu={
                <>
                  <ContextMenuItem onClick={openDetail}>
                    <SlidersHorizontalIcon className="size-4" />
                    Open module
                  </ContextMenuItem>
                  <ContextMenuItem onClick={() => void copyUsername(c.username)}>
                    <CopyIcon className="size-4" />
                    Copy username
                  </ContextMenuItem>
                  {canManage && (
                    <>
                      <ContextMenuSeparator />
                      <ContextMenuItem onClick={() => setRotateTarget(c)}>
                        <RefreshCwIcon className="size-4" />
                        Rotate password…
                      </ContextMenuItem>
                      <ContextMenuItem variant="destructive" onClick={() => setRevokeTarget(c)}>
                        <TrashIcon className="size-4" />
                        Revoke…
                      </ContextMenuItem>
                    </>
                  )}
                </>
              }
            >
              {(menuButton) => (
                <>
                  <ModuleIconCell
                    type={c.moduleType}
                    title={<span className="truncate font-mono font-medium">{c.instance}</span>}
                    subtitle={c.createdBy?.name ? `created by ${c.createdBy.name}` : undefined}
                  />
                  <div>
                    <Badge variant="secondary">{c.moduleType}</Badge>
                  </div>
                  <div
                    className="flex min-w-0 items-center gap-1"
                    onClick={(e) => e.stopPropagation()}
                  >
                    <code className="truncate font-mono text-xs text-muted-foreground">
                      {c.username}
                    </code>
                    <CopyButton value={c.username} label="username" size="icon-xs" />
                  </div>
                  <div>
                    <StateIndicator
                      tone={c.status === "ACTIVE" ? "ok" : "bad"}
                      hint={
                        c.status === "ACTIVE"
                          ? {
                              title: "Active",
                              body: "RabbitMQ user is provisioned with vhost permissions scoped to this instance's RPC queue.",
                            }
                          : {
                              title: "Disabled",
                              body: "Vhost permissions are stripped (instance is blocked). Unblocking the module restores access.",
                            }
                      }
                    >
                      {c.status === "ACTIVE" ? "active" : "disabled"}
                    </StateIndicator>
                  </div>
                  <div className="text-sm text-muted-foreground">
                    {c.lastUsedAt ? <FormattedDateTimeText date={c.lastUsedAt} /> : "—"}
                  </div>
                  <div>
                    {c.lastSyncError ? (
                      <StateIndicator
                        tone="bad"
                        hint={{
                          title: "Sync error",
                          body: "Core could not synchronize this credential to RabbitMQ's Management API.",
                          detail: c.lastSyncError,
                        }}
                      >
                        error
                      </StateIndicator>
                    ) : c.lastSyncedAt ? (
                      <StateIndicator
                        tone="ok"
                        hint={{
                          title: "Synced",
                          body: "User and vhost permissions were provisioned in RabbitMQ.",
                          detail: <FormattedDateTimeText date={c.lastSyncedAt} />,
                        }}
                      >
                        synced
                      </StateIndicator>
                    ) : (
                      <span className="text-sm text-muted-foreground">—</span>
                    )}
                  </div>
                  <div>{menuButton}</div>
                </>
              )}
            </ContextMenuRow>
          )
        }}
      />

      <CreateModuleCredentialDialog open={createOpen} onOpenChange={setCreateOpen} />
      <RotateModuleCredentialDialog credential={rotateTarget} onClose={() => setRotateTarget(null)} />
      <RevokeModuleCredentialDialog credential={revokeTarget} onClose={() => setRevokeTarget(null)} />
    </div>
  )
}
