import { type FormEvent, useState } from "react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { ErrorBanner } from "@/components/ui/error-banner"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useCreateOperation } from "@/graphql/hooks/operations"
import { useOperationStore } from "@/stores/operations"
import { useScopedOperationStore } from "@/stores/scoped-operation"

interface CreatedOperation {
  id: string
  name: string
  description?: string | null
}

export function CreateOperationDialog({
  onCreated,
}: {
  /** Runs after a successful create, once the dialog has closed. */
  onCreated?: (operation: CreatedOperation) => void
} = {}) {
  const createDialogOpen = useOperationStore((s) => s.createDialogOpen)
  const closeDialogs = useOperationStore((s) => s.closeDialogs)

  return (
    <Dialog
      open={createDialogOpen}
      onOpenChange={(open) => {
        if (!open) closeDialogs()
      }}
    >
      <DialogContent className="sm:max-w-md">
        {createDialogOpen && (
          <CreateOperationForm onClose={closeDialogs} onCreated={onCreated} />
        )}
      </DialogContent>
    </Dialog>
  )
}

function CreateOperationForm({
  onClose,
  onCreated,
}: {
  onClose: () => void
  onCreated?: (operation: CreatedOperation) => void
}) {
  const createOperation = useCreateOperation()
  const scopeOperation = useScopedOperationStore((s) => s.scopeOperation)
  const [name, setName] = useState("")
  const [description, setDescription] = useState("")
  const [error, setError] = useState<string | null>(null)

  const trimmedName = name.trim()

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!trimmedName || createOperation.isPending) return
    setError(null)

    try {
      const data = await createOperation.mutateAsync({
        name: trimmedName,
        description: description.trim() || undefined,
      })
      const created = data.createOperation
      onClose()
      if (onCreated) {
        onCreated(created)
      } else {
        toast.success(`Operation "${created.name}" created`, {
          action: {
            label: "Set active",
            onClick: () =>
              scopeOperation({
                id: created.id,
                name: created.name,
                description: created.description ?? "",
              }),
          },
        })
      }
    } catch (err) {
      setError(errorMessage(err, "Failed to create operation"))
    }
  }

  return (
    <>
      <DialogHeader>
        <DialogTitle>Create Operation</DialogTitle>
        <DialogDescription>
          Create a new operation. You will be added as its admin.
        </DialogDescription>
      </DialogHeader>
      <form onSubmit={handleSubmit} autoComplete="off">
        <FieldGroup>
          {error && <ErrorBanner>{error}</ErrorBanner>}
          <Field>
            <FieldLabel htmlFor="create-op-name">Name</FieldLabel>
            <Input
              id="create-op-name"
              name="name"
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              disabled={createOperation.isPending}
              required
              autoFocus
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="create-op-description">Description</FieldLabel>
            <Input
              id="create-op-description"
              name="description"
              type="text"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              disabled={createOperation.isPending}
              placeholder="Optional"
            />
          </Field>
        </FieldGroup>
        <DialogFooter className="mt-4">
          <Button
            type="button"
            variant="outline"
            onClick={onClose}
            disabled={createOperation.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={!trimmedName || createOperation.isPending}
          >
            {createOperation.isPending ? "Creating…" : "Create Operation"}
          </Button>
        </DialogFooter>
      </form>
    </>
  )
}
