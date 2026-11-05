import {
  DEFAULT_COMPARISON_EFFORTS,
  MAX_COMPARISON_EFFORTS,
  parseSelectedEffortIdsParam,
  type Attempt,
} from "./segmentDetail";
export function initialEffortSelection(
  value: string | null,
  efforts: Pick<Attempt, "id" | "duration_seconds">[],
) {
  if (value !== null) return parseSelectedEffortIdsParam(value);
  return efforts
    .filter((effort) => (effort.duration_seconds ?? 0) > 0)
    .slice(0, DEFAULT_COMPARISON_EFFORTS)
    .map((effort) => effort.id);
}
export function toggleEffort(selected: string[], id: string) {
  return selected.includes(id)
    ? selected.filter((value) => value !== id)
    : [...selected, id].slice(0, MAX_COMPARISON_EFFORTS);
}
