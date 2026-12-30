import { useEffect, useRef, useState } from "react"
import { CheckIcon, ChevronDownIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import { RECORDING_SPEEDS, formatRecordingSpeed } from "./recording-values"

export interface RecordingSpeedControlProps {
  speed: number
  speeds?: readonly number[]
  onSpeedChange: (speed: number) => void
  size?: "xs" | "sm"
  disabled?: boolean
}

/**
 * Compact playback speed picker rendered inline (no body portal) so it stays
 * visible and interactive when the recording player enters browser fullscreen.
 */
export function RecordingSpeedControl({
  speed,
  speeds = RECORDING_SPEEDS,
  onSpeedChange,
  size = "xs",
  disabled = false,
}: RecordingSpeedControlProps) {
  const [open, setOpen] = useState(false)
  const boxRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const onPointerDown = (e: PointerEvent) => {
      if (boxRef.current && !boxRef.current.contains(e.target as Node)) setOpen(false)
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation()
        setOpen(false)
      }
    }
    document.addEventListener("pointerdown", onPointerDown)
    document.addEventListener("keydown", onKeyDown, true)
    return () => {
      document.removeEventListener("pointerdown", onPointerDown)
      document.removeEventListener("keydown", onKeyDown, true)
    }
  }, [open])

  const label = formatRecordingSpeed(speed)
  const spedUp = Math.abs(speed - 1) > 0.001

  return (
    <div ref={boxRef} className="relative inline-flex">
      <Button
        type="button"
        variant={spedUp ? "secondary" : "ghost"}
        size={size}
        disabled={disabled}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={`Speed ${label}`}
        title="Playback speed ([ slower, ] faster)"
        className="gap-1 tabular-nums"
        onClick={() => setOpen((o) => !o)}
      >
        {label}
        <ChevronDownIcon className="size-3 opacity-60" />
      </Button>
      {open && (
        <div
          role="listbox"
          aria-label="Playback speed"
          className="absolute top-full right-0 z-50 mt-1 min-w-20 rounded-lg bg-popover p-1 text-xs text-popover-foreground shadow-md ring-1 ring-foreground/10"
        >
          {speeds.map((s) => {
            const active = Math.abs(s - speed) < 0.001
            return (
              <button
                key={s}
                type="button"
                role="option"
                aria-selected={active}
                onClick={() => {
                  onSpeedChange(s)
                  setOpen(false)
                }}
                className={cn(
                  "flex w-full cursor-pointer items-center justify-between gap-2 rounded-md px-2 py-1 text-left tabular-nums outline-none hover:bg-accent hover:text-accent-foreground focus-visible:bg-accent focus-visible:text-accent-foreground",
                  active && "font-medium",
                )}
              >
                <span>{formatRecordingSpeed(s)}</span>
                {active && <CheckIcon className="size-3.5 shrink-0" />}
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}
