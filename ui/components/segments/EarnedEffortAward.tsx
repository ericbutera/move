import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faMedal, faTrophy } from "@fortawesome/free-solid-svg-icons";
import {
  earnedAwardLabel,
  earnedPersonalRank,
  personalRankTone,
} from "@/lib/segmentAchievements";
type Props = { award?: string | null; rank?: number | null };
export default function EarnedEffortAward({ award, rank }: Props) {
  const saved = earnedPersonalRank(award, rank);
  const label = earnedAwardLabel(award, rank);
  if (!label) return null;
  return (
    <span
      className={`badge badge-xs gap-1 ${personalRankTone(saved)}`}
      title="Earned on this effort"
    >
      <FontAwesomeIcon
        icon={saved != null && saved > 3 ? faTrophy : faMedal}
        className="size-3"
        aria-hidden="true"
      />
      {label}
    </span>
  );
}
