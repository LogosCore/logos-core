import { describe, expect, it } from "vitest"
import { APP_ROLES, roleLabel, rolesChecked } from "./roles"

describe("the app's roles", () => {
  it("names each, and one this version does not know by its id", () => {
    expect(APP_ROLES.map((r) => r.id)).toEqual(["admin", "user", "module_developer"])
    expect(roleLabel("module_developer")).toBe("Module developer")
    expect(roleLabel("auditor")).toBe("auditor")
  })

  it("reads the roles a form checked, in the app's order", () => {
    const form = new FormData()
    form.set("role-module_developer", "on")
    form.set("role-user", "on")
    expect(rolesChecked(form)).toEqual(["user", "module_developer"])
    expect(rolesChecked(new FormData())).toEqual([])
  })
})
