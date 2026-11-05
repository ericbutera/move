"use client";
import HeatmapStatus from "./HeatmapStatus";
import HeatmapMap from "./HeatmapMap";
import HeatmapToolbar, { type HeatmapControls } from "./HeatmapToolbar";
export default function HeatmapResults({ state, palette }: HeatmapControls) {
  const metadata = state.query.data;
  return (
    <>
      {metadata ? (
        <HeatmapMap state={state} palette={palette} metadata={metadata} />
      ) : (
        <HeatmapToolbar state={state} palette={palette} />
      )}
      <HeatmapStatus state={state} />
    </>
  );
}
