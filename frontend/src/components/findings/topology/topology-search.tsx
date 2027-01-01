import { useEffect, useRef } from "react"
import { SearchIcon, XIcon } from "lucide-react"

const FLY_MIN_ZOOM = 0.9

export interface TopologySearchProps {
  query: string
  onQueryChange: (query: string) => void
  matchIds: ReadonlyArray<string>
  activeIndex: number
  onActiveIndexChange: (index: number) => void
  restoreSignal: number
  onSelect: (id: string) => void
  onEscape: () => "restored" | "cleared"
  onFlyTo: (id: string, minZoom?: number) => void
}

export function TopologySearch({
  query,
  onQueryChange,
  matchIds,
  activeIndex,
  onActiveIndexChange,
  restoreSignal,
  onSelect,
  onEscape,
  onFlyTo,
}: TopologySearchProps) {
  const inputRef = useRef<HTMLInputElement>(null)

  const lastFlownRef = useRef<string | null>(null)
  const activeId = matchIds[activeIndex] ?? null
  useEffect(() => {
    if (!activeId) {
      lastFlownRef.current = null
      return
    }
    if (lastFlownRef.current === activeId) return
    lastFlownRef.current = activeId
    onFlyTo(activeId, FLY_MIN_ZOOM)
  }, [activeId, onFlyTo])

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "/" || event.defaultPrevented) return
      const target = event.target as HTMLElement | null
      if (target?.closest("input, textarea, select, [contenteditable=true]"))
        return
      event.preventDefault()
      inputRef.current?.focus()
      inputRef.current?.select()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [])

  useEffect(() => {
    if (restoreSignal > 0) inputRef.current?.focus()
  }, [restoreSignal])

  const cycle = (direction: 1 | -1) => {
    if (matchIds.length === 0) return
    onActiveIndexChange(
      (activeIndex + direction + matchIds.length) % matchIds.length,
    )
  }

  const clear = () => {
    onQueryChange("")
    inputRef.current?.blur()
  }

  const onInputKeyDown = (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === "Enter") {
      event.preventDefault()
      const id = matchIds[activeIndex]
      if (id) {
        onSelect(id)
        inputRef.current?.blur()
      }
    } else if (event.key === "ArrowUp") {
      event.preventDefault()
      cycle(1)
    } else if (event.key === "ArrowDown") {
      event.preventDefault()
      cycle(-1)
    } else if (event.key === "Escape") {
      event.preventDefault()
      if (onEscape() === "cleared") inputRef.current?.blur()
    }
  }

  const hasQuery = query.trim().length > 0

  return (
    <div className="absolute left-1/2 top-3 z-10 flex w-72 -translate-x-1/2 items-center gap-2 rounded-md border bg-card/90 px-2.5 shadow-sm backdrop-blur">
      <SearchIcon className="size-3.5 shrink-0 text-muted-foreground" />
      <input
        ref={inputRef}
        value={query}
        onChange={(e) => onQueryChange(e.target.value)}
        onKeyDown={onInputKeyDown}
        placeholder="Search machines, IDs, IPs, subnets…"
        aria-label="Search topology"
        title={'Wrap in "quotes" to match whole values — "10.1.142.1" won’t match 10.1.142.13'}
        className="h-8 w-full bg-transparent text-xs outline-none placeholder:text-muted-foreground"
      />
      {hasQuery && (
        <>
          <span
            className="shrink-0 font-mono text-[11px] tabular-nums text-muted-foreground"
            title="↑↓ to cycle matches · Enter to select"
          >
            {matchIds.length === 0
              ? "0/0"
              : `${activeIndex + 1}/${matchIds.length}`}
          </span>
          <button
            type="button"
            onClick={clear}
            className="shrink-0 text-muted-foreground hover:text-foreground"
            aria-label="Clear search"
          >
            <XIcon className="size-3.5" />
          </button>
        </>
      )}
      {!hasQuery && (
        <kbd className="shrink-0 rounded border bg-muted px-1 font-mono text-[10px] text-muted-foreground">
          /
        </kbd>
      )}
    </div>
  )
}
