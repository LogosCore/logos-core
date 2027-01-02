import { describe, expect, it } from "vitest"
import {
  advanceVirtualWindow,
  dayGroups,
  dayHeadings,
  earliestRowDay,
  findDayJumpTarget,
  TASK_LIST_FIRST_INDEX,
  taskTree,
  type TreeTask,
} from "./task-tree"

// a, a composite task, its subtasks a1 and a2 queued after it; b, a plain
// task queued meanwhile, between them; c after them all.
const tasks: TreeTask[] = [{ id: "a" }, { id: "a1", parentId: "a" }, { id: "b" }, { id: "a2", parentId: "a" }, { id: "c" }]

/** The rows as ids, each with its place: "sub", "last", "hook", "stem" as it is each. */
const drawn = (list: readonly TreeTask[]) =>
  taskTree(list).map((r) => [r.task.id, ...(["sub", "last", "hook", "stem"] as const).filter((k) => r[k])].join(" "))

describe("taskTree", () => {
  it("puts a composite task's subtasks right under it, in their order, the last one closing its line", () => {
    expect(drawn(tasks)).toEqual(["a stem", "a1 sub", "a2 sub last", "b", "c"])
  })

  it("draws no stem under a composite task with none of its subtasks listed", () => {
    expect(drawn([{ id: "a" }, { id: "b" }])).toEqual(["a", "b"])
  })

  it("keeps a composite task's subtasks together where the first is when it is not listed, the first hooked", () => {
    expect(drawn(tasks.slice(1))).toEqual(["a1 sub hook", "a2 sub last", "b", "c"])
    expect(drawn([{ id: "b" }, { id: "a2", parentId: "a" }])).toEqual(["b", "a2 sub last hook"])
  })

  it("lists every task once, a subtask of a subtask (composites do not nest) as one of a composite not listed", () => {
    const odd = [{ id: "a" }, { id: "a1", parentId: "a" }, { id: "x", parentId: "a1" }]
    expect(drawn(odd)).toEqual(["a stem", "a1 sub last", "x sub last hook"])
  })
})

describe("dayHeadings", () => {
  // Each task's day: a and its first subtask on Monday, the rest on Tuesday.
  const days: Record<string, string> = { a: "Mon", a1: "Mon", b: "Tue", a2: "Tue", c: "Tue" }
  const dayOf = (t: TreeTask) => ({ key: days[t.id], label: days[t.id] })

  it("heads each day's first task, never between a composite task and its subtasks", () => {
    // a, a1, a2, b, c: a2 is Tuesday's, but under a.
    expect(dayHeadings(taskTree(tasks), dayOf)).toEqual(["Mon", null, null, "Tue", null])
  })

  it("heads a hooked subtask as a task of its day", () => {
    // a1, a2 (a not listed), b, c.
    expect(dayHeadings(taskTree(tasks.slice(1)), dayOf)).toEqual(["Mon", null, "Tue", null])
  })
})

describe("dayGroups", () => {
  const days: Record<string, string> = { a: "Mon", a1: "Mon", b: "Tue", a2: "Tue", c: "Tue" }
  const dayOf = (t: TreeTask) => ({ key: days[t.id], label: days[t.id] })

  it("counts rows per day group without splitting a composite task from its subtasks", () => {
    expect(dayGroups(taskTree(tasks), dayOf)).toEqual([
      { label: "Mon", count: 3 },
      { label: "Tue", count: 2 },
    ])
  })

  it("returns empty for no rows", () => {
    expect(dayGroups([], dayOf)).toEqual([])
  })
})

describe("findDayJumpTarget", () => {
  const days: Record<string, string> = {
    a: "2026-12-28",
    a1: "2026-12-28",
    a2: "2026-12-29",
    b: "2026-12-30",
    c: "2026-12-30",
  }
  const dayKeyOf = (t: TreeTask) => days[t.id]

  it("lands on a day group's first row when the day heads a group, and falls back to an unhooked subtask's row", () => {
    const rows = taskTree(tasks)
    expect(earliestRowDay(rows, dayKeyOf)).toBe("2026-12-28")
    expect(findDayJumpTarget(rows, "2026-12-28", dayKeyOf)).toEqual({ taskId: "a", rowIndex: 0, groupIndex: 0 })
    // 2026-12-29 only has subtask a2 under 2026-12-28's composite a, so it has no separate group header.
    expect(findDayJumpTarget(rows, "2026-12-29", dayKeyOf)).toEqual({ taskId: "a2", rowIndex: 2, groupIndex: null })
    expect(findDayJumpTarget(rows, "2026-12-30", dayKeyOf)).toEqual({ taskId: "b", rowIndex: 3, groupIndex: 1 })
    expect(findDayJumpTarget(rows, "2026-12-25", dayKeyOf)).toBeNull()
  })
})

describe("advanceVirtualWindow", () => {
  const initial = { key: "k1", firstId: null, firstItemIndex: TASK_LIST_FIRST_INDEX }

  it("anchors on the first row without changing firstItemIndex when new rows append at the bottom", () => {
    const w1 = advanceVirtualWindow(initial, "k1", taskTree([{ id: "t1" }, { id: "t2" }]))
    expect(w1).toEqual({ key: "k1", firstId: "t1", firstItemIndex: TASK_LIST_FIRST_INDEX })

    const w2 = advanceVirtualWindow(w1, "k1", taskTree([{ id: "t1" }, { id: "t2" }, { id: "t3" }]))
    expect(w2).toBe(w1)
  })

  it("decreases firstItemIndex by the exact number of prepended rows when older pages load", () => {
    const w1 = advanceVirtualWindow(initial, "k1", taskTree([{ id: "t3" }, { id: "t4" }]))
    const w2 = advanceVirtualWindow(w1, "k1", taskTree([{ id: "t1" }, { id: "t2" }, { id: "t3" }, { id: "t4" }]))
    expect(w2).toEqual({ key: "k1", firstId: "t1", firstItemIndex: TASK_LIST_FIRST_INDEX - 2 })
  })

  it("resets firstItemIndex when the list key changes", () => {
    const w1 = advanceVirtualWindow(initial, "k1", taskTree([{ id: "t3" }, { id: "t4" }]))
    const w2 = advanceVirtualWindow(w1, "k1", taskTree([{ id: "t1" }, { id: "t2" }, { id: "t3" }, { id: "t4" }]))
    const w3 = advanceVirtualWindow(w2, "k2", taskTree([{ id: "t2" }, { id: "t4" }]))
    expect(w3).toEqual({ key: "k2", firstId: "t2", firstItemIndex: TASK_LIST_FIRST_INDEX })
  })
})
