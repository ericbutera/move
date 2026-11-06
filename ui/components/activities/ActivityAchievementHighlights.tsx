import ActivityAchievementChip from "./ActivityAchievementChip";
import type { ActivitySummary } from "@/lib/activitySummary";

export default function ActivityAchievementHighlights({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const count = activity.achievement_count;
  const highlights = activity.achievement_highlights ?? [];
  if (count == null || count === 0) return null;
  return (
    <div
      className="mt-3 flex flex-wrap gap-2"
      aria-label={`${count} earned segment results`}
    >
      {highlights.map((achievement) => (
        <ActivityAchievementChip
          key={`${achievement.effort_id}-${achievement.overall_rank ? "overall" : "personal"}`}
          achievement={achievement}
        />
      ))}
      {highlights.length < count && (
        <span className="badge badge-ghost">
          +{count - highlights.length} more
        </span>
      )}
    </div>
  );
}
