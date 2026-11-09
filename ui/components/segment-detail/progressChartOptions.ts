import { createElement, type ComponentProps } from "react";
import type { YAxis } from "recharts";
import { formatDuration } from "@/lib/activityFormatting";
import type { ProgressPoint } from "@/lib/segmentProgress";
import SegmentProgressTooltipLabel from "./SegmentProgressTooltipLabel";
export const progressTimeAxis: ComponentProps<typeof YAxis> = {
  width: 80,
  tickFormatter: formatDuration,
  domain: ["auto", "auto"],
};
export const progressLine = {
  dataKey: "duration_seconds",
  name: "Time",
  stroke: "#2563eb",
  strokeWidth: 3,
  dot: { r: 3 },
  isAnimationActive: false,
};
export const progressScatter = {
  dataKey: "duration_seconds",
  name: "Time",
  fill: progressLine.stroke,
  fillOpacity: 0.8,
  line: false,
  isAnimationActive: false,
};
export const progressTooltip = {
  formatter: (value: unknown, name: unknown): [string, string] | null =>
    name === "Date"
      ? null
      : [formatDuration(typeof value === "number" ? value : null), "Time"],
  labelFormatter: (
    _value: unknown,
    entries: readonly { payload?: ProgressPoint }[],
  ) => {
    const point = entries[0]?.payload;
    return point ? createElement(SegmentProgressTooltipLabel, { point }) : null;
  },
  contentStyle: {
    background: "var(--color-base-100)",
    color: "var(--color-base-content)",
  },
};
