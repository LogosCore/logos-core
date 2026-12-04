import { useState, type ReactNode } from "react"
import { CheckIcon, ChevronDownIcon, SearchIcon } from "lucide-react"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { cn } from "@/lib/utils"
import { filterLabel, matchingOptions, togglePicked, type FilterNoun, type FilterOption } from "./filter-multi-select-state"

export type { FilterNoun, FilterOption } from "./filter-multi-select-state"

// Past this many options, a search box above them.
const SEARCH_FROM = 8

/**
 * A toolbar filter of several values (the server filters by them): a
 * trigger that looks like a Select's and says what is picked, and a popover
 * of the options to tick, each with how many rows have it, "All" first
 * (nothing picked). The options are the few values a list's rows name (its
 * files, its channels), not the rows: searched here when there are many.
 */
export function FilterMultiSelect({
  icon,
  noun,
  options,
  value,
  onChange,
  loading = false,
  className,
}: {
  icon?: ReactNode
  noun: FilterNoun
  options: readonly FilterOption[]
  /** The values picked; none for all. */
  value: readonly string[]
  onChange: (next: string[]) => void
  loading?: boolean
  className?: string
}) {
  const [open, setOpen] = useState(false)
  const [search, setSearch] = useState("")
  const shown = matchingOptions(options, search)
  const picked = new Set(value)
  const all = value.length === 0

  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        if (next) setSearch("")
      }}
    >
      <PopoverTrigger
        render={
          <button
            type="button"
            aria-label={`Filter by ${noun.many}`}
            className={cn(
              "flex h-8 w-fit min-w-0 items-center gap-1.5 rounded-lg border border-input bg-transparent py-2 pr-2 pl-2.5 text-sm whitespace-nowrap transition-colors outline-none select-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 dark:bg-input/30 dark:hover:bg-input/50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
              !all && "border-primary/60",
              className,
            )}
          />
        }
      >
        {icon && <span className="text-muted-foreground">{icon}</span>}
        <span className="min-w-0 truncate">{filterLabel(value, options, noun)}</span>
        <ChevronDownIcon className="ml-auto size-4 text-muted-foreground" />
      </PopoverTrigger>
      <PopoverContent className="w-80 overflow-hidden p-1.5" side="bottom" align="end" sideOffset={4}>
        {options.length > SEARCH_FROM && (
          <div className="relative mb-1.5">
            <SearchIcon className="pointer-events-none absolute top-1/2 left-2 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              autoFocus
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={`Search ${noun.many}...`}
              className="h-7 pl-7 text-xs"
            />
          </div>
        )}
        <button
          type="button"
          onClick={() => onChange([])}
          className={cn(
            "flex w-full items-center gap-2 rounded-md px-1.5 py-1.5 text-left text-sm",
            all ? "bg-accent text-accent-foreground" : "hover:bg-accent/50",
          )}
        >
          <span className="flex size-4 items-center justify-center">{all && <CheckIcon className="size-3.5 text-primary" />}</span>
          <span className="font-medium">All {noun.many}</span>
        </button>
        <div className="my-1 h-px bg-border" />
        <div className="max-h-64 overflow-y-auto" role="listbox" aria-multiselectable aria-label={noun.many}>
          {loading && options.length === 0 ? (
            <p className="py-3 text-center text-sm text-muted-foreground">Loading...</p>
          ) : shown.length === 0 ? (
            <p className="py-3 text-center text-sm text-muted-foreground">{options.length === 0 ? `No ${noun.many} yet` : `No ${noun.one} matches`}</p>
          ) : (
            shown.map((o) => (
              // The row owns the toggle; the Checkbox only shows it (readOnly,
              // or its own toggle would race the row's and cancel it).
              <button
                key={o.value}
                type="button"
                role="option"
                aria-selected={picked.has(o.value)}
                onClick={() => onChange(togglePicked(value, o.value, options))}
                className="flex w-full cursor-pointer items-center gap-2 rounded-md px-1.5 py-1.5 text-left text-sm hover:bg-accent/50"
              >
                <Checkbox checked={picked.has(o.value)} readOnly tabIndex={-1} aria-hidden />
                <span className="flex min-w-0 flex-1 items-baseline gap-1.5" title={o.hint ? `${o.label} · ${o.hint}` : o.label}>
                  <span className="truncate">{o.label}</span>
                  {o.hint && <span className="shrink-0 font-mono text-xs text-muted-foreground">{o.hint}</span>}
                </span>
                {o.count !== undefined && <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{o.count.toLocaleString("en-US")}</span>}
              </button>
            ))
          )}
        </div>
      </PopoverContent>
    </Popover>
  )
}
