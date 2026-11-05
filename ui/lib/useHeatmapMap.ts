"use client";
import { useEffect } from "react";
import { useHeatmapInstance } from "./useHeatmapInstance";
import { setHeatmapColor, setHeatmapTiles } from "./heatmapMap";
import { fitHeatmap, locateOnMap } from "./heatmapMapActions";
import type { HeatmapPaletteId } from "./heatmapColors";
import type { components } from "./openapi";
type Metadata = components["schemas"]["HeatmapMetadata"];
export function useHeatmapMap(
  query: string,
  color: HeatmapPaletteId,
  metadata: Metadata,
  refreshedAt: number,
) {
  const { ref, map, error, setError } = useHeatmapInstance(metadata);
  useEffect(() => {
    if (map) setHeatmapTiles(map, query, "blue");
  }, [query, map, refreshedAt]);
  useEffect(() => {
    if (map) setHeatmapColor(map, color);
  }, [color, query, map]);
  function fit(bounds: Metadata) {
    if (map) fitHeatmap(map, bounds);
  }
  function locate() {
    if (map) locateOnMap(map, () => setError(true));
  }
  return { ref, error, fit, locate };
}
