// Who gave a task, as its console says it: core, a person, or an agent on a
// person's behalf ("Claude (via alice)").

/** issuedBy of a task core gave itself. */
export const NO_ISSUER = "00000000-0000-0000-0000-000000000000"

export interface TaskIssuer {
  issuedBy: string
  issuedByName?: string | null
  issuedByAgent?: string | null
}

export function issuerOf(t: TaskIssuer): string {
  if (t.issuedBy === NO_ISSUER) return "core"
  const who = t.issuedByName ?? "someone gone"
  return t.issuedByAgent ? `${t.issuedByAgent} (via ${who})` : who
}
