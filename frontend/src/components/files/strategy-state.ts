import { compareFields, formatValue, type FieldDef } from "@/components/modules/management/field-values"
import type { AttrPair } from "@/components/structured/attrs"
import type {
  DistributionRolling,
  DistributionRuleOp,
  DistributionRulesMatch,
  DistributionStrategyInput,
  DistributionStrategyPatch,
  DistributionStrategyState,
} from "@/graphql/gql/graphql"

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

// A strategy's rules: what a fetch's recipient must be for core to grant it
// (core's models/distribution_rules.go). Each looks at "address" or a path
// into the details, as the records write them.

/** The rule operators, in the order the form offers them. */
export const RULE_OPS: readonly DistributionRuleOp[] = [
  "CONTAINS",
  "NOT_CONTAINS",
  "EQUALS",
  "NOT_EQUALS",
  "STARTS_WITH",
  "NOT_STARTS_WITH",
  "ENDS_WITH",
  "NOT_ENDS_WITH",
  "MATCHES",
  "NOT_MATCHES",
  "PRESENT",
  "MISSING",
  "IN_NETWORK",
  "NOT_IN_NETWORK",
]

/** How a rule reads, by its op, as core writes it (DistributionRule.String). */
export const RULE_OP_LABEL: Record<DistributionRuleOp, string> = {
  EQUALS: "is",
  NOT_EQUALS: "is not",
  CONTAINS: "contains",
  NOT_CONTAINS: "does not contain",
  STARTS_WITH: "starts with",
  NOT_STARTS_WITH: "does not start with",
  ENDS_WITH: "ends with",
  NOT_ENDS_WITH: "does not end with",
  MATCHES: "matches",
  NOT_MATCHES: "does not match",
  PRESENT: "is present",
  MISSING: "is missing",
  IN_NETWORK: "is in",
  NOT_IN_NETWORK: "is not in",
}

/** What the value field asks for, by op. */
export function rulePlaceholder(op: DistributionRuleOp): string {
  switch (op) {
    case "MATCHES":
    case "NOT_MATCHES":
      return "Firefox/1[0-9]{2}"
    case "IN_NETWORK":
    case "NOT_IN_NETWORK":
      return "10.0.0.0/8, 2001:db8::/32"
  }
  return "Firefox"
}

export interface RuleOf {
  path: string
  op: DistributionRuleOp
  value: string
}

/** A rule as the form keeps it: key tells rows apart while they are edited. */
export interface RuleDraft extends RuleOf {
  key: string
}

let lastRuleKey = 0
/** A new rule row's key. */
export function ruleKey(): string {
  lastRuleKey += 1
  return `rule-${lastRuleKey}`
}

/** Whether op compares with a value: all but present and missing. */
export function ruleTakesValue(op: DistributionRuleOp): boolean {
  return op !== "PRESENT" && op !== "MISSING"
}

/** A rule as it reads: `headers.user-agent contains "Firefox"`. */
export function ruleText(r: RuleOf): string {
  const words = RULE_OP_LABEL[r.op] ?? r.op.toLowerCase()
  return ruleTakesValue(r.op) ? `${r.path} ${words} ${JSON.stringify(r.value)}` : `${r.path} ${words}`
}

/** A strategy's rules on one line, by how they combine; "" for none. */
export function rulesText(rules: readonly RuleOf[], match: DistributionRulesMatch): string {
  if (rules.length === 0) return ""
  const texts = rules.map(ruleText)
  if (rules.length === 1) return `Only if ${texts[0]}`
  return match === "ANY" ? `Only if any: ${texts.join(" · ")}` : `Only if ${texts.join(" · ")}`
}

const IPV4 = /^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}$/

/** Whether s is a network as core takes it: an IPv4 or IPv6 address, with a prefix length or not. */
function isNetwork(s: string): boolean {
  const [addr, bits, ...rest] = s.split("/")
  if (rest.length > 0) return false
  const v4 = IPV4.test(addr)
  const v6 = !v4 && addr.includes(":") && /^[0-9a-fA-F:.]+$/.test(addr)
  if (!v4 && !v6) return false
  if (bits === undefined) return true
  return /^\d{1,3}$/.test(bits) && Number(bits) <= (v4 ? 32 : 128)
}

/**
 * What core would refuse in a rule, or null (core checks it again: an RE2
 * regexp is stricter than the browser's, an IPv6 address than this).
 */
export function ruleProblem(r: RuleOf): string | null {
  const path = r.path.trim()
  if (path === "") return "A field: address, or a path such as headers.user-agent"
  if (path.startsWith(".") || path.endsWith(".") || path.includes("..")) return "A path's keys are joined by single dots"
  switch (r.op) {
    case "CONTAINS":
    case "NOT_CONTAINS":
    case "STARTS_WITH":
    case "NOT_STARTS_WITH":
    case "ENDS_WITH":
    case "NOT_ENDS_WITH":
      return r.value === "" ? "A value to look for" : null
    case "MATCHES":
    case "NOT_MATCHES":
      try {
        new RegExp(r.value)
        return null
      } catch {
        return "Not a regular expression"
      }
    case "IN_NETWORK":
    case "NOT_IN_NETWORK": {
      const nets = r.value.split(/[\s,]+/).filter((s) => s !== "")
      if (nets.length === 0) return "A network at least: 10.0.0.0/8, 2001:db8::/32, 203.0.113.7"
      const bad = nets.find((n) => !isNetwork(n))
      return bad ? `"${bad}" is no address or network` : null
    }
  }
  return null
}

/**
 * A change of a strategy as its form makes it: of now (what the form holds)
 * what differs from was (what it held when it opened), alone, so it puts
 * back nothing core changed since (a download granted). A sequence's share
 * goes with a change to sequential; params with a change of channel; an
 * end taken off is "".
 */
export function strategyPatch(was: DistributionStrategyInput, now: DistributionStrategyInput): DistributionStrategyPatch {
  const same = (a: unknown, b: unknown) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null)
  const p: DistributionStrategyPatch = {}
  if (!same(now.fileIds, was.fileIds)) p.fileIds = now.fileIds
  if (now.rolling !== was.rolling) p.rolling = now.rolling
  if (now.rolling === "SEQUENTIAL" && (now.rolling !== was.rolling || now.perFile !== was.perFile)) p.perFile = now.perFile
  if (!same(now.rules, was.rules)) p.rules = now.rules
  if (now.rulesMatch !== was.rulesMatch) p.rulesMatch = now.rulesMatch
  if (now.channel !== was.channel) p.channel = now.channel
  if (now.channel !== was.channel || !same(now.params, was.params)) p.params = now.params
  if (now.availableDownloads !== was.availableDownloads) p.availableDownloads = now.availableDownloads
  if (now.active !== was.active) p.active = now.active
  if ((now.activeUntil ?? null) !== (was.activeUntil ?? null)) p.activeUntil = now.activeUntil ?? ""
  return p
}
