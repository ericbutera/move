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
export function segmentRefetchInterval(
  data: SegmentGroups | SegmentRuns | undefined,
) {
  return data?.status === "pending" ||
    (data &&
      "efforts" in data &&
      data.efforts.some((effort) => effort.playback_status === "pending"))
    ? 1500
    : false;
}
export function runRows(data: SegmentRuns) {
  return data.efforts.map((effort, index) => ({
    run: (data.page - 1) * data.per_page + index + 1,
    seconds: effort.duration_seconds,
    effort,
  }));
}
export type RunRow = ReturnType<typeof runRows>[number];
