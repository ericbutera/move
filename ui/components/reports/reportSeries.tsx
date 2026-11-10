import { Bar, Line } from "recharts";
import { REPORT_COLORS } from "@/lib/reports";
import { sportLabel } from "@/lib/activitySummary";
export function reportSeries(
  sports: string[],
  style: string,
  stacked: boolean,
) {
  return sports.map((sport, index) => {
    const common = {
      dataKey: sport,
      name: sportLabel(sport),
      isAnimationActive: false,
    };
    const color = REPORT_COLORS[index % REPORT_COLORS.length];
    if (style === "bar")
      return (
        <Bar
          key={sport}
          {...common}
          fill={color}
          stackId={stacked ? "activities" : undefined}
        />
      );
    return (
      <Line
        key={sport}
        {...common}
        stroke={color}
        strokeWidth={2}
        connectNulls={false}
      />
    );
  });
}
