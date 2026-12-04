import { describe, expect, it } from "vitest"
import { operationFileKeys, refreshKeysFor } from "./operation-files"

describe("what a group's change refetches", () => {
  it("files: the whole section", () => {
    expect(refreshKeysFor("FILES", "g")).toEqual([{ queryKey: operationFileKeys.all, exact: false }])
  })

  it("strategies: that group's alone", () => {
    expect(refreshKeysFor("STRATEGIES", "g")).toEqual([{ queryKey: ["operation-files", "strategies", "g"], exact: true }])
  })

  it("a download decided: the records, their counts and the group's strategies, not its files", () => {
    const keys = refreshKeysFor("RECORDS", "g")
    expect(keys).toEqual([
      { queryKey: ["operation-files", "distribution-records"], exact: false },
      { queryKey: ["operation-files", "distribution-record-facets", "g"], exact: true },
      { queryKey: ["operation-files", "strategies", "g"], exact: true },
    ])
    // A records list's key is under the prefix it refetches.
    const list = operationFileKeys.records({ groupId: "g", outcome: null, fileIds: null, channels: null, search: null })
    expect(list.slice(0, 2)).toEqual(keys[0].queryKey)
    expect(keys.some((k) => k.queryKey[1] === "files" || k.queryKey[1] === "groups")).toBe(false)
  })
})
