import { formatHeartRate } from "./activityFormatting";
import type { HeartRateZone } from "./activityAnalysis";

export function heartRateZoneRange(zone: HeartRateZone) {
  const lower = zone.lower_exclusive_bpm,
    upper = zone.upper_inclusive_bpm;
  if (lower == null && upper == null) return "Range unavailable";
  if (lower == null) return `Up to ${formatHeartRate(upper)}`;
  if (upper == null) return `Above ${formatHeartRate(lower)}`;
  return `Above ${formatHeartRate(lower)} to ${formatHeartRate(upper)}`;
}

export function zoneShare(value: number) {
  return Number.isInteger(value)
    ? `${value.toFixed(0)}%`
    : `${value.toFixed(1)}%`;
}
