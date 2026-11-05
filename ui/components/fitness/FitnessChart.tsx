"use client";

import {
  Bar,
  CartesianGrid,
  ComposedChart,
  Line,
  ReferenceLine,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { formatDateTime } from "@/lib/dateFormatting";
import ResponsiveChart from "../ui/ResponsiveChart";
import type { FitnessDay } from "@/lib/fitness";

type Props = {
  points: FitnessDay[];
  fitness: boolean;
  fatigue: boolean;
  form?: boolean;
};
const line = { dot: false, strokeWidth: 2, isAnimationActive: false };
const grid = {
  vertical: false,
  stroke: "var(--color-base-content)",
  strokeOpacity: 0.1,
};

function formLayers() {
  return (
    <>
      <ReferenceLine y={0} stroke="#64748b" strokeDasharray="4 4" />
      <Line {...line} dataKey="form" name="Form" stroke="#059669" />
    </>
  );
}

function loadLayers(props: Props) {
  return (
    <>
      <YAxis yAxisId="load" hide />
      <Bar
        dataKey="training_load"
        name="Training load"
        yAxisId="load"
        fill="#94a3b8"
        fillOpacity={0.35}
        isAnimationActive={false}
      />
      <Line
        {...line}
        dataKey="fitness"
        name="Fitness"
        hide={!props.fitness}
        stroke="#2563eb"
      />
      <Line
        {...line}
        dataKey="fatigue"
        name="Fatigue"
        hide={!props.fatigue}
        stroke="#7c3aed"
      />
    </>
  );
}

export default function FitnessChart(props: Props) {
  return (
    <div
      role="img"
      aria-label={props.form ? "Form history" : "Fitness and fatigue history"}
      className="h-72 w-full"
    >
      <ResponsiveChart minHeight={288}>
        <ComposedChart
          data={props.points}
          margin={{ top: 12, right: 12, bottom: 8, left: 0 }}
        >
          <CartesianGrid {...grid} />
          <XAxis
            dataKey="date"
            tickFormatter={(value) => formatDateTime(value)}
            minTickGap={36}
            tick={{ fontSize: 11 }}
          />
          <YAxis tick={{ fontSize: 11 }} includeHidden />
          <Tooltip
            labelFormatter={(value) => formatDateTime(String(value))}
            contentStyle={{
              background: "var(--color-base-100)",
              color: "var(--color-base-content)",
            }}
          />
          {props.form ? formLayers() : loadLayers(props)}
        </ComposedChart>
      </ResponsiveChart>
    </div>
  );
}
