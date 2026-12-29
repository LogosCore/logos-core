import { Loader2Icon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { isUnfinished } from "@/graphql/hooks/builds"
import { STATE_LABEL } from "./build-values"

type BuildBadgeVariant = "muted" | "info" | "success" | "danger"

const STATE_VARIANT: Record<string, BuildBadgeVariant> = {
  QUEUED: "muted",
  BUILDING: "info",
  SUCCEEDED: "success",
  FAILED: "danger",
  CANCELLED: "muted",
}

/** A build's state. Where it is in its pipeline is the pipeline's to show. */
export function BuildStateBadge({ build }: { build: { state: string } }) {
  return (
    <Badge variant={STATE_VARIANT[build.state] ?? "outline"}>
      {isUnfinished(build.state) && <Loader2Icon className="animate-spin" />}
      {STATE_LABEL[build.state] ?? build.state}
    </Badge>
  )
}
