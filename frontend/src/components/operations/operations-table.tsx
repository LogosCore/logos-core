import type { ReactNode } from "react"
import { useNavigate } from "react-router"
import {
  CopyIcon,
  ExternalLinkIcon,
  PencilIcon,
  SwordsIcon,
  Trash2Icon,
  UserPlusIcon,
  UsersIcon,
  XIcon,
} from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuSub,
  ContextMenuSubContent,
  ContextMenuSubTrigger,
} from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { SortableHeader } from "@/components/ui/sortable-header"
import { StatusDot } from "@/components/ui/status-dot"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Permissions } from "@/constants/permissions"
import type { OperationFieldsFragment } from "@/graphql/gql/graphql"
import { useAddOperationMember } from "@/graphql/hooks/operations"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import {
  navigationGlobalItems,
  navigationOperationItems,
  navigationOperationTopItems,
} from "@/navigation"
import { useAuthStore } from "@/stores/auth"
import { useOperationStore, type OperationSort } from "@/stores/operations"
import { useScopedOperationStore } from "@/stores/scoped-operation"
import {
  OPERATION_ROLE_LABEL,
  callerOperationRole,
  canManageOperation,
  formatMembersTooltip,
  operationRoleBadgeVariant,
} from "./operation-values"

interface OperationsTableProps {
  operations: OperationFieldsFragment[]
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  sort: OperationSort
  onSortChange: (sort: OperationSort) => void
  emptyState: ReactNode
}

const GRID_COLS =
  "grid-cols-[36px_minmax(0,1.8fr)_minmax(0,2.4fr)_112px_88px_minmax(0,1fr)_48px]"

const OPERATION_SURFACES = [
  ...navigationOperationTopItems,
  ...navigationGlobalItems,
  ...navigationOperationItems,
]

