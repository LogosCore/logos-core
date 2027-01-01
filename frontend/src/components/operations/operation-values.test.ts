import { describe, expect, it } from "vitest"
import {
  callerOperationRole,
  canManageOperation,
  formatMembersTooltip,
  isSoleOperationAdmin,
  sortOperationMembers,
  type MemberLike,
} from "./operation-values"

const MEMBERS: MemberLike[] = [
  { role: "VIEWER", user: { id: "u3", username: "charlie" } },
  { role: "ADMIN", user: { id: "u1", username: "alice" } },
  { role: "OPERATOR", user: { id: "u2", username: "bob" } },
]

describe("operation-values", () => {
  it("resolves caller role and management rights", () => {
    expect(callerOperationRole(MEMBERS, "u1")).toBe("ADMIN")
    expect(callerOperationRole(MEMBERS, "u2")).toBe("OPERATOR")
    expect(callerOperationRole(MEMBERS, "u9")).toBeNull()
    expect(callerOperationRole(MEMBERS, undefined)).toBeNull()

    expect(canManageOperation(MEMBERS, "u1", false)).toBe(true)
    expect(canManageOperation(MEMBERS, "u2", false)).toBe(false)
    expect(canManageOperation(MEMBERS, "u9", true)).toBe(true)
  })

  it("detects the sole operation admin", () => {
    expect(isSoleOperationAdmin(MEMBERS, "u1")).toBe(true)
    expect(isSoleOperationAdmin(MEMBERS, "u2")).toBe(false)

    const twoAdmins: MemberLike[] = [
      ...MEMBERS,
      { role: "ADMIN", user: { id: "u4", username: "dana" } },
    ]
    expect(isSoleOperationAdmin(twoAdmins, "u1")).toBe(false)
    expect(isSoleOperationAdmin(twoAdmins, "u4")).toBe(false)
  })

  it("sorts members by role hierarchy then username and formats tooltips", () => {
    const sorted = sortOperationMembers([
      ...MEMBERS,
      { role: "OPERATOR", user: { id: "u4", username: "anna" } },
    ])
    expect(sorted.map((m) => m.user.username)).toEqual(["alice", "anna", "bob", "charlie"])

    expect(formatMembersTooltip(MEMBERS, "u2", 2)).toBe(
      "alice (Admin) · bob (Operator, you) · +1 more",
    )
    expect(formatMembersTooltip([])).toBe("No members")
  })
})
