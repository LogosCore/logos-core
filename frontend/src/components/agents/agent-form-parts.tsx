import type { ReactNode } from "react"

/** One of two choices of a field ("every operation" / "only these"). */
export function Choice({
  checked,
  onSelect,
  children,
  name,
}: {
  checked: boolean
  onSelect: () => void
  children: ReactNode
  name: string
}) {
  return (
    <label className="flex cursor-pointer items-center gap-2 text-sm">
      <input type="radio" name={name} checked={checked} onChange={onSelect} className="size-3.5 accent-primary" />
      {children}
    </label>
  )
}
