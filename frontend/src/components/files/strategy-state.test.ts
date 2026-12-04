import { describe, expect, it } from "vitest"
import type { FieldDef } from "@/components/modules/management/field-values"
import {
  downloadsProblem,
  filesSummary,
  moveItem,
  nextFileIndex,
  perFileProblem,
  ruleProblem,
  rulesText,
  ruleText,
  strategyCopyItems,
  strategyParamPairs,
  strategyPatch,
  strategyStateAt,
} from "./strategy-state"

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

  it("is used up once a sequence gave each file its share; never one with no files", () => {
    const seq = { active: true, availableDownloads: 9, rolling: "SEQUENTIAL" as const, perFile: 2 }
    expect(strategyStateAt({ ...seq, files: [{ grants: 2 }, { grants: 1 }] }, now)).toBe("ACTIVE")
    expect(strategyStateAt({ ...seq, files: [{ grants: 2 }, { grants: 2 }] }, now)).toBe("USED_UP")
    expect(strategyStateAt({ ...seq, rolling: "IN_TURN", files: [{ grants: 2 }, { grants: 2 }] }, now)).toBe("ACTIVE")
    expect(strategyStateAt({ ...seq, files: [] }, now)).toBe("ACTIVE")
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

describe("strategy files", () => {
  const there = { id: "x" }
  const files = (...grants: (number | null)[]) => grants.map((g) => (g === null ? { grants: 0, file: null } : { grants: g, file: there }))

  it("names the file the next download gets, as core picks it among those there", () => {
    expect(nextFileIndex({ rolling: "IN_TURN", granted: 4, files: files(2, 1, 1) })).toBe(1)
    expect(nextFileIndex({ rolling: "IN_TURN", granted: 3, files: files(0, null, 0) })).toBe(2)
    expect(nextFileIndex({ rolling: "LEAST_DOWNLOADED", granted: 0, files: files(3, 1, 1) })).toBe(1)
    expect(nextFileIndex({ rolling: "LEAST_DOWNLOADED", granted: 0, files: files(3, null, 2) })).toBe(2)
    expect(nextFileIndex({ rolling: "SEQUENTIAL", perFile: 2, granted: 0, files: files(2, 1, 0) })).toBe(1)
    expect(nextFileIndex({ rolling: "SEQUENTIAL", perFile: 1, granted: 0, files: files(1, 1) })).toBeNull()
    expect(nextFileIndex({ rolling: "RANDOM", granted: 0, files: files(0, 0) })).toBeNull()
    expect(nextFileIndex({ rolling: "IN_TURN", granted: 0, files: files(null) })).toBeNull()
  })

  it("says how many files and how they roll", () => {
    expect(filesSummary({ rolling: "IN_TURN", files: [] })).toBe("No files")
    expect(filesSummary({ rolling: "RANDOM", files: [1] })).toBe("1 file")
    expect(filesSummary({ rolling: "LEAST_DOWNLOADED", files: [1, 2, 3] })).toBe("3 files · least downloaded")
    expect(filesSummary({ rolling: "SEQUENTIAL", perFile: 1000, files: [1, 2] })).toBe("2 files · sequential, 1,000 each")
  })

  it("moves one file within the order", () => {
    expect(moveItem(["a", "b", "c"], 2, 0)).toEqual(["c", "a", "b"])
    expect(moveItem(["a", "b", "c"], 0, 1)).toEqual(["b", "a", "c"])
    expect(moveItem(["a", "b", "c"], 1, 9)).toEqual(["a", "c", "b"])
    expect(moveItem(["a", "b"], 5, 0)).toEqual(["a", "b"])
  })

  it("takes a whole number of downloads per file, 1 or more", () => {
    expect(perFileProblem(" 3 ")).toBeNull()
    expect(perFileProblem("0")).toBe("A whole number, 1 or more")
    expect(perFileProblem("x")).toBe("A whole number, 1 or more")
    expect(perFileProblem("2147483648")).toBe("At most 2147483647")
  })
})

describe("strategy rules", () => {
  it("read as core writes them", () => {
    expect(ruleText({ path: "headers.user-agent", op: "CONTAINS", value: "Firefox" })).toBe('headers.user-agent contains "Firefox"')
    expect(ruleText({ path: "headers.referer", op: "MISSING", value: "" })).toBe("headers.referer is missing")
    const two = [
      { path: "headers.user-agent", op: "CONTAINS" as const, value: "Firefox" },
      { path: "address", op: "NOT_IN_NETWORK" as const, value: "10.0.0.0/8" },
    ]
    expect(rulesText([], "ALL")).toBe("")
    expect(rulesText(two.slice(0, 1), "ANY")).toBe('Only if headers.user-agent contains "Firefox"')
    expect(rulesText(two, "ALL")).toBe('Only if headers.user-agent contains "Firefox" · address is not in "10.0.0.0/8"')
    expect(rulesText(two, "ANY")).toBe('Only if any: headers.user-agent contains "Firefox" · address is not in "10.0.0.0/8"')
  })

  it("say what core would refuse", () => {
    expect(ruleProblem({ path: "headers.user-agent", op: "CONTAINS", value: "x" })).toBeNull()
    expect(ruleProblem({ path: " ", op: "EQUALS", value: "x" })).toMatch(/^A field/)
    expect(ruleProblem({ path: "headers..ua", op: "EQUALS", value: "x" })).toMatch(/single dots/)
    expect(ruleProblem({ path: "method", op: "EQUALS", value: "" })).toBeNull()
    expect(ruleProblem({ path: "method", op: "NOT_ENDS_WITH", value: "" })).toBe("A value to look for")
    expect(ruleProblem({ path: "method", op: "PRESENT", value: "" })).toBeNull()
    expect(ruleProblem({ path: "ua", op: "MATCHES", value: "(a" })).toBe("Not a regular expression")
    expect(ruleProblem({ path: "address", op: "IN_NETWORK", value: "10.0.0.0/8, 2001:db8::/32 203.0.113.7" })).toBeNull()
    expect(ruleProblem({ path: "address", op: "IN_NETWORK", value: " , " })).toMatch(/^A network at least/)
    expect(ruleProblem({ path: "address", op: "NOT_IN_NETWORK", value: "10.0.0.0/33" })).toBe('"10.0.0.0/33" is no address or network')
    expect(ruleProblem({ path: "address", op: "IN_NETWORK", value: "10.0.0.256" })).toBe('"10.0.0.256" is no address or network')
  })
})

describe("a strategy's change", () => {
  const was = {
    fileIds: ["a", "b"],
    rolling: "IN_TURN" as const,
    perFile: null,
    rules: [{ path: "method", op: "EQUALS" as const, value: "GET" }],
    rulesMatch: "ALL" as const,
    channel: "http-1",
    params: { path: "/x", content_type: "application/octet-stream" },
    availableDownloads: 5,
    active: true,
    activeUntil: "2026-12-31T10:00:00Z",
  }

  it("is nothing when nothing changed", () => {
    expect(strategyPatch(was, { ...was, fileIds: [...was.fileIds], params: { ...was.params } })).toEqual({})
  })

  it("is what changed alone: the downloads are not put back", () => {
    expect(strategyPatch(was, { ...was, active: false })).toEqual({ active: false })
    expect(strategyPatch(was, { ...was, fileIds: ["b", "a"] })).toEqual({ fileIds: ["b", "a"] })
    expect(strategyPatch(was, { ...was, availableDownloads: 9 })).toEqual({ availableDownloads: 9 })
    expect(strategyPatch(was, { ...was, rules: [] })).toEqual({ rules: [] })
  })

  it("an end taken off is empty", () => {
    expect(strategyPatch(was, { ...was, activeUntil: null })).toEqual({ activeUntil: "" })
  })

  it("a sequence takes its share; a channel its params", () => {
    expect(strategyPatch(was, { ...was, rolling: "SEQUENTIAL", perFile: 3 })).toEqual({ rolling: "SEQUENTIAL", perFile: 3 })
    expect(strategyPatch({ ...was, rolling: "SEQUENTIAL", perFile: 3 }, { ...was, rolling: "SEQUENTIAL", perFile: 4 })).toEqual({ perFile: 4 })
    expect(strategyPatch(was, { ...was, channel: "http-2" })).toEqual({ channel: "http-2", params: was.params })
    expect(strategyPatch(was, { ...was, params: { path: "/y" } })).toEqual({ params: { path: "/y" } })
  })
})
