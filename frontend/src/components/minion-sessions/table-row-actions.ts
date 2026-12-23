import { initialParamDrafts, type Draft, type FieldDef } from "@/components/modules/management/field-values"
import type { ConsoleCommand } from "./command-bar"
import { cellValue, type TableColumn } from "./table-result"

export interface ConsoleRowParam {
  param: string
  columns: readonly string[]
}

export interface ConsoleRowAction {
  id: string
  label: string
  command: string
  mode: string
  params: readonly ConsoleRowParam[]
}

export interface ResolvedRowAction {
  id: string
  label: string
  mode: "prefill" | "run"
  target: ConsoleCommand
  params: readonly ConsoleRowParam[]
}

/**
 * Filters a table command's declared rowActions to those whose target command
 * exists in the session's available commands (so builds that omitted
 * `microphone` or `webcam` never show dead action buttons).
 */
export function resolveTableRowActions(
  actions: readonly ConsoleRowAction[] | undefined,
  sessionCommands: readonly ConsoleCommand[] | undefined,
): ResolvedRowAction[] {
  if (!actions?.length || !sessionCommands?.length) return []
  const byId = new Map<string, ConsoleCommand>()
  for (const cmd of sessionCommands) {
    if (!cmd.legacy) byId.set(cmd.id, cmd)
  }
  const out: ResolvedRowAction[] = []
  for (const a of actions) {
    const target = byId.get(a.command)
    if (!target) continue
    out.push({
      id: a.id,
      label: a.label || target.label || target.id,
      mode: a.mode === "run" ? "run" : "prefill",
      target,
      params: a.params,
    })
  }
  return out
}

/** Picks the first non-empty cell value among `columnKeys` for `cells`. */
export function pickRowCell(
  columnKeys: readonly string[],
  tableColumns: readonly TableColumn[],
  cells: readonly unknown[],
): unknown {
  for (const key of columnKeys) {
    const idx = tableColumns.findIndex((c) => c.key === key)
    if (idx < 0 || idx >= cells.length) continue
    const raw = cells[idx]
    if (raw !== null && raw !== undefined && cellValue(raw) !== "") {
      return raw
    }
  }
  return undefined
}

function parseWxH(text: string): [number, number] | null {
  const m = /^(\d+)\s*[x×]\s*(\d+)$/i.exec(text.trim())
  if (!m) return null
  const w = Number(m[1])
  const h = Number(m[2])
  return Number.isFinite(w) && Number.isFinite(h) && w > 0 && h > 0 ? [w, h] : null
}

function compileFieldPattern(pattern: string | null | undefined): RegExp | null {
  if (!pattern) return null
  try {
    return new RegExp(pattern)
  } catch {
    return null
  }
}

function uniqueTokens(items: readonly string[]): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const item of items) {
    const key = item.toLowerCase()
    if (!seen.has(key)) {
      seen.add(key)
      out.push(item)
    }
  }
  return out
}

function nearestWxH(candidates: readonly string[], targetWxH: [number, number]): string {
  const targetArea = targetWxH[0] * targetWxH[1]
  let best = candidates[0]
  let bestDiff = Infinity
  for (const cand of candidates) {
    const wh = parseWxH(cand)
    if (!wh) continue
    const diff = Math.abs(wh[0] * wh[1] - targetArea)
    if (diff < bestDiff) {
      best = cand
      bestDiff = diff
    }
  }
  return best
}

type FieldOptions = NonNullable<FieldDef["options"]>

interface StringOptionsMatch {
  value: string
  options?: FieldOptions
}

/**
 * Resolves a table cell bound to a `string` field that declares `options`
 * (such as `webcam`'s `size` bound to `video_inputs`'s `sizes` column):
 *
 * - If the cell contains comma-separated candidate tokens matching `field.pattern`
 *   (e.g. `"1280x720, 960x540, 848x480, 640x480, ..."`), returns those exact
 *   tokens as the dialog's dropdown options and picks `field.default` when
 *   supported (or the nearest `WxH` candidate).
 * - If the cell is a `"minWxminH to maxWxmaxH"` stepwise range, narrows
 *   `field.options` to presets inside that range and picks `field.default` when
 *   in range.
 */
