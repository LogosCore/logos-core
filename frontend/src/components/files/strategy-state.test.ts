import { describe, expect, it } from "vitest"
import type { FieldDef } from "@/components/modules/management/field-values"
import { downloadsProblem, strategyCopyItems, strategyStateAt, strategySummary } from "./strategy-state"

const now = Date.parse("2026-11-26T12:00:00Z")
const past = "2026-11-26T11:59:00Z"
const future = "2026-11-26T12:01:00Z"

describe("strategy state", () => {
  it("is off before all, then ended (at its end too), then used up, else active", () => {
    expect(strategyStateAt({ active: true, availableDownloads: 3 }, now)).toBe("ACTIVE")
    expect(strategyStateAt({ active: true, availableDownloads: 1, activeUntil: future }, now)).toBe("ACTIVE")
    expect(strategyStateAt({ active: false, availableDownloads: 3, activeUntil: past }, now)).toBe("INACTIVE")
    expect(strategyStateAt({ active: true, availableDownloads: 3, activeUntil: past }, now)).toBe("EXPIRED")
    expect(strategyStateAt({ active: true, availableDownloads: 3, activeUntil: "2026-11-26T12:00:00Z" }, now)).toBe("EXPIRED")
    expect(strategyStateAt({ active: true, availableDownloads: 0, activeUntil: past }, now)).toBe("EXPIRED")
    expect(strategyStateAt({ active: true, availableDownloads: 0, activeUntil: null }, now)).toBe("USED_UP")
  })

  it("takes a whole number of downloads, 0 or more", () => {
    expect(downloadsProblem("0")).toBeNull()
    expect(downloadsProblem(" 25 ")).toBeNull()
    expect(downloadsProblem("")).toBe("A whole number, 0 or more")
    expect(downloadsProblem("-1")).toBe("A whole number, 0 or more")
    expect(downloadsProblem("1.5")).toBe("A whole number, 0 or more")
    expect(downloadsProblem("2147483648")).toBe("At most 2147483647")
  })
})

const field = (key: string, type: string, order: number, label = ""): FieldDef =>
  ({ key, type, order, label, required: false, advanced: false, platforms: [] }) as unknown as FieldDef

describe("strategy summary", () => {
  const fields = [field("save_as", "string", 2, "Saved as"), field("path", "string", 1, "Path"), field("token", "secret", 0), field("size", "bytes", 3)]

  it("shows the summary's params that are set, in its order", () => {
    expect(strategySummary({ path: "/x", save_as: "a.exe" }, fields, ["save_as", "path"])).toEqual([
      { key: "save_as", label: "Saved as", text: "a.exe" },
      { key: "path", label: "Path", text: "/x" },
    ])
    expect(strategySummary({ save_as: "a.exe" }, fields, ["path"])).toEqual([])
    expect(strategySummary({ path: "/x" }, fields, ["gone"])).toEqual([])
  })

  it("without one, the first two set in field order, no secret, values formatted", () => {
    expect(strategySummary({ token: "t", size: 2048, save_as: "a.exe" }, fields, [])).toEqual([
      { key: "save_as", label: "Saved as", text: "a.exe" },
      { key: "size", label: "size", text: "2 KiB" },
    ])
    expect(strategySummary(null, fields, [])).toEqual([])
  })
})

describe("strategy copy items", () => {
  it("every param with a value, in the fields' order: its own, else the channel's default, copied raw", () => {
    const withDefault = (f: FieldDef, d: unknown) => ({ ...f, default: d }) as FieldDef
    const fields = [
      field("save_as", "string", 2, "Saved as"),
      field("path", "string", 1, "Path"),
      field("token", "secret", 0),
      withDefault(field("content_type", "string", 3, "Content type"), "application/octet-stream"),
      field("tags", "string_list", 4),
      field("unset", "string", 5),
    ]
    const items = strategyCopyItems({ path: "/x y", token: "s3cret", tags: ["a", "b"], save_as: "" }, fields)
    expect(items.map((i) => [i.key, i.label, i.text, i.isDefault])).toEqual([
      ["token", "token", "s3cret", false],
      ["path", "Path", "/x y", false],
      ["content_type", "Content type", "application/octet-stream", true],
      ["tags", "tags", '["a","b"]', false],
    ])
    // The menu shows a secret masked; it copies it whole.
    expect(items[0].preview).not.toContain("s3cret")
  })
})
