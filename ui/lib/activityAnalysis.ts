import type { components } from "./openapi";

export type ActivityAnalysis = components["schemas"]["ActivityAnalysis"];
export type SegmentEffort = ActivityAnalysis["segment_efforts"][number];
export type ActivityClimb = ActivityAnalysis["climbs"][number];
export type HeartRateZone = ActivityAnalysis["heart_rate_zones"][number];
export type ChartPoint = ActivityAnalysis["chart_points"][number];
export type ActivityLap = ActivityAnalysis["laps"][number];
