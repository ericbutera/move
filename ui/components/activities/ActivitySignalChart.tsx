"use client";

import {
  Area,
  CartesianGrid,
  ComposedChart,
  Line,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import ResponsiveChart from "../ui/ResponsiveChart";
import ActivitySignalTooltip from "./ActivitySignalTooltip";
import {
  elapsedAxisLabel,
  signalLineStyle,
  signalRows,
  type SignalSeries,
} from "@/lib/activitySignals";
import type { ChartPoint } from "@/lib/activityAnalysis";

const axis = {
  axisLine: false,
  tickLine: false,
  type: "number" as const,
  dataKey: "elapsedSeconds",
  domain: [0, "dataMax"] as const,
  includeHidden: true,
  tick: { fill: "var(--color-base-content)", fontSize: 10 },
  tickFormatter: elapsedAxisLabel,
};
const layout = { margin: { top: 8, right: 8, bottom: 8, left: 0 } };
const grid = {
  vertical: false,
  stroke: "var(--color-base-content)",
  strokeOpacity: 0.1,
};
type Props = { points: ChartPoint[]; series: SignalSeries[] };

export default function ActivitySignalChart(props: Props) {
  return (
    <div
      role="img"
      aria-label="Activity signals chart"
      className="mt-5 overflow-hidden rounded-box border border-base-300 bg-base-200 p-3"
    >
      <div className="h-[208px] w-full">
        <ResponsiveChart>
          <ComposedChart data={signalRows(props.points)} {...layout}>
            <CartesianGrid {...grid} />
            <XAxis {...axis} />
            {props.series.map((series) => (
              <YAxis
                key={series.key}
                hide
                yAxisId={series.key}
                domain={["dataMin", "dataMax"]}
              />
            ))}
            <Tooltip content={<ActivitySignalTooltip />} />
            {props.series.map((series) => {
              const Layer = series.key === "elevation" ? Area : Line;
              return (
                <Layer
                  key={series.key}
                  name={series.label}
                  {...signalLineStyle(series)}
                />
              );
            })}
          </ComposedChart>
        </ResponsiveChart>
      </div>
    </div>
  );
}
