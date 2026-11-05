import type { components } from "./openapi";

export type ActivityAnalysis = components["schemas"]["ActivityAnalysis"];
export type SegmentEffort = ActivityAnalysis["segment_efforts"][number];
export type ActivityClimb = ActivityAnalysis["climbs"][number];
export type HeartRateZone = ActivityAnalysis["heart_rate_zones"][number];
export type ChartPoint = ActivityAnalysis["chart_points"][number];
export type ActivitySession = ActivityAnalysis["sessions"][number];
export type ActivityLap = ActivityAnalysis["laps"][number];

export type AnalysisStatus = ActivityAnalysis["status"]["signals"];

export function analysisCompleted(status: AnalysisStatus) {
  return status === "ready" || status === "empty";
}

export function analysisRefetchInterval(data: ActivityAnalysis | undefined) {
  return data && Object.values(data.status).includes("pending") ? 1500 : false;
}

export function routeDetailTabs(data: ActivityAnalysis) {
  return [
    {
      key: "segments",
      label: "Segments",
    },
    {
      key: "climbs",
      label: "Climbs",
      count: analysisCompleted(data.status.climbs)
        ? data.climb_count
        : undefined,
    },
  ];
}

export function defaultRouteDetail(data: ActivityAnalysis) {
  if (data.status.segments !== "empty") return "segments";
  return data.status.climbs === "ready" && data.climb_count > 0
    ? "climbs"
    : "segments";
}
