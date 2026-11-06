import { faRocket } from "@fortawesome/free-solid-svg-icons";
import type { RunRow } from "@/lib/activitySegments";
import ActivityRunAchievementIcon from "./ActivityRunAchievementIcon";
import ActivityRunAwards from "./ActivityRunAwards";
type Props = { cx?: number; cy?: number; payload?: RunRow; stroke?: string };
export default function ActivityRunMarker({ cx, cy, payload, stroke }: Props) {
  if (cx == null || cy == null) return null;
  if (!payload) return null;
  return (
    <g>
      <circle
        cx={cx}
        cy={cy}
        r={4}
        fill={stroke}
        stroke="var(--color-base-100)"
        strokeWidth={1}
      />
      <ActivityRunAwards effort={payload.effort} cx={cx} cy={cy} />
      {payload.isFastestOfDay && (
        <ActivityRunAchievementIcon
          icon={faRocket}
          label="Fastest run today"
          color="text-success"
          x={cx - 8}
          y={cy + 8}
        />
      )}
    </g>
  );
}
