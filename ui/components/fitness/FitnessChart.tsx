"use client";
import { CartesianGrid, ComposedChart, Tooltip } from "recharts";
import ResponsiveChart from "../ui/ResponsiveChart";
import type { FitnessDay } from "@/lib/fitness";
import { fitnessFormDomain } from "@/lib/fitnessPresentation";
import { fitnessAxes, formLayers, loadLayers } from "./fitnessChartLayers";
import FitnessTooltip from "./FitnessTooltip";
type Props = {
  points: FitnessDay[];
  fitness: boolean;
  fatigue: boolean;
  form?: boolean;
};
const FITNESS_CHART_HEIGHT = 360,
  FORM_CHART_HEIGHT = 220;
const grid = {
  vertical: false,
  stroke: "var(--color-base-content)",
  strokeOpacity: 0.1,
};
export default function FitnessChart(props: Props) {
  const height = props.form ? FORM_CHART_HEIGHT : FITNESS_CHART_HEIGHT;
  return (
    <div
      role="img"
      aria-label={props.form ? "Form history" : "Fitness and fatigue history"}
      className="w-full"
      style={{ height }}
    >
      <ResponsiveChart minHeight={height}>
        <ComposedChart
          data={props.points}
          margin={{ top: 8, right: 12, bottom: 12, left: 0 }}
        >
          <CartesianGrid {...grid} />
          {fitnessAxes(
            props.form ? fitnessFormDomain(props.points) : undefined,
          )}
          <Tooltip content={<FitnessTooltip form={props.form} />} />
          {props.form
            ? formLayers(props.points)
            : loadLayers(props.points, props)}
        </ComposedChart>
      </ResponsiveChart>
    </div>
  );
}
