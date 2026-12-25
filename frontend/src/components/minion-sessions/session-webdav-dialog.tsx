import { useState } from "react"
import { CopyIcon } from "lucide-react"
import { desktopDavUrl, fsMachineKey, machineDavUrl, operationDavUrl, rcloneCopyCommand, sessionDavUrl } from "@/components/file-browser/file-browser-export"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import type { MinionSessionFieldsFragment } from "@/graphql/gql/graphql"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { TabButton } from "./tab-button"

export function SessionWebDavDialog({
  session,
  onClose,
}: {
  session: MinionSessionFieldsFragment | null
  onClose: () => void
}) {
  return (
    <Dialog open={session !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-2xl">
        {session && <SessionWebDavBody key={session.id} session={session} />}
      </DialogContent>
    </Dialog>
  )
}

function SessionWebDavBody({ session }: { session: MinionSessionFieldsFragment }) {
  const [scope, setScope] = useState<"machine" | "operation">("machine")
  const machineKey = fsMachineKey(session.id, session.machineId)
  const opUrl = session.operationId ? operationDavUrl(session.operationId) : null
  const machineUrl = session.operationId ? machineDavUrl(session.operationId, machineKey) : sessionDavUrl(session.id)
  const activeScope = scope === "operation" && opUrl ? "operation" : "machine"
  const davUrl = activeScope === "operation" && opUrl ? opUrl : machineUrl
  const kioDavUrl = desktopDavUrl(davUrl)
  const targetDir = activeScope === "operation" ? "./collected-operation" : "./collected-machine"

  return (
    <>
      <DialogHeader className="min-w-0 pr-8">
        <DialogTitle>WebDAV — Session #{session.number}</DialogTitle>
        <DialogDescription>
          Browse or mirror downloaded files and recordings core holds for this machine over read-only WebDAV. Nothing is asked of the minion.
        </DialogDescription>
      </DialogHeader>

      <div className="flex min-w-0 flex-col gap-3 text-sm">
        <div className="flex items-center gap-1">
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
            label="WebDAV URL (browser, Finder, Windows Explorer, Cyberduck, cadaver):"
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
    </>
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
