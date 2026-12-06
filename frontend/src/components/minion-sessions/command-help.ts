import { conditionText, type FieldDef } from "@/components/modules/management/field-values"
import type { ConsoleCommand } from "./command-bar"

// What help's view (command-help-view.tsx) says of a command and its params.

/** What a search matches a command by: its id, label, description, and its params' keys, labels and values. */
export function commandSearchText(c: Pick<ConsoleCommand, "id" | "label" | "description" | "fields">): string {
  const params = c.fields.flatMap((f) => [f.key, f.label, f.description ?? "", ...(f.options ?? []).flatMap((o) => [o.value, o.label])])
  return [c.id, c.label, c.description ?? "", ...params].join(" ").toLowerCase()
}

/** A param's facts in a line: its type, required or its default, its range, under More options. */
export function paramFacts(f: FieldDef): string[] {
  const out: string[] = [f.type.toLowerCase()]
  if (f.required) out.push("required")
  else if (f.default !== null && f.default !== undefined && f.default !== "") out.push(`default ${String(f.default)}${f.unit ? ` ${f.unit}` : ""}`)
  if (f.min !== null && f.min !== undefined && f.max !== null && f.max !== undefined) out.push(`${f.min} to ${f.max}`)
  else if (f.min !== null && f.min !== undefined) out.push(`${f.min} at least`)
  else if (f.max !== null && f.max !== undefined) out.push(`${f.max} at most`)
  if (f.maxLength) out.push(`${f.maxLength} characters at most`)
  if (f.when) out.push(`only when ${conditionText(f.when)}`)
  if (f.advanced) out.push("under More options")
  return out
}
