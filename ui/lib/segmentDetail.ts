import type { components } from "./openapi";
import { pointAt } from "./effortInterpolation";
export { pointAt } from "./effortInterpolation";
export type Attempt = components["schemas"]["Attempt"];
export type EffortPoint = components["schemas"]["EffortPoint"];
export type SegmentPoint = components["schemas"]["Point"];
export const MAX_COMPARISON_EFFORTS = 8;
export const DEFAULT_COMPARISON_EFFORTS = 3;
export const EFFORT_COLORS = [
  "#0f766e",
  "#dc2626",
  "#2563eb",
  "#d97706",
  "#7c3aed",
  "#0891b2",
  "#65a30d",
  "#be123c",
];
export const RACE_PLAYBACK_SPEED_OPTIONS = [
  0.1, 0.25, 0.5, 0.75, 1, 1.25, 1.5, 2, 3, 4,
];
const FINISH_EPSILON_SECONDS = 0.0001;
export function parseSelectedEffortIdsParam(value: string | null) {
  const ids =
    value
      ?.split(",")
      .filter((id) => /^[a-f\d]{8}(?:-[a-f\d]{4}){3}-[a-f\d]{12}$/i.test(id)) ??
    [];
  return [...new Set(ids)].slice(0, MAX_COMPARISON_EFFORTS);
}
function positionRows(efforts: Attempt[], seconds: number) {
  return efforts.map((effort, index) => {
    const point = pointAt(effort.points, seconds, "elapsed_seconds");
    const finished =
      seconds > (effort.duration_seconds ?? Infinity) + FINISH_EPSILON_SECONDS;
    return {
      effort,
      color: EFFORT_COLORS[index],
      markerLabel: String(index + 1),
      point,
      finished,
      telemetry: finished ? null : point,
    };
  });
}
export function comparePosition(
  left: { point: EffortPoint | null; effort: Attempt },
  right: { point: EffortPoint | null; effort: Attempt },
) {
  const leftProgress = left.point?.progress ?? -1,
    rightProgress = right.point?.progress ?? -1;
  const progress = rightProgress - leftProgress;
  if (progress !== 0) return progress;
  if (leftProgress < 1) return 0;
  return (
    (left.effort.duration_seconds ?? Infinity) -
    (right.effort.duration_seconds ?? Infinity)
  );
}
export function liveRows(efforts: Attempt[], seconds: number) {
  const rows = positionRows(efforts, seconds);
  const leader = [...rows]
    .sort(comparePosition)
    .find((row) => row.point !== null);
  const progress = leader?.point?.progress;
  const leaderPoint =
    progress === undefined
      ? null
      : pointAt(leader!.effort.points, progress, "progress");
  return rows.map((row) => {
    const atLeader =
      progress === undefined
        ? null
        : pointAt(row.effort.points, progress, "progress");
    const speed = row.telemetry?.speed_mps,
      leaderSpeed = leader?.telemetry?.speed_mps;
    return {
      ...row,
      isLeader: row === leader,
      gap:
        row.point && atLeader && leaderPoint
          ? atLeader.elapsed_seconds - leaderPoint.elapsed_seconds
          : null,
      speedDelta:
        speed == null || leaderSpeed == null ? null : speed - leaderSpeed,
    };
  });
}
export type LiveRow = ReturnType<typeof liveRows>[number];
export function playbackLimit(efforts: Attempt[]) {
  return Math.max(0, ...efforts.map((effort) => effort.duration_seconds ?? 0));
}
