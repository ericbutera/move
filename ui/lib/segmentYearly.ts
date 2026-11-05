import type { components } from "./openapi";
import { formatDuration } from "./activityFormatting";
export type YearlyBest = components["schemas"]["YearlyBest"];
export function improvementLabel(seconds: number | null) {
  if (seconds == null) return "--";
  if (seconds === 0) return "No change";
  return (
    Math.abs(seconds).toFixed(1) + "s " + (seconds > 0 ? "faster" : "slower")
  );
}

export function yearlyProgressSummary(
  page: components["schemas"]["SegmentYearlyPage"],
) {
  if (page.total !== page.years.length) return null;
  const latest = page.years[0],
    first = page.years.at(-1);
  if (!first || !latest) return null;
  const firstTime = formatDuration(first.duration_seconds);
  if (page.years.length === 1)
    return `Only ${first.year} has a recorded result so far: ${firstTime}.`;
  if (latest.improvement_first_seconds == null) return null;
  const latestTime = formatDuration(latest.duration_seconds),
    change = improvementLabel(latest.improvement_first_seconds);
  return `Overall change: ${firstTime} to ${latestTime}, ${change} from ${first.year} to ${latest.year}.`;
}
