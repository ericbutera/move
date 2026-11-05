import type { RunRow } from "@/lib/activitySegments";
import { formatDuration } from "@/lib/activityFormatting";
import ActivityEffortSelection from "./ActivityEffortSelection";
import EffortAchievement from "../segments/EffortAchievement";
export default function ActivityRunLinks({ rows }: { rows: RunRow[] }) {
  return (
    <ul
      className="flex flex-wrap gap-x-4 gap-y-2 text-xs"
      aria-label="Segment runs"
    >
      {rows.map(({ run, effort }) => (
        <li key={effort.id} className="flex flex-wrap items-center gap-1.5">
          <span>
            Run {run}: {formatDuration(effort.duration_seconds)}
          </span>
          <EffortAchievement rank={effort.personal_rank} award={effort.award} />
          <ActivityEffortSelection effort={effort} />
        </li>
      ))}
    </ul>
  );
}
