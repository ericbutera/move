import CurrentPersonalRank from "../segments/CurrentPersonalRank";

export default function SegmentCurrentRankCell({
  rank,
}: {
  rank: number | null;
}) {
  return (
    <td className="whitespace-nowrap">
      <CurrentPersonalRank rank={rank} />
    </td>
  );
}
