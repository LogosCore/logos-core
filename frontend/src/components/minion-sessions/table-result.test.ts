import { describe, expect, it } from "vitest"
import { formatDateTime } from "@/lib/date-format"
import { cellText, cellValue, durationText, firstDirection, gridTemplate, isNumeric, rowTSV } from "./table-result"

describe("a table's cells", () => {
  it("show as their column's type", () => {
    expect(cellText({ type: "string" }, "ann")).toBe("ann")
    expect(cellText({ type: "int", unit: "ms" }, 250)).toBe("250 ms")
    expect(cellText({ type: "int" }, "9007199254740993")).toBe("9007199254740993")
    expect(cellText({ type: "number", unit: "%" }, 12.5)).toBe("12.5 %")
    expect(cellText({ type: "bool" }, true)).toBe("yes")
    expect(cellText({ type: "bool" }, false)).toBe("no")
    expect(cellText({ type: "bytes" }, 1024)).toMatch(/1(\.0)? KB/)
    expect(cellText({ type: "duration" }, 90_000)).toBe("1m 30s")
    expect(cellText({ type: "datetime" }, 1793347920)).toBe(formatDateTime(1793347920 * 1000))
    expect(cellText({ type: "url" }, "https://example.com")).toBe("https://example.com")
    expect(cellText({ type: "type 9" }, 3)).toBe("3")
    expect(cellText({ type: "string" }, null)).toBe("")
  })

  it("write durations as the app does", () => {
    expect(durationText(250)).toBe("250ms")
    expect(durationText(1500)).toBe("1.5s")
    expect(durationText(60_000)).toBe("1m")
    expect(durationText(7_205_000)).toBe("2h 5s")
    expect(durationText(90_061_000)).toBe("1d 1h 1m 1s")
  })

  it("copy as their values, a row tab-separated", () => {
    expect(cellValue(1024)).toBe("1024")
    expect(cellValue(true)).toBe("true")
    expect(cellValue(null)).toBe("")
    expect(rowTSV(["a\tb", 1, null, "c\nd"])).toBe("a b\t1\t\tc d")
  })

  it("take their widths and first sort by type", () => {
    expect(gridTemplate([{ type: "string" }, { type: "bytes" }, { type: "bool" }])).toBe("minmax(8rem,1fr) 6.5rem 4.5rem")
    expect(isNumeric("bytes")).toBe(true)
    expect(isNumeric("datetime")).toBe(false)
    expect(firstDirection("datetime")).toBe("DESC")
    expect(firstDirection("string")).toBe("ASC")
  })
})
