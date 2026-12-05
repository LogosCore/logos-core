import { describe, expect, it } from "vitest"
import { eventFields, eventTimeText, eventTSV, pickerMs, type EventType } from "./event-sequence"

const level: EventType = {
  key: "battery_level",
  label: "Battery level",
  fields: [
    { key: "level", label: "level", type: "int", unit: "%" },
    { key: "charging", label: "charging", type: "bool" },
  ],
}

describe("event sequence", () => {
  it("shows an event's time to the millisecond", () => {
    const ms = new Date(2026, 11, 6, 10, 30, 0, 123).getTime()
    expect(eventTimeText(ms)).toBe("2026.12.06 10:30:00.123")
  })

  it("shows its fields as their types do, or as they came when it does not fit", () => {
    expect(eventFields(level, { cells: [80, false] })).toEqual([
      { label: "level", text: "80 %" },
      { label: "charging", text: "no" },
    ])
    expect(eventFields(level, { cells: [80] })[1].text).toBe("")
    expect(eventFields(level, { cells: ["sixty", false, 3], problem: "field level" })).toEqual([
      { label: "level", text: "sixty" },
      { label: "charging", text: "false" },
      { label: "#3", text: "3" },
    ])
    expect(eventFields(undefined, { cells: ["ac"], problem: "waiting" })).toEqual([{ label: "#1", text: "ac" }])
  })

  it("reads a picker's value", () => {
    expect(pickerMs("")).toBeNull()
    expect(pickerMs("nonsense")).toBeNull()
    expect(pickerMs("2026-12-06T10:30")).toBe(new Date(2026, 11, 6, 10, 30).getTime())
  })

  it("copies an event: its time, type and values, tab-separated", () => {
    expect(eventTSV({ seq: 0, index: 0, time: 1000, type: "power", cells: ["a\tc", null, 3] })).toBe(
      "1970-01-01T00:00:01.000Z\tpower\ta c\t\t3",
    )
  })
})
