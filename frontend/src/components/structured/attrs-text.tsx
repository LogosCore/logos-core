import type { ReactNode } from "react"
import { cn } from "@/lib/utils"
import { pairsText, type AttrPair } from "./attrs"
import { HIGHLIGHT_TONES, splitHighlighted } from "./highlights"

/**
 * A structured record on one line: the highlighted fields' values up front,
 * each in its tone, then the record's own text (a log line's message), then
 * the rest of its fields as muted path=value pairs. preview is that tail
 * made once already (with nothing highlighted, it is all of the pairs).
 */
export function AttrsText({
  pairs,
  highlights,
  preview,
  children,
}: {
  pairs: readonly AttrPair[]
  highlights: readonly string[]
  preview?: string
  children?: ReactNode
}) {
  const split = highlights.length > 0 ? splitHighlighted(pairs, highlights) : null
  const rest = split ? pairsText(split.rest) : (preview ?? pairsText(pairs))
  return (
    <>
      {split?.picked.map((p) => (
        <span key={p.path} title={`${p.path}=${p.text}`} className={cn("mr-1.5 rounded px-1", HIGHLIGHT_TONES[p.tone].chip)}>
          {p.text}
        </span>
      ))}
      {children}
      {rest && (
        <span className="text-muted-foreground">
          {children ? " " : ""}
          {rest}
        </span>
      )}
    </>
  )
}
