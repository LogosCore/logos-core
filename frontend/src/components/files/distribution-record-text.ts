import type { FilterOption } from "@/components/ui/filter-multi-select-state"
import type { DistributionRecordFieldsFragment, DistributionRefusal } from "@/graphql/gql/graphql"

// What a distribution record says, in words: its outcome (why a refusal was
// refused).

/** Why core refused a fetch, as the records table says it. */
export const REFUSAL_TEXT: Record<DistributionRefusal, string> = {
  INACTIVE: "turned off",
  EXPIRED: "ended",
  USED_UP: "used up",
  RULES: "rules not met",
  OTHER_CHANNEL: "another channel's",
  NO_FILES: "no files",
  CHANNEL_NOT_REGISTERED: "channel not registered",
  NO_DISTRIBUTION: "channel does not distribute",
}

type Outcome = Pick<DistributionRecordFieldsFragment, "outcome" | "reason" | "downloadsLeft"> & { reasonDetail?: string | null }

/** What each refusal means, for the outcome's tooltip. */
export const REFUSAL_DETAIL: Record<DistributionRefusal, string> = {
  INACTIVE: "The strategy was turned off.",
  EXPIRED: "The strategy was past its end.",
  USED_UP: "The strategy had no downloads left, or its sequence gave each file its share.",
  RULES: "Who asked did not meet the strategy's rules.",
  OTHER_CHANNEL: "The strategy names another channel instance.",
  NO_FILES: "None of the strategy's files was there: deleted, or moved out of the group.",
  CHANNEL_NOT_REGISTERED: "The asking channel instance was not registered.",
  NO_DISTRIBUTION: "The asking channel instance declares no distribution.",
}

/** The outcome's tooltip under its title: what it took, or why it was refused. */
export function outcomeDetail(r: Outcome): string {
  if (r.outcome === "GRANTED") {
    if (r.downloadsLeft == null) return "A download taken off the strategy."
    const n = r.downloadsLeft
    return `A download taken off the strategy: ${n.toLocaleString("en-US")} ${n === 1 ? "download" : "downloads"} left after it.`
  }
  if (r.reason === "RULES" && r.reasonDetail) return `Not met: ${r.reasonDetail}.`
  return r.reason ? REFUSAL_DETAIL[r.reason] : "Core refused it."
}

/** "Granted · 4 left", "Refused · used up". */
export function outcomeText(r: Outcome): string {
  if (r.outcome === "GRANTED") {
    return r.downloadsLeft == null ? "Granted" : `Granted · ${r.downloadsLeft.toLocaleString("en-US")} left`
  }
  return r.reason ? `Refused · ${REFUSAL_TEXT[r.reason]}` : "Refused"
}

/**
 * The files filter's options, from the group's facets (most records first):
 * by name, and a name two files share told apart by the start of each id.
 */
export function fileOptions(files: readonly { fileId: string; fileName: string; records: number }[]): FilterOption[] {
  const named = new Map<string, number>()
  for (const f of files) named.set(f.fileName, (named.get(f.fileName) ?? 0) + 1)
  return files.map((f) => ({
    value: f.fileId,
    label: f.fileName || "(no name)",
    hint: (named.get(f.fileName) ?? 0) > 1 ? f.fileId.slice(0, 8) : undefined,
    count: f.records,
  }))
}

/** The channels filter's options: each instance, its module's name after it. */
export function channelOptions(channels: readonly { channel: string; channelKind: string; records: number }[]): FilterOption[] {
  return channels.map((c) => ({ value: c.channel, label: c.channel || "(unknown)", hint: c.channelKind || undefined, count: c.records }))
}
