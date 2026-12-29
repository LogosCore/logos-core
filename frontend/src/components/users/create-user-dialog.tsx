import { type FormEvent, useState } from "react"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { PasswordInput } from "@/components/password-input"
import { Switch } from "@/components/ui/switch"
import { useUserStore } from "@/stores/users"
import { useCreateUser } from "@/graphql/hooks/users"
import { APP_ROLES, rolesChecked } from "./roles"

import { ErrorBanner } from "@/components/ui/error-banner"
export function CreateUserDialog() {
  const createDialogOpen = useUserStore((s) => s.createDialogOpen)
  const closeDialogs = useUserStore((s) => s.closeDialogs)
  const createUser = useCreateUser()
  const [error, setError] = useState<string | null>(null)

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)

    const form = new FormData(e.currentTarget)
    const username = form.get("username") as string
    const password = form.get("password") as string
    const active = form.get("active") === "on"

    // Collect checked roles
    const roles = rolesChecked(form)

    if (roles.length === 0) {
      setError("At least one role must be selected")
      return
    }

    try {
      await createUser.mutateAsync({ username, password, roles, active })
      closeDialogs()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create user")
    }
  }

  return (
    <Dialog
      open={createDialogOpen}
      onOpenChange={(open) => {
        if (!open) {
          closeDialogs()
          setError(null)
        }
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Create User</DialogTitle>
          <DialogDescription>
            Add a new user to the system.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} autoComplete="off">
          <FieldGroup>
            {error && (
              <ErrorBanner>
                {error}
              </ErrorBanner>
            )}
            <Field>
              <FieldLabel htmlFor="create-username">Username</FieldLabel>
              <Input
                id="create-username"
                name="username"
                type="text"
                required
                autoFocus
              />
            </Field>
            <Field>
              <FieldLabel htmlFor="create-password">Password</FieldLabel>
              <PasswordInput
                id="create-password"
                name="password"
                minLength={12}
                placeholder="12 characters at least"
                required
              />
            </Field>
            <Field>
              <FieldLabel>Roles</FieldLabel>
              <div className="flex flex-wrap gap-x-4 gap-y-2">
                {APP_ROLES.map((r) => (
                  <label key={r.id} className="flex items-center gap-2 text-sm" title={r.title}>
                    <Checkbox name={`role-${r.id}`} defaultChecked={r.id === "user"} />
                    {r.label}
                  </label>
                ))}
              </div>
            </Field>
            <Field orientation="horizontal">
              <FieldLabel htmlFor="create-active">Active</FieldLabel>
              <Switch id="create-active" name="active" defaultChecked />
            </Field>
          </FieldGroup>
          <DialogFooter className="mt-4">
            <Button
              type="submit"
              disabled={createUser.isPending}
            >
              {createUser.isPending ? "Creating..." : "Create User"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
