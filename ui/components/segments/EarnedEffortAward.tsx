import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faMedal } from "@fortawesome/free-solid-svg-icons";
import { earnedAwardLabel } from "@/lib/segmentAchievements";

export default function EarnedEffortAward({
  award,
}: {
  award?: string | null;
}) {
  const label = earnedAwardLabel(award);
  if (!label) return null;
  return (
    <span
      className="badge badge-outline badge-primary badge-xs gap-1"
      title="Earned on this effort"
    >
      <FontAwesomeIcon icon={faMedal} className="size-3" aria-hidden="true" />
      {label}
    </span>
  );
}
