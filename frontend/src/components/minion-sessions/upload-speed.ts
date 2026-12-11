import { byteUnitFactor, splitBytes, type Draft, type FieldDef } from "@/components/modules/management/field-values"

// Upload here's Max speed (docs: contracts/task-results-and-actions.md, Max
// speed): the upload_file command's max_rate param, as the form's bytes
// control shows it. The row starts from the command's default and goes into
// the task's args. An upload_stream command declares none (a stream takes no
// cap), so its dialog shows no row.

export type Speed = Extract<Draft, { kind: "bytes" }>

/** The param the Max speed row is for; undefined for a command that declares none. */
export function speedField(command: { fields: readonly FieldDef[] }): FieldDef | undefined {
  return command.fields.find((f) => f.key === "max_rate")
}

/** What the row shows at first: the command's default, bytes a second; none (0) without one. */
export function initialSpeed(field: FieldDef): Speed {
  const n = field.default
  const bytes = typeof n === "number" && Number.isFinite(n) && n >= 0 ? Math.floor(n) : 0
  return { kind: "bytes", ...splitBytes(bytes) }
}

/** The task's max_rate as the row shows it; or why it does not read. */
export function speedOf(draft: Speed): { value: number } | { problem: string } {
  const text = draft.text.trim()
  if (text === "") return { problem: "Give a speed, or 0 for none" }
  const n = Number(text)
  if (!Number.isFinite(n) || n < 0) return { problem: "A speed is bytes a second: 0 or more" }
  const bytes = Math.round(n * byteUnitFactor(draft.unit))
  if (!Number.isSafeInteger(bytes)) return { problem: "That speed is more than a task can say" }
  return { value: bytes }
}
