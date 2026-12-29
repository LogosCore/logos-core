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
import { useUser, useUpdateUser } from "@/graphql/hooks/users"
import type { UpdateUserInput } from "@/graphql/gql/graphql"
import { APP_ROLES, rolesChecked } from "./roles"

import { ErrorBanner } from "@/components/ui/error-banner"
export function EditUserDialog() {
  const editDialogOpen = useUserStore((s) => s.editDialogOpen)
  const selectedUser = useUserStore((s) => s.selectedUser)
  const closeDialogs = useUserStore((s) => s.closeDialogs)
  const { data, isLoading } = useUser(selectedUser?.id ?? "")
  const updateUser = useUpdateUser()
  const [error, setError] = useState<string | null>(null)

  const user = data?.user
  // SSO accounts are owned by the identity provider: no password here, and
  // the username follows the provider. Roles stay editable but are re-synced
  // from the provider on the user's next login.
  const isSso = user?.authSource === "oidc"

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!selectedUser) return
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

    const input: UpdateUserInput = { username, roles, active }
    // Only include password if the user typed a new one
    if (password) input.password = password

    try {
      await updateUser.mutateAsync({ id: selectedUser.id, input })
      closeDialogs()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to update user")
    }
  }

  return (
    <Dialog
      open={editDialogOpen}
      onOpenChange={(open) => {
        if (!open) {
          closeDialogs()
          setError(null)
        }
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Edit User</DialogTitle>
          <DialogDescription>
            {isSso
              ? "This account signs in through single sign-on. Username and password are managed by the identity provider."
              : "Update user details. Leave password blank to keep it unchanged."}
          </DialogDescription>
        </DialogHeader>
        {isLoading || !user ? (
          <div className="py-8 text-center text-sm text-muted-foreground">
            Loading...
          </div>
        ) : (
          <form onSubmit={handleSubmit} key={user.id}>
            <FieldGroup>
              {error && (
                <ErrorBanner>
                  {error}
                </ErrorBanner>
              )}
              <Field>
                <FieldLabel htmlFor="edit-username">Username</FieldLabel>
                <Input
                  id="edit-username"
                  name="username"
                  type="text"
                  required
                  defaultValue={user.username}
                  readOnly={isSso}
                  aria-readonly={isSso}
                />
              </Field>
              {!isSso && (
                <Field>
                  <FieldLabel htmlFor="edit-password">
                    Password
                  </FieldLabel>
                  <PasswordInput
                    id="edit-password"
                    name="password"
                    minLength={12}
                    placeholder="Blank keeps it; 12 characters at least"
                  />
                </Field>
              )}
              <Field>
                <FieldLabel>Roles</FieldLabel>
                {isSso && (
                  <p className="text-xs text-muted-foreground">
                    Roles are re-synced from the identity provider at each sign-in; local changes last until then.
                  </p>
                )}
                <div className="flex flex-wrap gap-x-4 gap-y-2">
                  {APP_ROLES.map((r) => (
                    <label key={r.id} className="flex items-center gap-2 text-sm" title={r.title}>
                      <Checkbox name={`role-${r.id}`} defaultChecked={user.roles.includes(r.id)} />
                      {r.label}
                    </label>
                  ))}
                </div>
              </Field>
              <Field orientation="horizontal">
                <FieldLabel htmlFor="edit-active">Active</FieldLabel>
                <Switch
                  id="edit-active"
                  name="active"
                  defaultChecked={user.active}
                />
              </Field>
            </FieldGroup>
            <DialogFooter className="mt-4">
              <Button
                type="submit"
                disabled={updateUser.isPending}
              >
                {updateUser.isPending ? "Saving..." : "Save Changes"}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
