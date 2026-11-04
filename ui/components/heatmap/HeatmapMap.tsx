"use client";
import { useHeatmapMap } from "@/lib/useHeatmapMap";
import type { HeatmapPaletteId } from "@/lib/heatmapColors";
import type { components } from "@/lib/openapi";
import HeatmapMapControls from "./HeatmapMapControls";
export default function HeatmapMap({
  query,
  color,
  metadata,
}: {
  query: string;
  color: HeatmapPaletteId;
  metadata: components["schemas"]["HeatmapMetadata"];
}) {
  const { ref, error, fit, locate } = useHeatmapMap(query, color, metadata);
  return (
    <div className="relative">
      <div
        ref={ref}
        className="h-[70vh] min-h-96"
        role="img"
        aria-label="Your cycling heatmap"
      />
      <HeatmapMapControls fit={() => fit(metadata)} locate={locate} />
      {error && (
        <p
          role="alert"
          className="absolute bottom-3 left-3 rounded-box bg-base-100 p-3"
        >
          Map or location unavailable. Adjust the view or reload to retry.
        </p>
      )}
    </div>
  );
}
