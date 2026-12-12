import { ClockIcon, PinIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import type { OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import { formatAutoDeleteRemaining } from "./retention-format"

type RetentionGroup = Pick<OperationFileGroupFieldsFragment, "keep" | "autoDeletesAt">

/** Shows whether a group is pinned (`Keep`) or scheduled for idle auto-deletion. */
export function GroupRetentionBadge({ group }: { group: RetentionGroup }) {
  if (group.keep) {
    return (
      <Badge variant="secondary" className="shrink-0 gap-1 font-normal" title="Exempt from automatic idle-strategy cleanup">
        <PinIcon className="size-3" />
        Kept
      </Badge>
    )
  }
  if (!group.autoDeletesAt) {
    return null
  }
  const label = formatAutoDeleteRemaining(group.autoDeletesAt)
  if (!label) {
    return null
  }
  return (
    <Badge
      variant="outline"
      className="shrink-0 gap-1 border-amber-500/40 text-amber-600 dark:text-amber-400 font-normal"
      title={`All distribution strategies are expired or off. Scheduled for auto-deletion at ${new Date(group.autoDeletesAt).toLocaleString()}`}
    >
      <ClockIcon className="size-3" />
      {label}
    </Badge>
  )
}
