import CurrentPersonalRank from "./CurrentPersonalRank";
import EarnedEffortAward from "./EarnedEffortAward";

export default function EffortAchievement({
  rank,
  award,
  earnedRank,
}: {
  rank: number | null;
  award?: string | null;
  earnedRank?: number | null;
}) {
  return (
    <>
      <CurrentPersonalRank rank={rank} />
      <EarnedEffortAward award={award} rank={earnedRank} />
    </>
  );
}
