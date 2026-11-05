"use client";
import { useMemo } from "react";
import { profileChartRows } from "@/lib/segmentProfile";
import type { Attempt, LiveRow, SegmentPoint } from "@/lib/segmentDetail";
import ComparisonProfilePlot from "./ComparisonProfilePlot";
type Props = { points: SegmentPoint[]; efforts: Attempt[]; rows: LiveRow[] };
export default function SegmentComparisonChart({
  points,
  efforts,
  rows,
}: Props) {
  const data = useMemo(
    () => profileChartRows(points, efforts),
    [points, efforts],
  );
  return (
    <div
      className="h-72 border-t border-base-300 bg-base-100/95 p-3"
      role="img"
      aria-label="Segment elevation and attempt times by distance"
    >
      <ComparisonProfilePlot
        data={data}
        points={points}
        efforts={efforts}
        rows={rows}
      />
    </div>
  );
}
