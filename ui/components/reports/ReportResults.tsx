import type { ReportData, ReportDefinition } from "@/lib/reports";
import type { UnitSystem } from "@/lib/activityFormatting";
import ReportOverview from "./ReportOverview";
import ReportChart from "./ReportChart";
import ReportSummary from "./ReportSummary";
import ReportGrid from "./ReportGrid";
type Props = {
  data: ReportData;
  definition: ReportDefinition;
  units: UnitSystem;
  onPageChange: (page: number) => void;
};
export default function ReportResults(props: Props) {
  return (
    <div className="space-y-6">
      <ReportOverview {...props} />
      {props.data.totals.activities === 0 && (
        <p>No activities match these filters.</p>
      )}
      {props.data.points.length > 0 && <ReportChart {...props} />}
      {props.definition.id === "summary" ? (
        <ReportSummary {...props} />
      ) : (
        <ReportGrid {...props} />
      )}
    </div>
  );
}
