import { useEffect, useState, type KeyboardEventHandler, type Ref } from "react"
import { SearchIcon, XIcon } from "lucide-react"
import { Input } from "@/components/ui/input"
import { cn } from "@/lib/utils"

interface SearchInputProps {
  value: string
  onValueChange: (value: string) => void
  placeholder?: string
  /** Set to 0 for synchronous client-side filtering (no debounce timer). */
  debounceMs?: number
  size?: "default" | "sm"
  autoFocus?: boolean
  inputRef?: Ref<HTMLInputElement>
  onKeyDown?: KeyboardEventHandler<HTMLInputElement>
  "aria-label"?: string
  className?: string
  inputClassName?: string
  // Tooltip; defaults to the quoted-match hint of server-side search on default size.
  title?: string
}

const DEFAULT_TITLE =
  'Wrap in "quotes" to match whole values — "10.1.142.1" won’t match 10.1.142.13'

export function SearchInput({
  value,
  onValueChange,
  placeholder = "Search...",
  debounceMs = 300,
  size = "default",
  autoFocus,
  inputRef,
  onKeyDown,
  "aria-label": ariaLabel,
  className,
  inputClassName,
  title,
}: SearchInputProps) {
  const isSm = size === "sm"
  const resolvedTitle = title !== undefined ? title : isSm ? "" : DEFAULT_TITLE

  // Debounce search input — local state syncs to caller after delay.
  // When debounceMs === 0, updates propagate synchronously without a timer.
  const [inputValue, setInputValue] = useState(value)
  const [syncedValue, setSyncedValue] = useState(value)
  if (value !== syncedValue) {
    setSyncedValue(value)
    setInputValue(value)
  }

  useEffect(() => {
    if (debounceMs <= 0) return
    const timeout = setTimeout(() => onValueChange(inputValue), debounceMs)
    return () => clearTimeout(timeout)
  }, [inputValue, onValueChange, debounceMs])

  function handleChange(next: string) {
    setInputValue(next)
    if (debounceMs <= 0) {
      setSyncedValue(next)
      onValueChange(next)
    }
  }

  return (
    <div className={className ?? (isSm ? "relative w-full" : "relative w-full max-w-md")}>
      <SearchIcon
        className={cn(
          "pointer-events-none absolute top-1/2 -translate-y-1/2 text-muted-foreground",
          isSm ? "left-2 size-3.5" : "left-2.5 size-4",
        )}
      />
      <Input
        ref={inputRef}
        autoFocus={autoFocus}
        aria-label={ariaLabel}
        placeholder={placeholder}
        value={inputValue}
        onChange={(e) => handleChange(e.target.value)}
        onKeyDown={onKeyDown}
        title={resolvedTitle || undefined}
        className={
          inputClassName ??
          (isSm
            ? cn("h-7 text-xs", inputValue ? "pl-7 pr-7" : "pl-7")
            : inputValue
              ? "pl-9 pr-8"
              : "pl-9")
        }
      />
      {inputValue && (
        <button
          type="button"
          aria-label="Clear search"
          onClick={() => handleChange("")}
          className="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
        >
          <XIcon className={isSm ? "size-3.5" : "size-4"} />
        </button>
      )}
    </div>
  )
}