function matchStringWithOptions(field: FieldDef, raw: unknown): StringOptionsMatch | null {
  const str = cellValue(raw).trim()
  if (str === "") return null

  const presetLabels = new Map<string, { label: string; description?: string | null }>()
  for (const o of field.options ?? []) {
    presetLabels.set(o.value.toLowerCase(), { label: o.label || o.value, description: o.description })
  }
  const defStr = typeof field.default === "string" ? field.default.trim() : ""

  // Stepwise range ("160x120 to 1920x1080"): filter declared presets to range.
  const rangeMatch = /^(\d+\s*[x×]\s*\d+)\s+to\s+(\d+\s*[x×]\s*\d+)$/i.exec(str)
  if (rangeMatch) {
    const lo = parseWxH(rangeMatch[1])
    const hi = parseWxH(rangeMatch[2])
    if (lo && hi) {
      const minW = Math.min(lo[0], hi[0])
      const maxW = Math.max(lo[0], hi[0])
      const minH = Math.min(lo[1], hi[1])
      const maxH = Math.max(lo[1], hi[1])
      const inRange = (field.options ?? []).filter((o) => {
        const wh = parseWxH(o.value)
        return wh !== null && wh[0] >= minW && wh[0] <= maxW && wh[1] >= minH && wh[1] <= maxH
      })
      if (inRange.length > 0) {
        const chosen =
          inRange.find((o) => o.value.toLowerCase() === defStr.toLowerCase())?.value ??
          (parseWxH(defStr) ? nearestWxH(inRange.map((o) => o.value), parseWxH(defStr)!) : inRange[0].value)
        return { value: chosen, options: inRange }
      }
    }
  }

  const re = compileFieldPattern(field.pattern)
  const tokens = uniqueTokens(
    str
      .split(",")
      .map((part) => part.trim())
      .filter((part) => part !== ""),
  )
  if (tokens.length > 0 && tokens.every((t) => !re || re.test(t))) {
    const options =
      tokens.length > 1
        ? tokens.map((v) => {
            const preset = presetLabels.get(v.toLowerCase())
            const wh = parseWxH(v)
            return {
              value: v,
              label: preset?.label ?? (wh ? `${wh[0]}×${wh[1]}` : v),
              description: preset?.description,
            }
          })
        : undefined

    let value = tokens[0]
    if (tokens.length > 1 && defStr !== "") {
      const exactDef = tokens.find((t) => t.toLowerCase() === defStr.toLowerCase())
      if (exactDef !== undefined) {
        value = exactDef
      } else {
        const defWh = parseWxH(defStr)
        if (defWh) value = nearestWxH(tokens, defWh)
      }
    }
    return { value, options }
  }

  if (!re || re.test(str)) {
    return { value: str }
  }
  return null
}

/**
 * Coerces a non-empty cell value to a valid option value of an enum field, or
 * returns null to keep the field's default.
 *
 * - Exact case-insensitive match wins.
 * - Numeric enums (sample rates, channel counts, frame rates): picks the
 *   numerically nearest option (ties broken toward the smaller value).
 * - Resolution enums (`WxH`, e.g. `640x480`, `1280x720`): parses comma-separated
 *   resolutions or `"minWxminH to maxWxmaxH"` ranges from `video_inputs` and
 *   keeps the field's default if the camera supports it, otherwise picks the
 *   nearest supported option by pixel area.
 */
export function matchEnumOption(field: FieldDef, raw: unknown): string | null {
  const opts = field.options?.map((o) => o.value) ?? []
  if (opts.length === 0) return null
  const str = cellValue(raw).trim()
  if (str === "") return null

  const lower = str.toLowerCase()
  const exact = opts.find((o) => o.toLowerCase() === lower)
  if (exact !== undefined) return exact

  // Numeric enum options (e.g. "8000", "16000", "48000" or "1", "2").
  const numOpts = opts.map((o) => ({ value: o, num: Number(o) }))
  if (numOpts.every((o) => Number.isFinite(o.num))) {
    const numMatch = /^-?\d+(?:\.\d+)?/.exec(str)
    const target = typeof raw === "number" ? raw : numMatch ? Number(numMatch[0]) : NaN
    if (Number.isFinite(target)) {
      let best = numOpts[0]
      for (let i = 1; i < numOpts.length; i++) {
        const cand = numOpts[i]
        const dCand = Math.abs(cand.num - target)
        const dBest = Math.abs(best.num - target)
        if (dCand < dBest || (dCand === dBest && cand.num < best.num)) {
          best = cand
        }
      }
      return best.value
    }
  }

  // WxH resolution enum options (e.g. "320x240", "640x480", "1280x720").
  const resOpts = opts.map((o) => ({ value: o, wh: parseWxH(o) }))
  if (resOpts.every((o) => o.wh !== null)) {
    const defStr = typeof field.default === "string" ? field.default : ""
    const rangeMatch = /^(\d+\s*[x×]\s*\d+)\s+to\s+(\d+\s*[x×]\s*\d+)$/i.exec(str)
    if (rangeMatch) {
      const lo = parseWxH(rangeMatch[1])
      const hi = parseWxH(rangeMatch[2])
      if (lo && hi) {
        const minW = Math.min(lo[0], hi[0])
        const maxW = Math.max(lo[0], hi[0])
        const minH = Math.min(lo[1], hi[1])
        const maxH = Math.max(lo[1], hi[1])
        const inRange = resOpts.filter(
          (o) => o.wh![0] >= minW && o.wh![0] <= maxW && o.wh![1] >= minH && o.wh![1] <= maxH,
        )
        if (inRange.length > 0) {
          return inRange.find((o) => o.value === defStr)?.value ?? inRange[0].value
        }
      }
    }

    const offered = str
      .split(",")
      .map((part) => parseWxH(part))
      .filter((wh): wh is [number, number] => wh !== null)
    if (offered.length > 0) {
      const exactSupported = resOpts.filter((o) =>
        offered.some(([w, h]) => o.wh![0] === w && o.wh![1] === h),
      )
      if (exactSupported.length > 0) {
        return exactSupported.find((o) => o.value === defStr)?.value ?? exactSupported[0].value
      }
      // Pick option closest in pixel area to the camera's first listed size.
      const targetArea = offered[0][0] * offered[0][1]
      let best = resOpts[0]
      for (let i = 1; i < resOpts.length; i++) {
        const cand = resOpts[i]
        if (
          Math.abs(cand.wh![0] * cand.wh![1] - targetArea) <
          Math.abs(best.wh![0] * best.wh![1] - targetArea)
        ) {
          best = cand
        }
      }
      return best.value
    }
  }

  return null
}

