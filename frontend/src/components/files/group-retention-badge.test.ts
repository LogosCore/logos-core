import { describe, expect, it } from "vitest"
import { formatAutoDeleteRemaining } from "./retention-format"

describe("formatAutoDeleteRemaining", () => {
  const now = Date.parse("2026-12-12T12:00:00Z")

  it("formats remaining days when >= 24h", () => {
    expect(formatAutoDeleteRemaining("2026-12-19T12:00:00Z", now)).toBe("Auto-deletes in 7d")
    expect(formatAutoDeleteRemaining("2026-12-14T00:00:00Z", now)).toBe("Auto-deletes in 2d")
  })

  it("formats remaining hours when < 24h", () => {
    expect(formatAutoDeleteRemaining("2026-12-12T17:30:00Z", now)).toBe("Auto-deletes in 6h")
  })

  it("reports soon when past due", () => {
    expect(formatAutoDeleteRemaining("2026-12-12T11:59:00Z", now)).toBe("Auto-deletes soon")
  })
})
