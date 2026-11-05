"use client";
import { useSegmentBuilderMap } from "@/lib/useSegmentBuilderMap";
import type { BuilderPoint } from "@/lib/segmentBuilder";
import MapBasemapControls from "../ui/MapBasemapControls";
export default function SegmentBuilderMapCanvas({
  points,
  selected,
}: {
  points: BuilderPoint[];
  selected: BuilderPoint[];
}) {
  const { ref, error, retry, basemap, setBasemap } = useSegmentBuilderMap(
    points,
    selected,
  );
  return (
    <div className="relative overflow-hidden rounded-box border border-base-300 bg-base-200">
      <div className="absolute left-3 top-3 z-10 max-w-[calc(100%-4rem)]">
        <MapBasemapControls value={basemap} change={setBasemap} />
      </div>
      <div
        ref={ref}
        role="img"
        aria-label="Segment builder map"
        className="h-[28rem] w-full"
      />
      {error && (
        <p role="alert" className="absolute inset-x-0 bottom-0 bg-base-100 p-3">
          The map could not load.{" "}
          <button className="btn btn-sm" onClick={retry}>
            Retry map
          </button>
        </p>
      )}
    </div>
  );
}
