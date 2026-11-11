import type { TooltipContentProps } from "recharts";
import type { ReportDefinition } from "@/lib/reports";
import type { UnitSystem } from "@/lib/activityFormatting";
import { reportValue } from "@/lib/reportFormatting";
import { sortReportTooltip } from "@/lib/reportTooltip";
type Props = Partial<TooltipContentProps<number, string>> & {
  definition: ReportDefinition;
  units: UnitSystem;
};
export default function ReportTooltip({
  active,
  payload,
  label,
  definition,
  units,
}: Props) {
  if (!active || !payload?.length) return null;
  return (
    <div className="rounded-box border border-base-300 bg-base-100 p-3 text-sm shadow-lg">
      <p className="font-semibold">{label}</p>
      {sortReportTooltip(payload).map((item) => (
        <p key={String(item.dataKey)}>
          {item.name}:{" "}
          {reportValue(
            typeof item.value === "number" ? item.value : null,
            definition.metric,
            units,
          )}{" "}
          <span className="text-base-content/70">
            ({item.payload.known[String(item.dataKey)]} of{" "}
            {item.payload.activities[String(item.dataKey)]} activities with
            data)
          </span>
        </p>
      ))}
    </div>
  );
}
