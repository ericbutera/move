import { CartesianGrid, ComposedChart, Tooltip, XAxis, YAxis } from "recharts";
import type { ReportData, ReportDefinition } from "@/lib/reports";
import { reportAxes, reportPlotData } from "@/lib/reportChart";
import type { UnitSystem } from "@/lib/activityFormatting";
import ResponsiveChart from "../ui/ResponsiveChart";
import ReportTooltip from "./ReportTooltip";
import { reportSeries } from "./reportSeries";
export type ReportChartProps = {
  data: ReportData;
  definition: ReportDefinition;
  units: UnitSystem;
};
export default function ReportPlot({
  data,
  definition,
  units,
  style,
}: ReportChartProps & { style: string }) {
  const { xAxis, yAxis } = reportAxes(data.interval, definition, units);
  const stacked =
    definition.metric !== "average_hr" && definition.metric !== "max_hr";
  return (
    <div
      className="h-80 min-w-0"
      role="img"
      aria-label={`${definition.title} by activity type and period`}
    >
      <ResponsiveChart minHeight={320}>
        <ComposedChart
          data={reportPlotData(data)}
          margin={{ top: 16, right: 16, bottom: 8, left: 16 }}
        >
          <CartesianGrid strokeDasharray="4 4" />
          <XAxis {...xAxis} />
          <YAxis {...yAxis} />
          <Tooltip
            content={<ReportTooltip definition={definition} units={units} />}
          />
          {reportSeries(data.sports, style, stacked)}
        </ComposedChart>
      </ResponsiveChart>
    </div>
  );
}
