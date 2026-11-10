import {
  formatElevation,
  formatHeartRate,
  type UnitSystem,
} from "./activityFormatting";
import type { ReportDefinition, ReportEntry, ReportMetric } from "./reports";

export function reportDuration(value: number | null) {
  if (value == null) return "--";
  const seconds = Math.max(0, Math.round(value));
  return `${Math.floor(seconds / 3600)}:${String(Math.floor((seconds % 3600) / 60)).padStart(2, "0")}:${String(seconds % 60).padStart(2, "0")}`;
}
export function reportDistance(value: number | null, units: UnitSystem) {
  if (value == null) return "--";
  return `${(value / (units === "imperial" ? 1609.344 : 1000)).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} ${units === "imperial" ? "mi" : "km"}`;
}
export function reportValue(
  value: number | null,
  metric: ReportDefinition["metric"] | "average_distance",
  units: UnitSystem,
): string {
  if (value == null) return "--";
  switch (metric) {
    case "distance":
    case "average_distance":
      return reportDistance(value, units);
    case "ascent":
      return formatElevation(value, units);
    case "time":
      return reportDuration(value);
    case "average_hr":
    case "max_hr":
      return formatHeartRate(value);
    default:
      return value.toLocaleString();
  }
}
export function entryValue(
  entry: ReportEntry,
  definition: ReportDefinition,
  basis: string,
) {
  switch (definition.metric) {
    case "activities":
      return 1;
    case "average_hr":
      return entry.average_heart_rate_bpm;
    case "max_hr":
      return entry.max_heart_rate_bpm;
    case "ascent":
      return entry.ascent_m;
    case "time": {
      if (basis === "elapsed") return entry.elapsed_seconds;
      return basis === "timer" ? entry.timer_seconds : entry.moving_seconds;
    }
    default:
      return entry.distance_m;
  }
}
export function coverage(metric: ReportMetric, total: number) {
  return `${metric.known.toLocaleString()} of ${total.toLocaleString()} activities with data`;
}
