import { useState, type ReactNode } from "react"
import { Maximize2Icon, Minimize2Icon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogClose, DialogContent, DialogTitle } from "@/components/ui/dialog"
import { paneTextStyle, usePaneText } from "@/components/minion-sessions/pane-text"
import { cn } from "@/lib/utils"

// The frame a file's views open in (a downloaded mark's file in a session's
// file browser, a file on the Files page, a build's sidecar): generous by
// default (matching RecordModal), with an Expand/Restore toggle beside Close
// for dense tables, logs or hex dumps. The view's tab row names the file, so
// the dialog has no header: its title is for screen readers, and its window
// controls are handed to the view for its tab row's end.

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
  /** The view, given the expand + close controls for its tab row's end. */
  children: (close: ReactNode) => ReactNode
}) {
  const textSize = usePaneText()
  const [expanded, setExpanded] = useState(false)
  const [wasOpen, setWasOpen] = useState(open)
  if (open !== wasOpen) {
    setWasOpen(open)
    if (!open && expanded) setExpanded(false)
  }

  const controls = (
    <>
      <Button
        type="button"
        variant="ghost"
        size="icon-xs"
        title={expanded ? "Restore size" : "Expand"}
        aria-label={expanded ? "Restore preview size" : "Expand preview"}
        aria-pressed={expanded}
        onClick={() => setExpanded((e) => !e)}
      >
        {expanded ? <Minimize2Icon /> : <Maximize2Icon />}
      </Button>
      <DialogClose render={<Button variant="ghost" size="icon-xs" title="Close" aria-label="Close" />}>
        <XIcon />
      </DialogClose>
    </>
  )
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent
        overlayClassName="bg-black/50 duration-0 dark:bg-black/70"
        className={cn(
          "work-pad flex flex-col gap-0 overflow-hidden p-0 duration-0",
          expanded
            ? "h-[calc(100svh-1rem)] max-w-[calc(100%-1rem)] sm:max-w-[calc(100%-1rem)]"
            : "h-[calc(100svh-4rem)] max-w-[calc(100%-2rem)] sm:max-w-[min(calc(100%-4rem),80rem)] max-sm:h-svh max-sm:max-w-none max-sm:rounded-none",
        )}
        // Out of the pane's element (a portal), so its text size is given again.
        style={paneTextStyle(textSize)}
        showCloseButton={false}
      >
        <DialogTitle className="sr-only">{title}</DialogTitle>
        <div className="flex min-h-0 flex-1 flex-col">{children(controls)}</div>
      </DialogContent>
    </Dialog>
  )
}
