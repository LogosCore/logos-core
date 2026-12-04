import { LoaderIcon } from "lucide-react"
import { FileViewDialog } from "@/components/file-preview/file-view-dialog"
import { FileView } from "@/components/minion-sessions/file-view"
import { useMinionTask } from "@/graphql/hooks/file-browser"

// A downloaded mark's file: the file core keeps of the download task, in
// the view its task shows it with (file-view.tsx), in the frame a file's
// views open in (file-view-dialog.tsx).

export function DownloadedFileDialog({ taskId, onClose }: { taskId: string | null; onClose: () => void }) {
  const q = useMinionTask(taskId)
  const file = q.data?.minionTask?.file ?? null
  return (
    <FileViewDialog open={taskId !== null} title={file?.name ?? "Downloaded file"} onClose={onClose}>
      {(close) => (
        <>
          {!file && <div className="flex justify-end border-b px-2 py-1">{close}</div>}
          {q.isLoading ? (
            <div className="flex flex-1 items-center justify-center text-muted-foreground">
              <LoaderIcon className="size-4 animate-spin" />
            </div>
          ) : file ? (
            <FileView key={file.id} file={file} end={close} />
          ) : (
            <p className="p-4 text-sm text-muted-foreground">
              {q.isError ? (q.error instanceof Error ? q.error.message : "Couldn't read the task.") : "Core no longer keeps this file."}
            </p>
          )}
        </>
      )}
    </FileViewDialog>
  )
}
