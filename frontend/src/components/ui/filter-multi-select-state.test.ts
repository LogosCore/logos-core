import { describe, expect, test } from "vitest"
import { filterLabel, matchingOptions, pickedOffered, togglePicked, type FilterOption } from "./filter-multi-select-state"

const OPTIONS: FilterOption[] = [
  { value: "a", label: "setup.exe", count: 4 },
  { value: "b", label: "agent.zip", hint: "http", count: 2 },
  { value: "c", label: "Notes.TXT", count: 1 },
]
const FILES = { one: "file", many: "files" }

describe("filter multi-select", () => {
  test("the trigger's words", () => {
    expect(filterLabel([], OPTIONS, FILES)).toBe("All files")
    expect(filterLabel(["b"], OPTIONS, FILES)).toBe("agent.zip")
    expect(filterLabel(["gone"], OPTIONS, FILES)).toBe("1 file")
    expect(filterLabel(["a", "c"], OPTIONS, FILES)).toBe("2 files")
  })

  test("a search, word by word, case aside", () => {
    expect(matchingOptions(OPTIONS, "  ")).toBe(OPTIONS)
    expect(matchingOptions(OPTIONS, "notes").map((o) => o.value)).toEqual(["c"])
    expect(matchingOptions(OPTIONS, "ZIP http").map((o) => o.value)).toEqual(["b"])
    expect(matchingOptions(OPTIONS, "zip ftp")).toEqual([])
  })

  test("a toggle keeps the options' order", () => {
    expect(togglePicked([], "c", OPTIONS)).toEqual(["c"])
    expect(togglePicked(["c"], "a", OPTIONS)).toEqual(["a", "c"])
    expect(togglePicked(["a", "c"], "a", OPTIONS)).toEqual(["c"])
  })

  test("values no option offers are dropped", () => {
    expect(pickedOffered(["a", "gone", "c"], OPTIONS)).toEqual(["a", "c"])
    expect(pickedOffered(["a"], [])).toEqual([])
  })
})
