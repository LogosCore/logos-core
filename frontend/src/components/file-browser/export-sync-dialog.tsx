import { useState } from "react"
import { CopyIcon, DownloadIcon, FolderDownIcon } from "lucide-react"
import { TabButton } from "@/components/minion-sessions/tab-button"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { desktopDavUrl, downloadCollectedZip, machineDavUrl, operationDavUrl, rcloneCopyCommand, sessionDavUrl } from "./file-browser-export"

export function ExportSyncDialog({
  open,
  onOpenChange,
  sessionId,
  operationId,
  machineKey,
  currentPath,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  sessionId: string
  operationId: string | null
  machineKey: string
  currentPath: string | null
}) {
  const [busy, setBusy] = useState(false)
  const [scope, setScope] = useState<"machine" | "operation">("machine")
  const opUrl = operationId ? operationDavUrl(operationId) : null
  const machineUrl = operationId && machineKey ? machineDavUrl(operationId, machineKey) : sessionDavUrl(sessionId)
  const activeScope = scope === "operation" && opUrl ? "operation" : "machine"
  const davUrl = activeScope === "operation" && opUrl ? opUrl : machineUrl
  const kioDavUrl = desktopDavUrl(davUrl)
  const targetDir = activeScope === "operation" ? "./collected-operation" : "./collected-machine"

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
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader className="min-w-0 pr-8">
          <DialogTitle>Export downloaded files</DialogTitle>
          <DialogDescription>
            Download or mirror complete files core already holds for this machine, in the host&apos;s folder hierarchy. Nothing is asked of the minion.
          </DialogDescription>
        </DialogHeader>

        <div className="flex min-w-0 flex-col gap-3 text-sm">
          <div className="flex flex-wrap items-center gap-2">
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

          <div className="border-t pt-3">
            <div className="mb-2 flex items-center gap-1">
              <TabButton active={activeScope === "machine"} onClick={() => setScope("machine")}>
                This machine
              </TabButton>
              {opUrl && (
                <TabButton active={activeScope === "operation"} onClick={() => setScope("operation")}>
                  Whole operation
                </TabButton>
              )}
            </div>

            <div className="flex min-w-0 flex-col gap-3">
              <CommandBlock
                label="WebDAV URL (browser, Finder, Windows Explorer, Cyberduck):"
                text={davUrl}
                what="WebDAV URL"
              />
              <CommandBlock
                label="Desktop file manager URL (Dolphin):"
                text={kioDavUrl}
                what="webdavs URL"
              />
              <CommandBlock
                label="Incremental sync with rclone:"
                text={rcloneCopyCommand(davUrl, targetDir)}
                what="rclone command"
              />
              <p className="text-xs text-muted-foreground">
                Sign in with your Logos username and password, or use a personal <span className="font-mono">lgs_…</span> API key
                (read-only keys work) as the password (<span className="font-mono">LOGOS_API_KEY</span> in the{" "}
                <span className="font-mono">rclone</span> command above).
              </p>
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  )
}

function CommandBlock({ label, text, what }: { label: string; text: string; what: string }) {
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <p className="text-xs text-muted-foreground">{label}</p>
      <div className="flex min-w-0 items-start gap-2">
        <pre className="min-w-0 flex-1 overflow-x-auto rounded-md bg-muted px-3 py-2 font-mono text-xs break-all whitespace-pre-wrap">
          {text}
        </pre>
        <Button
          variant="outline"
          size="icon-sm"
          className="shrink-0"
          title={`Copy the ${what}`}
          aria-label={`Copy the ${what}`}
          onClick={() => void copyToClipboard(text, what)}
        >
          <CopyIcon />
        </Button>
      </div>
    </div>
  )
}
