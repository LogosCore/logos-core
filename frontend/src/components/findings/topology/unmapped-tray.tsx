import { useMemo, useState } from "react"
import { ChevronUpIcon, PencilIcon, SearchIcon, ServerIcon, XIcon } from "lucide-react"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { MachineIcon } from "@/components/findings/machine-icon"
import { Button } from "@/components/ui/button"

interface UnmappedTrayProps {
  machines: ReadonlyArray<MachineFieldsFragment>
  onInspect: (machineId: string) => void
  onEdit: (machine: MachineFieldsFragment) => void
}

/**
 * Compact bottom pill holding machines that have 0 network interfaces, 0 routes,
 * and 0 cross-host logins yet — keeping dozens of unenriched session stubs from
 * turning the network architecture diagram into a wall of unconnected bricks.
 */
export function UnmappedTray({
  machines,
  onInspect,
  onEdit,
}: UnmappedTrayProps) {
  const [open, setOpen] = useState(false)
  const [filter, setFilter] = useState("")

  const filtered = useMemo(() => {
    const q = filter.trim().toLowerCase()
    if (!q) return machines
    return machines.filter(
      (m) =>
        m.hostname.toLowerCase().includes(q) ||
        (m.os ?? "").toLowerCase().includes(q) ||
        (m.machineKey ?? "").toLowerCase().includes(q),
    )
  }, [machines, filter])

  if (machines.length === 0) return null

  return (
    <div className="absolute bottom-3 left-1/2 z-10 -translate-x-1/2">
      {open ? (
        <div className="flex w-72 flex-col overflow-hidden rounded-md border bg-card/95 text-xs shadow-md backdrop-blur">
          <div className="flex items-center justify-between border-b px-3 py-2">
            <span className="flex items-center gap-1.5 font-medium">
              <ServerIcon className="size-3.5 text-muted-foreground" />
              {machines.length} unmapped machine{machines.length === 1 ? "" : "s"}
            </span>
            <Button
              variant="ghost"
              size="icon"
              className="size-5 text-muted-foreground hover:text-foreground"
              onClick={() => setOpen(false)}
              aria-label="Collapse unmapped machines"
            >
              <XIcon className="size-3.5" />
            </Button>
          </div>
          {machines.length > 5 && (
            <div className="flex items-center gap-1.5 border-b px-2.5 py-1.5">
              <SearchIcon className="size-3 text-muted-foreground" />
              <input
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
                placeholder="Filter unmapped…"
                className="w-full bg-transparent text-xs outline-none placeholder:text-muted-foreground"
              />
            </div>
          )}
          <div className="no-scrollbar flex max-h-52 flex-col overflow-y-auto p-1">
            {filtered.map((m) => (
              <div
                key={m.id}
                className="flex items-center justify-between gap-1 rounded px-2 py-1 hover:bg-muted"
              >
                <button
                  type="button"
                  onClick={() => onInspect(m.id)}
                  className="flex min-w-0 flex-1 items-center gap-1.5 text-left"
                >
                  <MachineIcon
                    emoji={m.emoji}
                    icon={m.icon}
                    color={m.color}
                    os={m.os}
                    size={13}
                    className="text-muted-foreground"
                  />
                  <span className="truncate font-mono text-[11.5px]">
                    {m.hostname}
                  </span>
                </button>
                <button
                  type="button"
                  onClick={() => onEdit(m)}
                  className="shrink-0 rounded p-1 text-muted-foreground hover:text-foreground"
                  title="Edit interfaces / routes"
                  aria-label={`Edit ${m.hostname}`}
                >
                  <PencilIcon className="size-3" />
                </button>
              </div>
            ))}
          </div>
        </div>
      ) : (
        <Button
          variant="secondary"
          size="sm"
          onClick={() => setOpen(true)}
          className="h-7 gap-1.5 border bg-card/90 text-xs shadow-sm backdrop-blur"
          title="Machines without network interfaces or routes yet"
        >
          <ServerIcon className="size-3.5 text-muted-foreground" />
          {machines.length} unmapped machine{machines.length === 1 ? "" : "s"}
          <ChevronUpIcon className="size-3 text-muted-foreground" />
        </Button>
      )}
    </div>
  )
}
