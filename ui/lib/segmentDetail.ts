// Bike comparison colors and playback multipliers; UUIDs remain Move's identity.
import type { components } from "./openapi";
export type Attempt = components["schemas"]["Attempt"];
export type EffortPoint = components["schemas"]["EffortPoint"];
export const EFFORT_COLORS = [
  "#2563eb",
  "#dc2626",
  "#16a34a",
  "#9333ea",
  "#ea580c",
  "#0891b2",
  "#db2777",
  "#4f46e5",
];
export const RACE_PLAYBACK_SPEED_OPTIONS = [
  0.1, 0.25, 0.5, 0.75, 1, 1.25, 1.5, 2, 3, 4,
];
export function parseSelectedEffortIdsParam(value: string | null) {
  const ids =
    value
      ?.split(",")
      .filter((id) => /^[a-f\d]{8}(?:-[a-f\d]{4}){3}-[a-f\d]{12}$/i.test(id)) ??
    [];
  return [...new Set(ids)].slice(0, 8);
}
export function pointAt(
  points: EffortPoint[],
  value: number,
  axis: "progress" | "elapsed_seconds",
) {
  if (points.length === 0) return null;
  const after = points.findIndex((point) => point[axis] >= value);
  if (after <= 0) return after < 0 ? points.at(-1)! : points[0];
  const left = points[after - 1],
    right = points[after];
  if (right[axis] === value) return right;
  if (right.break_before) return null;
  const width = right[axis] - left[axis];
  const ratio = width > 0 ? (value - left[axis]) / width : 0;
  return {
    sample_no: null,
    break_before: false,
    progress: mix(left.progress, right.progress, ratio),
    elapsed_seconds: mix(left.elapsed_seconds, right.elapsed_seconds, ratio),
    latitude: mix(left.latitude, right.latitude, ratio),
    longitude: mix(left.longitude, right.longitude, ratio),
    elevation_m: mixNullable(left.elevation_m, right.elevation_m, ratio),
    heart_rate_bpm: mixNullable(
      left.heart_rate_bpm,
      right.heart_rate_bpm,
      ratio,
    ),
    cadence_rpm: mixNullable(left.cadence_rpm, right.cadence_rpm, ratio),
    power_w: mixNullable(left.power_w, right.power_w, ratio),
    speed_mps: mixNullable(left.speed_mps, right.speed_mps, ratio),
  };
}
function mix(left: number, right: number, ratio: number) {
  return left + (right - left) * ratio;
}
function mixNullable(left: number | null, right: number | null, ratio: number) {
  return left === null || right === null ? null : mix(left, right, ratio);
}
export function liveRows(efforts: Attempt[], seconds: number) {
  const rows = efforts.map((effort, index) => ({
    effort,
    color: EFFORT_COLORS[index],
    point: pointAt(effort.points, seconds, "elapsed_seconds"),
  }));
  const leader = rows.reduce(
    (best, row) => Math.max(best, row.point?.progress ?? 0),
    0,
  );
  const finished = rows.filter(
    (row) => row.point?.progress === leader && row.point.progress >= 1,
  );
  const leaderElapsed = finished.length
    ? Math.min(...finished.map((row) => row.effort.duration_seconds ?? seconds))
    : seconds;
  return rows.map((row) => {
    const atLeader = pointAt(row.effort.points, leader, "progress");
    return {
      ...row,
      gap:
        row.point && atLeader
          ? Math.max(0, atLeader.elapsed_seconds - leaderElapsed)
          : null,
    };
  });
}
