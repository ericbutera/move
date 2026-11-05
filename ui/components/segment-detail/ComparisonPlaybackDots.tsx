import { ReferenceDot } from "recharts";
import type { LiveRow } from "@/lib/segmentDetail";
export default function ComparisonPlaybackDots({
  rows,
  distance,
}: {
  rows: LiveRow[];
  distance: number;
}) {
  return (
    <>
      {rows
        .filter((row) => row.point)
        .map((row) => (
          <ReferenceDot
            key={row.effort.id}
            yAxisId="elapsed"
            x={row.point!.progress * distance}
            y={row.point!.elapsed_seconds}
            r={5.5}
            fill={row.color}
            stroke="white"
          />
        ))}
    </>
  );
}
