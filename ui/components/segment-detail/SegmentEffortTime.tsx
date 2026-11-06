import Link from "next/link";
import { formatDuration } from "@/lib/activityFormatting";
import type { Attempt } from "@/lib/segmentDetail";
import EffortAchievement from "../segments/EffortAchievement";

export default function SegmentEffortTime({ effort }: { effort: Attempt }) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Link
        href={`/activities/${effort.activity_id}`}
        className="transition hover:text-primary"
        title={effort.title}
      >
        {formatDuration(effort.duration_seconds)}
      </Link>
      <EffortAchievement
        rank={effort.rank}
        award={effort.award}
        earnedRank={effort.earned_personal_rank}
      />
    </div>
  );
}
