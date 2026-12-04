import { describe, expect, it } from "vitest"
import type { FieldDef } from "@/components/modules/management/field-values"
import { downloadsProblem, strategyCopyItems, strategyParamPairs, strategyStateAt } from "./strategy-state"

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

describe("strategy param pairs", () => {
  it("every param the channel gets as key=value, a secret masked, a value with a space quoted", () => {
    const withDefault = (f: FieldDef, d: unknown) => ({ ...f, default: d }) as FieldDef
    const fields = [
      field("save_as", "string", 2, "Saved as"),
      field("path", "string", 1, "Path"),
      field("token", "secret", 0),
      withDefault(field("content_type", "string", 3), "image/png"),
      field("size", "bytes", 4),
    ]
    const pairs = strategyParamPairs({ path: "/my files/x", token: "s3cret", save_as: "a.exe", size: 2048 }, fields)
    expect(pairs.map((p) => p.path)).toEqual(["token", "path", "save_as", "content_type", "size"])
    expect(pairs[0].text).not.toContain("s3cret")
    expect(pairs.slice(1)).toEqual([
      { path: "path", text: '"/my files/x"' },
      { path: "save_as", text: "a.exe" },
      { path: "content_type", text: "image/png" },
      { path: "size", text: '"2 KiB"' },
    ])
    expect(strategyParamPairs(null, [])).toEqual([])
  })
})
