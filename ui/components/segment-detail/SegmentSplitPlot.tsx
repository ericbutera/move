"use client";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import ResponsiveChart from "../ui/ResponsiveChart";
import {
  splitSeconds,
  splitChartSection,
  type SplitSection,
  type SplitControls,
} from "@/lib/segmentSplits";
type Props = { sections: SplitSection[]; controls: SplitControls };
const TOOLTIP_STYLE = {
  background: "var(--color-base-100)",
  color: "var(--color-base-content)",
};
const BAR = {
  dataKey: "available_seconds",
  name: "Time available",
  isAnimationActive: false,
};
function tooltipValue(value: unknown): [string, string] {
  return [
    splitSeconds(typeof value === "number" ? value : null),
    "Time available",
  ];
}
export default function SegmentSplitPlot({ sections, controls }: Props) {
  const events = {
    onMouseMove: (state: Parameters<typeof splitChartSection>[0]) =>
      controls.hover(splitChartSection(state)),
    onMouseLeave: () => controls.hover(null),
    onClick: (state: Parameters<typeof splitChartSection>[0]) =>
      controls.select(splitChartSection(state) ?? controls.active),
  };
  return (
    <ResponsiveChart minHeight={288}>
      <BarChart data={sections} {...events}>
        <CartesianGrid strokeDasharray="4 4" />
        <XAxis dataKey="number" tickFormatter={(value) => "S" + value} />
        <YAxis tickFormatter={splitSeconds} />
        <Tooltip
          formatter={tooltipValue}
          labelFormatter={(label) => "Section " + label}
          contentStyle={TOOLTIP_STYLE}
        />
        <Bar {...BAR}>
          {sections.map((section) => (
            <Cell
              key={section.number}
              fill={section.number === controls.active ? "#f97316" : "#2563eb"}
            />
          ))}
        </Bar>
      </BarChart>
    </ResponsiveChart>
  );
}
