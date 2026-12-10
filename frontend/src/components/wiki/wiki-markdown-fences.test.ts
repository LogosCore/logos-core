import { describe, expect, it } from "vitest"
import { azureMermaidToFences, fenceLanguage } from "./wiki-markdown-fences"
import { looksLikeMarkdown } from "./wiki-markdown-paste"

// Kept in step with hocuspocus/src/__tests__/markdown-fences.test.ts: the
// two files are copies.

describe("fenceLanguage", () => {
  it("reads the first word, lowercased", () => {
    expect(fenceLanguage("mermaid")).toBe("mermaid")
    expect(fenceLanguage("Mermaid")).toBe("mermaid")
    expect(fenceLanguage('  python title="app.py"')).toBe("python")
    expect(fenceLanguage("{.mermaid}")).toBe("mermaid")
    expect(fenceLanguage("c++")).toBe("c++")
    expect(fenceLanguage("")).toBeNull()
  })
})

describe("azureMermaidToFences", () => {
  it("turns an Azure DevOps mermaid block into a mermaid fence", () => {
    expect(azureMermaidToFences("Intro\n\n::: mermaid\ngraph LR\n  a --> b\n:::\n\nAfter")).toBe(
      "Intro\n\n```mermaid\ngraph LR\n  a --> b\n```\n\nAfter",
    )
  })

  it("leaves an unclosed block and one inside a fence alone", () => {
    const unclosed = "::: mermaid\ngraph LR\n  a --> b"
    expect(azureMermaidToFences(unclosed)).toBe(unclosed)
    const fenced = "```\n::: mermaid\ngraph LR\n:::\n```"
    expect(azureMermaidToFences(fenced)).toBe(fenced)
  })

  it("uses a longer fence around backticks", () => {
    expect(azureMermaidToFences('::: mermaid\ngraph LR\n  a["```"] --> b\n:::')).toBe(
      '````mermaid\ngraph LR\n  a["```"] --> b\n````',
    )
  })
})

describe("looksLikeMarkdown", () => {
  it("takes a pasted Azure DevOps diagram alone as Markdown", () => {
    expect(looksLikeMarkdown("::: mermaid\ngraph LR\n  a --> b\n:::")).toBe(true)
  })
})
