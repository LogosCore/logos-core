import { MachineDocument } from "@/graphql/gql/graphql"
import { graphqlClient } from "@/lib/graphql-client"

// Separate module so Vite's split-graphql-documents rewrites the static
// MachineDocument import into a tiny lazy chunk only fetched when `?machine=`
// is actually present in the URL.
export function fetchMachineById(id: string) {
  return graphqlClient(MachineDocument, { id })
}
