// Markdown from elsewhere, read the way its own tools read it.
//
// A copy of hocuspocus/src/markdown-fences.ts, which reads Markdown written
// through MCP and imports; this one serves the web app's paste. A change to
// either belongs in both.

/**
 * The language a fenced code block's info string names: its first word,
 * lowercased, as CommonMark suggests and GitHub and the rest read it.
 * "Mermaid", "python title=app.py", "{.mermaid}" (pandoc) → "mermaid",
 * "python", "mermaid". Null when there is none.
 */
export function fenceLanguage(info: string | null | undefined): string | null {
  const word = (info ?? "").trim().split(/[\s{}]+/).find(Boolean)
  if (!word) return null
  const name = word.replace(/^\./, "").toLowerCase()
  return name || null
}

const FENCE_OPEN = /^ {0,3}(`{3,}|~{3,})/
const AZURE_MERMAID_OPEN = /^ {0,3}:::\s*mermaid\s*$/i
const CONTAINER_CLOSE = /^ {0,3}:::\s*$/

/**
 * Rewrites Azure DevOps wiki diagrams (`::: mermaid` … `:::`) as the
 * ```mermaid fences everything else uses, so they come in as Mermaid code
 * blocks rather than run-together paragraphs. Text inside fenced code blocks
 * is never touched, and an opener with no closing `:::` is left as it was.
 */
export function azureMermaidToFences(markdown: string): string {
  if (!/:::\s*mermaid/i.test(markdown)) return markdown
  const lines = markdown.split("\n")
  const out: string[] = []
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const fence = FENCE_OPEN.exec(line)
    if (fence) {
      const end = closingFenceIndex(lines, i + 1, fence[1])
      out.push(...lines.slice(i, end + 1))
      i = end
      continue
    }
    if (AZURE_MERMAID_OPEN.test(line)) {
      let end = i + 1
      while (end < lines.length && !CONTAINER_CLOSE.test(lines[end])) end++
      if (end < lines.length) {
        const body = lines.slice(i + 1, end)
        const ticks = "`".repeat(Math.max(3, longestBacktickRun(body) + 1))
        out.push(`${ticks}mermaid`, ...body, ticks)
        i = end
        continue
      }
    }
    out.push(line)
  }
  return out.join("\n")
}

/** The line closing a fence opened with `marker`, or the last line. */
function closingFenceIndex(lines: string[], from: number, marker: string): number {
  const close = new RegExp(`^ {0,3}${marker[0] === "`" ? "`" : "~"}{${marker.length},}\\s*$`)
  for (let j = from; j < lines.length; j++) {
    if (close.test(lines[j])) return j
  }
  return lines.length - 1
}

function longestBacktickRun(lines: string[]): number {
  let longest = 0
  for (const line of lines) {
    for (const run of line.match(/`+/g) ?? []) longest = Math.max(longest, run.length)
  }
  return longest
}
