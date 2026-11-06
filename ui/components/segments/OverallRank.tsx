import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faCrown, faTrophy } from "@fortawesome/free-solid-svg-icons";
import {
  overallRankLabel,
  personalRankTone,
  OVERALL_RANK_HELP,
} from "@/lib/segmentAchievements";

export default function OverallRank({
  rank,
  earned = false,
}: {
  rank?: number | null;
  earned?: boolean;
}) {
  const label = overallRankLabel(rank);
  if (!label) return null;
  return (
    <span
      className={`badge badge-xs gap-1 ${personalRankTone(rank ?? null)}`}
      title={
        earned
          ? "Overall rank earned on this activity; later leaderboard changes do not erase it."
          : OVERALL_RANK_HELP
      }
    >
      <FontAwesomeIcon
        icon={rank === 1 ? faCrown : faTrophy}
        className="size-3"
        aria-hidden="true"
      />
      {label}
    </span>
  );
}
