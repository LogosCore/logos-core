import { compareFields, formatValue, type FieldDef } from "@/components/modules/management/field-values"
import type { AttrPair } from "@/components/structured/attrs"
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

/**
 * A strategy's params as its row's details show them, as a distribution's
 * details read (components/structured): key=value, every param the channel
 * gets (strategyCopyItems: its own, else the channel's default), in the
 * fields' order, a value as the table writes it (a secret masked), quoted
 * when it holds a space, a quote or "=".
 */
export function strategyParamPairs(params: Record<string, unknown> | null | undefined, fields: readonly FieldDef[]): AttrPair[] {
  return strategyCopyItems(params, fields).map((it) => ({
    path: it.key,
    text: /[\s"=]/.test(it.preview) ? JSON.stringify(it.preview) : it.preview,
  }))
}
