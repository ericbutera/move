"use client";
import type { useHeatmapFilters } from "@/lib/useHeatmapFilters";
import type { HeatmapPaletteId } from "@/lib/heatmapColors";
import HeatmapReadError from "./HeatmapReadError";
import HeatmapMap from "./HeatmapMap";
export default function HeatmapResults({
  state,
  color,
}: {
  state: ReturnType<typeof useHeatmapFilters>;
  color: HeatmapPaletteId;
}) {
  if (state.query.isPending) return <p role="status">Loading your routes…</p>;
  const retry = () => {
    void state.query.refetch();
  };
  if (!state.query.data) return <HeatmapReadError retry={retry} />;
  return (
    <>
      {state.query.isError && <HeatmapReadError retry={retry} />}
      <p role="status">
        {state.query.data.count} rides · {state.query.data.pending} preparing
      </p>
      {state.query.data.count === 0 && state.query.data.pending === 0 && (
        <p>No eligible rides match these filters.</p>
      )}
      <HeatmapMap
        query={state.tileQuery}
        color={color}
        metadata={state.query.data}
        refreshedAt={state.query.dataUpdatedAt}
      />
    </>
  );
}
