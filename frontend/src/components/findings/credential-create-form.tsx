import { type FormEvent, useState } from "react"
import { ArrowLeftIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  useCreateCredential,
  useCredentialTags,
} from "@/graphql/hooks/credentials"
import {
  CredentialFormFields,
  type CredentialFormValues,
} from "@/components/findings/credential-form-fields"
import { CredentialValiditySelect } from "@/components/findings/credential-validity-utils"
import type { CredentialFieldsFragment, CredentialType } from "@/graphql/gql/graphql"
import { propertyDraftsToInputs } from "@/components/findings/credential-property-drafts"
import {
  credentialCreateFields,
  emptyCredentialFormValues,
} from "@/components/findings/credential-form-values"
import { useCredentialTypeSpecs } from "@/components/findings/credential-type-utils"

import { ErrorBanner } from "@/components/ui/error-banner"
/**
 * Inline "create credential" form shared by every picker that offers a
 * "Create new credential" path (wiki insert, mark-hash-cracked, task relations).
 * On success the new credential node is reported via `onCreated` so the caller
 * can decide what to do next (insert reference, link cracked hash, add chip, etc.).
 */
interface CredentialCreateFormProps {
  operationId: string
  /** Seeded into the `name` field — e.g. whatever the operator typed into the picker search. */
  initialName?: string
  /** Stable id prefix for form field DOM ids (avoids collisions between mounts). */
  idPrefix: string
  /** Submit label, e.g. "Create & insert" or "Create & mark cracked". */
  submitLabel: string
  /** Submit label while the mutation is in flight. */
  submitPendingLabel?: string
  onCreated: (credential: CredentialFieldsFragment) => void
  onBack: () => void
  /** The types the credential may be (a field that takes some): the form
   * starts at the first and offers only these. All when empty. */
  types?: readonly CredentialType[]
}

export function CredentialCreateForm({
  operationId,
  initialName = "",
  idPrefix,
  submitLabel,
  submitPendingLabel = "Saving…",
  onCreated,
  onBack,
  types,
}: CredentialCreateFormProps) {
  const createCredential = useCreateCredential()
  const { data: tagsData, isLoading: tagsLoading } =
    useCredentialTags(operationId)
  const [values, setValues] = useState<CredentialFormValues>(() => {
    const v = emptyCredentialFormValues(initialName)
    return types && types.length > 0 && !types.includes(v.type) ? { ...v, type: types[0] } : v
  })
  const specs = useCredentialTypeSpecs()
  const spec = specs.get(values.type)
  const [error, setError] = useState<string | null>(null)

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    try {
      const res = await createCredential.mutateAsync({
        operationId,
        input: {
          name: values.name,
          type: values.type,
          ...credentialCreateFields(values, spec),
          properties: propertyDraftsToInputs(values.properties),
          validity: values.validity,
          tags: values.tags,
        },
      })
      onCreated(res.createCredential)
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to create credential",
      )
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      autoComplete="off"
      className="flex flex-col gap-4"
    >
      {error && (
        <ErrorBanner>
          {error}
        </ErrorBanner>
      )}
      <CredentialFormFields
        idPrefix={idPrefix}
        values={values}
        onChange={setValues}
        specs={specs}
        types={types}
        tagSuggestions={tagsData?.credentialTags ?? []}
        tagSuggestionsLoading={tagsLoading}
      />
      <div className="flex flex-row items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={onBack}
            disabled={createCredential.isPending}
          >
            <ArrowLeftIcon className="size-3.5" />
            Back
          </Button>
          <CredentialValiditySelect
            id="cred-validity"
            value={values.validity}
            onValueChange={(validity) => setValues((v) => ({ ...v, validity }))}
          />
        </div>
        <Button
          type="submit"
          disabled={createCredential.isPending || !values.name.trim() || !spec}
        >
          {createCredential.isPending ? submitPendingLabel : submitLabel}
        </Button>
      </div>
    </form>
  )
}
