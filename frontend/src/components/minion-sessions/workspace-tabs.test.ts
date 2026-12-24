import { describe, expect, it } from "vitest"
import { fileBrowserTabId, mediaTabId, regBrowserTabId, workspaceTab } from "./workspace-tabs"

describe("workspaceTab", () => {
  it("reads every session workspace tab kind", () => {
    expect(workspaceTab("session-1")).toEqual({ kind: "console", sessionId: "session-1" })
    expect(workspaceTab(fileBrowserTabId("session-1"))).toEqual({ kind: "files", sessionId: "session-1" })
    expect(workspaceTab(regBrowserTabId("session-1"))).toEqual({ kind: "registry", sessionId: "session-1" })
    expect(workspaceTab(mediaTabId("session-1"))).toEqual({ kind: "media", sessionId: "session-1" })
  })

  it("keeps Media distinct from other prefixed tabs", () => {
    expect(workspaceTab("media:files:session-1")).toEqual({ kind: "media", sessionId: "files:session-1" })
    expect(mediaTabId("session-1")).toBe("media:session-1")
  })
})
