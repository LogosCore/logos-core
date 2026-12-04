import { useEffect, useRef, type ReactNode } from "react"
import { useBlocker } from "react-router"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Permissions } from "@/constants/permissions"
import { useDistributionChannelChangedSubscription, useOperationFileChangedSubscription } from "@/graphql/hooks/operation-files"
import { useMyOperationRole } from "@/graphql/hooks/operations"
import { useAuthStore } from "@/stores/auth"
import { FilesSectionContext, type FilesSection } from "./files-section"
import { useUploads } from "./use-uploads"

/** Whether a path is in the Distributions section: the groups list, or a group's page. */
function inFiles(pathname: string): boolean {
  return pathname === "/distributions" || pathname.startsWith("/distributions/")
}

/**
 * The Files section of an operation (files-section.ts): its pages share the
 * uploads, which go on from the groups list to a group's page and back, and
 * stop only when the section is left (asked first) or another operation is
 * scoped. Its files and groups are live while any of its pages shows.
 */
export function FilesSectionProvider({
  operationId,
  operationName,
  children,
}: {
  operationId: string
  operationName: string
  children: ReactNode
}) {
  const hasPermission = useAuthStore((s) => s.hasPermission)
  const role = useMyOperationRole(operationId).data?.myOperationRole ?? null
  // The server allows app admins in any operation; OPERATION_DELETE is what
  // only they hold.
  const canWrite = role === "ADMIN" || role === "OPERATOR" || hasPermission(Permissions.OPERATION_DELETE)
  useOperationFileChangedSubscription(operationId)
  useDistributionChannelChangedSubscription(operationId !== "")
  const uploads = useUploads(operationId)

  // One hidden file input for every Upload of the section: pick says where
  // the files picked go.
  const input = useRef<HTMLInputElement>(null)
  const picked = useRef<((files: File[]) => void) | null>(null)
  const section: FilesSection = {
    operationId,
    operationName,
    canWrite,
    uploads,
    pick: (onPicked) => {
      picked.current = onPicked
      input.current?.click()
    },
  }

  return (
    <FilesSectionContext.Provider value={section}>
      <input
        ref={input}
        type="file"
        multiple
        hidden
        onChange={(e) => {
          const files = Array.from(e.target.files ?? [])
          // The same file picked again is a change too.
          e.target.value = ""
          const done = picked.current
          picked.current = null
          if (files.length > 0) done?.(files)
        }}
      />
      {children}
      <LeaveWhileUploadingDialog uploading={uploads.left > 0} />
    </FilesSectionContext.Provider>
  )
}

/** Asks before a navigation out of the Files section stops the uploads on their way; the browser asks before a reload or a close. */
function LeaveWhileUploadingDialog({ uploading }: { uploading: boolean }) {
  const blocker = useBlocker(({ currentLocation, nextLocation }) => uploading && inFiles(currentLocation.pathname) && !inFiles(nextLocation.pathname))

  useEffect(() => {
    if (!uploading) return
    const ask = (e: BeforeUnloadEvent) => {
      e.preventDefault()
      // Still required by some browsers to show the prompt at all.
      e.returnValue = ""
    }
    window.addEventListener("beforeunload", ask)
    return () => window.removeEventListener("beforeunload", ask)
  }, [uploading])

  return (
    <Dialog open={blocker.state === "blocked"} onOpenChange={(open) => !open && blocker.reset?.()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Stop the uploads?</DialogTitle>
          <DialogDescription>Files are still uploading. Leaving Files stops them; the files already uploaded stay.</DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" onClick={() => blocker.reset?.()}>
            Stay
          </Button>
          <Button variant="destructive" onClick={() => blocker.proceed?.()}>
            Leave and stop them
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
