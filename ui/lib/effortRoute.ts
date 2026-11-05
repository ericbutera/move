import type { EffortPoint } from "./segmentDetail";
export function effortRouteParts(points: EffortPoint[]) {
  const parts: { points: EffortPoint[] }[] = [];
  for (const point of points) {
    if (point.break_before || parts.length === 0) parts.push({ points: [] });
    parts.at(-1)!.points.push(point);
  }
  return parts.filter((part) => part.points.length >= 2);
}
