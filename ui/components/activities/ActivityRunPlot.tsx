"use client";
import {
  CartesianGrid,
  Line,
  LineChart,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import type { RunRow } from "@/lib/activitySegments";
import { elapsedAxisLabel } from "@/lib/activitySignals";
import ResponsiveChart from "../ui/ResponsiveChart";
import ActivityRunTooltip from "./ActivityRunTooltip";
const axis = {
  axisLine: false,
  tickLine: false,
  tick: { fill: "var(--color-base-content)", fontSize: 10 },
};
const horizontal = {
  ...axis,
  dataKey: "run",
  tickFormatter: (run: number) => `Run ${run}`,
};
const vertical = {
  ...axis,
  domain: ["auto", "auto"],
  tickFormatter: elapsedAxisLabel,
  width: 48,
};
const grid = {
  vertical: false,
  stroke: "var(--color-base-content)",
  strokeOpacity: 0.1,
};
const line = {
  dataKey: "seconds",
  strokeWidth: 2,
  dot: { r: 4 },
  connectNulls: false,
  isAnimationActive: false,
};
export default function ActivityRunPlot({
  rows,
  color,
}: {
  rows: RunRow[];
  color: string;
}) {
  return (
    <div className="h-52 min-w-0" role="img" aria-label="Segment run times">
      <ResponsiveChart minWidth={0}>
        <LineChart
          data={rows}
          margin={{ top: 12, right: 12, bottom: 8, left: 0 }}
        >
          <CartesianGrid {...grid} />
          <XAxis {...horizontal} />
          <YAxis {...vertical} />
          <Tooltip content={<ActivityRunTooltip />} />
          <Line {...line} stroke={color} />
        </LineChart>
      </ResponsiveChart>
    </div>
  );
}
