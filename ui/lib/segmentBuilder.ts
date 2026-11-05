import type { components } from "./openapi";
export type BuilderSource = components["schemas"]["SegmentBuilder"];
export type BuilderPoint = components["schemas"]["BuilderPoint"];
export type BuilderSelection = { start: number; end: number };
export function builderSelection(points: BuilderPoint[]): BuilderSelection {
  return { start: 0, end: Math.max(0, points.length - 1) };
}
export function initialBuilderSelection(
  source: BuilderSource,
): BuilderSelection {
  if (!source.edit) return builderSelection(source.points);
  return {
    start: source.points.findIndex(
      (point) => point.sample_no === source.edit?.first_sample,
    ),
    end: source.points.findIndex(
      (point) => point.sample_no === source.edit?.last_sample,
    ),
  };
}
export function moveBuilderBoundary(
  selection: BuilderSelection,
  boundary: "start" | "end",
  value: number,
): BuilderSelection {
  if (!Number.isFinite(value)) return selection;
  const index = Math.trunc(value);
  return boundary === "start"
    ? { ...selection, start: Math.max(0, Math.min(index, selection.end - 1)) }
    : { ...selection, end: Math.max(selection.start + 1, index) };
}
export function selectedBuilderPoints(
  points: BuilderPoint[],
  selection: BuilderSelection,
) {
  return points.slice(selection.start, selection.end + 1);
}
export function builderDistance(points: BuilderPoint[]) {
  const first = points[0],
    last = points.at(-1);
  if (
    !first ||
    !last ||
    first.distance_meters == null ||
    last.distance_meters == null ||
    points.some((point) => point.progress_part !== first.progress_part)
  )
    return null;
  const distance = last.distance_meters - first.distance_meters;
  return distance >= 0 ? distance : null;
}
export function builderDuration(points: BuilderPoint[]) {
  const first = points[0]?.recorded_at,
    last = points.at(-1)?.recorded_at;
  if (!first || !last) return null;
  const seconds = (Date.parse(last) - Date.parse(first)) / 1000;
  return Number.isFinite(seconds) && seconds >= 0 ? seconds : null;
}
export function builderCrop(
  source: BuilderSource,
  title: string,
  selection: BuilderSelection,
) {
  const first = source.points[selection.start],
    last = source.points[selection.end];
  if (!first || !last || selection.end <= selection.start)
    throw new Error("Choose at least two route points.");
  return {
    recording_id: source.recording_id,
    recording_sha256: source.recording_sha256,
    title: title.trim(),
    part_no: source.part_no,
    first_sample: first.sample_no,
    last_sample: last.sample_no,
  };
}