export function OperationsTable({
  operations,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  sort,
  onSortChange,
  emptyState,
}: OperationsTableProps) {
  const navigate = useNavigate()
  const hasPermission = useAuthStore((s) => s.hasPermission)
  const currentUserId = useAuthStore((s) => s.user?.userId)
  const openEditDialog = useOperationStore((s) => s.openEditDialog)
  const openDeleteDialog = useOperationStore((s) => s.openDeleteDialog)
  const openMembersDialog = useOperationStore((s) => s.openMembersDialog)
  const scopedOperation = useScopedOperationStore((s) => s.scopedOperation)
  const scopeOperation = useScopedOperationStore((s) => s.scopeOperation)
  const unscopeOperation = useScopedOperationStore((s) => s.unscopeOperation)
  const addMember = useAddOperationMember()

  const canDelete = hasPermission(Permissions.OPERATION_DELETE)
  const canViewMembers = hasPermission(Permissions.OPERATION_MEMBER)
  const isAppAdmin = canDelete

  function activate(op: OperationFieldsFragment) {
    scopeOperation({
      id: op.id,
      name: op.name,
      description: op.description,
    })
  }

  function openSurface(op: OperationFieldsFragment, url: string) {
    if (scopedOperation?.id !== op.id) {
      activate(op)
    }
    navigate(url)
  }

  async function joinSelfAsAdmin(op: OperationFieldsFragment) {
    if (!currentUserId) return
    try {
      await addMember.mutateAsync({
        operationId: op.id,
        userId: currentUserId,
        role: "ADMIN",
      })
      toast.success(`Joined "${op.name}" as Admin`)
    } catch (err) {
      toast.error("Could not join operation", {
        description: errorMessage(err, "Request failed"),
      })
    }
  }

  return (
    <VirtualizedDataTable
      items={operations}
      isLoading={isLoading}
      isFetchingNextPage={isFetchingNextPage}
      hasNextPage={hasNextPage}
      fetchNextPage={fetchNextPage}
      gridCols={GRID_COLS}
      entityNoun="operations"
      header={
        <>
          <div />
          <SortableHeader
            label="Name"
            field="NAME"
            sort={sort}
            onSortChange={onSortChange}
          />
          <div>Description</div>
          <div>Your role</div>
          <div>Members</div>
          <SortableHeader
            label="Created"
            field="CREATED_AT"
            sort={sort}
            onSortChange={onSortChange}
            initialDirection="DESC"
          />
          <div />
        </>
      }
      emptyState={emptyState}
      renderRow={(op) => {
        const myRole = callerOperationRole(op.members, currentUserId)
        const canEdit = canManageOperation(op.members, currentUserId, isAppAdmin)
        const isScoped = scopedOperation?.id === op.id
        const membersTitle = formatMembersTooltip(op.members, currentUserId)

        return (
          <ContextMenuRow
            gridCols={GRID_COLS}
            onOpen={() => {
              if (!isScoped) activate(op)
            }}
            className={isScoped ? "bg-primary/[0.06] hover:bg-primary/10" : undefined}
            menuLabel={`Actions for ${op.name}`}
            menu={
              <>
                {isScoped ? (
                  <ContextMenuItem onClick={unscopeOperation}>
                    <XIcon className="size-4" />
                    Leave active operation
                  </ContextMenuItem>
                ) : (
                  <ContextMenuItem onClick={() => activate(op)}>
                    <SwordsIcon className="size-4" />
                    Set as active operation
                  </ContextMenuItem>
                )}

                <ContextMenuSub>
                  <ContextMenuSubTrigger>
                    <ExternalLinkIcon className="size-4" />
                    Open in
                  </ContextMenuSubTrigger>
                  <ContextMenuSubContent className="min-w-44">
                    {OPERATION_SURFACES.map((surface) => {
                      const Icon = surface.icon
                      return (
                        <ContextMenuItem
                          key={surface.url}
                          onClick={() => openSurface(op, surface.url)}
                        >
                          {Icon && <Icon className="size-4" />}
                          {surface.title}
                        </ContextMenuItem>
                      )
                    })}
                  </ContextMenuSubContent>
                </ContextMenuSub>

                {(canViewMembers || canEdit || (isAppAdmin && myRole === null)) && (
                  <>
                    <ContextMenuSeparator />
                    {canViewMembers && (
                      <ContextMenuItem
                        onClick={() => openMembersDialog({ id: op.id, name: op.name })}
                      >
                        <UsersIcon className="size-4" />
                        {canEdit ? "Manage members…" : "View members…"}
                      </ContextMenuItem>
                    )}
                    {isAppAdmin && myRole === null && currentUserId && (
                      <ContextMenuItem
                        disabled={addMember.isPending}
                        onClick={() => void joinSelfAsAdmin(op)}
                      >
                        <UserPlusIcon className="size-4" />
                        Join as Admin
                      </ContextMenuItem>
                    )}
                    {canEdit && (
                      <ContextMenuItem
                        onClick={() =>
                          openEditDialog({
                            id: op.id,
                            name: op.name,
                            description: op.description,
                          })
                        }
                      >
                        <PencilIcon className="size-4" />
                        Edit…
                      </ContextMenuItem>
                    )}
                  </>
                )}

                <ContextMenuSeparator />
                <ContextMenuItem
                  onClick={() => void copyToClipboard(op.name, "operation name")}
                >
                  <CopyIcon className="size-4" />
                  Copy name
                </ContextMenuItem>
                <ContextMenuItem
                  onClick={() => void copyToClipboard(op.id, "operation ID")}
                >
                  <CopyIcon className="size-4" />
                  Copy ID
                </ContextMenuItem>

                {canDelete && (
                  <>
                    <ContextMenuSeparator />
                    <ContextMenuItem
                      variant="destructive"
                      onClick={() => openDeleteDialog({ id: op.id, name: op.name })}
                    >
                      <Trash2Icon className="size-4" />
                      Delete…
                    </ContextMenuItem>
                  </>
                )}
              </>
            }
          >
            {(menuButton) => (
              <>
                <div>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-pressed={isScoped}
                    aria-label={
                      isScoped
                        ? `Leave active operation ${op.name}`
                        : `Set ${op.name} as active operation`
                    }
                    title={isScoped ? "Leave active operation" : "Set as active operation"}
                    className={isScoped ? "text-primary" : "text-muted-foreground"}
                    onClick={(e) => {
                      e.stopPropagation()
                      if (isScoped) unscopeOperation()
                      else activate(op)
                    }}
                    onKeyDown={(e) => e.stopPropagation()}
                  >
                    <SwordsIcon className="size-4" />
                  </Button>
                </div>

                <div className="flex min-w-0 items-center gap-2">
                  <span className="truncate font-medium" title={op.name}>
                    {op.name}
                  </span>
                  {isScoped && (
                    <StatusDot tone="success" size="sm">
                      Active
                    </StatusDot>
                  )}
                </div>

                <div
                  className="truncate text-muted-foreground"
                  title={op.description || undefined}
                >
                  {op.description || "—"}
                </div>

                <div className="min-w-0">
                  {myRole ? (
                    <Badge variant={operationRoleBadgeVariant(myRole)}>
                      {OPERATION_ROLE_LABEL[myRole]}
                    </Badge>
                  ) : (
                    <span className="text-xs text-muted-foreground">Not a member</span>
                  )}
                </div>

                <div>
                  {canViewMembers ? (
                    <button
                      type="button"
                      title={membersTitle}
                      aria-label={`${op.members.length} ${op.members.length === 1 ? "member" : "members"} in ${op.name}`}
                      onClick={(e) => {
                        e.stopPropagation()
                        openMembersDialog({ id: op.id, name: op.name })
                      }}
                      onKeyDown={(e) => e.stopPropagation()}
                      className="inline-flex h-5 items-center gap-1 rounded-4xl bg-secondary px-2 text-xs font-medium text-secondary-foreground tabular-nums transition-colors hover:bg-secondary/75 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                    >
                      <UsersIcon className="size-3 text-muted-foreground" />
                      {op.members.length}
                    </button>
                  ) : (
                    <Badge variant="secondary" title={membersTitle} className="tabular-nums">
                      <UsersIcon className="size-3" />
                      {op.members.length}
                    </Badge>
                  )}
                </div>

                <div className="truncate text-sm text-muted-foreground">
                  <FormattedDateTimeText date={op.createdAt} />
                </div>

                <div>{menuButton}</div>
              </>
            )}
          </ContextMenuRow>
        )
      }}
    />
  )
}
