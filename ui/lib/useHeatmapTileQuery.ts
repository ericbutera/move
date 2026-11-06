"use client";
import { useHeatmapEmphasis } from "./useHeatmapEmphasis";
import { useDebouncedValue } from "./useDebouncedValue";
export function useHeatmapTileQuery(filters: string) {
  const { value } = useHeatmapEmphasis();
  const emphasis = useDebouncedValue(value, 250);
  const query = new URLSearchParams(filters);
  query.set("emphasis", String(emphasis));
  return query.toString();
}
