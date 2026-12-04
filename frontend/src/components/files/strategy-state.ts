import { compareFields, formatValue, type FieldDef } from "@/components/modules/management/field-values"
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

/** A param of a strategy as its row shows it. */
export interface SummaryItem {
  key: string
  label: string
  text: string
}

/**
 * The params that tell a strategy from the others, as its row shows them:
 * those of its channel's summary that are set, or, when the channel names
 * none, the first two set in its fields' order (no secret). A param not set
 * takes the channel's default, and is not shown.
 */
export function strategySummary(
  params: Record<string, unknown> | null | undefined,
  fields: readonly FieldDef[],
  summary: readonly string[],
): SummaryItem[] {
  const values = params ?? {}
  const byKey = new Map(fields.map((f) => [f.key, f]))
  const isSet = (v: unknown) => v !== null && v !== undefined && v !== "" && !(Array.isArray(v) && v.length === 0)
  const keys =
    summary.length > 0
      ? summary
      : [...fields]
          .sort(compareFields)
          .filter((f) => f.type !== "secret" && isSet(values[f.key]))
          .slice(0, 2)
          .map((f) => f.key)
  const out: SummaryItem[] = []
  for (const key of keys) {
    const f = byKey.get(key)
    const v = values[key]
    if (!f || !isSet(v)) continue
    out.push({ key, label: f.label || key, text: formatValue(f.type, v, f.unit) })
  }
  return out
}

/** One param a strategy's Copy menu offers: its label, what is copied, and what the menu shows of it. */
export interface CopyItem {
  key: string
  label: string
  /** What is copied: a string as it is, any other value as its JSON. */
  text: string
  /** What the menu shows: the value as the table writes it (a secret masked). */
  preview: string
  /** Not set on the strategy: the channel's default. */
  isDefault: boolean
}

/**
 * Every param of the strategy's channel that has a value, in the fields'
 * order: the strategy's own, or the channel's default when it sets none
 * (what the channel gets). A param with neither is left out.
 */
export function strategyCopyItems(params: Record<string, unknown> | null | undefined, fields: readonly FieldDef[]): CopyItem[] {
  const values = params ?? {}
  const isSet = (v: unknown) => v !== null && v !== undefined && v !== "" && !(Array.isArray(v) && v.length === 0)
  const out: CopyItem[] = []
  for (const f of [...fields].sort(compareFields)) {
    const own = isSet(values[f.key])
    const v = own ? values[f.key] : f.default
    if (!isSet(v)) continue
    out.push({
      key: f.key,
      label: f.label || f.key,
      text: typeof v === "string" ? v : JSON.stringify(v),
      preview: formatValue(f.type, v, f.unit),
      isDefault: !own,
    })
  }
  return out
}
