import type { DistributionStrategyState } from "@/graphql/gql/graphql"

// What a distribution strategy comes to at a time, as core says it
// (models.DistributionStrategy.StateAt): off before all, then ended (at its
// end exactly too), then used up; else active. Worked out here as well, with
// the shared clock, so one shows as ended the moment its end passes.

export function strategyStateAt(
  d: { active: boolean; availableDownloads: number; activeUntil?: string | null },
  now: number,
): DistributionStrategyState {
  if (!d.active) return "INACTIVE"
  if (d.activeUntil && now >= Date.parse(d.activeUntil)) return "EXPIRED"
  if (d.availableDownloads <= 0) return "USED_UP"
  return "ACTIVE"
}

export const STRATEGY_STATE_LABEL: Record<DistributionStrategyState, string> = {
  ACTIVE: "Active",
  INACTIVE: "Inactive",
  EXPIRED: "Expired",
  USED_UP: "Used up",
}

/** Why core would refuse a number of available downloads, or null: a whole number, 0 or more (a GraphQL Int at most). */
export function downloadsProblem(text: string): string | null {
  const t = text.trim()
  if (!/^\d+$/.test(t)) return "A whole number, 0 or more"
  if (Number(t) > 2147483647) return "At most 2147483647"
  return null
}
