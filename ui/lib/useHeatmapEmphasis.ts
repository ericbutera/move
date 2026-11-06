"use client";
import { HEATMAP_EMPHASIS_KEY, parseHeatmapEmphasis } from "./heatmapEmphasis";
import { useHeatmapPreference } from "./useHeatmapPreference";
export function useHeatmapEmphasis() {
  return useHeatmapPreference(HEATMAP_EMPHASIS_KEY, parseHeatmapEmphasis, 100);
}
