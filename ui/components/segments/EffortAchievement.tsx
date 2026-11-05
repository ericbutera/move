import CurrentPersonalRank from "./CurrentPersonalRank";
import EarnedEffortAward from "./EarnedEffortAward";

export default function EffortAchievement({
  rank,
  award,
}: {
  rank: number | null;
  award?: string | null;
}) {
  return (
    <>
      <CurrentPersonalRank rank={rank} />
      <EarnedEffortAward award={award} />
    </>
  );
}
