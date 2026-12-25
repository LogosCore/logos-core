import { useState } from "react"
import { DownloadIcon, FolderDownIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { downloadCollectedZip } from "./file-browser-export"

export function ExportSyncDialog({
  open,
  onOpenChange,
  sessionId,
  currentPath,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  sessionId: string
  currentPath: string | null
}) {
  const [busy, setBusy] = useState(false)

  const triggerZip = async (path?: string | null) => {
    setBusy(true)
    try {
      await downloadCollectedZip(sessionId, path)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader className="min-w-0 pr-8">
          <DialogTitle>Export downloaded files</DialogTitle>
          <DialogDescription>
            Download complete files core already holds for this machine as a <span className="font-mono">.zip</span> archive, in the host&apos;s folder hierarchy. Nothing is asked of the minion.
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-wrap items-center gap-2 text-sm">
          <Button size="sm" disabled={busy} onClick={() => void triggerZip(null)}>
            <DownloadIcon />
            Download machine (.zip)
          </Button>
          {currentPath !== null && (
            <Button size="sm" variant="outline" disabled={busy} title={currentPath} onClick={() => void triggerZip(currentPath)}>
              <FolderDownIcon />
              Download current folder (.zip)
            </Button>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}
