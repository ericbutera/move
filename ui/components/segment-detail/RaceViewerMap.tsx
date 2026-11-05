"use client";
import { useEffect, useMemo } from "react";
import type { Attempt, LiveRow, SegmentPoint } from "@/lib/segmentDetail";
import type { MapBasemap } from "@/lib/mapBasemap";
import { comparisonMapRows } from "@/lib/segmentProfile";
import { useRaceMap } from "@/lib/useRaceMap";
type Props = {
  points: SegmentPoint[];
  efforts: Attempt[];
  rows: LiveRow[];
  follow?: boolean;
  basemap?: MapBasemap;
  className?: string;
};
export default function RaceViewerMap({
  points,
  efforts,
  rows,
  follow = false,
  basemap = "default",
  className = "h-96",
}: Props) {
  const route = useMemo(() => ({ parts: [{ points }] }), [points]);
  const { ref, error, update } = useRaceMap(route, efforts, basemap);
  useEffect(() => {
    update(comparisonMapRows(rows, points), follow);
  }, [rows, follow, points, update]);
  return (
    <div className={"relative min-h-96 " + className}>
      <div
        ref={ref}
        style={{ position: "absolute", inset: 0 }}
        role="img"
        aria-label="Segment comparison map"
      />
      {error && (
        <p role="alert" className="absolute inset-x-0 top-12 bg-base-100 p-3">
          Map unavailable. Playback and rider progress remain available.
        </p>
      )}
      {points.length < 2 && (
        <p role="status" className="absolute inset-x-0 top-12 bg-base-100 p-3">
          Segment route is unavailable.
        </p>
      )}
    </div>
  );
}
