import { faMedal, faTrophy } from "@fortawesome/free-solid-svg-icons";
import type { RunRow } from "@/lib/activitySegments";
import { earnedAwardLabel, earnedAwardColor } from "@/lib/segmentAchievements";
import ActivityRunAchievementIcon from "./ActivityRunAchievementIcon";
type Props = { effort: RunRow["effort"]; cx: number; cy: number };
export default function ActivityRunAwards({ effort, cx, cy }: Props) {
  const rank = effort.earned_personal_rank;
  const earned = earnedAwardLabel(effort.award, rank);
  if (!earned) return null;
  return (
    <ActivityRunAchievementIcon
      icon={rank != null && rank > 3 ? faTrophy : faMedal}
      label={`${earned} earned`}
      color={earnedAwardColor(effort.award, rank)}
      x={cx - 8}
      y={cy - 24}
    />
  );
}
