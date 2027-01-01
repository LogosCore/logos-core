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

export interface TaskCommentAuthor {
  authorId: string
  authorName?: string | null
  authorAgent?: string | null
}

export function commentAuthorOf(c: TaskCommentAuthor): string {
  return issuerOf({ issuedBy: c.authorId, issuedByName: c.authorName, issuedByAgent: c.authorAgent })
}

/** Single-line preview of a comment for compact task rows. */
export function firstCommentLine(text: string): string {
  return text.replace(/\s+/g, " ").trim()
}
