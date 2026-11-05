import { formatSpeed, type UnitSystem } from "./activityFormatting";
import type { LiveRow } from "./segmentDetail";
export function effortDate(value: string | null) {
  return value
    ? new Date(value).toLocaleDateString(undefined, { dateStyle: "medium" })
    : "Untimed";
}
export function gapLabel(row: LiveRow) {
  if (row.isLeader) return "Lead";
  if (row.gap === null) return "—";
  return signedLabel(row.gap.toFixed(1) + "s");
}
export function liveSpeedLabel(row: LiveRow, units: UnitSystem) {
  if (row.isLeader) return formatSpeed(row.telemetry?.speed_mps, units);
  if (row.speedDelta === null) return "--";
  return signedLabel(formatSpeed(row.speedDelta, units));
}

function signedLabel(value: string) {
  const label = value.replace(/^-0\.0(?=[s ])/, "0.0");
  return (Number.parseFloat(label) > 0 ? "+" : "") + label;
}
