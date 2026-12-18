import { ClockIcon, PinIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import type { OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import { formatAutoDeleteRemaining } from "./retention-format"

type RetentionGroup = Pick<OperationFileGroupFieldsFragment, "ephemeral" | "keep" | "autoDeletesAt">

/** Shows whether a group is ephemeral, pinned (`Keep`), or scheduled for idle auto-deletion. */
export function GroupRetentionBadge({ group }: { group: RetentionGroup }) {
  const autoDeleteLabel = !group.keep && group.autoDeletesAt ? formatAutoDeleteRemaining(group.autoDeletesAt) : ""
  if (!group.ephemeral && !group.keep && !autoDeleteLabel) {
    return null
  }
  return (
    <>
      {group.ephemeral && (
        <Badge variant="outline" className="shrink-0 font-normal text-muted-foreground" title="Ephemeral service-managed group">
          Ephemeral
        </Badge>
      )}
      {group.keep && (
        <Badge variant="secondary" className="shrink-0 gap-1 font-normal" title="Exempt from automatic idle-strategy cleanup">
          <PinIcon className="size-3" />
          Kept
        </Badge>
      )}
      {autoDeleteLabel && group.autoDeletesAt && (
        <Badge
          variant="outline"
          className="shrink-0 gap-1 border-amber-500/40 text-amber-600 dark:text-amber-400 font-normal"
          title={`All distribution strategies are expired, used up, or off. Scheduled for auto-deletion at ${new Date(group.autoDeletesAt).toLocaleString()}`}
        >
          <ClockIcon className="size-3" />
          {autoDeleteLabel}
        </Badge>
      )}
    </>
  )
}
