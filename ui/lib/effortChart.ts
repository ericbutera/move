import { pointAt, type Attempt, type EffortPoint } from "./segmentDetail";
export type ComparisonSignal =
  | "gap"
  | "elapsed_seconds"
  | "heart_rate_bpm"
  | "cadence_rpm"
  | "power_w"
  | "speed_mps"
  | "elevation_m";
export function comparisonChartRows(
  efforts: Attempt[],
  signal: ComparisonSignal,
) {
  return Array.from({ length: 101 }, (_, index) => {
    const progress = index / 100;
    const points = efforts.map((effort) =>
      pointAt(effort.points, progress, "progress"),
    );
    const fastest = Math.min(
      ...points.map((point) => point?.elapsed_seconds ?? Infinity),
    );
    const values = points.map((point) => signalValue(point, signal, fastest));
    return {
      progress: index,
      ...Object.fromEntries(
        efforts.map((effort, offset) => [effort.id, values[offset]]),
      ),
    };
  });
}
function signalValue(
  point: EffortPoint | null,
  signal: ComparisonSignal,
  fastest: number,
) {
  if (!point) return null;
  return signal === "gap" ? point.elapsed_seconds - fastest : point[signal];
}
