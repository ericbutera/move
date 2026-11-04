"use client";
import { useHeatmapPalette } from "@/lib/useHeatmapPalette";
import { useHeatmapFilters } from "@/lib/useHeatmapFilters";

import HeatmapFilters from "./HeatmapFilters";
import HeatmapColorPicker from "./HeatmapColorPicker";
import HeatmapHelp from "./HeatmapHelp";
import HeatmapRebuild from "./HeatmapRebuild";
import HeatmapResults from "./HeatmapResults";
export default function HeatmapPanel() {
  const state = useHeatmapFilters();
  const { color, setColor } = useHeatmapPalette();
  return (
    <section className="space-y-4">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-3xl font-semibold">Heatmap</h1>
        <HeatmapColorPicker value={color} onChange={setColor} />
      </header>
      <HeatmapFilters state={state} />
      <HeatmapResults state={state} color={color} />
      <HeatmapRebuild />
      <HeatmapHelp />
    </section>
  );
}
