import Link from "next/link";
import {
  earnedRankLabel,
  overallRankLabel,
  personalRankTone,
} from "@/lib/segmentAchievements";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faMedal } from "@fortawesome/free-solid-svg-icons";
import type { components } from "@/lib/openapi";
export default function ActivityAchievementChip({
  achievement,
}: {
  achievement: components["schemas"]["AchievementHighlight"];
}) {
  return (
    <Link
      className={`inline-flex max-w-full items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium ${personalRankTone(achievement.overall_rank ?? achievement.personal_rank ?? null)}`}
      href={
        achievement.overall_rank
          ? `/segments/${achievement.segment_id}?sort=overall`
          : `/segments/${achievement.segment_id}?efforts=${achievement.effort_id}`
      }
      title={`Earned on this activity · ${achievement.segment_title}`}
    >
      <FontAwesomeIcon icon={faMedal} className="size-3" />
      <span>
        {achievement.overall_rank
          ? overallRankLabel(achievement.overall_rank)
          : earnedRankLabel(achievement.personal_rank ?? null)}
      </span>
      <span className="truncate">{achievement.segment_title}</span>
    </Link>
  );
}
