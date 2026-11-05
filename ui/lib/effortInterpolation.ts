import type { EffortPoint } from "./segmentDetail";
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
