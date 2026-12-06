// The app's roles, as core defines them (core/pkg/auth/permissions): what
// the user dialogs offer and the users table shows.

export interface AppRole {
  id: string
  label: string
  /** What it gives, for its checkbox's hover. */
  title: string
}

export const APP_ROLES: readonly AppRole[] = [
  { id: "admin", label: "Admin", title: "Everything: users, operations, modules, storage" },
  { id: "user", label: "User", title: "Their own profile and sessions; operations they are a member of" },
  { id: "module_developer", label: "Module developer", title: "A user's, and the Modules page: modules' configuration, actions, logs" },
]

/** A role as the app names it: its label, else its id (a role this version does not know). */
export function roleLabel(id: string): string {
  return APP_ROLES.find((r) => r.id === id)?.label ?? id
}

/** The roles checked in a form whose checkboxes are named role-<id>. */
export function rolesChecked(form: FormData): string[] {
  return APP_ROLES.filter((r) => form.get(`role-${r.id}`)).map((r) => r.id)
}
