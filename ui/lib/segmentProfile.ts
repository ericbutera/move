import {
  pointAt,
  type Attempt,
  type LiveRow,
  type SegmentPoint,
} from "./segmentDetail";
const MAX_PROFILE_POINTS = 400;
export function profilePointAt(points: SegmentPoint[], distance: number) {
  const after = points.findIndex((point) => point.distance_meters >= distance);
  if (after <= 0) return after < 0 ? (points.at(-1) ?? null) : points[0];
  const left = points[after - 1],
    right = points[after];
  if (right.distance_meters === distance) return right;
  const ratio =
    (distance - left.distance_meters) /
    (right.distance_meters - left.distance_meters);
  const mix = (first: number, second: number) =>
    first + (second - first) * ratio;
  return {
    distance_meters: distance,
    latitude: mix(left.latitude, right.latitude),
    longitude: mix(left.longitude, right.longitude),
    elevation_m:
      left.elevation_m === null || right.elevation_m === null
        ? null
        : mix(left.elevation_m, right.elevation_m),
  };
}
function breakDistances(efforts: Attempt[], distance: number) {
  return efforts.flatMap((effort) =>
    effort.points.flatMap((point, index) => {
      if (!point.break_before || index === 0) return [];
      const previous = effort.points[index - 1];
      return [
        previous.progress,
        (previous.progress + point.progress) / 2,
        point.progress,
      ].map((progress) => progress * distance);
    }),
  );
}
export function profileChartRows(points: SegmentPoint[], efforts: Attempt[]) {
  const distance = points.at(-1)?.distance_meters ?? 0;
  const stride = Math.max(1, Math.ceil(points.length / MAX_PROFILE_POINTS));
  const sampled = points
    .filter((_, index) => index % stride === 0)
    .map((point) => point.distance_meters);
  const distances = [
    ...new Set([...sampled, distance, ...breakDistances(efforts, distance)]),
  ].sort((left, right) => left - right);
  return distances.map((value) => ({
    distance: value,
    elevation: profilePointAt(points, value)?.elevation_m ?? null,
    ...Object.fromEntries(
      efforts.map((effort) => [
        effort.id,
        pointAt(effort.points, distance > 0 ? value / distance : 0, "progress")
          ?.elapsed_seconds ?? null,
      ]),
    ),
  }));
}

export function comparisonMapRows(rows: LiveRow[], points: SegmentPoint[]) {
  const distance = points.at(-1)?.distance_meters ?? 0;
  return rows.map((row) => {
    const position =
      row.point && profilePointAt(points, row.point.progress * distance);
    return {
      ...row,
      point:
        position && row.point
          ? {
              ...row.point,
              latitude: position.latitude,
              longitude: position.longitude,
            }
          : null,
    };
  });
}
