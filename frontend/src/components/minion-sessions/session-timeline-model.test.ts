import { describe, expect, it } from "vitest"
import {
  coalesceSpans,
  computeTimelineSummary,
  formatDurationMs,
  packConcurrentRows,
  pickAxisTicks,
  pickAxisTickStep,
  presetWindow,
  type TimelineSpan,
} from "./session-timeline-model"

function makeSpan(overrides: Partial<TimelineSpan>): TimelineSpan {
  return {
    id: "sp-1",
    lane: "STANDING",
    kind: "live",
    point: false,
    startedAt: "2026-12-13T10:00:00.000Z",
    endedAt: "2026-12-13T11:00:00.000Z",
    taskId: null,
    intervalMs: null,
    jitter: null,
    pid: null,
    host: null,
    buildId: null,
    reason: null,
    connPlace: null,
    fromPlace: null,
    channel: null,
    connKind: null,
    via: [],
    command: null,
    port: null,
    bind: null,
    bound: null,
    target: null,
    routes: [],
    udp: false,
    tls: false,
    openedByName: null,
    streams: null,
    up: null,
    down: null,
    serves: [],
    downstream: [],
    ...overrides,
  }
}

describe("session-timeline-model", () => {
  it("clamps preset windows to session creation", () => {
    const created = Date.parse("2026-12-13T08:00:00.000Z")
    const now = Date.parse("2026-12-13T10:00:00.000Z")
    expect(presetWindow("1h", created, now)).toEqual([Date.parse("2026-12-13T09:00:00.000Z"), now])
    expect(presetWindow("24h", created, now)).toEqual([created, now])
    expect(presetWindow("all", created, now)).toEqual([created, now])
  })

  it("coalesces sub-pixel consecutive flaps into clusters", () => {
    const from = Date.parse("2026-12-01T00:00:00.000Z")
    const to = Date.parse("2026-12-15T00:00:00.000Z")
    const spans: TimelineSpan[] = [
      makeSpan({ id: "1", kind: "late", startedAt: "2026-12-05T10:00:00.000Z", endedAt: "2026-12-05T10:01:00.000Z" }),
      makeSpan({ id: "2", kind: "late", startedAt: "2026-12-05T10:02:00.000Z", endedAt: "2026-12-05T10:03:00.000Z" }),
      makeSpan({ id: "3", kind: "late", startedAt: "2026-12-10T10:00:00.000Z", endedAt: "2026-12-10T10:01:00.000Z" }),
    ]
    const out = coalesceSpans(spans, from, to, 800)
    expect(out).toHaveLength(2)
    expect(out[0].count).toBe(2)
    expect(out[0].totalMs).toBe(120_000)
    expect(out[1].count).toBe(1)
  })

  it("drops spans that end at or before fromMs or start at or after toMs", () => {
    const from = Date.parse("2026-12-13T10:00:00.000Z")
    const to = Date.parse("2026-12-13T12:00:00.000Z")
    const spans: TimelineSpan[] = [
      makeSpan({ id: "old", kind: "late", startedAt: "2026-12-13T08:00:00.000Z", endedAt: "2026-12-13T09:00:00.000Z" }),
      makeSpan({ id: "edge-left", kind: "lost", startedAt: "2026-12-13T09:00:00.000Z", endedAt: "2026-12-13T10:00:00.000Z" }),
      makeSpan({ id: "inside", kind: "live", startedAt: "2026-12-13T10:00:00.000Z", endedAt: "2026-12-13T12:00:00.000Z" }),
      makeSpan({ id: "edge-right", kind: "late", startedAt: "2026-12-13T12:00:00.000Z", endedAt: "2026-12-13T13:00:00.000Z" }),
    ]
    const out = coalesceSpans(spans, from, to, 800)
    expect(out.map((c) => c.id)).toEqual(["inside"])
  })

  it("packs concurrent tunnels into non-overlapping sub-rows", () => {
    const from = Date.parse("2026-12-13T10:00:00.000Z")
    const to = Date.parse("2026-12-13T12:00:00.000Z")
    const { rows, rowCount } = packConcurrentRows(
      [
        makeSpan({ id: "t1", lane: "TUNNEL", kind: "socks", startedAt: "2026-12-13T10:00:00.000Z", endedAt: "2026-12-13T11:00:00.000Z" }),
        makeSpan({ id: "t2", lane: "TUNNEL", kind: "rdp", startedAt: "2026-12-13T10:30:00.000Z", endedAt: "2026-12-13T11:30:00.000Z" }),
        makeSpan({ id: "t3", lane: "TUNNEL", kind: "forward", startedAt: "2026-12-13T11:00:00.000Z", endedAt: "2026-12-13T11:45:00.000Z" }),
      ],
      from,
      to,
    )
    expect(rowCount).toBe(2)
    expect(rows.map((r) => r.row)).toEqual([0, 1, 0])
  })

  it("computes uptime and lost windows accurately", () => {
    const from = Date.parse("2026-12-13T10:00:00.000Z")
    const to = Date.parse("2026-12-13T14:00:00.000Z")
    const summary = computeTimelineSummary(
      [
        makeSpan({ id: "1", kind: "live", startedAt: "2026-12-13T10:00:00.000Z", endedAt: "2026-12-13T13:00:00.000Z" }),
        makeSpan({ id: "2", kind: "lost", startedAt: "2026-12-13T13:00:00.000Z", endedAt: "2026-12-13T14:00:00.000Z" }),
      ],
      from,
      to,
    )
    expect(summary.livePct).toBeCloseTo(75)
    expect(summary.lostCount).toBe(1)
    expect(summary.lostMs).toBe(3600_000)
    expect(formatDurationMs(summary.lostMs)).toBe("1h")
  })

  it("includes a leading tick before fromMs when unaligned so labels slide cleanly off-edge", () => {
    const from = Date.parse("2026-12-13T10:15:00.000Z")
    const to = Date.parse("2026-12-13T16:15:00.000Z")
    const step = pickAxisTickStep(from, to, 760)
    expect(step).toBe(60 * 60_000)
    const ticks = pickAxisTicks(from, to, 760)
    expect(ticks[0].atMs).toBe(Date.parse("2026-12-13T10:00:00.000Z"))
    expect(ticks[1].atMs).toBe(Date.parse("2026-12-13T11:00:00.000Z"))
    expect(ticks[ticks.length - 1].atMs).toBe(Date.parse("2026-12-13T16:00:00.000Z"))
  })
})
