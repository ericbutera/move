import type { RunRow } from "@/lib/activitySegments";
import { formatDuration } from "@/lib/activityFormatting";
import OverallRank from "../segments/OverallRank";
import EarnedEffortAward from "../segments/EarnedEffortAward";
type Props = {
  active?: boolean;
  payload?: ReadonlyArray<{ payload?: RunRow }>;
};
export default function ActivityRunTooltip({ active, payload }: Props) {
  const row = payload?.[0]?.payload;
  if (!active || !row) return null;
  return (
    <div className="space-y-1 rounded-box border border-base-300 bg-base-100 p-3 text-xs shadow-lg">
      <p className="font-semibold">Run {row.run}</p>
      <p>{formatDuration(row.seconds)}</p>
      {row.effort.max_heart_rate_bpm != null && (
        <p>Peak HR {row.effort.max_heart_rate_bpm} bpm</p>
      )}
      {row.isFastestOfDay && <p className="text-success">Fastest run today</p>}
      <OverallRank rank={row.effort.earned_overall_rank} earned />
      <EarnedEffortAward
        award={row.effort.award}
        rank={row.effort.earned_personal_rank}
      />
    </div>
  );
}
