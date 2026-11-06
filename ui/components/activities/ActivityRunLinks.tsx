import type { RunRow } from "@/lib/activitySegments";
import { formatDuration } from "@/lib/activityFormatting";
import ActivityEffortSelection from "./ActivityEffortSelection";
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
