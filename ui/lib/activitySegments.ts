import type { components } from "./openapi";
export type SegmentGroup = components["schemas"]["ActivitySegmentGroup"];
export type SegmentGroups = components["schemas"]["ActivitySegmentGroups"];
export type SegmentRuns = components["schemas"]["ActivitySegmentRuns"];
export const segmentColors = [
  "#f43f5e",
  "#8b5cf6",
  "#00a6a6",
  "#ec4899",
  "#06b6d4",
  "#f97316",
  "#84b51b",
  "#a78bfa",
  "#10b981",
  "#d946ef",
];
export function runRows(data: SegmentRuns, bestEffortID?: string | null) {
  return data.efforts.map((effort, index) => ({
    run: (data.page - 1) * data.per_page + index + 1,
    seconds: effort.duration_seconds,
    isFastestOfDay: effort.id === bestEffortID,
    effort,
  }));
}
export type RunRow = ReturnType<typeof runRows>[number];
