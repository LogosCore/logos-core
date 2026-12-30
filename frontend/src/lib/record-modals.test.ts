import { describe, expect, it } from "vitest"
import {
  leavesRecordModal,
  openMove,
  recordModalKey,
  recordModalOf,
  replaceMove,
  sameRecord,
  searchOf,
  withRecordModal,
  type RecordModal,
} from "./record-modals"

const params = (s: string) => new URLSearchParams(s)

describe("recordModalOf", () => {
  it("reads each modal", () => {
    expect(recordModalOf(params("build=b-1"))).toEqual({ kind: "build", id: "b-1" })
    expect(recordModalOf(params("newBuild=bob"))).toEqual({ kind: "new-build", factory: "bob", from: null })
    expect(recordModalOf(params("newBuild=bob&buildFrom=b-1"))).toEqual({ kind: "new-build", factory: "bob", from: "b-1" })
    expect(recordModalOf(params("endpoint=e-1"))).toEqual({ kind: "endpoint", id: "e-1" })
    expect(recordModalOf(params("newEndpoint=http&endpointFrom=e-1"))).toEqual({ kind: "new-endpoint", channel: "http", from: "e-1" })
  })

  it("reads a build's tab, and leaves out one it does not know", () => {
    expect(recordModalOf(params("build=b-1&buildTab=pipeline"))).toEqual({ kind: "build", id: "b-1", tab: "pipeline" })
    expect(recordModalOf(params("build=b-1&buildTab=targets"))).toEqual({ kind: "build", id: "b-1", tab: "targets" })
    expect(recordModalOf(params("build=b-1&buildTab=sessions"))).toEqual({ kind: "build", id: "b-1", tab: "sessions" })
    expect(recordModalOf(params("build=b-1&buildTab=commands"))).toEqual({ kind: "build", id: "b-1", tab: "commands" })
    expect(recordModalOf(params("build=b-1&buildTab=connections"))).toEqual({ kind: "build", id: "b-1", tab: "connections" })
    expect(recordModalOf(params("build=b-1&buildTab=logs"))).toEqual({ kind: "build", id: "b-1" })
    expect(withRecordModal(params(""), { kind: "build", id: "b-1", tab: "json" }).toString()).toBe("build=b-1&buildTab=json")
    // Another modal drops it.
    expect(withRecordModal(params("build=b-1&buildTab=json"), { kind: "endpoint", id: "e-1" }).toString()).toBe("endpoint=e-1")
  })

  it("reads a session and its tab", () => {
    expect(recordModalOf(params("session=s-1"))).toEqual({ kind: "session", id: "s-1" })
    expect(recordModalOf(params("session=s-1&sessionTab=json"))).toEqual({ kind: "session", id: "s-1", tab: "json" })
    expect(recordModalOf(params("session=s-1&sessionTab=feedback"))).toEqual({ kind: "session", id: "s-1", tab: "feedback" })
    expect(recordModalOf(params("session=s-1&sessionTab=connections"))).toEqual({ kind: "session", id: "s-1", tab: "connections" })
    expect(recordModalOf(params("session=s-1&sessionTab=pipeline"))).toEqual({ kind: "session", id: "s-1" })
    expect(withRecordModal(params("view=archived"), { kind: "session", id: "s-1", tab: "json" }).toString()).toBe(
      "view=archived&session=s-1&sessionTab=json",
    )
    // A build opened from it takes its place.
    expect(withRecordModal(params("session=s-1&sessionTab=json"), { kind: "build", id: "b-1" }).toString()).toBe("build=b-1")
  })

  it("is none without a modal key, or with an empty one", () => {
    expect(recordModalOf(params(""))).toBeNull()
    expect(recordModalOf(params("tab=hosts&build="))).toBeNull()
    expect(recordModalOf(params("buildFrom=b-1"))).toBeNull()
  })

  it("opens one modal when several are named", () => {
    expect(recordModalOf(params("endpoint=e-1&build=b-1"))?.kind).toBe("build")
  })
})

