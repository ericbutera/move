"use client";
import { useEffect } from "react";
import { attachHeatmapOverview, setHeatmapOverview } from "./heatmapOverview";
import { positionHeatmap, savedCamera } from "./heatmapCamera";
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
    pending,
  }: {
    query: string;
    color: HeatmapPaletteId;
    refreshedAt: number;
    pending: boolean;
  },
  metadata: Metadata,
) {
  const { ref, map, view, error } = useHeatmapInstance(metadata);
  useEffect(() => {
    if (map && !pending) setHeatmapTiles(map, query, "blue");
  }, [query, map, refreshedAt, pending]);
  useEffect(() => {
    if (map) setHeatmapColor(map, color);
  }, [color, query, map]);
  useEffect(() => {
    if (!map || pending) return;
    setHeatmapOverview(map, metadata.locations ?? []);
    if (!savedCamera() && metadata.count > 0) positionHeatmap(map, metadata);
  }, [map, metadata, pending]);
  useEffect(() => {
    if (map && view) return attachHeatmapOverview(map, view);
  }, [map, view]);
  function changeView(action: HeatmapViewAction) {
    view?.request(action, metadata);
  }
  return { ref, error, changeView };
}
