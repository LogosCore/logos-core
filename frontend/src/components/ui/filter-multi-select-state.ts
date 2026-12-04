/** A value a filter offers: its label, a hint after it, and how many rows have it. */
export interface FilterOption {
  value: string
  label: string
  hint?: string
  count?: number
}

/** What a filter is of, for its trigger: "All files", "setup.exe", "3 files". */
export interface FilterNoun {
  one: string
  many: string
}

/** The trigger's words for the values picked (none: all). */
export function filterLabel(picked: readonly string[], options: readonly FilterOption[], noun: FilterNoun): string {
  if (picked.length === 0) return `All ${noun.many}`
  if (picked.length === 1) return options.find((o) => o.value === picked[0])?.label ?? `1 ${noun.one}`
  return `${picked.length} ${noun.many}`
}

/** The options whose label, hint or value has every word of the search, case aside. */
export function matchingOptions(options: readonly FilterOption[], search: string): readonly FilterOption[] {
  const words = search.toLowerCase().split(/\s+/).filter(Boolean)
  if (words.length === 0) return options
  return options.filter((o) => {
    const text = `${o.label} ${o.hint ?? ""} ${o.value}`.toLowerCase()
    return words.every((w) => text.includes(w))
  })
}

/** picked with value added, or taken out when it was there, in the options' order. */
export function togglePicked(picked: readonly string[], value: string, options: readonly FilterOption[]): string[] {
  const next = new Set(picked)
  if (next.has(value)) next.delete(value)
  else next.add(value)
  const order = new Map(options.map((o, i) => [o.value, i]))
  return [...next].sort((a, b) => (order.get(a) ?? Infinity) - (order.get(b) ?? Infinity))
}

/** The values picked that an option still offers: the others name rows no longer here. */
export function pickedOffered(picked: readonly string[], options: readonly FilterOption[]): string[] {
  const offered = new Set(options.map((o) => o.value))
  return picked.filter((v) => offered.has(v))
}
