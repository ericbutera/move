"use client";
import { useHeatmapTileQuery } from "@/lib/useHeatmapTileQuery";
import { useHeatmapMap } from "@/lib/useHeatmapMap";
import type { components } from "@/lib/openapi";
import HeatmapToolbar, { type HeatmapControls } from "./HeatmapToolbar";
export default function HeatmapMap({
  state,
  palette,
  metadata,
}: HeatmapControls & { metadata: components["schemas"]["HeatmapMetadata"] }) {
  const { ref, error, changeView } = useHeatmapMap(
    {
      query: useHeatmapTileQuery(state.tileQuery, palette.color),
      color: palette.color,
      refreshedAt: state.query.dataUpdatedAt,
      pending: state.query.isPlaceholderData,
    },
    metadata,
  );
  const { west, south, east, north } = metadata;
  const canFit = [west, south, east, north].every((value) => value != null);
  return (
    <>
      <div
        ref={ref}
        style={{ position: "absolute", inset: 0 }}
        role="img"
        aria-label="Your cycling heatmap"
      />
      <HeatmapToolbar
        state={state}
        palette={palette}
        view={{ change: changeView, canFit }}
      />
      {error && (
        <p
          role="alert"
          className="heatmap-message absolute bottom-32 left-3 z-10 max-w-[calc(100%-5rem)]"
        >
          Map or location unavailable. Adjust the view or reload to retry.
        </p>
      )}
    </>
  );
}
