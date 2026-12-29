import { useEffect, useRef, useState, type ReactNode } from "react"
import { SearchInput } from "@/components/ui/search-input"
import { cn } from "@/lib/utils"

export interface InfinitePickerListProps<T> {
  items: readonly T[]
  getKey: (item: T) => string
  renderItem: (item: T) => ReactNode
  onPick: (item: T) => void
  search: string
  onSearchChange: (search: string) => void
  placeholder: string
  /** Value whose changes reset the highlighted row back to 0 (e.g. debounced query). */
  resetKey?: string
  isLoading: boolean
  hasNextPage?: boolean
  isFetchingNextPage?: boolean
  fetchNextPage?: () => unknown
  emptyMessage: ReactNode
  footer?: ReactNode
  /** Extra classes on each row button (e.g. `items-start` for multi-line rows). */
  rowClassName?: string
}

/**
 * Searchable, keyboard-navigable (`ArrowUp`/`ArrowDown`/`Enter`) infinite-scroll
 * entity picker list. Shared by Host, Hash, and Credential pickers so every
 * picker dialog has identical keyboard, scroll, loading, and empty-state UX.
 */
export function InfinitePickerList<T>({
  items,
  getKey,
  renderItem,
  onPick,
  search,
  onSearchChange,
  placeholder,
  resetKey = search,
  isLoading,
  hasNextPage,
  isFetchingNextPage,
  fetchNextPage,
  emptyMessage,
  footer,
  rowClassName,
}: InfinitePickerListProps<T>) {
  const [activeIndex, setActiveIndex] = useState(0)
  const activeItemRef = useRef<HTMLButtonElement | null>(null)

  const [lastResetKey, setLastResetKey] = useState(resetKey)
  if (lastResetKey !== resetKey) {
    setLastResetKey(resetKey)
    setActiveIndex(0)
  }

  useEffect(() => {
    activeItemRef.current?.scrollIntoView({ block: "nearest" })
  }, [activeIndex])

  function onKeyDown(e: React.KeyboardEvent<HTMLInputElement>) {
    if (e.key === "ArrowDown") {
      e.preventDefault()
      setActiveIndex((i) => Math.min(i + 1, Math.max(items.length - 1, 0)))
    } else if (e.key === "ArrowUp") {
      e.preventDefault()
      setActiveIndex((i) => Math.max(i - 1, 0))
    } else if (e.key === "Enter") {
      e.preventDefault()
      const item = items[activeIndex]
      if (item !== undefined) onPick(item)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <SearchInput
        debounceMs={0}
        autoFocus
        value={search}
        onValueChange={onSearchChange}
        onKeyDown={onKeyDown}
        placeholder={placeholder}
        className="relative w-full"
        title=""
      />
      <div
        role="listbox"
        className="max-h-72 overflow-y-auto rounded-lg border bg-card"
        onScroll={(e) => {
          const el = e.currentTarget
          if (
            hasNextPage &&
            !isFetchingNextPage &&
            fetchNextPage &&
            el.scrollTop + el.clientHeight >= el.scrollHeight - 32
          ) {
            void fetchNextPage()
          }
        }}
      >
        {isLoading && items.length === 0 ? (
          <div className="p-3 text-sm text-muted-foreground">Loading…</div>
        ) : items.length === 0 ? (
          <div className="p-3 text-sm text-muted-foreground">{emptyMessage}</div>
        ) : (
          items.map((item, i) => {
            const isActive = i === activeIndex
            return (
              <button
                key={getKey(item)}
                ref={(el) => {
                  if (isActive) activeItemRef.current = el
                }}
                type="button"
                role="option"
                onMouseEnter={() => setActiveIndex(i)}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => onPick(item)}
                aria-selected={isActive}
                className={cn(
                  "flex w-full items-center gap-2 border-b px-3 py-2 text-left text-sm outline-hidden last:border-b-0",
                  isActive
                    ? "bg-accent text-accent-foreground"
                    : "hover:bg-accent/60",
                  rowClassName,
                )}
              >
                {renderItem(item)}
              </button>
            )
          })
        )}
        {isFetchingNextPage && (
          <div className="p-2 text-center text-xs text-muted-foreground">
            Loading more…
          </div>
        )}
      </div>
      {footer}
    </div>
  )
}
