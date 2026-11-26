import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { operationFileUrl } from "@/lib/build-file-upload"

/** Saves a file kept in the operation under the name it has now (a click on a link the browser downloads). */
export function downloadOperationFile(f: Pick<OperationFileFieldsFragment, "id" | "name">) {
  const a = document.createElement("a")
  a.href = operationFileUrl(f.id)
  a.download = f.name
  a.click()
}
