"use client";

import ActivityMeasurements from "./ActivityMeasurements";
import {
  formatDistance,
  formatDuration,
  formatHeartRate,
} from "@/lib/activityFormatting";
import { sportLabel } from "@/lib/activitySummary";
import { useUnitSystem } from "@/lib/unitPreferences";
import type { ActivitySession } from "@/lib/activityAnalysis";

export default function ActivitySessionRow({
  session,
}: {
  session: ActivitySession;
}) {
  const units = useUnitSystem();
  const metrics = session.metrics;
  return (
    <tr>
      <th scope="row">
        <details>
          <summary className="cursor-pointer">
            Session {session.session_index + 1}
          </summary>
          <div className="min-w-64 py-2 font-normal">
            <p>Elapsed: {formatDuration(metrics.elapsed_seconds)}</p>
            <ActivityMeasurements metrics={metrics} />
            {session.bounds_conflict && (
              <p className="text-xs text-base-content/60">
                Some observations fall outside the recorded session interval.
              </p>
            )}
          </div>
        </details>
      </th>
      <td>{sportLabel(session.sport)}</td>
      <td className="whitespace-nowrap tabular-nums">
        {formatDuration(metrics.timer_seconds)}
      </td>
      <td className="whitespace-nowrap tabular-nums">
        {formatDistance(metrics.distance_m, units)}
      </td>
      <td className="whitespace-nowrap tabular-nums">
        {formatHeartRate(metrics.average_heart_rate_bpm)}
      </td>
    </tr>
  );
}
