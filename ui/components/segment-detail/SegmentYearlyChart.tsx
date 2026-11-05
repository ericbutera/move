"use client";
import type { ComponentProps } from "react";
import {
  CartesianGrid,
  Line,
  LineChart,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import ResponsiveChart from "../ui/ResponsiveChart";
import { formatDuration } from "@/lib/activityFormatting";
import type { YearlyBest } from "@/lib/segmentYearly";
const yearlyAxis: ComponentProps<typeof YAxis> = {
  width: 80,
  tickFormatter: formatDuration,
  domain: ["auto", "auto"],
};
export default function SegmentYearlyChart({ years }: { years: YearlyBest[] }) {
  return (
    <div
      className="h-80 w-full"
      role="img"
      aria-label="Yearly best time history"
    >
      <ResponsiveChart minHeight={320}>
        <LineChart
          data={years.slice().reverse()}
          margin={{ top: 12, right: 24, bottom: 8, left: 8 }}
        >
          <CartesianGrid strokeDasharray="4 4" />
          <XAxis dataKey="year" />
          <YAxis {...yearlyAxis} />
          <Tooltip
            formatter={(value) => [
              formatDuration(typeof value === "number" ? value : null),
              "Best time",
            ]}
            contentStyle={{
              background: "var(--color-base-100)",
              color: "var(--color-base-content)",
            }}
          />
          <Line
            dataKey="duration_seconds"
            name="Best time"
            stroke="#2563eb"
            strokeWidth={3}
            dot={{ r: 4 }}
            isAnimationActive={false}
          />
        </LineChart>
      </ResponsiveChart>
    </div>
  );
}
