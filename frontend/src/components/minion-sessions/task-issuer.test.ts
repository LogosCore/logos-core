import { describe, expect, it } from "vitest"
import { NO_ISSUER, issuerOf } from "./task-issuer"

describe("issuerOf", () => {
  it("says core, a person, or an agent via a person", () => {
    expect(issuerOf({ issuedBy: NO_ISSUER })).toBe("core")
    expect(issuerOf({ issuedBy: "u", issuedByName: "alice" })).toBe("alice")
    expect(issuerOf({ issuedBy: "u", issuedByName: "alice", issuedByAgent: "Claude" })).toBe("Claude (via alice)")
    expect(issuerOf({ issuedBy: "u", issuedByAgent: "Claude" })).toBe("Claude (via someone gone)")
  })
})
