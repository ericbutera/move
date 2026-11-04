import { formatDuration } from "@/lib/activityFormatting";
import type { components } from "@/lib/openapi";

type Props = { statistics?: components["schemas"]["Statistics"] | null };

export default function SegmentStatistics({ statistics }: Props) {
  if (!statistics) return <p className="text-sm">Not calculated yet.</p>;
  return (
    <div className="text-sm">
      <p>
        {statistics.effort_count} attempts · {statistics.timed_effort_count}{" "}
        timed
      </p>
      <p>Personal best: {formatDuration(statistics.best_seconds)}</p>
      <p className="text-xs text-base-content/60">
        Last calculated{" "}
        <time dateTime={statistics.calculated_at}>
          {new Date(statistics.calculated_at).toLocaleString()}
        </time>
        . Results update after imports finish.
      </p>
    </div>
  );
}
