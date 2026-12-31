import type { MachineFieldsFragment } from "@/graphql/gql/graphql"

// All addresses across every interface, deduplicated (a CIDR can legitimately
// repeat across interfaces — e.g. re-imported data — and duplicate keys would
// crash list/badge renders). Shared by the machines table row and the wiki
// machine reference picker so both surface the same address list.
export function machineAddresses(m: MachineFieldsFragment): string[] {
  return [...new Set(m.interfaces.flatMap((i) => i.addresses))]
}
