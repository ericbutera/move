import { formatDateTime } from "@/lib/dateFormatting";
import type { LiveRow } from "@/lib/segmentDetail";
import EffortTelemetry from "./EffortTelemetry";
export default function ComparisonAthleteName({
  row,
  rider,
}: {
  row: LiveRow;
  rider: string;
}) {
  return (
    <details className="dropdown">
      <summary className="cursor-pointer list-none">
        <span className="block truncate font-semibold">{rider}</span>
        <span className="text-xs text-base-content/60">
          {formatDateTime(row.effort.started_at)}
        </span>
      </summary>
      <div className="dropdown-content z-20 w-60 rounded-box border border-base-300 bg-base-100 p-3 shadow-xl">
        <p className="mb-2 font-semibold">{row.effort.title}</p>
        <EffortTelemetry point={row.telemetry} />
      </div>
    </details>
  );
}
