import type { ReactNode } from "react"
import { XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogClose, DialogContent, DialogTitle } from "@/components/ui/dialog"
import { paneTextStyle, usePaneText } from "@/components/minion-sessions/pane-text"

// The frame a file's views open in (a downloaded mark's file in a session's
// file browser, a file on the Files page): most of the window, the view
// filling it to its edges. The view's tab row names the file, so the dialog
// has no header: its title is for screen readers, and its close is handed
// to the view for its tab row's end.

export function FileViewDialog({
  open,
  title,
  onClose,
  children,
}: {
  open: boolean
  /** The file's name, for screen readers. */
  title: string
  onClose: () => void
  /** The view, given the close button for its tab row's end. */
  children: (close: ReactNode) => ReactNode
}) {
  const textSize = usePaneText()
  const close = (
    <DialogClose render={<Button variant="ghost" size="icon-xs" title="Close" aria-label="Close" />}>
      <XIcon />
    </DialogClose>
  )
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent
        className="work-pad flex h-[80vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-5xl"
        // Out of the pane's element (a portal), so its text size is given again.
        style={paneTextStyle(textSize)}
        showCloseButton={false}
      >
        <DialogTitle className="sr-only">{title}</DialogTitle>
        <div className="flex min-h-0 flex-1 flex-col">{children(close)}</div>
      </DialogContent>
    </Dialog>
  )
}
