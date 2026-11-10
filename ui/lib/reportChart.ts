import type { ReportData, ReportDefinition } from "./reports";
import { reportValue } from "./reportFormatting";
import type { UnitSystem } from "./activityFormatting";
export function reportPlotData(data: ReportData) {
  return data.points.map((point) => ({
    period: point.period,
    known: point.known,
    activities: point.activities,
    ...point.values,
  }));
}
export function reportAxes(
  interval: string,
  definition: ReportDefinition,
  units: UnitSystem,
) {
  return {
    xAxis: {
      dataKey: "period",
      minTickGap: 35,
      tickFormatter: (value: string) =>
        value.slice(0, interval === "year" ? 4 : 10),
    },
    yAxis: {
      width: 95,
      tickFormatter: (value: number) =>
        reportValue(value, definition.metric, units),
    },
  };
}
