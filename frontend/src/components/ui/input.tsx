import * as React from "react"
import { Input as InputPrimitive } from "@base-ui/react/input"

import { useWheelStep } from "@/hooks/use-wheel-step"
import { cn } from "@/lib/utils"

/** A number prop (min, max, step) as a number; none for one not set, or not a number ("any"). */
function numberOf(v: string | number | undefined): number | undefined {
  if (v === undefined || v === "") return undefined
  const n = Number(v)
  return Number.isFinite(n) ? n : undefined
}

function Input({
  className,
  type,
  ref,
  wheelStep,
  ...props
}: React.ComponentProps<"input"> & {
  /**
   * The wheel over it steps its number (hooks/use-wheel-step.ts): on for a
   * number field and a numeric text one (inputMode numeric: whole numbers,
   * 0 at least unless min says otherwise; decimal), within min and max, from
   * the placeholder's number when empty. false: off.
   */
  wheelStep?: boolean
}) {
  const own = React.useRef<HTMLInputElement | null>(null)
  const stepping = wheelStep ?? (type === "number" || props.inputMode === "numeric" || props.inputMode === "decimal")
  useWheelStep(own, stepping, {
    step: numberOf(props.step),
    min: numberOf(props.min),
    max: numberOf(props.max),
    integer: props.inputMode === "numeric",
    placeholder: props.placeholder,
  })
  const setRef = (node: HTMLInputElement | null) => {
    own.current = node
    if (typeof ref === "function") ref(node)
    else if (ref) ref.current = node
  }
  return (
    <InputPrimitive
      ref={setRef}
      type={type}
      data-slot="input"
      data-wheel-step={stepping ? "" : undefined}
      className={cn(
        "h-8 w-full min-w-0 rounded-lg border border-input bg-transparent px-2.5 py-1 text-base transition-colors outline-none file:inline-flex file:h-6 file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-foreground placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:cursor-not-allowed disabled:bg-input/50 disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 md:text-sm dark:bg-input/30 dark:disabled:bg-input/80 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40",
        className
      )}
      {...props}
    />
  )
}

export { Input }
