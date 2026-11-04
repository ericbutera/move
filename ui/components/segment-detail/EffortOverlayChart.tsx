"use client";
import { Line, LineChart, Tooltip, XAxis, YAxis } from "recharts";
import ResponsiveChart from "../ui/ResponsiveChart";
import type { comparisonChartRows } from "@/lib/effortChart";
import { EFFORT_COLORS, type Attempt } from "@/lib/segmentDetail";
export default function EffortOverlayChart({
  rows,
  efforts,
}: {
  rows: ReturnType<typeof comparisonChartRows>;
  efforts: Attempt[];
}) {
  return (
    <div
      className="mt-4 h-72"
      role="img"
      aria-label="Effort signals aligned by segment progress"
    >
      <ResponsiveChart>
        <LineChart data={rows}>
          <XAxis dataKey="progress" unit="%" />
          <YAxis />
          <Tooltip />
          {efforts.map((effort, index) => (
            <Line
              key={effort.id}
              type="linear"
              dataKey={effort.id}
              name={effort.title}
              stroke={EFFORT_COLORS[index]}
              dot={false}
              connectNulls={false}
              isAnimationActive={false}
            />
          ))}
        </LineChart>
      </ResponsiveChart>
    </div>
  );
}
