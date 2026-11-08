"use client";
import type { useHeatmapFilters } from "@/lib/useHeatmapFilters";
import type { useHeatmapPalette } from "@/lib/useHeatmapPalette";
import HeatmapColorPicker from "./HeatmapColorPicker";
import HeatmapFilters from "./HeatmapFilters";
import RefreshButton from "../ui/RefreshButton";
import HeatmapHelp from "./HeatmapHelp";
import HeatmapZoomPreset, {
  type HeatmapZoomActions,
} from "./HeatmapZoomPreset";
export type HeatmapControls = {
  state: ReturnType<typeof useHeatmapFilters>;
  palette: ReturnType<typeof useHeatmapPalette>;
};
export default function HeatmapToolbar({
  state,
  palette,
  view,
}: HeatmapControls & { view?: HeatmapZoomActions }) {
  return (
    <div className="pointer-events-none absolute right-0 top-0 z-20 max-w-full p-3 sm:p-4">
      <div
        role="toolbar"
        aria-label="Heatmap controls"
        className="heatmap-toolbar pointer-events-auto relative flex max-w-full flex-wrap items-center justify-end gap-1 rounded-xl border border-base-300/70 bg-base-100/95 p-2 shadow-lg backdrop-blur"
      >
        <HeatmapZoomPreset view={view} />
        <HeatmapColorPicker value={palette.color} onChange={palette.setColor} />
        <HeatmapFilters state={state} />
        <RefreshButton
          iconOnly
          loading={state.query.isFetching}
          onRefresh={() => void state.refresh()}
        />
        <HeatmapHelp
          color={palette.color}
          count={
            state.query.isPlaceholderData ? undefined : state.query.data?.count
          }
        />
      </div>
    </div>
  );
}
