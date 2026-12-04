import { compareFields, formatValue, type FieldDef } from "@/components/modules/management/field-values"
import type { AttrPair } from "@/components/structured/attrs"
import type { DistributionRolling, DistributionStrategyState } from "@/graphql/gql/graphql"

// What a distribution strategy comes to at a time, as core says it
// (models.DistributionStrategy.StateAt): off before all, then ended (at its
// end exactly too), then used up (no downloads left, or a sequence that gave
// each file its share); else active. Worked out here as well, with the
// shared clock, so one shows as ended the moment its end passes.

interface StateOf {
  active: boolean
  availableDownloads: number
  activeUntil?: string | null
  rolling?: DistributionRolling
  perFile?: number | null
  files?: readonly { grants: number }[]
}

export function strategyStateAt(d: StateOf, now: number): DistributionStrategyState {
  if (!d.active) return "INACTIVE"
  if (d.activeUntil && now >= Date.parse(d.activeUntil)) return "EXPIRED"
  if (d.availableDownloads <= 0 || sequenceDone(d)) return "USED_UP"
  return "ACTIVE"
}

/** A sequence that gave each of its files its share; never one with no files. */
function sequenceDone(d: StateOf): boolean {
  const files = d.files ?? []
  return d.rolling === "SEQUENTIAL" && files.length > 0 && files.every((f) => f.grants >= (d.perFile ?? 0))
}

/** The rollings, in the order the form offers them. */
export const ROLLINGS: readonly DistributionRolling[] = ["IN_TURN", "RANDOM", "LEAST_DOWNLOADED", "SEQUENTIAL"]

export const ROLLING_LABEL: Record<DistributionRolling, string> = {
  IN_TURN: "In turn",
  RANDOM: "Random",
  LEAST_DOWNLOADED: "Least downloaded",
  SEQUENTIAL: "Sequential",
}

/** How each rolling picks the file of a download, for the form and the tooltips. */
export const ROLLING_DETAIL: Record<DistributionRolling, string> = {
  IN_TURN: "Each download gets the next file in their order, and the first again after the last.",
  RANDOM: "Each download gets any of the files, each as likely.",
  LEAST_DOWNLOADED: "Each download gets the file given least so far (the first of those in their order).",
  SEQUENTIAL: "The files in their order, each a set number of downloads before the next; used up after the last.",
}

interface PickOf {
  rolling: DistributionRolling
  granted: number
  perFile?: number | null
  /** file: null for one not there (deleted, moved out). */
  files: readonly { grants: number; file?: unknown }[]
}

/**
 * The file the next download gets, as core picks it
 * (models.DistributionStrategy.Pick) among the files there: its index in
 * files; null when none is there, the sequence is done, or it is random
 * (any of them).
 */
export function nextFileIndex(d: PickOf): number | null {
  const live = d.files.flatMap((f, i) => (f.file ? [i] : []))
  if (live.length === 0) return null
  switch (d.rolling) {
    case "RANDOM":
      return null
    case "LEAST_DOWNLOADED":
      return live.reduce((best, i) => (d.files[i].grants < d.files[best].grants ? i : best))
    case "SEQUENTIAL":
      return live.find((i) => d.files[i].grants < (d.perFile ?? 0)) ?? null
  }
  return live[d.granted % live.length]
}

/** What a strategy's files cell says of them: "3 files · in turn", or "1 file" (one file has no rolling). */
export function filesSummary(d: { rolling: DistributionRolling; perFile?: number | null; files: readonly unknown[] }): string {
  const n = d.files.length
  if (n <= 1) return n === 1 ? "1 file" : "No files"
  const rolling = ROLLING_LABEL[d.rolling].toLowerCase()
  return d.rolling === "SEQUENTIAL" && d.perFile ? `${n} files · ${rolling}, ${d.perFile.toLocaleString("en-US")} each` : `${n} files · ${rolling}`
}

/** list with its item at from moved to to (clamped to the list). */
export function moveItem<T>(list: readonly T[], from: number, to: number): T[] {
  const out = [...list]
  if (from < 0 || from >= out.length) return out
  const [item] = out.splice(from, 1)
  out.splice(Math.max(0, Math.min(to, out.length)), 0, item)
  return out
}

/** Why core would refuse a sequence's downloads per file, or null: a whole number, 1 or more. */
export function perFileProblem(text: string): string | null {
  const t = text.trim()
  if (!/^\d+$/.test(t) || Number(t) < 1) return "A whole number, 1 or more"
  if (Number(t) > 2147483647) return "At most 2147483647"
  return null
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
