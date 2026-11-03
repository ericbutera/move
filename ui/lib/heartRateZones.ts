import { formatHeartRate } from "./activityFormatting";
import type { HeartRateZone } from "./activityAnalysis";

export function heartRateZoneRange(zone: HeartRateZone) {
  if (zone.min_bpm == null && zone.max_bpm == null) return "Range unavailable";
  if (zone.min_bpm == null) return `Up to ${formatHeartRate(zone.max_bpm)}`;
  if (zone.max_bpm == null) return `Above ${formatHeartRate(zone.min_bpm - 1)}`;
  return `${formatHeartRate(zone.min_bpm)} to ${formatHeartRate(zone.max_bpm)}`;
}

export function zoneShare(value: number) {
  return Number.isInteger(value)
    ? `${value.toFixed(0)}%`
    : `${value.toFixed(1)}%`;
}
