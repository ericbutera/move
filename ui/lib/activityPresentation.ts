import type { ActivitySummary } from "./activitySummary";
import {
  DEFAULT_UNIT_SYSTEM,
  type UnitSystem,
  formatDistance,
  formatDuration,
  formatElevation,
  formatHeartRate,
  formatSpeed,
  formatCadence,
  formatPower,
} from "./activityFormatting";

type Metrics = ActivitySummary["metrics"];

export function activityTiles(
  metrics: Metrics,
  units: UnitSystem = DEFAULT_UNIT_SYSTEM,
) {
  return [
    { label: "Distance", value: formatDistance(metrics.distance_m, units) },
    {
      label: "Average speed",
      value: formatSpeed(metrics.average_speed_mps, units),
    },
    {
      label: "Elevation gain",
      value: formatElevation(metrics.ascent_m, units),
    },
    {
      label: "Moving time",
      value: formatDuration(metrics.moving_seconds),
    },
    {
      label: "Average heart rate",
      value: formatHeartRate(metrics.average_heart_rate_bpm),
    },
  ];
}

export function measurementRows(
  metrics: Metrics,
  units: UnitSystem = DEFAULT_UNIT_SYSTEM,
) {
  return [
    {
      label: "Speed",
      average: formatSpeed(metrics.average_speed_mps, units),
      maximum: formatSpeed(metrics.max_speed_mps, units),
      visible: true,
    },
    {
      label: "Heart rate",
      average: formatHeartRate(metrics.average_heart_rate_bpm),
      maximum: formatHeartRate(metrics.max_heart_rate_bpm),
      visible:
        metrics.average_heart_rate_bpm != null ||
        metrics.max_heart_rate_bpm != null,
    },
    {
      label: "Cadence",
      average: formatCadence(metrics.average_cadence_rpm),
      maximum: formatCadence(metrics.max_cadence_rpm),
      visible:
        metrics.average_cadence_rpm != null || metrics.max_cadence_rpm != null,
    },
    {
      label: "Power",
      average: formatPower(metrics.average_power_w),
      maximum: formatPower(metrics.max_power_w),
      visible: metrics.average_power_w != null || metrics.max_power_w != null,
    },
  ].filter((row) => row.visible);
}
