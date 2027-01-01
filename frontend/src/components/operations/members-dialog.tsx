import { useMemo, useState } from "react"
import { LoaderIcon, UserPlusIcon, XIcon } from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { ErrorBanner } from "@/components/ui/error-banner"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { SuggestionInput } from "@/components/ui/suggestion-input"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Permissions } from "@/constants/permissions"
import type { OperationRole } from "@/graphql/gql/graphql"
import {
  useAddOperationMember,
  useOperation,
  useRemoveOperationMember,
  useUpdateOperationMemberRole,
  useUserSuggestions,
} from "@/graphql/hooks/operations"
import { useAuthStore } from "@/stores/auth"
import { useOperationStore } from "@/stores/operations"
import {
  OPERATION_ROLE_LABEL,
  OPERATION_ROLE_OPTIONS,
  canManageOperation,
  isSoleOperationAdmin,
  operationRoleBadgeVariant,
  sortOperationMembers,
} from "./operation-values"

export function MembersDialog() {
  const membersDialogOpen = useOperationStore((s) => s.membersDialogOpen)
  const selectedOperation = useOperationStore((s) => s.selectedOperation)
  const closeDialogs = useOperationStore((s) => s.closeDialogs)

  return (
    <Dialog
      open={membersDialogOpen}
      onOpenChange={(open) => {
        if (!open) closeDialogs()
      }}
    >
      <DialogContent className="max-w-lg">
        {membersDialogOpen && selectedOperation && (
          <MembersDialogBody
            key={selectedOperation.id}
            operationId={selectedOperation.id}
            operationName={selectedOperation.name}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

function MembersDialogBody({
  operationId,
  operationName,
}: {
  operationId: string
  operationName: string
}) {
  const { data, isLoading } = useOperation(operationId)
  const hasPermission = useAuthStore((s) => s.hasPermission)
  const currentUserId = useAuthStore((s) => s.user?.userId)

  const addMember = useAddOperationMember()
  const removeMember = useRemoveOperationMember()
  const updateRole = useUpdateOperationMemberRole()

  const [userSearch, setUserSearch] = useState("")
  const [selectedUserId, setSelectedUserId] = useState<string | null>(null)
  const [selectedUsername, setSelectedUsername] = useState<string | null>(null)
  const [selectedRole, setSelectedRole] = useState<OperationRole>("VIEWER")
  const [pendingUserId, setPendingUserId] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const operation = data?.operation
  const members = useMemo(
    () => sortOperationMembers(operation?.members ?? []),
    [operation?.members],
  )

  const isAppAdmin = hasPermission(Permissions.OPERATION_DELETE)
  const canManage = canManageOperation(members, currentUserId, isAppAdmin)

  const { data: suggestionsData, isLoading: suggestionsLoading } =
    useUserSuggestions(userSearch)

  const memberUserIds = useMemo(
    () => new Set(members.map((m) => m.user.id)),
    [members],
  )
  const availableUsers = useMemo(
    () =>
      (suggestionsData?.userSuggestions ?? []).filter(
        (u) => !memberUserIds.has(u.id),
      ),
    [suggestionsData, memberUserIds],
  )

  const isMember = !!currentUserId && memberUserIds.has(currentUserId)

  async function handleJoinSelf() {
    if (!currentUserId) return
    setError(null)
    try {
      await addMember.mutateAsync({
        operationId,
        userId: currentUserId,
        role: "ADMIN",
      })
      toast.success(`Joined "${operation?.name ?? operationName}" as Admin`)
    } catch (err) {
      setError(errorMessage(err, "Failed to join operation"))
    }
  }

  async function handleAddMember() {
    if (!selectedUserId) return
    setError(null)
    const addedName = selectedUsername
    const addedRole = selectedRole

    try {
      await addMember.mutateAsync({
        operationId,
        userId: selectedUserId,
        role: selectedRole,
      })
      setSelectedUserId(null)
      setSelectedUsername(null)
      setUserSearch("")
      setSelectedRole("VIEWER")
      if (addedName) {
        toast.success(`Added ${addedName} as ${OPERATION_ROLE_LABEL[addedRole]}`)
      }
    } catch (err) {
      setError(errorMessage(err, "Failed to add member"))
    }
  }

  async function handleRemoveMember(userId: string, username: string) {
    setError(null)
    setPendingUserId(userId)

    try {
      await removeMember.mutateAsync({ operationId, userId })
      toast.success(`Removed ${username} from operation`)
    } catch (err) {
      setError(errorMessage(err, "Failed to remove member"))
    } finally {
      setPendingUserId(null)
    }
  }

  async function handleRoleChange(
    userId: string,
    username: string,
    role: OperationRole,
  ) {
    setError(null)
    setPendingUserId(userId)

    try {
      await updateRole.mutateAsync({ operationId, userId, role })
      toast.success(`${username} is now ${OPERATION_ROLE_LABEL[role]}`)
    } catch (err) {
      setError(errorMessage(err, "Failed to update role"))
    } finally {
      setPendingUserId(null)
    }
  }

  return (
    <>
      <DialogHeader>
        <DialogTitle>Members</DialogTitle>
        <DialogDescription>
          {canManage ? "Manage" : "View"} members of{" "}
          <span className="font-medium text-foreground">
            {operation?.name ?? operationName}
          </span>
        </DialogDescription>
      </DialogHeader>

      {error && <ErrorBanner>{error}</ErrorBanner>}

      {isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-10 w-full" />
          ))}
        </div>
      ) : (
        <>
          {canManage && (
            <div className="space-y-2 border-b pb-4">
              <div className="flex items-center justify-between gap-2">
                <div className="text-sm font-medium">Add member</div>
                {isAppAdmin && currentUserId && !isMember && (
                  <Button
                    type="button"
                    variant="outline"
                    size="xs"
                    onClick={() => void handleJoinSelf()}
                    disabled={addMember.isPending}
                  >
                    <UserPlusIcon />
                    Join as Admin
                  </Button>
                )}
              </div>
              <div className="flex gap-2">
                <SuggestionInput
                  className="flex-1"
                  search={userSearch}
                  onSearchChange={setUserSearch}
                  loading={suggestionsLoading}
                  selected={
                    selectedUserId
                      ? { value: selectedUserId, label: selectedUsername ?? "" }
                      : null
                  }
                  onSelect={(opt) => {
                    if (opt) {
                      setSelectedUserId(opt.value)
                      setSelectedUsername(opt.label)
                    } else {
                      setSelectedUserId(null)
                      setSelectedUsername(null)
                    }
                  }}
                  options={availableUsers.map((u) => ({
                    value: u.id,
                    label: u.username,
                  }))}
                  placeholder="Search users..."
                  emptyMessage="No matching users"
                />
                <Select
                  value={selectedRole}
                  onValueChange={(val) => setSelectedRole(val as OperationRole)}
                >
                  <SelectTrigger aria-label="New member role">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {OPERATION_ROLE_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button
                  size="icon"
                  aria-label="Add selected member"
                  onClick={() => void handleAddMember()}
                  disabled={!selectedUserId || addMember.isPending}
                >
                  {addMember.isPending ? (
                    <LoaderIcon className="size-4 animate-spin" />
                  ) : (
                    <UserPlusIcon className="size-4" />
                  )}
                </Button>
              </div>
            </div>
          )}

          <div className="space-y-1">
            <div className="text-sm font-medium tabular-nums">
              Current members ({members.length})
            </div>
            {members.length === 0 ? (
              <div className="py-4 text-center text-sm text-muted-foreground">
                No members
              </div>
            ) : (
              <div className="max-h-64 space-y-1 overflow-y-auto">
                {members.map((member) => {
                  const isYou = member.user.id === currentUserId
                  const soleAdmin = isSoleOperationAdmin(members, member.user.id)
                  const rowBusy = pendingUserId === member.user.id
                  const soleAdminHint = soleAdmin
                    ? "An operation must keep at least one admin"
                    : undefined

                  return (
                    <div
                      key={member.user.id}
                      className="flex items-center gap-2 rounded-md px-2 py-1.5 hover:bg-muted/50"
                    >
                      <div className="flex min-w-0 flex-1 items-baseline gap-1.5">
                        <span className="truncate text-sm font-medium">
                          {member.user.username}
                        </span>
                        {isYou && (
                          <span className="shrink-0 text-xs text-muted-foreground">
                            (you)
                          </span>
                        )}
                      </div>

                      {canManage ? (
                        <Select
                          value={member.role}
                          disabled={soleAdmin || rowBusy}
                          onValueChange={(val) =>
                            void handleRoleChange(
                              member.user.id,
                              member.user.username,
                              val as OperationRole,
                            )
                          }
                        >
                          <SelectTrigger
                            size="sm"
                            title={soleAdminHint}
                            aria-label={`Role for ${member.user.username}`}
                          >
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            {OPERATION_ROLE_OPTIONS.map((opt) => (
                              <SelectItem key={opt.value} value={opt.value}>
                                {opt.label}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      ) : (
                        <Badge variant={operationRoleBadgeVariant(member.role)}>
                          {OPERATION_ROLE_LABEL[member.role]}
                        </Badge>
                      )}

                      {canManage && (
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          aria-label={`Remove ${member.user.username}`}
                          title={soleAdminHint ?? `Remove ${member.user.username}`}
                          onClick={() =>
                            void handleRemoveMember(
                              member.user.id,
                              member.user.username,
                            )
                          }
                          disabled={soleAdmin || rowBusy}
                        >
                          <XIcon className="size-4" />
                        </Button>
                      )}
                    </div>
                  )
                })}
              </div>
            )}
          </div>
        </>
      )}
    </>
  )
}
