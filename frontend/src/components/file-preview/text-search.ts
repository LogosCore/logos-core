/** Cap per-line highlight spans so a 1-char search on very wide lines never bloats the DOM. */
const MAX_HIGHLIGHTS_PER_LINE = 64

export interface TextLineRow {
  /** 1-based line number in the original file. */
  lineNumber: number
  text: string
  matched: boolean
}

export interface TextSearchResult {
  rows: TextLineRow[]
  /** Indices into `rows` that contain at least one match. */
  matchRowIndices: number[]
  /** Total substring occurrences across all lines. */
  totalMatches: number
}

export interface HighlightSegment {
  text: string
  hit: boolean
}

/** Splits text into lines, normalizing CRLF/CR and dropping a single trailing newline sentinel. */
export function splitTextLines(text: string): string[] {
  if (text.length === 0) return []
  const normalized = text.includes("\r") ? text.replace(/\r\n/g, "\n").replace(/\r/g, "\n") : text
  const parts = normalized.split("\n")
  if (parts.length > 1 && parts[parts.length - 1] === "") {
    parts.pop()
  }
  return parts
}

/**
 * Case-insensitive substring search across lines. Preserves leading/trailing
 * whitespace in `query` so boundary searches (e.g. `" main"` or `".text "`) work.
 */
export function searchTextLines(
  lines: readonly string[],
  query: string,
  matchingOnly: boolean,
): TextSearchResult {
  if (query.length === 0) {
    const rows: TextLineRow[] = new Array(lines.length)
    for (let i = 0; i < lines.length; i++) {
      rows[i] = { lineNumber: i + 1, text: lines[i], matched: false }
    }
    return { rows, matchRowIndices: [], totalMatches: 0 }
  }

  const needle = query.toLowerCase()
  const nLen = needle.length
  const rows: TextLineRow[] = []
  const matchRowIndices: number[] = []
  let totalMatches = 0

  for (let i = 0; i < lines.length; i++) {
    const text = lines[i]
    const hay = text.toLowerCase()
    let pos = hay.indexOf(needle)
    const matched = pos !== -1
    if (matched) {
      while (pos !== -1) {
        totalMatches++
        pos = hay.indexOf(needle, pos + nLen)
      }
    }
    if (!matchingOnly || matched) {
      const rowIndex = rows.length
      rows.push({ lineNumber: i + 1, text, matched })
      if (matched) matchRowIndices.push(rowIndex)
    }
  }

  return { rows, matchRowIndices, totalMatches }
}

/** Splits one visible line into plain and matched segments for `<mark>` rendering. */
export function highlightTextLine(text: string, query: string): HighlightSegment[] {
  if (query.length === 0 || text.length === 0) return [{ text, hit: false }]
  const needle = query.toLowerCase()
  const hay = text.toLowerCase()
  const nLen = needle.length

  let pos = hay.indexOf(needle)
  if (pos === -1) return [{ text, hit: false }]

  const out: HighlightSegment[] = []
  let cursor = 0
  let hits = 0
  while (pos !== -1 && hits < MAX_HIGHLIGHTS_PER_LINE) {
    if (pos > cursor) {
      out.push({ text: text.slice(cursor, pos), hit: false })
    }
    out.push({ text: text.slice(pos, pos + nLen), hit: true })
    cursor = pos + nLen
    hits++
    pos = hay.indexOf(needle, cursor)
  }
  if (cursor < text.length) {
    out.push({ text: text.slice(cursor), hit: false })
  }
  return out
}
