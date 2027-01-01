import type { OperationRole } from "@/graphql/gql/graphql"

export interface MemberLike {
  role: OperationRole
  user: {
    id: string
    username: string
  }
}

export const OPERATION_ROLE_OPTIONS: readonly { value: OperationRole; label: string }[] = [
  { value: "ADMIN", label: "Admin" },
  { value: "OPERATOR", label: "Operator" },
  { value: "VIEWER", label: "Viewer" },
]

export const OPERATION_ROLE_LABEL: Record<OperationRole, string> = {
  ADMIN: "Admin",
  OPERATOR: "Operator",
  VIEWER: "Viewer",
}

export function operationRoleBadgeVariant(role: OperationRole) {
  switch (role) {
    case "ADMIN":
      return "info" as const
    case "OPERATOR":
      return "secondary" as const
    case "VIEWER":
      return "outline" as const
  }
}

const ROLE_ORDER: Record<OperationRole, number> = {
  ADMIN: 0,
  OPERATOR: 1,
  VIEWER: 2,
}

/** The signed-in user's role in an operation, or null when they are not a member. */
export function callerOperationRole(
  members: readonly MemberLike[],
  userId: string | undefined,
): OperationRole | null {
  if (!userId) return null
  return members.find((m) => m.user.id === userId)?.role ?? null
}

/** Whether the caller can edit an operation's metadata and membership. */
export function canManageOperation(
  members: readonly MemberLike[],
  userId: string | undefined,
  isAppAdmin: boolean,
): boolean {
  return isAppAdmin || callerOperationRole(members, userId) === "ADMIN"
}

/** True when `userId` is the only ADMIN in `members` (removing or demoting them is forbidden). */
export function isSoleOperationAdmin(
  members: readonly MemberLike[],
  userId: string,
): boolean {
  let adminCount = 0
  let targetIsAdmin = false
  for (const m of members) {
    if (m.role === "ADMIN") {
      adminCount++
      if (m.user.id === userId) targetIsAdmin = true
    }
  }
  return targetIsAdmin && adminCount === 1
}

/** Sort members with admins first, then operators, then viewers, and alphabetically within a role. */
export function sortOperationMembers<T extends MemberLike>(members: readonly T[]): T[] {
  return [...members].sort((a, b) => {
    const roleDiff = ROLE_ORDER[a.role] - ROLE_ORDER[b.role]
    if (roleDiff !== 0) return roleDiff
    return a.user.username.localeCompare(b.user.username)
  })
}

/** Compact tooltip summary of an operation's members. */
export function formatMembersTooltip(
  members: readonly MemberLike[],
  currentUserId?: string,
  limit = 6,
): string {
  if (members.length === 0) return "No members"
  const sorted = sortOperationMembers(members)
  const preview = sorted.slice(0, limit).map((m) => {
    const you = m.user.id === currentUserId ? ", you" : ""
    return `${m.user.username} (${OPERATION_ROLE_LABEL[m.role]}${you})`
  })
  const remaining = sorted.length - preview.length
  return remaining > 0 ? `${preview.join(" · ")} · +${remaining} more` : preview.join(" · ")
}
