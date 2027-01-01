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
import { Skeleton } from "@/components/ui/skeleton"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useOperation, useUpdateOperation } from "@/graphql/hooks/operations"
import { useOperationStore, type SelectedOperation } from "@/stores/operations"

export function EditOperationDialog() {
  const editDialogOpen = useOperationStore((s) => s.editDialogOpen)
  const selectedOperation = useOperationStore((s) => s.selectedOperation)
  const closeDialogs = useOperationStore((s) => s.closeDialogs)

  return (
    <Dialog
      open={editDialogOpen}
      onOpenChange={(open) => {
        if (!open) closeDialogs()
      }}
    >
      <DialogContent className="sm:max-w-md">
        {editDialogOpen && selectedOperation && (
          <EditOperationBody
            key={selectedOperation.id}
            selected={selectedOperation}
            onClose={closeDialogs}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

function EditOperationBody({
  selected,
  onClose,
}: {
  selected: SelectedOperation
  onClose: () => void
}) {
  const hasSeed = selected.description !== undefined
  const { data, isLoading } = useOperation(hasSeed ? "" : selected.id)
  const resolved = hasSeed
    ? { id: selected.id, name: selected.name, description: selected.description ?? "" }
    : data?.operation ?? null

  return (
    <>
      <DialogHeader>
        <DialogTitle>Edit Operation</DialogTitle>
        <DialogDescription>Update operation details.</DialogDescription>
      </DialogHeader>
      {!resolved && isLoading ? (
        <div className="space-y-3 py-2">
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
        </div>
      ) : resolved ? (
        <EditOperationForm
          key={`${resolved.id}:${resolved.name}:${resolved.description}`}
          operation={resolved}
          onClose={onClose}
        />
      ) : null}
    </>
  )
}

function EditOperationForm({
  operation,
  onClose,
}: {
  operation: { id: string; name: string; description: string }
  onClose: () => void
}) {
  const updateOperation = useUpdateOperation()
  const [name, setName] = useState(operation.name)
  const [description, setDescription] = useState(operation.description)
  const [error, setError] = useState<string | null>(null)

  const trimmedName = name.trim()
  const trimmedDescription = description.trim()
  const changed =
    trimmedName !== operation.name || trimmedDescription !== operation.description

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!trimmedName || !changed || updateOperation.isPending) return
    setError(null)

    try {
      const data = await updateOperation.mutateAsync({
        id: operation.id,
        input: { name: trimmedName, description: trimmedDescription },
      })
      toast.success(`Operation "${data.updateOperation.name}" updated`)
      onClose()
    } catch (err) {
      setError(errorMessage(err, "Failed to update operation"))
    }
  }

  return (
    <form onSubmit={handleSubmit} autoComplete="off">
      <FieldGroup>
        {error && <ErrorBanner>{error}</ErrorBanner>}
        <Field>
          <FieldLabel htmlFor="edit-op-name">Name</FieldLabel>
          <Input
            id="edit-op-name"
            name="name"
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            disabled={updateOperation.isPending}
            required
            autoFocus
          />
        </Field>
        <Field>
          <FieldLabel htmlFor="edit-op-description">Description</FieldLabel>
          <Input
            id="edit-op-description"
            name="description"
            type="text"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            disabled={updateOperation.isPending}
            placeholder="Optional"
          />
        </Field>
      </FieldGroup>
      <DialogFooter className="mt-4">
        <Button
          type="button"
          variant="outline"
          onClick={onClose}
          disabled={updateOperation.isPending}
        >
          Cancel
        </Button>
        <Button
          type="submit"
          disabled={!trimmedName || !changed || updateOperation.isPending}
        >
          {updateOperation.isPending ? "Saving…" : "Save Changes"}
        </Button>
      </DialogFooter>
    </form>
  )
}
