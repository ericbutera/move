"use client";
import { HEATMAP_COLOR_STORAGE_KEY, heatmapPalette } from "./heatmapColors";
import { useHeatmapPreference } from "./useHeatmapPreference";
function parsePalette(raw: string | null) {
  return heatmapPalette(raw).id;
}
export function useHeatmapPalette() {
  const { value: color, setValue: setColor } = useHeatmapPreference(
    HEATMAP_COLOR_STORAGE_KEY,
    parsePalette,
    "blue",
  );
  return { color, setColor };
}
