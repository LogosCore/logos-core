import { describe, expect, test } from "vitest"
import { initialSpeed, speedField, speedOf } from "./upload-speed"
import type { ConsoleCommand } from "./command-bar"

// Upload here's Max speed row (docs: contracts/task-results-and-actions.md,
// Max speed): only a command that declares max_rate has one; it starts from
// the command's default, and what it shows is the task's max_rate.

function command(fields: Partial<ConsoleCommand["fields"][number]>[]): Pick<ConsoleCommand, "fields"> {
  return { fields: fields as ConsoleCommand["fields"] }
}

describe("upload speed", () => {
  test("a command that declares max_rate has the row; one without does not", () => {
    const capped = command([{ key: "max_rate", type: "bytes", default: 0 }])
    const stream = command([{ key: "stream", type: "stream" }, { key: "path", type: "string" }])
    expect(speedField(capped)?.key).toBe("max_rate")
    expect(speedField(stream)).toBeUndefined()
  })

  test("it starts from the command's default, in the largest unit that keeps it whole", () => {
    const of = (def: unknown) => initialSpeed(command([{ key: "max_rate", type: "bytes", default: def }]).fields[0])
    expect(of(0)).toEqual({ kind: "bytes", text: "0", unit: "B" })
    expect(of(1 << 16)).toEqual({ kind: "bytes", text: "64", unit: "KiB" })
    expect(of(1 << 20)).toEqual({ kind: "bytes", text: "1", unit: "MiB" })
    // A default that is not a whole number of bytes, or none at all: none.
    expect(of(1500.7)).toEqual({ kind: "bytes", text: "1500", unit: "B" })
    expect(of(undefined)).toEqual({ kind: "bytes", text: "0", unit: "B" })
    expect(of("fast")).toEqual({ kind: "bytes", text: "0", unit: "B" })
  })

  test("what it shows is the task's max_rate, bytes a second", () => {
    expect(speedOf({ kind: "bytes", text: "64", unit: "KiB" })).toEqual({ value: 1 << 16 })
    expect(speedOf({ kind: "bytes", text: " 1.5 ", unit: "MiB" })).toEqual({ value: 1572864 })
    expect(speedOf({ kind: "bytes", text: "0", unit: "GiB" })).toEqual({ value: 0 })
    // A fraction of a byte rounds to the nearest one.
    expect(speedOf({ kind: "bytes", text: "0.4", unit: "B" })).toEqual({ value: 0 })
    expect(speedOf({ kind: "bytes", text: "0.6", unit: "B" })).toEqual({ value: 1 })
  })

  test("what does not read says why", () => {
    expect(speedOf({ kind: "bytes", text: "", unit: "B" })).toEqual({ problem: "Give a speed, or 0 for none" })
    expect(speedOf({ kind: "bytes", text: "-1", unit: "B" })).toEqual({ problem: "A speed is bytes a second: 0 or more" })
    expect(speedOf({ kind: "bytes", text: "fast", unit: "B" })).toEqual({ problem: "A speed is bytes a second: 0 or more" })
    expect(speedOf({ kind: "bytes", text: "1e30", unit: "B" })).toEqual({ problem: "That speed is more than a task can say" })
  })
})
