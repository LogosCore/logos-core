import { PlusIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { SearchInput } from "@/components/ui/search-input"
import { useAuthStore } from "@/stores/auth"
import { useUserStore } from "@/stores/users"
import { Permissions } from "@/constants/permissions"

export function UsersToolbar() {
  const hasPermission = useAuthStore((s) => s.hasPermission)
  const search = useUserStore((s) => s.search)
  const setSearch = useUserStore((s) => s.setSearch)
  const openCreateDialog = useUserStore((s) => s.openCreateDialog)

  return (
    <>
      <SearchInput
        value={search}
        onValueChange={setSearch}
        placeholder="Search users..."
      />
      {hasPermission(Permissions.USER_CREATE) && (
        <Button className="ml-auto" onClick={openCreateDialog}>
          <PlusIcon className="size-4" />
          Create User
        </Button>
      )}
    </>
  )
}
