import { HandIcon } from "lucide-react"

/**
 * The mark of a task an agent gave that awaits an operator's approval,
 * everywhere it shows: the task's state (task-state.tsx) and the count
 * beside a session's number (session-cells.tsx). One icon and one tone, so
 * the two read as the same thing. The hand says it; the tone is the text's
 * own, darker than the grey of tasks that only wait. Not orange: at icon
 * size Tailwind's orange reads as the red of a failed task.
 */
export const APPROVAL_ICON = HandIcon
export const APPROVAL_TONE = "text-foreground"
