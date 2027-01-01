import { useState } from "react"
import { ChevronRightIcon, HardDriveIcon } from "lucide-react"
import { Input } from "@/components/ui/input"
import { cn } from "@/lib/utils"
import { cleanPathInput, crumbs } from "./dir-listing"

function focusAndSelect(node: HTMLInputElement | null) {
  if (!node) return
  node.focus()
  node.select()
}

export function PathBreadcrumb({
  path,
  sep,
  showRoots = false,
  onOpen,
  onOpenRoot,
}: {
  path: string | null
  sep: "/" | "\\"
  /** Renders the machine-roots icon crumb before the path segments. */
  showRoots?: boolean
  /** Navigates to a folder path; when absent, editing still opens read-only for copying. */
  onOpen?: (path: string) => void
  /** Navigates to the machine's roots (null path), and handles submitting an empty path. */
  onOpenRoot?: () => void
}) {
  const [draft, setDraft] = useState<string | null>(null)
  const [lastPath, setLastPath] = useState(path)
  if (path !== lastPath) {
    setLastPath(path)
    setDraft(null)
  }

  const canEdit = !!onOpen || !!onOpenRoot
  const startEditing = () => setDraft(path ?? "")

  if (draft !== null) {
    return (
      <form
        className="flex min-w-0 flex-1 items-center"
        onSubmit={(e) => {
          e.preventDefault()
          const next = cleanPathInput(draft, sep)
          setDraft(null)
          if (next !== null) onOpen?.(next)
          else if (draft.trim() === "") onOpenRoot?.()
        }}
      >
        <Input
          ref={focusAndSelect}
          name="path"
          aria-label="Path"
          value={draft}
          readOnly={!canEdit}
          placeholder={showRoots ? "Enter path…" : undefined}
          autoComplete="off"
          autoCorrect="off"
          autoCapitalize="none"
          spellCheck={false}
          enterKeyHint="go"
          onChange={(e) => setDraft(e.target.value)}
          onBlur={() => setDraft(null)}
          onKeyDown={(e) => {
            if (e.key === "Escape" && !e.nativeEvent.isComposing) {
              e.preventDefault()
              e.stopPropagation()
              setDraft(null)
            }
          }}
          className="h-6 px-1.5 py-0 font-mono text-xs md:text-xs"
        />
      </form>
    )
  }

  const way = path ? crumbs(path, sep) : []
  const editHint = canEdit ? "Click to copy or edit path" : "Click to copy path"

  return (
    <nav
      aria-label="Path"
      title={editHint}
      onClick={startEditing}
      className="flex min-h-6 min-w-0 flex-1 cursor-text items-center overflow-x-auto rounded px-0.5 font-mono text-xs [scrollbar-width:thin] hover:bg-muted/40"
    >
      <ol className="flex items-center">
        {showRoots && (
          <li className="flex shrink-0 items-center">
            <button
              type="button"
              aria-current={path === null ? "location" : undefined}
              className={cn(
                "shrink-0 rounded px-1 py-0.5 hover:bg-muted",
                path !== null && onOpenRoot ? "cursor-pointer" : "cursor-text",
              )}
              title={path !== null && onOpenRoot ? "The machine's roots" : editHint}
              onClick={(e) => {
                e.stopPropagation()
                if (path !== null && onOpenRoot) onOpenRoot()
                else startEditing()
              }}
            >
              <HardDriveIcon className="size-3.5 text-muted-foreground" />
            </button>
          </li>
        )}
        {way.map((c, i) => {
          const isCurrent = i === way.length - 1
          const showChevron = i > 1 || (i === 1 && !way[0].label.endsWith(sep))
          return (
            <li key={c.path} className="flex shrink-0 items-center">
              {showChevron && <ChevronRightIcon aria-hidden="true" className="size-3 text-muted-foreground" />}
              {isCurrent ? (
                <button
                  type="button"
                  aria-current="location"
                  className="cursor-text rounded px-1 py-0.5 font-semibold hover:bg-muted"
                  title={editHint}
                  onClick={(e) => {
                    e.stopPropagation()
                    startEditing()
                  }}
                >
                  {c.label}
                </button>
              ) : onOpen ? (
                <button
                  type="button"
                  className="cursor-pointer rounded px-1 py-0.5 hover:bg-muted"
                  title={`Open ${c.path}`}
                  onClick={(e) => {
                    e.stopPropagation()
                    onOpen(c.path)
                  }}
                >
                  {c.label}
                </button>
              ) : (
                <span className="px-1 py-0.5">{c.label}</span>
              )}
            </li>
          )
        })}
      </ol>
    </nav>
  )
}
