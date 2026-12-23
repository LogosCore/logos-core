import { useMemo, useState } from "react"
import { LoaderIcon, XIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { SearchInput } from "@/components/ui/search-input"
import { Permissions } from "@/constants/permissions"
import { useMyOperations } from "@/hooks/use-my-operations"
import { effectiveRole } from "@/lib/agent-scope"
import { useAuthStore } from "@/stores/auth"
import type { OperationRole } from "@/graphql/gql/graphql"
import { Choice } from "./agent-form-parts"

const roleWord = (r: OperationRole) => r.toLowerCase()

/**
 * Where the agent reaches: every operation its owner is in (now and later),
 * or only the ones picked. Only the owner's operations are offered, an app
 * admin's included: an agent never takes its owner's admin rights, so any
 * other operation would reach nothing. Each shows the role the agent gets
 * there, the lower of the owner's and the key's cap.
 *
 * Inline, not in a popover: the old picker opened a popover inside the form's
 * sheet, and its choices did not take.
 */
export function AgentOperationsField({
  value,
  onChange,
  maxRole,
  saved,
}: {
  /** null: every operation, now and later. */
  value: string[] | null
  onChange: (next: string[] | null) => void
  maxRole: OperationRole
  /** The key's operations as saved, for the names of ones not listed. */
  saved: { id: string; name: string }[]
}) {
  const [search, setSearch] = useState("")
  const debounced = search.trim()
  const isAppAdmin = useAuthStore((s) => s.hasPermission(Permissions.OPERATION_DELETE))

  const all = useMyOperations("")
  const listed = useMyOperations(debounced)
  const picked = useMemo(() => new Set(value ?? []), [value])

  // An id picked that is none of the owner's operations: one they left, or
  // one deleted. Known only once every page of them is in.
  const complete = !all.hasNextPage && !all.isLoading
  const stray =
    value === null || !complete
      ? []
      : value
          .filter((id) => !all.operations.some((o) => o.id === id))
          .map((id) => ({ id, name: saved.find((s) => s.id === id)?.name ?? id }))

  function toggle(id: string, on: boolean) {
    const next = new Set(picked)
    if (on) next.add(id)
    else next.delete(id)
    onChange([...next])
  }

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap gap-x-4 gap-y-1.5">
        <Choice name="agent-ops" checked={value === null} onSelect={() => onChange(null)}>
          Every operation I&apos;m in{all.total > 0 ? ` (${all.total})` : ""}
        </Choice>
        <Choice name="agent-ops" checked={value !== null} onSelect={() => value === null && onChange([])}>
          Only these{value && value.length > 0 ? ` (${value.length})` : ""}
        </Choice>
      </div>

      {value === null ? (
        <div className="flex flex-wrap gap-1.5">
          {all.isLoading && <LoaderIcon className="size-3.5 animate-spin text-muted-foreground" />}
          {all.operations.slice(0, 8).map((o) => (
            <Badge key={o.id} variant="secondary" className="font-normal">
              {o.name} · {roleWord(effectiveRole(o.role, maxRole))}
            </Badge>
          ))}
          {all.total > 8 && (
            <Badge variant="outline" className="font-normal">
              and {all.total - 8} more
            </Badge>
          )}
          <Badge variant="outline" className="font-normal text-muted-foreground">
            Public wiki
          </Badge>
        </div>
      ) : (
        <div className="space-y-2 rounded-md border p-2">
          {all.total > 8 && <SearchInput value={search} onValueChange={setSearch} placeholder="Search your operations" title="" />}
          <div className="max-h-56 space-y-0.5 overflow-y-auto">
            {listed.isLoading && (
              <div className="flex justify-center py-3">
                <LoaderIcon className="size-3.5 animate-spin text-muted-foreground" />
              </div>
            )}
            {!listed.isLoading && listed.operations.length === 0 && (
              <p className="py-3 text-center text-sm text-muted-foreground">
                {debounced ? "None of your operations matches." : "You are a member of no operation."}
              </p>
            )}
            {listed.operations.map((o) => (
              <label
                key={o.id}
                className="flex cursor-pointer items-center gap-2 rounded-md px-1.5 py-1 text-sm hover:bg-accent/50"
              >
                <Checkbox checked={picked.has(o.id)} onCheckedChange={(on) => toggle(o.id, on)} />
                <span className="min-w-0 flex-1 truncate">{o.name}</span>
                <span className="shrink-0 text-xs text-muted-foreground">
                  as {roleWord(effectiveRole(o.role, maxRole))}
                </span>
              </label>
            ))}
            {listed.hasNextPage && (
              <Button
                type="button"
                variant="ghost"
                size="xs"
                className="w-full"
                disabled={listed.isFetchingNextPage}
                onClick={() => listed.fetchNextPage()}
              >
                {listed.isFetchingNextPage ? "Loading…" : "Show more"}
              </Button>
            )}
          </div>
          {stray.length > 0 && (
            <div className="flex flex-wrap items-center gap-1.5 border-t pt-2">
              <span className="text-xs text-muted-foreground">Not yours any more, reaches nothing:</span>
              {stray.map((o) => (
                <Badge key={o.id} variant="destructive" className="gap-1 font-normal">
                  {o.name}
                  <button type="button" aria-label={`Remove ${o.name}`} onClick={() => toggle(o.id, false)}>
                    <XIcon className="size-3" />
                  </button>
                </Badge>
              ))}
            </div>
          )}
        </div>
      )}
      {isAppAdmin && (
        <p className="text-xs text-muted-foreground">
          Only operations you are a member of are listed — agent keys do not inherit global admin access.
        </p>
      )}
    </div>
  )
}
