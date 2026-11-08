"use client";
import { useHeatmapEmphasis } from "./useHeatmapEmphasis";
import { useDebouncedValue } from "./useDebouncedValue";
import type { HeatmapPaletteId } from "./heatmapColors";
export function useHeatmapTileQuery(
  filters: string,
  color: HeatmapPaletteId = "blue",
) {
  const { value } = useHeatmapEmphasis();
  const emphasis = useDebouncedValue(value, 250);
  const query = new URLSearchParams(filters);
  query.set("emphasis", String(emphasis));
  if (color === "red-heat") query.set("palette", "red-heat");
  return query.toString();
}
