import { useState } from "react"
import { DownloadIcon, FileSpreadsheetIcon, FolderDownIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Switch } from "@/components/ui/switch"
import { downloadCollectedZip, downloadSnapshotList, type SnapshotListFormat } from "./file-browser-export"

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
  const [includeDeleted, setIncludeDeleted] = useState(false)

  const triggerZip = async (path?: string | null) => {
    setBusy(true)
    try {
      await downloadCollectedZip(sessionId, path)
    } finally {
      setBusy(false)
    }
  }

  const triggerList = async (format: SnapshotListFormat, path?: string | null) => {
    setBusy(true)
    try {
      await downloadSnapshotList(sessionId, format, path, includeDeleted)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader className="min-w-0 pr-8">
          <DialogTitle>Export</DialogTitle>
          <DialogDescription>
            Export from core&apos;s snapshot and kept downloads for this machine. Nothing is asked of the minion.
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4 text-sm">
          <div className="space-y-2">
            <div className="text-xs font-medium text-muted-foreground">Downloaded files (.zip)</div>
            <div className="flex flex-wrap items-center gap-2">
              <Button size="sm" disabled={busy} onClick={() => void triggerZip(null)}>
                <DownloadIcon />
                Machine (.zip)
              </Button>
              {currentPath !== null && (
                <Button size="sm" variant="outline" disabled={busy} title={currentPath} onClick={() => void triggerZip(currentPath)}>
                  <FolderDownIcon />
                  Current folder (.zip)
                </Button>
              )}
            </div>
          </div>

          <div className="space-y-2 border-t pt-3">
            <div className="flex items-center justify-between gap-2">
              <span className="text-xs font-medium text-muted-foreground">Flat file list (path, size, last modified)</span>
              <label className="flex cursor-pointer items-center gap-1.5 text-xs text-muted-foreground">
                <Switch size="sm" checked={includeDeleted} onCheckedChange={setIncludeDeleted} />
                Include deleted
              </label>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <Button size="sm" variant="outline" disabled={busy} onClick={() => void triggerList("csv", null)}>
                <FileSpreadsheetIcon />
                Machine (.csv)
              </Button>
              <Button size="sm" variant="outline" disabled={busy} onClick={() => void triggerList("tsv", null)}>
                <FileSpreadsheetIcon />
                Machine (.tsv)
              </Button>
              {currentPath !== null && (
                <>
                  <Button size="sm" variant="outline" disabled={busy} title={currentPath} onClick={() => void triggerList("csv", currentPath)}>
                    <FileSpreadsheetIcon />
                    Current folder (.csv)
                  </Button>
                  <Button size="sm" variant="outline" disabled={busy} title={currentPath} onClick={() => void triggerList("tsv", currentPath)}>
                    <FileSpreadsheetIcon />
                    Current folder (.tsv)
                  </Button>
                </>
              )}
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  )
}
