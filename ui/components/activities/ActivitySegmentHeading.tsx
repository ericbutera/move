import type { SegmentGroup } from "@/lib/activitySegments";
import EarnedEffortAward from "../segments/EarnedEffortAward";
import ActivitySegmentTitle from "./ActivitySegmentTitle";

export default function ActivitySegmentHeading({
  group,
  color,
}: {
  group: SegmentGroup;
  color: string;
}) {
  return (
    <div className="min-w-0 space-y-1">
      <ActivitySegmentTitle group={group} color={color} />
      <div className="flex flex-wrap items-center gap-2 text-xs text-base-content/60">
        <span>
          {group.effort_count} {group.effort_count === 1 ? "run" : "runs"}
        </span>
        <EarnedEffortAward
          award={group.award}
          rank={group.earned_personal_rank}
        />
      </div>
    </div>
  );
}
