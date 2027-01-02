// A session's tasks as its console's list shows them: each composite task
// with its subtasks right under it, a tree's lines joining them as a
// process list's tree is drawn (process-list-view.tsx). Composites do not
// nest (docs: contracts/task-outsourcing), so a tree is a composite task
// and its subtasks.

/** What a task is to the tree. */
export interface TreeTask {
  id: string
  parentId?: string | null
}

/** A task's place in the tree: what its lines draw. */
export interface TaskTreePlace {
  /** A subtask: under its composite task, its corner in that task's column. */
  sub: boolean
  /** A subtask, the last of its composite's listed: an elbow (└), else a tee (├). */
  last: boolean
  /**
   * A subtask, the first of its composite's listed when the list does not
   * hold that task (a search, the important ones alone, a page not loaded):
   * its corner joins nothing above.
   */
  hook: boolean
  /** A composite task with subtasks listed under it: a stem down to them. */
  stem: boolean
}

/** A task as the list shows it, with its place in the tree. */
export interface TaskTreeRow<T extends TreeTask = TreeTask> extends TaskTreePlace {
  task: T
}

/**
 * Tasks as the list shows them: in their order, but for subtasks, each
 * composite task's right under it, in theirs; those of a composite task
 * the list does not hold together, where the first of them is.
 */
export function taskTree<T extends TreeTask>(tasks: readonly T[]): TaskTreeRow<T>[] {
  // A subtask's composite task is one of these; a subtask never is.
  const tops = new Set(tasks.filter((t) => !t.parentId).map((t) => t.id))
  const subs = new Map<string, T[]>()
  for (const t of tasks) {
    if (!t.parentId) continue
    const list = subs.get(t.parentId)
    if (list) list.push(t)
    else subs.set(t.parentId, [t])
  }
  const rows: TaskTreeRow<T>[] = []
  const under = (parent: string, hooked: boolean) => {
    const list = subs.get(parent) ?? []
    list.forEach((task, i) => rows.push({ task, sub: true, last: i === list.length - 1, hook: hooked && i === 0, stem: false }))
  }
  // Composite tasks not held, whose subtasks are in already.
  const placed = new Set<string>()
  for (const t of tasks) {
    if (!t.parentId) {
      rows.push({ task: t, sub: false, last: false, hook: false, stem: subs.has(t.id) })
      under(t.id, false)
    } else if (!tops.has(t.parentId) && !placed.has(t.parentId)) {
      placed.add(t.parentId)
      under(t.parentId, true)
    }
  }
  return rows
}

/**
 * The day headings over a list's rows (taskTree), by each row: a day's
 * label over the first task of the day, else null. None comes between a
 * composite task and its subtasks, whatever their day: it would cut the
 * tree's lines.
 */
export function dayHeadings<T extends TreeTask>(
  rows: readonly TaskTreeRow<T>[],
  dayOf: (t: T) => { key: string; label: string },
): (string | null)[] {
  let last: string | null = null
  return rows.map((r) => {
    if (r.sub && !r.hook) return null
    const day = dayOf(r.task)
    if (day.key === last) return null
    last = day.key
    return day.label
  })
}

/** A day's group of consecutive rows, for GroupedVirtuoso. */
export interface DayGroup {
  label: string
  count: number
}

/**
 * Groups rows (taskTree) by their day headings: each heading starts a group,
 * and subtasks stay in their composite task's group.
 */
export function dayGroups<T extends TreeTask>(
  rows: readonly TaskTreeRow<T>[],
  dayOf: (t: T) => { key: string; label: string },
): DayGroup[] {
  const headings = dayHeadings(rows, dayOf)
  const groups: DayGroup[] = []
  for (const label of headings) {
    if (label !== null) {
      groups.push({ label, count: 1 })
    } else if (groups.length > 0) {
      groups[groups.length - 1].count++
    }
  }
  return groups
}

/** Where jumping to a calendar day lands in the grouped task tree. */
export interface DayJumpTarget {
  taskId: string
  rowIndex: number
  /** The DayGroup index when the day has a heading of its own; null for a subtask under an earlier day's composite task. */
  groupIndex: number | null
}

/**
 * Finds where day (YYYY-MM-DD) starts in rows (taskTree): its day group's
 * first row when day heads a group, else the first row queued on day.
 */
export function findDayJumpTarget<T extends TreeTask>(
  rows: readonly TaskTreeRow<T>[],
  day: string,
  dayKeyOf: (t: T) => string,
): DayJumpTarget | null {
  let last: string | null = null
  let group = -1
  for (let i = 0; i < rows.length; i++) {
    const r = rows[i]
    if (r.sub && !r.hook) continue
    const k = dayKeyOf(r.task)
    if (k !== last) {
      last = k
      group++
      if (k === day) return { taskId: r.task.id, rowIndex: i, groupIndex: group }
    }
  }
  const idx = rows.findIndex((r) => dayKeyOf(r.task) === day)
  return idx >= 0 ? { taskId: rows[idx].task.id, rowIndex: idx, groupIndex: null } : null
}

/**
 * The earliest calendar day (YYYY-MM-DD) among rows, or null when empty: once
 * !hasOlder or earliestRowDay < targetDay, every task of targetDay is loaded.
 */
export function earliestRowDay<T extends TreeTask>(
  rows: readonly TaskTreeRow<T>[],
  dayKeyOf: (t: T) => string,
): string | null {
  let earliest: string | null = null
  for (const r of rows) {
    const k = dayKeyOf(r.task)
    if (earliest === null || k < earliest) earliest = k
  }
  return earliest
}

/** Where a bottom-anchored virtual list starts counting, so prepended older pages keep every shown row's index. */
export const TASK_LIST_FIRST_INDEX = 1_000_000_000

/** Tracks the top anchor of a virtualized task list across prepends, appends, and filter resets. */
export interface VirtualWindow {
  key: string
  firstId: string | null
  firstItemIndex: number
}

/**
 * Advances the virtual window for a newest-last task list:
 * - Filter/session change (key changed): resets to TASK_LIST_FIRST_INDEX.
 * - Older tasks prepended at the top: decreases firstItemIndex by how many rows shifted before the previous first row.
 * - Newer tasks appended at the bottom or updated in place: leaves firstItemIndex untouched.
 */
export function advanceVirtualWindow<T extends TreeTask>(
  prev: VirtualWindow,
  key: string,
  rows: readonly TaskTreeRow<T>[],
): VirtualWindow {
  const firstId = rows[0]?.task.id ?? null
  if (prev.key !== key) {
    return { key, firstId, firstItemIndex: TASK_LIST_FIRST_INDEX }
  }
  if (firstId === null) {
    return prev.firstId === null && prev.firstItemIndex === TASK_LIST_FIRST_INDEX
      ? prev
      : { key, firstId: null, firstItemIndex: TASK_LIST_FIRST_INDEX }
  }
  if (prev.firstId === null) {
    return { key, firstId, firstItemIndex: TASK_LIST_FIRST_INDEX }
  }
  if (prev.firstId === firstId) {
    return prev
  }
  const movedTo = rows.findIndex((r) => r.task.id === prev.firstId)
  if (movedTo > 0) {
    return {
      key,
      firstId,
      firstItemIndex: Math.max(0, prev.firstItemIndex - movedTo),
    }
  }
  return { key, firstId, firstItemIndex: prev.firstItemIndex }
}
