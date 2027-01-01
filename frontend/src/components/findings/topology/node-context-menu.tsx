import { useEffect, useRef } from "react"
import { CopyIcon, EyeOffIcon, PencilIcon } from "lucide-react"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"

export type NodeMenuState = { x: number; y: number } & (
  | { kind: "host"; host: MachineFieldsFragment; ip?: string | null }
  | { kind: "identity"; user: string }
  | { kind: "copy"; copyLabel: string; value: string }
)

interface NodeContextMenuProps {
  menu: NodeMenuState
  onHide: (user: string) => void
  onEdit: (host: MachineFieldsFragment) => void
  onCopy: (value: string, label: string) => void
  onClose: () => void
}

export function NodeContextMenu({
  menu,
  onHide,
  onEdit,
  onCopy,
  onClose,
}: NodeContextMenuProps) {
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const onPointerDown = (e: PointerEvent) => {
      if (!ref.current?.contains(e.target as Node)) onClose()
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose()
    }
    window.addEventListener("pointerdown", onPointerDown, true)
    window.addEventListener("keydown", onKeyDown)
    window.addEventListener("scroll", onClose, true)
    window.addEventListener("blur", onClose)
    return () => {
      window.removeEventListener("pointerdown", onPointerDown, true)
      window.removeEventListener("keydown", onKeyDown)
      window.removeEventListener("scroll", onClose, true)
      window.removeEventListener("blur", onClose)
    }
  }, [onClose])

  return (
    <div
      ref={ref}
      role="menu"
      className="fixed z-50 min-w-44 overflow-hidden rounded-md border bg-popover p-1 text-sm shadow-md"
      style={{ left: menu.x, top: menu.y }}
    >
      {menu.kind === "host" && (
        <>
          <MenuItem
            Icon={PencilIcon}
            onClick={() => onEdit(menu.host)}
            onClose={onClose}
          >
            Edit machine
          </MenuItem>
          {menu.ip && (
            <MenuItem
              Icon={CopyIcon}
              onClick={() => onCopy(menu.ip!, "IP")}
              onClose={onClose}
            >
              Copy IP ({menu.ip})
            </MenuItem>
          )}
          {menu.host.machineKey && (
            <MenuItem
              Icon={CopyIcon}
              onClick={() => onCopy(menu.host.machineKey!, "machine ID")}
              onClose={onClose}
            >
              Copy machine ID
            </MenuItem>
          )}
        </>
      )}
      {menu.kind === "identity" && (
        <MenuItem
          Icon={EyeOffIcon}
          onClick={() => onHide(menu.user)}
          onClose={onClose}
        >
          Hide <span className="font-mono">{menu.user}</span>
        </MenuItem>
      )}
      {menu.kind === "copy" && (
        <MenuItem
          Icon={CopyIcon}
          onClick={() => onCopy(menu.value, menu.copyLabel)}
          onClose={onClose}
        >
          Copy {menu.copyLabel}
        </MenuItem>
      )}
    </div>
  )
}

function MenuItem({
  Icon,
  onClick,
  onClose,
  children,
}: {
  Icon: typeof EyeOffIcon
  onClick: () => void
  onClose: () => void
  children: React.ReactNode
}) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={() => {
        onClick()
        onClose()
      }}
      className="flex w-full items-center gap-2 rounded px-2 py-1.5 text-left hover:bg-muted"
    >
      <Icon className="size-3.5 shrink-0 text-muted-foreground" />
      <span className="truncate">{children}</span>
    </button>
  )
}
