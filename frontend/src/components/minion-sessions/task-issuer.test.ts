import { describe, expect, it } from "vitest"
import { NO_ISSUER, commentAuthorOf, firstCommentLine, issuerOf } from "./task-issuer"

describe("issuerOf", () => {
  it("says core, a person, or an agent via a person", () => {
    expect(issuerOf({ issuedBy: NO_ISSUER })).toBe("core")
    expect(issuerOf({ issuedBy: "u", issuedByName: "alice" })).toBe("alice")
    expect(issuerOf({ issuedBy: "u", issuedByName: "alice", issuedByAgent: "Claude" })).toBe("Claude (via alice)")
    expect(issuerOf({ issuedBy: "u", issuedByAgent: "Claude" })).toBe("Claude (via someone gone)")
  })

  it("formats comment authors and single-line previews", () => {
    expect(commentAuthorOf({ authorId: "u", authorName: "bob" })).toBe("bob")
    expect(commentAuthorOf({ authorId: "u", authorName: "alice", authorAgent: "Claude" })).toBe("Claude (via alice)")
    expect(firstCommentLine("  enum ports\nand services  ")).toBe("enum ports and services")
  })
})
