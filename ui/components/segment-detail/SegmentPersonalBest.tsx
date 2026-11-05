import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faMedal } from "@fortawesome/free-solid-svg-icons";
import { formatDuration } from "@/lib/activityFormatting";
import type { Segment } from "@/lib/segments";

export default function SegmentPersonalBest({
  statistics,
}: Pick<Segment, "statistics">) {
  return (
    <div className="min-w-[14rem] border border-base-300 bg-base-200 px-4 py-4">
      <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.16em] text-base-content/55">
        <FontAwesomeIcon
          icon={faMedal}
          className="h-3.5 w-3.5 text-primary"
          aria-hidden="true"
        />
        <span>Your PR {formatDuration(statistics?.best_seconds)}</span>
      </div>
      <div className="mt-2 font-semibold text-base-content">
        Your segment history
      </div>
      <div className="mt-1 text-sm text-base-content/65">
        {statistics
          ? `${statistics.timed_effort_count} timed efforts`
          : "Waiting for matched efforts"}
      </div>
    </div>
  );
}
