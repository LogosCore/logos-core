import { GraphQLRequestError } from "@/lib/graphql-client"

/** The first GraphQL `extensions.code` on an error, if it carries one. */
export function graphqlErrorCode(err: unknown): string | null {
  if (!(err instanceof GraphQLRequestError)) return null
  for (const e of err.errors) {
    const code = e.extensions?.code
    if (typeof code === "string") return code
  }
  return null
}

/** The problems by field key a GraphQL error carries (`extensions.problems`), if any. */
export function graphqlErrorProblems(err: unknown): Record<string, string> | null {
  if (!(err instanceof GraphQLRequestError)) return null
  for (const e of err.errors) {
    const problems = e.extensions?.problems
    if (problems && typeof problems === "object" && !Array.isArray(problems)) {
      const out: Record<string, string> = {}
      for (const [k, v] of Object.entries(problems)) if (typeof v === "string") out[k] = v
      return out
    }
  }
  return null
}

export function errorMessage(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback
}
