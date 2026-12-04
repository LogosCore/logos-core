// Where a module's log fields highlighted (components/structured/
// highlights.ts) are kept: by module kind, as modules of a kind log the same
// fields.

/** What the highlights of a module are kept under: modules of a kind log the same fields. */
export function highlightsKey(module: { type: string; name: string }): string {
  return `${module.type}:${module.name}`
}
