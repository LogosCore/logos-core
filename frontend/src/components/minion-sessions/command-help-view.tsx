import { useEffect, useMemo, useRef, useState } from "react"
import { ChevronDownIcon, ChevronRightIcon, CornerDownLeftIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { FieldDef } from "@/components/modules/management/field-values"
import { cn } from "@/lib/utils"
import type { ConsoleCommand } from "./command-bar"
import { usage } from "./command-line"
import { commandSearchText, paramFacts } from "./command-help"

// A help task's view (core's own command, protocol.CommandHelp): the
// session's commands as a reference, drawn from what the console already
// knows of them (their build schema), core's text answer aside. A row a
// command, searched by any of its words; one opened tells all of it: its
// description, how it is typed, each param (its type, default, range,
// values, when it applies). help <command> opens on that one. A command
// goes to the command line from here, to be finished there.

export function CommandHelpView({
  commands,
  topic,
  onUse,
}: {
  commands: readonly ConsoleCommand[]
  /** The command help was asked about: opened, in view. */
  topic?: string
  /** Puts a line on the command line; absent where the viewer may not give tasks. */
  onUse?: (line: string) => void
}) {
  const listed = useMemo(() => commands.filter((c) => c.id !== "help"), [commands])
  const [query, setQuery] = useState("")
  const [open, setOpen] = useState<ReadonlySet<string>>(() => new Set(topic ? [topic] : []))
  const listRef = useRef<HTMLDivElement>(null)
  const known = !topic || listed.some((c) => c.id === topic)

  const words = query.trim().toLowerCase().split(/\s+/).filter(Boolean)
  const shown = words.length === 0 ? listed : listed.filter((c) => words.every((w) => commandSearchText(c).includes(w)))

  // help <command>: that one in view.
  useEffect(() => {
    if (!topic) return
    const list = listRef.current
    const row = list?.querySelector<HTMLElement>(`[data-command="${CSS.escape(topic)}"]`)
    if (list && row) list.scrollTop = row.offsetTop - list.offsetTop
  }, [topic])

  const toggle = (id: string) =>
    setOpen((o) => {
      const next = new Set(o)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex items-center gap-2 border-b px-3 py-1.5">
        <Input value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Search commands and params" className="h-7 max-w-80 flex-1 text-xs" />
        <span className="text-xs text-muted-foreground tabular-nums">
          {shown.length === listed.length ? `${listed.length} commands` : `${shown.length} of ${listed.length}`}
        </span>
        <span className="flex-1" />
        {open.size > 0 && (
          <Button variant="ghost" size="xs" onClick={() => setOpen(new Set())}>
            Fold all
          </Button>
        )}
      </div>
      {!known && <p className="border-b px-3 py-1.5 text-xs text-amber-700 dark:text-amber-400">No command “{topic}”.</p>}
      <div ref={listRef} className="relative min-h-0 flex-1 overflow-y-auto">
        {shown.map((c) => (
          <CommandEntry key={c.id} command={c} open={open.has(c.id)} onToggle={() => toggle(c.id)} onUse={onUse} />
        ))}
        {shown.length === 0 && <p className="px-3 py-4 text-xs text-muted-foreground">No command matches.</p>}
        <p className="border-t px-3 py-2 text-xs text-muted-foreground">
          Typed, words fill a command&apos;s params in the order shown; <code className="font-mono">--param=value</code> sets any of them
          anywhere. &lt;param&gt; is required, [param=x] defaults to x.
        </p>
      </div>
    </div>
  )
}

function CommandEntry({
  command: c,
  open,
  onToggle,
  onUse,
}: {
  command: ConsoleCommand
  open: boolean
  onToggle: () => void
  onUse?: (line: string) => void
}) {
  // Its params in the form's order (its own, then More options): the order words fill them.
  const fields = useMemo(() => {
    const byKey = new Map(c.fields.map((f) => [f.key, f]))
    return c.params.map((p) => byKey.get(p.key)).filter((f): f is FieldDef => f !== undefined)
  }, [c])
  return (
    <div data-command={c.id} className={cn("border-b", open && "bg-muted/20")}>
      <button
        type="button"
        onClick={onToggle}
        aria-expanded={open}
        className="flex w-full items-baseline gap-2 px-3 py-1.5 text-left text-sm hover:bg-muted/40"
      >
        {open ? (
          <ChevronDownIcon className="size-3.5 flex-none self-center text-muted-foreground" />
        ) : (
          <ChevronRightIcon className="size-3.5 flex-none self-center text-muted-foreground" />
        )}
        <code className="flex-none font-mono text-xs font-medium">{c.id}</code>
        <span className="min-w-0 flex-1 text-xs text-muted-foreground">{c.label}</span>
        <Marks command={c} />
      </button>
      {open && (
        <div className="flex flex-col gap-2 pr-3 pb-3 pl-8 text-xs">
          {c.description && <p className="leading-relaxed break-words whitespace-pre-line">{c.description}</p>}
          <div className="flex items-start gap-2">
            <code className="min-w-0 flex-1 rounded-sm bg-muted px-2 py-1 font-mono break-words">{usage(c)}</code>
            {onUse && (
              <Button
                variant="outline"
                size="xs"
                className="flex-none"
                onClick={() => onUse(`${c.id} `)}
                title="Put it on the command line, to finish it there"
              >
                <CornerDownLeftIcon />
                Type it
              </Button>
            )}
          </div>
          {fields.length === 0 ? (
            <p className="text-muted-foreground">It takes no params.</p>
          ) : (
            <dl className="grid grid-cols-[minmax(5rem,max-content)_minmax(0,1fr)] gap-x-4 gap-y-2">
              {fields.map((f) => (
                <Param key={f.key} field={f} />
              ))}
            </dl>
          )}
        </div>
      )}
    </div>
  )
}

function Param({ field: f }: { field: FieldDef }) {
  const about = [f.label !== f.key ? f.label : "", f.description ?? ""].filter(Boolean)
  return (
    <>
      <dt className="font-mono break-all">
        {f.key}
        {f.required && <span className="text-muted-foreground">*</span>}
      </dt>
      <dd className="flex min-w-0 flex-col gap-1 break-words">
        <span className="text-muted-foreground">{paramFacts(f).join(" · ")}</span>
        {about.length > 0 && <span>{about.join(": ")}</span>}
        {(f.options?.length ?? 0) > 0 && (
          <span className="flex flex-wrap gap-1">
            {f.options!.map((o) => (
              <span key={o.value} className="rounded-sm border px-1.5 py-0.5" title={o.description ?? undefined}>
                <code className="font-mono">{o.value}</code>
                {o.label && o.label !== o.value && <span className="text-muted-foreground"> {o.label}</span>}
              </span>
            ))}
          </span>
        )}
      </dd>
    </>
  )
}

/** A command's marks: its factory runs it, composite, legacy, the connection kinds it works over. */
function Marks({ command: c }: { command: ConsoleCommand }) {
  const marks = [
    c.factory && { text: "factory", title: "Its factory runs it itself: nothing goes to the minion" },
    c.composite && { text: "composite", title: `Its factory's code runs ${(c.uses ?? []).join(", ")} as its subtasks` },
    c.legacy && { text: "legacy", title: "Kept for the builds that have it: no new build gets it" },
    (c.kinds?.length ?? 0) > 0 && { text: `over ${c.kinds!.join(", ")}`, title: "It works over these connections only" },
  ].filter((m): m is { text: string; title: string } => Boolean(m))
  if (marks.length === 0) return null
  return (
    <span className="flex flex-none gap-1">
      {marks.map((m) => (
        <span key={m.text} className="rounded-sm border px-1 text-[10px] text-muted-foreground" title={m.title}>
          {m.text}
        </span>
      ))}
    </span>
  )
}
