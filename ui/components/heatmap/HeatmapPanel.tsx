"use client";
import { useHeatmapPalette } from "@/lib/useHeatmapPalette";
import { useHeatmapFilters } from "@/lib/useHeatmapFilters";
import HeatmapResults from "./HeatmapResults";
export default function HeatmapPanel() {
  const state = useHeatmapFilters();
  const palette = useHeatmapPalette();
  return (
    <section
      className="relative h-full w-full overflow-hidden bg-base-200"
      aria-label="Cycling heatmap"
    >
      <h1 className="sr-only">Maps</h1>
      <HeatmapResults state={state} palette={palette} />
    </section>
  );
}
