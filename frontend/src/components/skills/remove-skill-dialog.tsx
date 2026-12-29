import { useState } from "react"
import { toast } from "sonner"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useRemoveSkill } from "@/graphql/hooks/skills"
import { useSkillStore } from "@/stores/skills"

export function RemoveSkillDialog() {
  const removeDialogOpen = useSkillStore((s) => s.removeDialogOpen)
  const selectedSkill = useSkillStore((s) => s.selectedSkill)
  const closeDialogs = useSkillStore((s) => s.closeDialogs)
  const remove = useRemoveSkill()
  const [error, setError] = useState<string | null>(null)

  async function handleRemove() {
    if (!selectedSkill) return
    setError(null)
    try {
      await remove.mutateAsync(selectedSkill.name)
      toast.success(`Removed ${selectedSkill.name}`)
      closeDialogs()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to remove the skill")
    }
  }

  return (
    <ConfirmDialog
      open={removeDialogOpen}
      onCancel={() => {
        closeDialogs()
        setError(null)
      }}
      onConfirm={handleRemove}
      title="Remove Skill"
      description={
        <>
          Delete{" "}
          <span className="font-medium text-foreground">
            {selectedSkill?.name}
          </span>{" "}
          and every version of it. The bundles are deleted, the history goes,
          and the name becomes available for anyone to claim. This cannot be
          undone. Copies people already downloaded are unaffected.
        </>
      }
      error={error}
      confirmLabel="Remove"
      pendingLabel="Removing…"
      pending={remove.isPending}
      destructive
    />
  )
}
