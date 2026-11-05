import type { ActivitySummary } from "./activitySummary";
import { formatDuration } from "./activityFormatting";

// FIT timer time excludes stopped timers but is not a measurement of movement.
export function activityDuration(metrics: ActivitySummary["metrics"]) {
  if (metrics.moving_seconds != null)
    return {
      label: "Moving time",
      value: formatDuration(metrics.moving_seconds),
    };
  if (metrics.timer_seconds != null)
    return {
      label: "Timer time",
      value: formatDuration(metrics.timer_seconds),
    };
  return {
    label: "Elapsed time",
    value: formatDuration(metrics.elapsed_seconds),
  };
}
