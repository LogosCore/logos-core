import { useState } from "react"

/**
 * value while there is one, and the last one after (undefined until the
 * first): what a drawer shows while it slides out, its record gone.
 */
export function useLastShown<T>(value: T | undefined): T | undefined {
  const [last, setLast] = useState(value)
  if (value !== undefined && value !== last) setLast(value)
  return value ?? last
}
