import type { components } from "./openapi";
import { formatDuration } from "./activityFormatting";
import { improvementLabel } from "./segmentYearly";
export type ProgressPage = components["schemas"]["SegmentProgressPage"];
export type ProgressPoint = components["schemas"]["SegmentProgressPoint"];
export const PROGRESS_RANGES = [
  { value: "all", label: "All time" },
  { value: "year", label: "Year" },
  { value: "six_months", label: "6 months" },
  { value: "month", label: "Month" },
  { value: "week", label: "Week" },
  { value: "day", label: "Day" },
] as const;
export type ProgressRange = (typeof PROGRESS_RANGES)[number]["value"];
export function progressRange(value: string | null): ProgressRange {
  return PROGRESS_RANGES.find((range) => range.value === value)?.value ?? "all";
}
export function progressPeriod(value: string, grain: string) {
  if (grain === "year") return value.slice(0, 4);
  return new Intl.DateTimeFormat("en-US", {
    timeZone: "UTC",
    month: "short",
    year: "numeric",
  }).format(new Date(value));
}
export function progressTick(value: number, range: string) {
  const options: Intl.DateTimeFormatOptions = {
    timeZone: "UTC",
    month: "short",
  };
  if (range === "all") {
    delete options.month;
    options.year = "numeric";
  }
  if (range === "month" || range === "week") options.day = "numeric";
  if (range === "day") {
    delete options.month;
    options.hour = "numeric";
    options.minute = "2-digit";
  }
  return new Intl.DateTimeFormat("en-US", options).format(new Date(value));
}
export function progressSummary(
  data: ProgressPage | undefined,
  points: ProgressPoint[],
) {
  if (!data) return "";
  if (data.grain !== "year") return "";
  if (data.total !== points.length) return "";
  const latest = points[0],
    first = points.at(-1);
  if (!latest || !first) return "";
  if (points.length === 1)
    return `Only ${first.period.slice(0, 4)} has a recorded result so far: ${formatDuration(first.duration_seconds)}.`;
  if (latest.improvement_first_seconds === null) return "";
  return `Overall change: ${formatDuration(first.duration_seconds)} to ${formatDuration(latest.duration_seconds)}, ${improvementLabel(latest.improvement_first_seconds)} from ${first.period.slice(0, 4)} to ${latest.period.slice(0, 4)}.`;
}

export function progressUsesPeriods(range: string) {
  return range === "all" || range === "year" || range === "six_months";
}
export function progressPlotPoints(points: ProgressPoint[], range: string) {
  const periods = progressUsesPeriods(range);
  return points
    .slice()
    .reverse()
    .map((point) => ({
      ...point,
      position: Date.parse(periods ? point.period : point.started_at),
      background_seconds: periods
        ? point.duration_seconds
        : point.daily_best_seconds,
      background_percentile: periods
        ? point.percentile
        : point.daily_best_percentile,
    }));
}
export function progressToday(now = new Date()) {
  return [
    now.getFullYear(),
    String(now.getMonth() + 1).padStart(2, "0"),
    String(now.getDate()).padStart(2, "0"),
  ].join("-");
}
