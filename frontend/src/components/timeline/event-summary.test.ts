import { describe, expect, it } from "vitest"
import { FolderXIcon, KeyRoundIcon, SquareTerminalIcon } from "lucide-react"
import type { TimelineEventFieldsFragment } from "@/graphql/gql/graphql"
import { subjectKindAccent, subjectKindIcon } from "./event-icons"
import {
  parseEventDeletionReason,
  renderEventSummary,
  renderSubjectKindSummary,
} from "./event-summary"

function makeEvent(overrides: Partial<TimelineEventFieldsFragment>): TimelineEventFieldsFragment {
  return {
    id: "ev-1",
    operationId: "op-1",
    topic: "minion_task.result_deleted",
    subjectKind: "minion_task",
    subjectId: "task-1",
    subjectName: "shell whoami",
    actorKind: "user",
    actorLabel: "alice",
    actor: { id: "u-1", username: "alice" },
    occurredAt: "2026-12-30T12:00:00Z",
    metadata: "",
    ...overrides,
  }
}

describe("admin deletion timeline events", () => {
  it("renders human summaries for command result, FS snapshot, and registry snapshot deletions", () => {
    expect(
      renderEventSummary(
        makeEvent({
          topic: "minion_task.result_deleted",
          subjectKind: "minion_task",
          subjectName: "shell cat /etc/shadow",
        }),
      ),
    ).toBe('alice deleted result of command "shell cat /etc/shadow"')

    expect(
      renderEventSummary(
        makeEvent({
          topic: "file_browser.tree_deleted",
          subjectKind: "fs_snapshot",
          subjectName: "C:\\Users\\Administrator (DC01)",
        }),
      ),
    ).toBe('alice deleted file snapshot tree "C:\\Users\\Administrator (DC01)"')

    expect(
      renderEventSummary(
        makeEvent({
          topic: "reg_browser.tree_deleted",
          subjectKind: "reg_snapshot",
          subjectName: "HKLM\\SAM (DC01)",
        }),
      ),
    ).toBe('alice deleted registry snapshot tree "HKLM\\SAM (DC01)"')
  })

  it("pluralizes group summaries and resolves icons/accents", () => {
    expect(renderSubjectKindSummary("minion_task", 1)).toBe("1 command result deletion")
    expect(renderSubjectKindSummary("minion_task", 3)).toBe("3 command result deletions")
    expect(renderSubjectKindSummary("fs_snapshot", 2)).toBe("2 file snapshot deletions")
    expect(renderSubjectKindSummary("reg_snapshot", 1)).toBe("1 registry snapshot deletion")

    expect(subjectKindIcon("minion_task")).toBe(SquareTerminalIcon)
    expect(subjectKindIcon("fs_snapshot")).toBe(FolderXIcon)
    expect(subjectKindIcon("reg_snapshot")).toBe(KeyRoundIcon)

    expect(subjectKindAccent("minion_task")).toBe("text-rose-500")
    expect(subjectKindAccent("fs_snapshot")).toBe("text-rose-500")
    expect(subjectKindAccent("reg_snapshot")).toBe("text-rose-500")
  })

  it("extracts deletion reason from metadata safely", () => {
    expect(parseEventDeletionReason(JSON.stringify({ reason: "out of scope PII" }))).toBe("out of scope PII")
    expect(parseEventDeletionReason("")).toBe("")
    expect(parseEventDeletionReason("{malformed")).toBe("")
  })
})
