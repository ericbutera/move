import type { ActivitySummary } from "@/lib/activitySummary";
import { measurementRows } from "@/lib/activityPresentation";

export default function ActivityMeasurements({
  metrics,
}: {
  metrics: ActivitySummary["metrics"];
}) {
  return (
    <div className="min-w-0 overflow-x-auto">
      <table className="table table-sm" aria-label="Activity measurements">
        <thead>
          <tr>
            <th scope="col">
              <span className="sr-only">Metric</span>
            </th>
            <th scope="col">Avg</th>
            <th scope="col">Max</th>
          </tr>
        </thead>
        <tbody>
          {measurementRows(metrics).map(({ label, average, maximum }) => (
            <tr key={label}>
              <th scope="row" className="font-medium text-base-content">
                {label}
              </th>
              <td className="tabular-nums">{average}</td>
              <td className="tabular-nums">{maximum}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
