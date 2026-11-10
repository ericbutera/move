import type { UnitSystem } from "@/lib/activityFormatting";
import type { ReportData, ReportDefinition } from "@/lib/reports";
import InfoTooltip from "../ui/InfoTooltip";
import ReportOverviewMetrics from "./ReportOverviewMetrics";
type Props = {
  data: ReportData;
  definition: ReportDefinition;
  units: UnitSystem;
};
export default function ReportOverview(props: Props) {
  const help = `Dates use ${props.data.timezone}. Missing values appear as -- and are excluded from totals and averages. Zero means a saved zero or an empty period. ${props.data.undated} undated activities excluded from this report. Use each metric's help icon for its data coverage.`;
  return (
    <div className="space-y-3">
      <div className="flex items-center gap-1 text-sm text-base-content/60">
        {props.data.totals.activities.toLocaleString()} activities
        <InfoTooltip label="Report data details" tip={help} icon="help" />
      </div>
      <ReportOverviewMetrics {...props} />
    </div>
  );
}
