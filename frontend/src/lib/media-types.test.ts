import { describe, expect, test } from "vitest"
import { MEDIA_TYPES, matchMediaTypes } from "./media-types"

const types = (q: string) => matchMediaTypes(q).map((m) => m.type)

describe("media types", () => {
  test("each listed once, as a Content-Type says it", () => {
    const all = MEDIA_TYPES.map((m) => m.type)
    expect(new Set(all).size).toBe(all.length)
    for (const t of all) {
      // The HTTP channel's content_type pattern, a fair stand-in for any.
      expect(t).toMatch(/^[\w.+-]+\/[\w.+-]+( *; *[\w.+-]+=[\w.+-]+)*$/)
    }
    for (const m of MEDIA_TYPES) {
      for (const e of m.extensions) expect(e).toMatch(/^[a-z0-9]+$/)
    }
  })

  test("an empty query: all, application/octet-stream first", () => {
    expect(types("")).toEqual(MEDIA_TYPES.map((m) => m.type).slice(0, 50))
    expect(types("  ")[0]).toBe("application/octet-stream")
  })

  test("by extension, with or without its dot, the whole one first", () => {
    expect(types("exe").slice(0, 2)).toEqual([
      "application/vnd.microsoft.portable-executable",
      "application/x-msdownload",
    ])
    expect(types(".PDF")[0]).toBe("application/pdf")
    // doc: Word 97-2003 first, then docx and docm, which start with it.
    expect(types("doc").slice(0, 3)).toEqual([
      "application/msword",
      "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
      "application/vnd.ms-word.document.macroEnabled.12",
    ])
  })

  test("by any part of the type or the name", () => {
    expect(types("image/")).toEqual(MEDIA_TYPES.filter((m) => m.type.startsWith("image/")).map((m) => m.type))
    expect(types("svg+")).toEqual(["image/svg+xml"])
    expect(types("installer")).toEqual(["application/x-msi"])
    expect(types("Excel")).toContain("application/vnd.ms-excel")
  })

  test("a type typed whole: itself, first", () => {
    expect(types("application/zip")[0]).toBe("application/zip")
    expect(types("text/plain; charset=utf-8")).toEqual(["text/plain; charset=utf-8"])
  })

  test("nothing it knows", () => {
    expect(types("application/x-something-else")).toEqual([])
  })
})