describe("withRecordModal", () => {
  it("keeps the page's own query and replaces the modal", () => {
    const p = params("tab=hosts&build=b-1")
    const next = withRecordModal(p, { kind: "new-build", factory: "bob", from: "b-1" })
    expect(next.toString()).toBe("tab=hosts&newBuild=bob&buildFrom=b-1")
    expect(p.toString()).toBe("tab=hosts&build=b-1") // not changed in place
    expect(withRecordModal(next, null).toString()).toBe("tab=hosts")
  })

  it("round-trips every modal", () => {
    const modals: RecordModal[] = [
      { kind: "build", id: "b-1" },
      { kind: "build", id: "b-1", tab: "overview" },
      { kind: "new-build", factory: "bob", from: null },
      { kind: "new-build", factory: "bob", from: "b-1" },
      { kind: "new-build", factory: "bob", from: "b-1", session: "s-1" },
      { kind: "new-build", factory: "archive", from: null, bundle: "b-1", target: "zip" },
      { kind: "endpoint", id: "e-1" },
      { kind: "new-endpoint", channel: "http", from: "e-1" },
    ]
    for (const m of modals) expect(recordModalOf(withRecordModal(params("q=1"), m))).toEqual(m)
  })
})

describe("recordModalKey", () => {
  it("is equal for equal modals only", () => {
    expect(recordModalKey({ kind: "build", id: "b-1" })).toBe(recordModalKey({ kind: "build", id: "b-1" }))
    expect(recordModalKey({ kind: "build", id: "b-1" })).not.toBe(recordModalKey({ kind: "build", id: "b-2" }))
    expect(recordModalKey({ kind: "new-build", factory: "bob", from: null })).not.toBe(
      recordModalKey({ kind: "new-build", factory: "bob", from: "b-1" }),
    )
    expect(recordModalKey(null)).toBe("")
  })
})

describe("leavesRecordModal", () => {
  const at = (pathname: string, search: string) => ({ pathname, search })

  it("is closing the modal, or putting another in its place", () => {
    const editing = at("/builds", "?newBuild=bob")
    expect(leavesRecordModal(editing, at("/builds", ""))).toBe(true)
    expect(leavesRecordModal(editing, at("/builds", "?build=b-1"))).toBe(true)
    expect(leavesRecordModal(editing, at("/builds", "?newBuild=bob&buildFrom=b-1"))).toBe(true)
    expect(leavesRecordModal(editing, at("/wiki", "?newBuild=bob"))).toBe(true)
  })

  it("is not a change to the page's own query", () => {
    expect(leavesRecordModal(at("/findings", "?endpoint=e-1"), at("/findings", "?ops=all&endpoint=e-1"))).toBe(false)
  })

  it("is not anything when no modal is open", () => {
    expect(leavesRecordModal(at("/builds", "?q=1"), at("/wiki", ""))).toBe(false)
  })
})

describe("searchOf", () => {
  it("is ?query, or nothing", () => {
    expect(searchOf(params("a=1"))).toBe("?a=1")
    expect(searchOf(params(""))).toBe("")
  })
})

describe("opening a modal over another", () => {
  const session: RecordModal = { kind: "session", id: "s-1" }
  const build: RecordModal = { kind: "build", id: "b-1" }

  it("knows another tab of a record is still it", () => {
    expect(sameRecord(session, { kind: "session", id: "s-1", tab: "connections" })).toBe(true)
    expect(sameRecord(build, { kind: "build", id: "b-1", tab: "targets" })).toBe(true)
    expect(sameRecord(session, { kind: "session", id: "s-2" })).toBe(false)
    expect(sameRecord(build, { kind: "new-build", factory: "bob", from: "b-1" })).toBe(false)
  })

  it("gives another record an entry of its own, so closing it returns to the one it was opened from", () => {
    // A session's build, a build's target's session: over the open one.
    expect(openMove(session, build, true)).toEqual({ replace: false, inApp: true })
    expect(openMove(build, session, false)).toEqual({ replace: false, inApp: true })
    // Over the page.
    expect(openMove(null, session, false)).toEqual({ replace: false, inApp: true })
  })

  it("puts another tab in the record's entry, as the record came", () => {
    expect(openMove(session, { kind: "session", id: "s-1", tab: "json" }, true)).toEqual({ replace: true, inApp: true })
    // Opened from a link: no entry of the app's under it, still.
    expect(openMove(build, { kind: "build", id: "b-1", tab: "pipeline" }, false)).toEqual({ replace: true, inApp: false })
  })

  it("moves a form on to what it made in its place", () => {
    expect(replaceMove({ kind: "new-build", factory: "bob", from: null }, true)).toEqual({ replace: true, inApp: true })
    expect(replaceMove({ kind: "new-build", factory: "bob", from: null }, false)).toEqual({ replace: true, inApp: false })
    expect(replaceMove(null, false)).toEqual({ replace: false, inApp: true })
  })
})
