import { CartesianGrid, XAxis, YAxis } from "recharts";
import {
  formatDistance,
  formatDuration,
  formatElevation,
} from "@/lib/activityFormatting";
import { useUnitSystem } from "@/lib/unitPreferences";
const AXIS_STYLE = {
  axisLine: false,
  tickLine: false,
  tick: { fill: "var(--color-base-content)", fontSize: 10 },
};
export default function ComparisonProfileAxes({
  distance,
}: {
  distance: number;
}) {
  const units = useUnitSystem();
  return (
    <>
      <CartesianGrid
        vertical={false}
        stroke="currentColor"
        strokeOpacity={0.12}
      />
      <XAxis
        {...AXIS_STYLE}
        type="number"
        dataKey="distance"
        domain={[0, distance]}
        tickFormatter={(value) => formatDistance(value, units)}
      />
      <YAxis
        {...AXIS_STYLE}
        yAxisId="elevation"
        width={68}
        tickFormatter={(value) => formatElevation(value, units)}
      />
      <YAxis
        {...AXIS_STYLE}
        yAxisId="elapsed"
        orientation="right"
        width={72}
        tickFormatter={formatDuration}
      />
    </>
  );
}
