import Link from "next/link";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faMedal } from "@fortawesome/free-solid-svg-icons";
import type { components } from "@/lib/openapi";
export default function ActivityAchievementChip({
  achievement,
}: {
  achievement: components["schemas"]["AchievementHighlight"];
}) {
  const labels = {
    first: "First effort",
    "personal-best": "PR",
    "matched-best": "Matched PR",
  };
  return (
    <Link
      className="inline-flex max-w-full items-center gap-1.5 rounded-full border border-primary/40 bg-primary/10 px-3 py-1 text-xs font-medium"
      href={`/segments/${achievement.segment_id}?efforts=${achievement.effort_id}`}
      title={achievement.segment_title}
    >
      <FontAwesomeIcon icon={faMedal} className="size-3" />
      <span>{labels[achievement.kind]}</span>
      <span className="truncate">{achievement.segment_title}</span>
    </Link>
  );
}
