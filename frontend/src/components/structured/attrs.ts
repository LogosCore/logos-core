// Structured records' fields (a module's log line's attrs, a distribution
// record's details): each source has its own structure, so nothing here
// knows a key. Flattened to path=value pairs for a one-line preview and the
// search, nested objects by their dotted paths. core's models.AttrPairsText
// writes the same text (the cases of core/pkg/models/testdata/
// attr-pairs.json hold both to it).

/** One attr of a record, flattened: a nested object's by its dotted path. */
export interface AttrPair {
  /** "headers.accept": the detail pane's path too. */
  path: string
  /** Its value as the one-line preview writes it: quoted when it holds a space, a quote or "=". */
  text: string
}

export function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null && !Array.isArray(v)
}

/**
 * Flattens attrs to pairs in the record's own key order, nested objects as
 * dotted paths; values with spaces are quoted. For the list and the filter
 * only — the detail pane shows the structure.
 */
export function attrPairs(attrs: Record<string, unknown> | null): AttrPair[] {
  if (!attrs) return []
  const pairs: AttrPair[] = []
  const walk = (obj: Record<string, unknown>, prefix: string) => {
    for (const [k, v] of Object.entries(obj)) {
      if (isRecord(v)) {
        walk(v, `${prefix}${k}.`)
        continue
      }
      const s = typeof v === "string" ? v : JSON.stringify(v)
      pairs.push({ path: `${prefix}${k}`, text: /[\s"=]/.test(s) ? JSON.stringify(s) : s })
    }
  }
  walk(attrs, "")
  return pairs
}

/** Pairs on one line as `key=value`, a space between. */
export function pairsText(pairs: readonly AttrPair[]): string {
  return pairs.map((p) => `${p.path}=${p.text}`).join(" ")
}

/** Renders attrs on one line as `key=value` pairs (attrPairs). */
export function formatAttrs(attrs: Record<string, unknown> | null): string {
  return pairsText(attrPairs(attrs))
}

/**
 * A predicate for texts holding every whitespace-separated word of query,
 * case aside (text lowercased already); the query is split once.
 */
export function wordsMatcher(query: string): (lowerText: string) => boolean {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean)
  if (words.length === 0) return () => true
  return (text) => words.every((w) => text.includes(w))
}
