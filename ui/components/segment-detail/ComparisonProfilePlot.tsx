"use client";
import { Area, ComposedChart, Tooltip } from "recharts";
import type { Attempt, LiveRow, SegmentPoint } from "@/lib/segmentDetail";
import type { profileChartRows } from "@/lib/segmentProfile";
import ResponsiveChart from "../ui/ResponsiveChart";
import ComparisonChartTooltip from "./ComparisonChartTooltip";
import ComparisonProfileAxes from "./ComparisonProfileAxes";
import ComparisonEffortLines from "./ComparisonEffortLines";
import ComparisonPlaybackDots from "./ComparisonPlaybackDots";
type Props = {
  data: ReturnType<typeof profileChartRows>;
  points: SegmentPoint[];
  efforts: Attempt[];
  rows: LiveRow[];
};
const ELEVATION_AREA = {
  yAxisId: "elevation",
  dataKey: "elevation",
  stroke: "#9ca3af",
  fill: "#d1d5db",
  fillOpacity: 0.45,
  connectNulls: false,
  isAnimationActive: false,
};
export default function ComparisonProfilePlot({
  data,
  points,
  efforts,
  rows,
}: Props) {
  const distance = points.at(-1)?.distance_meters ?? 0;
  return (
    <ResponsiveChart minWidth={0}>
      <ComposedChart
        data={data}
        margin={{ top: 12, right: 12, bottom: 4, left: 8 }}
      >
        <ComparisonProfileAxes distance={distance} />
        <Tooltip
          content={<ComparisonChartTooltip points={points} efforts={efforts} />}
        />
        <Area type="linear" {...ELEVATION_AREA} />
        <ComparisonEffortLines efforts={efforts} />
        <ComparisonPlaybackDots rows={rows} distance={distance} />
      </ComposedChart>
    </ResponsiveChart>
  );
}
