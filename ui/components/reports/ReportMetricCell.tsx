import type { ReportMetric, ReportDefinition } from "@/lib/reports";
import { coverage, reportValue } from "@/lib/reportFormatting";
import type { UnitSystem } from "@/lib/activityFormatting";
import InfoTooltip from "../ui/InfoTooltip";
type Props = {
  metric: ReportMetric;
  kind: ReportDefinition["metric"] | "average_distance";
  units: UnitSystem;
  total: number;
};
export default function ReportMetricCell({
  metric,
  kind,
  units,
  total,
}: Props) {
  return (
    <span className="inline-flex items-center gap-1 whitespace-nowrap tabular-nums">
      {reportValue(metric.value, kind, units)}
      {metric.known < total && (
        <InfoTooltip
          label="Metric data coverage"
          tip={coverage(metric, total)}
          icon="help"
        />
      )}
    </span>
  );
}
