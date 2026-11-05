import { formatDateTime } from "@/lib/dateFormatting";
import type { ActivityDetails } from "@/lib/activityEdit";
import { formatDuration } from "@/lib/activityFormatting";

export default function ActivityRecordingFacts({
  activity,
}: {
  activity: ActivityDetails;
}) {
  const facts = [
    ["Elapsed time", formatDuration(activity.metrics.elapsed_seconds)],
    ...(activity.gear_name ? [["Gear", activity.gear_name]] : []),
    ...(activity.private_notes
      ? [["Private notes", activity.private_notes]]
      : []),
    ...(activity.metrics.timer_seconds != null
      ? [["Timer time", formatDuration(activity.metrics.timer_seconds)]]
      : []),
    [
      "Started",
      formatDateTime(activity.started_at, activity.utc_offset_seconds),
    ],
    ["Ended", formatDateTime(activity.ended_at, activity.utc_offset_seconds)],
  ];
  return (
    <dl className="grid min-w-0 content-start grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 border-t border-base-300 pt-3 text-sm md:border-l md:border-t-0 md:pl-6 md:pt-0">
      {facts.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="text-base-content/60">{label}</dt>
          <dd className="min-w-0 whitespace-pre-wrap break-words font-medium text-base-content">
            {value}
          </dd>
        </div>
      ))}
    </dl>
  );
}
