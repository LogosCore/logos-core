import { describe, expect, it } from "vitest"
import { mediaSessionLabel } from "./session-media-label"

describe("mediaSessionLabel", () => {
  const sessions = [
    { id: "session-a", number: 7, host: "dc01", user: "root" },
    { id: "session-b", number: 8, host: "dc01", user: "alice" },
  ]

  it("distinguishes sessions of one machine by number and host user", () => {
    expect(mediaSessionLabel(sessions, "session-a")).toBe("#7 root@dc01")
    expect(mediaSessionLabel(sessions, "session-b")).toBe("#8 alice@dc01")
  })

  it("keeps purged and missing sessions identifiable", () => {
    expect(mediaSessionLabel(sessions, "session-purged")).toBe("Session session-purged")
    expect(mediaSessionLabel(sessions, null)).toBe("Unknown session")
  })
})
