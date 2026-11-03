import type { ActivitySummary } from "./activitySummary";
import {
  formatDistance,
  formatDuration,
  formatElevation,
  formatHeartRate,
  formatSpeed,
} from "./activityFormatting";

type Metrics = ActivitySummary["metrics"];

export function activityTiles(metrics: Metrics) {
  return [
    { label: "Distance", value: formatDistance(metrics.distance_m) },
    { label: "Average speed", value: formatSpeed(metrics.average_speed_mps) },
    { label: "Elevation gain", value: formatElevation(metrics.ascent_m) },
    {
      label: "Moving time",
      value: formatDuration(metrics.moving_seconds ?? metrics.elapsed_seconds),
    },
    {
      label: "Average heart rate",
      value: formatHeartRate(metrics.average_heart_rate_bpm),
    },
  ];
}
