"use client";
import { useSegmentSplitMap } from "@/lib/useSegmentSplitMap";
import { type SplitControls } from "@/lib/segmentSplits";
import type { SegmentPoint } from "@/lib/segmentDetail";
import MapBasemapControls from "../ui/MapBasemapControls";
type Props = { points: SegmentPoint[]; count: number; controls: SplitControls };
export default function SegmentSplitMapCanvas({
  points,
  count,
  controls,
}: Props) {
  const { ref, error, retry, basemap, setBasemap } = useSegmentSplitMap(
    points,
    count,
    controls,
  );
  return (
    <div className="relative overflow-hidden rounded-box border border-base-300">
      <div className="absolute left-3 top-3 z-10 max-w-[calc(100%-4rem)]">
        <MapBasemapControls value={basemap} change={setBasemap} />
      </div>
      <div
        ref={ref}
        role="img"
        aria-label="Segment split sections map"
        className="h-96 w-full"
      />
      {error && (
        <p role="alert" className="absolute inset-x-0 bottom-0 bg-base-100 p-3">
          Map unavailable. Split results remain available.{" "}
          <button className="btn btn-sm" onClick={retry}>
            Retry map
          </button>
        </p>
      )}
    </div>
  );
}
