"use client";
import {
  CartesianGrid,
  Line,
  LineChart,
  Scatter,
  ScatterChart,
  Tooltip,
} from "recharts";
import ResponsiveChart from "../ui/ResponsiveChart";
import {
  progressPlotPoints,
  progressUsesPeriods,
  type ProgressPoint,
} from "@/lib/segmentProgress";
import {
  progressLine,
  progressScatter,
  progressTooltip,
} from "./progressChartOptions";
import { progressChartAxes } from "./progressChartAxes";
import ProgressPerformanceBackground from "./ProgressPerformanceBackground";
import ProgressPerformanceDot from "./ProgressPerformanceDot";
import ProgressTooltipContent from "./ProgressTooltipContent";
type Props = { points: ProgressPoint[]; range: string };
export default function SegmentProgressChart({ points, range }: Props) {
  const data = progressPlotPoints(points, range);
  const periods = progressUsesPeriods(range);
  const Chart = periods ? LineChart : ScatterChart;
  return (
    <div
      className="h-80 w-full min-w-0"
      role="img"
      aria-label={
        periods ? "Segment progress history" : "Segment effort scatterplot"
      }
    >
      <ResponsiveChart minHeight={320}>
        <Chart data={data} margin={{ top: 12, right: 24, bottom: 8, left: 8 }}>
          <CartesianGrid strokeDasharray="4 4" />
          {progressChartAxes(range)}
          <ProgressPerformanceBackground data={data} />
          <Tooltip {...progressTooltip} content={<ProgressTooltipContent />} />
          {periods ? (
            <Line
              data={data}
              {...progressLine}
              stroke="none"
              dot={<ProgressPerformanceDot />}
              activeDot={<ProgressPerformanceDot r={5} />}
            />
          ) : (
            <Scatter
              data={data}
              {...progressScatter}
              shape={<ProgressPerformanceDot />}
              activeShape={<ProgressPerformanceDot r={5} />}
            />
          )}
        </Chart>
      </ResponsiveChart>
    </div>
  );
}
