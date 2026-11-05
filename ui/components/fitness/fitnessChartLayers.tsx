import {
  Bar,
  Line,
  ReferenceArea,
  ReferenceLine,
  XAxis,
  YAxis,
} from "recharts";
import { formatDateTime } from "@/lib/dateFormatting";
import { fitnessNumber, type FitnessDay } from "@/lib/fitness";
import {
  FITNESS_COLORS,
  fitnessFormBands,
  fitnessMetricRange,
} from "@/lib/fitnessPresentation";
const line = {
  type: "monotone" as const,
  dot: false,
  strokeWidth: 3,
  isAnimationActive: false,
};
const tick = { fill: "var(--color-base-content)", fontSize: 10 };
export function fitnessAxes(domain?: [number, number]) {
  return (
    <>
      <XAxis
        dataKey="date"
        tickFormatter={(value) => formatDateTime(value)}
        minTickGap={28}
        tick={tick}
        axisLine={false}
        tickLine={false}
        includeHidden
      />
      <YAxis
        tick={tick}
        axisLine={false}
        tickLine={false}
        width={54}
        includeHidden
        domain={domain}
      />
    </>
  );
}
function maximumFitness(points: FitnessDay[]) {
  const { max } = fitnessMetricRange(points, "fitness");
  if (max == null) return null;
  return (
    <ReferenceLine
      y={max}
      stroke={FITNESS_COLORS.fitness}
      strokeDasharray="5 5"
      strokeOpacity={0.7}
      label={{
        value: "Max fitness " + fitnessNumber(max),
        position: "insideTopRight",
        fill: FITNESS_COLORS.fitness,
        fontSize: 12,
      }}
    />
  );
}
export function formLayers(points: FitnessDay[]) {
  return (
    <>
      {fitnessFormBands(points).map((zone) => (
        <ReferenceArea
          key={zone.label}
          y1={zone.start}
          y2={zone.end}
          fill={zone.color}
          fillOpacity={0.08}
        />
      ))}
      <ReferenceLine y={0} stroke="#64748b" strokeDasharray="4 4" />
      <Line {...line} dataKey="form" name="Form" stroke={FITNESS_COLORS.form} />
    </>
  );
}
export function loadLayers(
  points: FitnessDay[],
  visible: { fitness: boolean; fatigue: boolean },
) {
  return (
    <>
      <YAxis yAxisId="load" hide />
      {visible.fitness && maximumFitness(points)}
      <Bar
        dataKey="training_load"
        name="Training load"
        yAxisId="load"
        fill={FITNESS_COLORS.training_load}
        fillOpacity={0.35}
        barSize={10}
        radius={[4, 4, 0, 0]}
        isAnimationActive={false}
      />
      <Line
        {...line}
        dataKey="fitness"
        name="Fitness"
        hide={!visible.fitness}
        stroke={FITNESS_COLORS.fitness}
      />
      <Line
        {...line}
        dataKey="fatigue"
        name="Fatigue"
        hide={!visible.fatigue}
        stroke={FITNESS_COLORS.fatigue}
      />
    </>
  );
}
