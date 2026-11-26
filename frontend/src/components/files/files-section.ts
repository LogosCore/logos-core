import { createContext, useContext } from "react"
import type { UploadItem, UploadTarget } from "./upload-queue"

/**
 * What the Files section's pages (the groups list, a group's page) share,
 * from FilesSectionProvider: the operation, whether the caller may write,
 * the uploads (they go on from one page to the other, and stop only when
 * the section is left), and the one file picker.
 */
export interface FilesSection {
  operationId: string
  operationName: string
  /** Operators and admins of the operation, and app admins. */
  canWrite: boolean
  uploads: FileUploads
  /** Opens the file picker; onPicked gets the files picked, if any. */
  pick: (onPicked: (files: File[]) => void) => void
}

export interface FileUploads {
  items: readonly UploadItem[]
  /** Uploads not failed: queued or on their way. */
  left: number
  /** Queues files for target; a file over maxSize (when known) fails at once. */
  add: (files: readonly File[], target: UploadTarget, maxSize: number | null) => void
  /** The target of a batch for a new group named name: its first file to land makes the group. */
  newGroup: (name: string) => UploadTarget
  retry: (key: string) => void
  cancel: (key: string) => void
}

export const FilesSectionContext = createContext<FilesSection | null>(null)

/** The Files section a page is in; only its pages call it. */
export function useFilesSection(): FilesSection {
  const section = useContext(FilesSectionContext)
  if (!section) throw new Error("useFilesSection is for the Files section's pages (FilesSectionProvider)")
  return section
}
