import type { ReactNode } from "react"
import { StoredFileView } from "@/components/file-preview/stored-file-view"
import { LabelRow } from "@/components/ui/info-card"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { operationFileUrl } from "@/lib/build-file-upload"
import { formatDateTime } from "@/lib/date-format"

// A file kept in the operation, as its group's "Show" opens it (in the frame
// a file's views open in, file-view-dialog.tsx, as a session's file browser
// opens a downloaded file): its preview (the wiki's renderers, for a type
// they show), what it is (its details and the commands that check a
// download), and its bytes (Hex). Its distribution strategies are the group
// page's, beside the list.

export function FileView({
  file: f,
  end,
}: {
  file: OperationFileFieldsFragment
  /** At the tab row's end, after the download: a dialog's close. */
  end?: ReactNode
}) {
  return (
    <StoredFileView
      url={operationFileUrl(f.id)}
      name={f.name}
      size={f.size}
      contentType={f.contentType}
      sha256={f.sha256}
      end={end}
      extraRows={
        <LabelRow label="Uploaded">
          <span className="tabular-nums">{formatDateTime(f.createdAt)}</span>
          {f.uploadedBy.name && <span className="text-muted-foreground"> by {f.uploadedBy.name}</span>}
        </LabelRow>
      }
    />
  )
}
