"use client";
import { useEffect } from "react";
import { useHeatmapInstance } from "./useHeatmapInstance";
import { setHeatmapColor, setHeatmapTiles } from "./heatmapMap";
import { fitHeatmap } from "./heatmapMapActions";
import type { HeatmapPaletteId } from "./heatmapColors";
import type { components } from "./openapi";
type Metadata = components["schemas"]["HeatmapMetadata"];
export function useHeatmapMap(
  {
    query,
    color,
    refreshedAt,
  }: { query: string; color: HeatmapPaletteId; refreshedAt: number },
  metadata: Metadata,
) {
  const { ref, map, error } = useHeatmapInstance(metadata);
  useEffect(() => {
    if (map) setHeatmapTiles(map, query, "blue");
  }, [query, map, refreshedAt]);
  useEffect(() => {
    if (map) setHeatmapColor(map, color);
  }, [color, query, map]);
  function fit(bounds: Metadata) {
    if (map) fitHeatmap(map, bounds);
  }
  return { ref, error, fit };
}
