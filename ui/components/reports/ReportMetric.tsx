import type { ReportMetric as Metric, ReportDefinition } from "@/lib/reports";
import { coverage, reportValue } from "@/lib/reportFormatting";
import type { UnitSystem } from "@/lib/activityFormatting";
import InfoTooltip from "../ui/InfoTooltip";
type Props = {
  label: string;
  metric: Metric;
  kind: ReportDefinition["metric"] | "average_distance";
  total: number;
  units: UnitSystem;
};
export default function ReportMetric(props: Props) {
  return (
    <div className="row-span-2 grid min-w-0 grid-rows-subgrid gap-y-1">
      <dt className="flex items-start gap-1 text-sm text-base-content/60">
        {props.label}
        <InfoTooltip
          label={`${props.label} data coverage`}
          tip={coverage(props.metric, props.total)}
          icon="help"
        />
      </dt>
      <dd className="whitespace-nowrap text-xl font-semibold tabular-nums">
        {reportValue(props.metric.value, props.kind, props.units)}
      </dd>
    </div>
  );
}