/**
 * Builds the `ConsoleCommand` and `initialDrafts` for `SessionCommandDialog`
 * from a table row, starting from the target command's defaults, overlaying
 * bound non-empty cells, and populating dynamic suggestions for `string` fields
 * with `options` (e.g. a camera's exact supported resolutions).
 */
export function buildRowActionPrefill(
  action: ResolvedRowAction,
  tableColumns: readonly TableColumn[],
  cells: readonly unknown[],
): { command: ConsoleCommand; drafts: Record<string, Draft> } {
  const fields = action.target.fields
  const drafts = initialParamDrafts(fields)
  const fieldByKey = new Map(fields.map((f) => [f.key, f]))
  const dynamicOptions = new Map<string, FieldOptions>()

  for (const binding of action.params) {
    const field = fieldByKey.get(binding.param)
    if (!field) continue
    const raw = pickRowCell(binding.columns, tableColumns, cells)
    if (raw === undefined) continue

    if (field.type === "bool") {
      const on = typeof raw === "boolean" ? raw : cellValue(raw).toLowerCase() === "true"
      drafts[field.key] = { kind: "bool", value: on }
      continue
    }
    if (field.type === "enum") {
      const matched = matchEnumOption(field, raw)
      if (matched !== null) {
        drafts[field.key] = { kind: "text", text: matched }
      }
      continue
    }
    if (field.type === "int" || field.type === "number") {
      const text = typeof raw === "number" ? String(raw) : cellValue(raw).trim()
      if (text !== "" && Number.isFinite(Number(text))) {
        drafts[field.key] = { kind: "text", text }
      }
      continue
    }
    if (field.type === "string" && field.options && field.options.length > 0) {
      const matched = matchStringWithOptions(field, raw)
      if (matched !== null) {
        drafts[field.key] = { kind: "text", text: matched.value }
        if (matched.options) {
          dynamicOptions.set(field.key, matched.options)
        }
      }
      continue
    }
    drafts[field.key] = { kind: "text", text: cellValue(raw) }
  }

  let command = action.target
  if (dynamicOptions.size > 0) {
    command = {
      ...action.target,
      fields: action.target.fields.map((f) => {
        const opts = dynamicOptions.get(f.key)
        return opts ? { ...f, options: opts } : f
      }),
      params: action.target.params.map((p) => {
        const opts = dynamicOptions.get(p.key)
        return opts ? { ...p, options: opts.map((o) => o.value) } : p
      }),
    }
  }

  return { command, drafts }
}

/**
 * Builds `initialDrafts` for `SessionCommandDialog` from a table row, starting
 * from the target command's defaults and overlaying bound non-empty cells.
 */
export function buildRowActionDrafts(
  action: ResolvedRowAction,
  tableColumns: readonly TableColumn[],
  cells: readonly unknown[],
): Record<string, Draft> {
  return buildRowActionPrefill(action, tableColumns, cells).drafts
}

/**
 * Builds plain wire/mutation args for `mode === "run"` actions (populated from
 * non-empty bound cells, leaving unbound/empty params to the command's defaults).
 */
export function buildRowActionArgs(
  action: ResolvedRowAction,
  tableColumns: readonly TableColumn[],
  cells: readonly unknown[],
): Record<string, unknown> {
  const args: Record<string, unknown> = {}
  const fieldByKey = new Map(action.target.fields.map((f) => [f.key, f]))

  for (const binding of action.params) {
    const field = fieldByKey.get(binding.param)
    if (!field) continue
    const raw = pickRowCell(binding.columns, tableColumns, cells)
    if (raw === undefined) continue

    if (field.type === "bool") {
      args[field.key] = typeof raw === "boolean" ? raw : cellValue(raw).toLowerCase() === "true"
    } else if (field.type === "enum") {
      const matched = matchEnumOption(field, raw)
      if (matched !== null) args[field.key] = matched
    } else if (field.type === "int") {
      const n = typeof raw === "number" ? Math.trunc(raw) : Number.parseInt(cellValue(raw), 10)
      if (Number.isFinite(n)) args[field.key] = n
    } else if (field.type === "number") {
      const n = typeof raw === "number" ? raw : Number(cellValue(raw))
      if (Number.isFinite(n)) args[field.key] = n
    } else if (field.type === "string" && field.options && field.options.length > 0) {
      const matched = matchStringWithOptions(field, raw)
      if (matched !== null) args[field.key] = matched.value
    } else {
      args[field.key] = cellValue(raw)
    }
  }
  return args
}
