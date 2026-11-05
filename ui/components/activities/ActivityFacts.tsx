import { formatDateTime } from "@/lib/dateFormatting";
import {
  sportLabel,
  metric,
  type ActivitySummary,
} from "@/lib/activitySummary";

export default function ActivityFacts({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const facts = [
    [
      "Recorded start",
      formatDateTime(activity.started_at, activity.utc_offset_seconds),
    ],
    [
      "Recorded end",
      formatDateTime(activity.ended_at, activity.utc_offset_seconds),
    ],
    ["Place", activity.location_name || "Place unavailable"],
    ["Activity", sportLabel(activity.sport)],
    ["Distance", metric(activity.metrics.distance_m, "m")],
    ["Elapsed time", metric(activity.metrics.elapsed_seconds, "s")],
    ["Timer time", metric(activity.metrics.timer_seconds, "s")],
    ["Moving time", metric(activity.metrics.moving_seconds, "s")],
    ["Elevation gain", metric(activity.metrics.ascent_m, "m")],
  ];
  return (
    <dl className="grid grid-cols-2 gap-3 rounded-box bg-base-100 p-6">
      {facts.map(([label, value]) => (
        <div key={label}>
          <dt className="text-sm opacity-70">{label}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  );
}
