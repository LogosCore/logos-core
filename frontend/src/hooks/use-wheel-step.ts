import { useEffect, type RefObject } from "react"
import { stepNumberText, WheelAccumulator, WheelLatch, wheelPixels, type StepOptions } from "@/lib/wheel-step"

// The wheel over a number field steps its number: up adds a step, down takes
// one off, Shift ten (lib/wheel-step.ts). components/ui/input.tsx turns it on
// for every number field, and a numeric text one (inputMode numeric or
// decimal), marking it data-wheel-step.
//
// A wheel gesture is the field's only if it began over the field: one page
// latch notes every wheel event first (on window, in the capture phase, and
// passive, so it never holds a scroll up), and a page scroll that passes
// over a field goes on scrolling the page. Each field listens itself (not
// passive: only its own wheel events wait for it), and keeps the page from
// scrolling under the pointer while the gesture is its, a bound reached too.

const latch = new WheelLatch<Element>()
let watching = false

function watchWheel() {
  if (watching || typeof window === "undefined") return
  watching = true
  window.addEventListener(
    "wheel",
    (e) => {
      const over = e.target instanceof Element ? e.target.closest("[data-wheel-step]") : null
      latch.note(performance.now(), over)
    },
    { capture: true, passive: true },
  )
}

/** Sets a field's value as typing it would: React's onChange hears it. */
function setFieldValue(el: HTMLInputElement, value: string) {
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set?.call(el, value)
  el.dispatchEvent(new Event("input", { bubbles: true }))
}

/** Steps ref's number with the wheel while enabled; a disabled or read-only field is left alone. */
export function useWheelStep(ref: RefObject<HTMLInputElement | null>, enabled: boolean, options: StepOptions) {
  const { step, min, max, integer, placeholder } = options
  useEffect(() => {
    const el = ref.current
    if (!enabled || !el) return
    watchWheel()
    const steps = new WheelAccumulator()
    let gesture = -1
    const onWheel = (e: WheelEvent) => {
      const going = latch.current()
      if (going.owner !== el || el.disabled || el.readOnly) return
      // The gesture is the field's: the page does not scroll, nor does a
      // focused number field step on its own as well.
      e.preventDefault()
      if (going.gesture !== gesture) {
        gesture = going.gesture
        steps.reset()
      }
      const n = steps.add(wheelPixels(e), e.deltaMode !== WheelEvent.DOM_DELTA_PIXEL) * (e.shiftKey ? 10 : 1)
      const next = stepNumberText(el.value, n, { step, min, max, integer, placeholder })
      if (next !== null) setFieldValue(el, next)
    }
    el.addEventListener("wheel", onWheel, { passive: false })
    return () => el.removeEventListener("wheel", onWheel)
  }, [ref, enabled, step, min, max, integer, placeholder])
}
