import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faMedal, faTrophy } from "@fortawesome/free-solid-svg-icons";
import {
  personalRankLabel,
  personalRankTone,
  CURRENT_PERSONAL_RANK_HELP,
} from "@/lib/segmentAchievements";

export default function CurrentPersonalRank({ rank }: { rank: number | null }) {
  const label = personalRankLabel(rank);
  if (!label || rank == null) return null;
  return (
    <span
      className={`badge badge-xs gap-1 ${personalRankTone(rank)}`}
      title={CURRENT_PERSONAL_RANK_HELP}
    >
      <FontAwesomeIcon
        icon={rank <= 3 ? faMedal : faTrophy}
        className="size-3"
        aria-hidden="true"
      />
      {label}
    </span>
  );
}
