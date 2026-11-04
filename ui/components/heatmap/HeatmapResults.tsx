"use client";
import type { useHeatmapFilters } from "@/lib/useHeatmapFilters";
import type { HeatmapPaletteId } from "@/lib/heatmapColors";
import HeatmapMap from "./HeatmapMap";
export default function HeatmapResults({
  state,
  color,
}: {
  state: ReturnType<typeof useHeatmapFilters>;
  color: HeatmapPaletteId;
}) {
  if (state.query.isPending) return <p role="status">Loading your routes…</p>;
  if (state.query.isError)
    return (
      <p role="alert">
        Heatmap unavailable. Check your filters.{" "}
        <button
          className="btn btn-sm"
          onClick={() => void state.query.refetch()}
        >
          Retry
        </button>
      </p>
    );
  return (
    <>
      <p role="status">
        {state.query.data.count} rides · {state.query.data.pending} preparing
      </p>
      {state.query.data.count === 0 && (
        <p>No eligible rides match these filters.</p>
      )}
      <HeatmapMap
        query={state.tileQuery}
        color={color}
        metadata={state.query.data}
      />
    </>
  );
}
