import Link from "next/link";
import SegmentEffortTime from "./SegmentEffortTime";
import type { Attempt } from "@/lib/segmentDetail";
import SegmentEffortCompare from "./SegmentEffortCompare";
import SegmentCurrentRankCell from "./SegmentCurrentRankCell";
import SegmentEffortDate from "./SegmentEffortDate";
import OverallRank from "../segments/OverallRank";
import EarnedEffortAward from "../segments/EarnedEffortAward";
type Props = {
  effort: Attempt;
  selection: { selected: string[]; toggle: (id: string) => void };
};

export default function SegmentEffortRow({ effort, selection }: Props) {
  const selected = selection.selected.includes(effort.id);
  return (
    <tr
      className={effort.rank === 1 ? "bg-primary/10" : undefined}
      data-selected={selected}
    >
      <td className="font-mono text-sm font-semibold tabular-nums text-base-content/70">
        {effort.rank ?? "—"}
      </td>
      <td>
        <SegmentEffortCompare effort={effort} selection={selection} />
      </td>
      <td className="whitespace-nowrap font-semibold text-base-content">
        <SegmentEffortTime effort={effort} />
      </td>
      <td>
        <OverallRank rank={effort.overall_rank} />
      </td>
      <SegmentCurrentRankCell rank={effort.rank} />
      <td className="whitespace-nowrap">
        <OverallRank rank={effort.earned_overall_rank} earned />
        <EarnedEffortAward
          award={effort.award}
          rank={effort.earned_personal_rank}
        />
      </td>
      <td>
        <Link
          className="transition hover:text-primary"
          href={`/activities/${effort.activity_id}`}
        >
          {effort.title}
        </Link>
      </td>
      <SegmentEffortDate startedAt={effort.started_at} />
    </tr>
  );
}
