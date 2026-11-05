"use client";
import { useEffect } from "react";
import { useHeatmapInstance } from "./useHeatmapInstance";
import { setHeatmapColor, setHeatmapTiles } from "./heatmapMap";
import type { HeatmapViewAction } from "./heatmapView";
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
  const { ref, map, view, error } = useHeatmapInstance(metadata);
  useEffect(() => {
    if (map) setHeatmapTiles(map, query, "blue");
  }, [query, map, refreshedAt]);
  useEffect(() => {
    if (map) setHeatmapColor(map, color);
  }, [color, query, map]);
  function changeView(action: HeatmapViewAction) {
    view?.request(action, metadata);
  }
  return { ref, error, changeView };
}
