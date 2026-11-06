import type { SegmentGroup } from "@/lib/activitySegments";
import { formatDuration } from "@/lib/activityFormatting";
export default function ActivitySegmentFacts({
  group,
}: {
  group: SegmentGroup;
}) {
  return (
    <div className="flex flex-wrap gap-2 text-xs">
      <span className="badge badge-ghost">
        Best {formatDuration(group.best_duration_seconds)}
      </span>
      {group.personal_rank != null && (
        <span className="badge badge-ghost">
          Current personal #{group.personal_rank}
        </span>
      )}
      {group.peak_heart_rate_bpm != null && (
        <span className="badge badge-ghost">
          Peak HR {group.peak_heart_rate_bpm} bpm
        </span>
      )}
      {group.trend && (
        <span className="badge badge-ghost capitalize">{group.trend}</span>
      )}
    </div>
  );
}
