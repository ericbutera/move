import ActivityAchievementChip from "./ActivityAchievementChip";
import type { ActivitySummary } from "@/lib/activitySummary";
export default function ActivityAchievementHighlights({
  activity,
}: {
  activity: ActivitySummary;
}) {
  return (
    <div className="my-2 flex flex-wrap gap-2" aria-label="Earned achievements">
      {activity.achievement_highlights?.map((achievement) => (
        <ActivityAchievementChip
          key={achievement.effort_id}
          achievement={achievement}
        />
      ))}
    </div>
  );
}
