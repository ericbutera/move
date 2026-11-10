import type { ReportData, ReportDefinition } from "@/lib/reports";
import { TIME_LABELS } from "@/lib/reports";
import type { UnitSystem } from "@/lib/activityFormatting";
import ReportMetric from "./ReportMetric";
type Props = {
  data: ReportData;
  definition: ReportDefinition;
  units: UnitSystem;
};
const metrics = [
  { key: "distance", label: "Total distance" },
  { key: "average_distance", label: "Average distance per activity" },
  { key: "ascent", label: "Total ascent" },
  { key: "time", label: "Activity time" },
] as const;
export default function ReportOverviewMetrics({
  data,
  definition,
  units,
}: Props) {
  const totals = data.totals;
  if (definition.id !== "summary")
    return (
      <dl className="grid grid-cols-1 gap-y-1">
        {definition.metric !== "activities" && (
          <ReportMetric
            label={definition.title}
            metric={totals[definition.metric]}
            kind={definition.metric}
            total={totals.activities}
            units={units}
          />
        )}
      </dl>
    );
  return (
    <dl className="grid grid-cols-1 gap-x-6 gap-y-1 sm:grid-cols-2 xl:grid-cols-4">
      {metrics.map(({ key, label }) => (
        <ReportMetric
          key={key}
          label={
            key === "time"
              ? TIME_LABELS[data.time_basis as keyof typeof TIME_LABELS]
              : label
          }
          metric={totals[key]}
          kind={key}
          total={totals.activities}
          units={units}
        />
      ))}
    </dl>
  );
}
