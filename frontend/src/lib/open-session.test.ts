import { describe, expect, it } from "vitest"
import { paneSessionNow, setConsoleTask, setPaneSession } from "./open-session"

describe("open session", () => {
  it("gives the task of the console in front alone", () => {
    setConsoleTask("a", "t1")
    setConsoleTask("b", "t2")
    setPaneSession({ id: "a", view: "console" })
    expect(paneSessionNow()).toEqual({ id: "a", view: "console", taskId: "t1" })
    setPaneSession({ id: "b", view: "files" })
    expect(paneSessionNow()).toEqual({ id: "b", view: "files" })
    setConsoleTask("a", null)
    setPaneSession({ id: "a", view: "console" })
    expect(paneSessionNow()).toEqual({ id: "a", view: "console" })
    setPaneSession(null)
    expect(paneSessionNow()).toBeNull()
  })
})
