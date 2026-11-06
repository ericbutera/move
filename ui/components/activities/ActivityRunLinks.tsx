import type { RunRow } from "@/lib/activitySegments";
import { formatDuration } from "@/lib/activityFormatting";
import ActivityEffortSelection from "./ActivityEffortSelection";
import OverallRank from "../segments/OverallRank";
import EarnedEffortAward from "../segments/EarnedEffortAward";
export default function ActivityRunLinks({ rows }: { rows: RunRow[] }) {
  return (
    <ul
      className="max-h-24 overflow-y-auto text-xs"
      aria-label="Segment runs"
      tabIndex={0}
    >
      {rows.map(({ run, effort }) => (
        <li
          key={effort.id}
          className="flex h-8 items-center gap-3 whitespace-nowrap"
        >
          <span>
            Run {run}: {formatDuration(effort.duration_seconds)}
          </span>
          <OverallRank rank={effort.earned_overall_rank} earned />
          <EarnedEffortAward
            award={effort.award}
            rank={effort.earned_personal_rank}
          />
          <ActivityEffortSelection effort={effort} />
        </li>
      ))}
    </ul>
  );
}
