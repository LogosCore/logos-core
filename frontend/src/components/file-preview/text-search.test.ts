import { describe, expect, it } from "vitest"
import { highlightTextLine, searchTextLines, splitTextLines } from "./text-search"

describe("splitTextLines", () => {
  it("normalizes CRLF/CR and drops one trailing newline sentinel", () => {
    expect(splitTextLines("")).toEqual([])
    expect(splitTextLines("a\r\nb\r\n")).toEqual(["a", "b"])
    expect(splitTextLines("a\nb\n\n")).toEqual(["a", "b", ""])
  })
})

describe("searchTextLines and highlightTextLine", () => {
  const sample = [
    "Address          Size     Section  Symbol",
    "0000000140001000 00000048 .text    main.main",
    "0000000140001050 00000120 .text    crypto/tls.(*Conn).Handshake",
    "0000000140090000 00000010 .rdata   main.buildVersion",
  ]

  it("returns all rows with 1-based line numbers when query is empty", () => {
    const res = searchTextLines(sample, "", false)
    expect(res.rows).toHaveLength(4)
    expect(res.rows[0]).toEqual({ lineNumber: 1, text: sample[0], matched: false })
    expect(res.matchRowIndices).toEqual([])
    expect(res.totalMatches).toBe(0)
  })

  it("matches case-insensitively and counts multiple hits per line", () => {
    const res = searchTextLines(sample, "MAIN", false)
    expect(res.rows).toHaveLength(4)
    expect(res.matchRowIndices).toEqual([1, 3])
    expect(res.totalMatches).toBe(3)
  })

  it("filters to matching lines while preserving original 1-based line numbers", () => {
    const res = searchTextLines(sample, "handshake", true)
    expect(res.rows).toEqual([
      {
        lineNumber: 3,
        text: "0000000140001050 00000120 .text    crypto/tls.(*Conn).Handshake",
        matched: true,
      },
    ])
    expect(res.matchRowIndices).toEqual([0])
    expect(res.totalMatches).toBe(1)
  })

  it("preserves whitespace in query and splits highlight segments", () => {
    const res = searchTextLines(sample, " main.", true)
    expect(res.rows.map((r) => r.lineNumber)).toEqual([2, 4])
    expect(highlightTextLine("0040 .text main.main", "main")).toEqual([
      { text: "0040 .text ", hit: false },
      { text: "main", hit: true },
      { text: ".", hit: false },
      { text: "main", hit: true },
    ])
  })
})
