import Link from "next/link";
import type { SegmentGroup } from "@/lib/activitySegments";
import EffortAchievement from "../segments/EffortAchievement";
export default function ActivitySegmentHeading({
  group,
  color,
}: {
  group: SegmentGroup;
  color: string;
}) {
  return (
    <div className="min-w-0 space-y-1">
      <div className="flex min-w-0 items-center gap-2">
        <span
          aria-hidden="true"
          className="status status-lg shrink-0 rounded-full bg-none shadow-none"
          style={{ backgroundColor: color }}
        />
        <Link
          className="link link-hover truncate font-semibold"
          href={`/segments/${group.segment_id}`}
        >
          {group.title}
        </Link>
      </div>
      <div className="flex flex-wrap items-center gap-2 text-xs text-base-content/60">
        <span>
          {group.effort_count} {group.effort_count === 1 ? "run" : "runs"}
        </span>
        <EffortAchievement rank={group.personal_rank} />
      </div>
    </div>
  );
}
