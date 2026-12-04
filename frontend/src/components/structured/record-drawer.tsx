import type { ReactNode } from "react"
import { Sheet, SheetContent, SheetTitle } from "@/components/ui/sheet"

/**
 * A record picked in a list (a module's log line, a distribution record),
 * in the app's drawer (ui/sheet.tsx, as the wiki's Trash and the agent
 * form): from the right, over a dimmed page; a press outside it, Esc or its
 * pane's × close it. Its own ↑ ↓ step to the list's next record (onStep),
 * as the list's own keys would: the drawer holds the focus while open.
 * Shown while open is true; children are what to show.
 */
export function RecordDrawer({
  open,
  label,
  onClose,
  onStep,
  children,
}: {
  open: boolean
  /** What the drawer is, for assistive tech: "Log line details". */
  label: string
  onClose: () => void
  /** Moves to the record before (-1) or after (+1) in the list. */
  onStep?: (by: -1 | 1) => void
  children: ReactNode
}) {
  return (
    <Sheet open={open} onOpenChange={(next) => !next && onClose()}>
      {/* Important: SheetContent's own width sits behind a data-side
          selector, which outranks a plain sm:max-w-* (agent-form-sheet.tsx). */}
      <SheetContent
        side="right"
        showCloseButton={false}
        className="w-full gap-0 p-0 sm:max-w-xl!"
        onKeyDown={(e) => {
          if (!onStep || (e.key !== "ArrowUp" && e.key !== "ArrowDown")) return
          // Keys in a field, or a scroll of the pane's own text, stay theirs.
          if (e.target instanceof HTMLElement && e.target.closest("input,textarea,select,[contenteditable=true]")) return
          e.preventDefault()
          onStep(e.key === "ArrowUp" ? -1 : 1)
        }}
      >
        <SheetTitle className="sr-only">{label}</SheetTitle>
        {children}
      </SheetContent>
    </Sheet>
  )
}
