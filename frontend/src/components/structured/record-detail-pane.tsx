import { useState, type ReactNode } from "react"
import { BracesIcon, CopyIcon, HighlighterIcon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { cn } from "@/lib/utils"
import { detailSections, type DetailRow } from "./attr-detail"
import { HIGHLIGHT_TONES, MAX_HIGHLIGHTS } from "./highlights"

interface RecordDetailPaneProps {
  /** What the pane is, for assistive tech: "Log line details". */
  label: string
  /** The record's own head (a log line's level, time and message): above the fields. */
  header: ReactNode
  /** Its fields, in their source's structure (a log line's attrs, a recipient's details). */
  attrs: Record<string, unknown> | null
  /** The whole record as JSON: the raw view, and what the copy button copies. */
  json: string
  /** What the copy says it copied: "log line". */
  copyLabel: string
  /** Under the fields, at the footer's end: how to move between records. */
  hint?: ReactNode
  /** What the pane says when the record has no fields. */
  empty?: string
  onClose: () => void
  /** The fields highlighted in every row (highlights.ts), by path. */
  highlights: readonly string[]
  /** Highlights a field in every row, or stops. */
  onHighlight: (path: string) => void
  className?: string
}

/**
 * One structured record laid out for reading (a module's log line, a
 * distribution record): its head, then its fields as their source
 * structured them (attr-detail.ts), or the raw JSON. A field can be
 * highlighted from here: its value then goes up front in every row.
 */
export function RecordDetailPane({
  label,
  header,
  attrs,
  json,
  copyLabel,
  hint = "↑ ↓ to move · Esc to close",
  empty = "No fields on this line.",
  onClose,
  highlights,
  onHighlight,
  className,
}: RecordDetailPaneProps) {
  const [raw, setRaw] = useState(false)
  const sections = detailSections(attrs)

  return (
    <aside
      className={cn("flex min-h-0 flex-col overflow-hidden rounded-xl border bg-card", className)}
      aria-label={label}
      onKeyDown={(e) => {
        if (e.key === "Escape") onClose()
      }}
    >
      <header className="flex items-start gap-2 border-b px-4 py-3">
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">{header}</div>
        <Button variant="ghost" size="icon-sm" title="Copy as JSON" onClick={() => copyToClipboard(json, copyLabel)}>
          <CopyIcon />
        </Button>
        <Button variant="ghost" size="icon-sm" title="Close (Esc)" onClick={onClose}>
          <XIcon />
        </Button>
      </header>

      <div className="min-h-0 flex-1 overflow-y-auto">
        {sections.length === 0 && !raw && <p className="px-4 py-6 text-center text-sm text-muted-foreground">{empty}</p>}
        {!raw &&
          sections.map((s) => (
            <section key={s.path} className="border-b last:border-b-0">
              {s.path && (
                <h4 className="bg-muted/40 px-4 py-1.5 font-mono text-[11px] font-semibold text-muted-foreground">
                  {s.path}
                  <span className="ml-1 font-normal">· {s.rows.length}</span>
                </h4>
              )}
              <dl className="divide-y">
                {s.rows.map((r) => (
                  <FieldRow
                    key={r.path}
                    row={r}
                    tone={highlights.indexOf(r.path)}
                    full={highlights.length >= MAX_HIGHLIGHTS}
                    onHighlight={onHighlight}
                  />
                ))}
              </dl>
            </section>
          ))}
        {raw && <pre className="px-4 py-3 font-mono text-xs break-all whitespace-pre-wrap">{json}</pre>}
      </div>

      <footer className="flex items-center justify-between border-t px-4 py-2">
        <Button variant="ghost" size="sm" onClick={() => setRaw((r) => !r)}>
          <BracesIcon />
          {raw ? "Show fields" : "Raw JSON"}
        </Button>
        {hint && <span className="text-xs text-muted-foreground">{hint}</span>}
      </footer>
    </aside>
  )
}

/**
 * A field: its name, its value, and on hover its buttons: highlight it in
 * every row (shown while it is, in its tone), copy its value.
 */
function FieldRow({
  row,
  tone,
  full,
  onHighlight,
}: {
  row: DetailRow
  /** Its place among the highlighted fields, -1 when it is not one. */
  tone: number
  /** As many fields are highlighted as can be: no more until one stops. */
  full: boolean
  onHighlight: (path: string) => void
}) {
  const on = tone >= 0
  return (
    <div className="group grid grid-cols-[minmax(7rem,38%)_1fr_auto] items-start gap-2 px-4 py-1.5 hover:bg-muted/40">
      <dt className="truncate font-mono text-xs text-muted-foreground" title={row.path}>
        {on ? <span className={cn("rounded px-1", HIGHLIGHT_TONES[tone].chip)}>{row.label}</span> : row.label}
      </dt>
      <dd className="min-w-0 font-mono text-xs break-all whitespace-pre-wrap">
        {row.text === "" ? <span className="text-muted-foreground">""</span> : row.text}
      </dd>
      <span className="flex items-center gap-1.5">
        <button
          type="button"
          className={cn(
            "transition-opacity focus-visible:opacity-100 disabled:cursor-not-allowed",
            on ? "opacity-100" : "opacity-0 group-hover:opacity-100",
          )}
          title={
            on
              ? "Stop highlighting it in every row"
              : full
                ? `At most ${MAX_HIGHLIGHTS} fields highlighted: stop one first`
                : "Highlight it in every row: its value up front"
          }
          aria-label={on ? `Stop highlighting ${row.path}` : `Highlight ${row.path} in every row`}
          aria-pressed={on}
          disabled={!on && full}
          onClick={() => onHighlight(row.path)}
        >
          <HighlighterIcon className={cn("size-3.5", on ? HIGHLIGHT_TONES[tone].icon : "text-muted-foreground hover:text-foreground")} />
        </button>
        <button
          type="button"
          className="opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100"
          title="Copy value"
          onClick={() => copyToClipboard(row.text, row.label)}
        >
          <CopyIcon className="size-3.5 text-muted-foreground hover:text-foreground" />
        </button>
      </span>
    </div>
  )
}
