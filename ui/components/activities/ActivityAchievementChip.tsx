import Link from "next/link";
import { personalRankLabel, personalRankTone } from "@/lib/segmentAchievements";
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
      className={`inline-flex max-w-full items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium ${personalRankTone(achievement.personal_rank)}`}
      href={`/segments/${achievement.segment_id}?efforts=${achievement.effort_id}`}
      title={`Current rank in your segment history · ${achievement.segment_title}`}
    >
      <FontAwesomeIcon icon={faMedal} className="size-3" />
      <span>{personalRankLabel(achievement.personal_rank)}</span>
      <span className="truncate">{achievement.segment_title}</span>
    </Link>
  );
}
