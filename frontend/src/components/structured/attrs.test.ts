import { readFileSync } from "node:fs"
import { resolve } from "node:path"
import { describe, expect, test } from "vitest"
import { attrPairs, pairsText, wordsMatcher } from "./attrs"

interface Case {
  why: string
  attrs: Record<string, unknown>
  text: string
}

describe("structured attrs", () => {
  // The cases core's models.AttrPairsText is tested against too: core
  // searches distribution records by the text this writes.
  test("path=value text, as core writes it", () => {
    const cases = JSON.parse(readFileSync(resolve(__dirname, "../../../../core/pkg/models/testdata/attr-pairs.json"), "utf8")) as Case[]
    expect(cases.length).toBeGreaterThan(4)
    for (const c of cases) expect(pairsText(attrPairs(c.attrs)), c.why).toBe(c.text)
  })

  test("every word, case aside", () => {
    const text = "granted setup.exe http-1 headers.user-agent=curl/8"
    expect(wordsMatcher("")(text)).toBe(true)
    expect(wordsMatcher("  CURL   setup ")(text)).toBe(true)
    expect(wordsMatcher("user-agent=curl refused")(text)).toBe(false)
  })
})
