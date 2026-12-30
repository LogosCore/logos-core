import { useEffect, useRef, type RefObject } from "react"
import { stepRecordingSpeed } from "./recording-values"

function applyPlaybackRate(el: HTMLMediaElement, rate: number) {
  try {
    el.defaultPlaybackRate = rate
    el.playbackRate = rate
  } catch {
    // Keep the browser's current rate if outside its supported bounds.
  }
}

/**
 * Gives a media element its file, applies its playback rate, and plays it,
 * stopping and releasing the source when the player closes or changes URL.
 */
export function usePlayback(ref: RefObject<HTMLMediaElement | null>, url: string, rate = 1) {
  const initialRateRef = useRef(rate)
  useEffect(() => {
    initialRateRef.current = rate
  }, [rate])

  useEffect(() => {
    const el = ref.current
    if (!el) return
    el.src = url
    applyPlaybackRate(el, initialRateRef.current)
    void el.play().catch(() => {})
    return () => {
      el.pause()
      el.removeAttribute("src")
      el.load()
    }
  }, [ref, url])

  useEffect(() => {
    const el = ref.current
    if (!el) return
    applyPlaybackRate(el, rate)
  }, [ref, rate])
}

function isEditableKeyTarget(target: EventTarget | null): boolean {
  if (target instanceof HTMLInputElement || target instanceof HTMLSelectElement) return true
  if (target instanceof HTMLTextAreaElement) {
    return !target.readOnly && !target.classList.contains("xterm-helper-textarea")
  }
  return target instanceof HTMLElement && target.isContentEditable
}

/**
 * Keyboard `[` (slower) and `]` (faster) shortcuts for an open recording
 * player when focus is inside the player or on the document body.
 */
export function useRecordingSpeedKeys(
  rootRef: RefObject<HTMLElement | null>,
  speeds: readonly number[],
  currentSpeed: number,
  onSpeedChange: (next: number) => void,
) {
  useEffect(() => {
    if (speeds.length === 0) return
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey) return
      if (e.key !== "[" && e.key !== "]") return
      if (isEditableKeyTarget(e.target)) return
      const root = rootRef.current
      if (!root) return
      const active = document.activeElement
      const insideOrBody =
        active === null || active === document.body || active === document.documentElement || root.contains(active)
      if (!insideOrBody) return
      e.preventDefault()
      onSpeedChange(stepRecordingSpeed(speeds, currentSpeed, e.key === "]" ? 1 : -1))
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [rootRef, speeds, currentSpeed, onSpeedChange])
}
