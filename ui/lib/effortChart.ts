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
  const steps = Array.from({ length: 101 }, (_, index) => index / 100);
  const gaps = efforts.flatMap((effort) =>
    effort.points.flatMap((point, index) =>
      point.break_before && index > 0
        ? [(point.progress + effort.points[index - 1].progress) / 2]
        : [],
    ),
  );
  return [...new Set([...steps, ...gaps])]
    .sort((left, right) => left - right)
    .map((progress) => {
      const points = efforts.map((effort) =>
        pointAt(effort.points, progress, "progress"),
      );
      const fastest = Math.min(
        ...points.map((point) => point?.elapsed_seconds ?? Infinity),
      );
      const values = points.map((point) => signalValue(point, signal, fastest));
      return {
        progress: progress * 100,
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
