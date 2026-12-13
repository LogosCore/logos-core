import { preloadable } from "@/lib/preloadable"

export const scheduleStopCode = preloadable(() => import("./schedule-stop-dialog"))

export function preloadScheduleStopDialog() {
  void scheduleStopCode.load()
}
