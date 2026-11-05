import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faMedal, faTrophy } from "@fortawesome/free-solid-svg-icons";

export default function EffortAchievement({
  rank,
  award,
}: {
  rank: number | null;
  award?: string | null;
}) {
  if (award) {
    const labels: Record<string, string> = {
      first: "First effort",
      "personal-best": "PR",
      "matched-best": "Matched PR",
    };
    return (
      <span
        className="badge badge-primary badge-xs gap-1"
        title="Earned on this effort"
      >
        <FontAwesomeIcon icon={faMedal} className="size-3" aria-hidden="true" />
        {labels[award] ?? award}
      </span>
    );
  }
  if (rank == null || rank > 10) return null;
  return (
    <span
      className="badge badge-outline badge-primary gap-1"
      title="Current rank in your segment history"
    >
      <FontAwesomeIcon
        icon={rank === 1 ? faMedal : faTrophy}
        className="size-3"
        aria-hidden="true"
      />
      {rank === 1 ? "PR" : `Personal #${rank}`}
    </span>
  );
}
