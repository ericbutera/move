import ActivityAchievementChip from "./ActivityAchievementChip";
import type { ActivitySummary } from "@/lib/activitySummary";

export default function ActivityAchievementHighlights({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const count = activity.achievement_count;
  const highlights = activity.achievement_highlights ?? [];
  if (count == null)
    return <p className="my-2 text-sm">Achievements not calculated yet.</p>;
  return (
    <section className="my-2 space-y-2" aria-label="Earned achievements">
      <p className="text-sm">
        {count} earned achievements
        {highlights.length < count && ` · Showing ${highlights.length}`}
      </p>
      <div className="flex flex-wrap gap-2">
        {highlights.map((achievement) => (
          <ActivityAchievementChip
            key={achievement.effort_id}
            achievement={achievement}
          />
        ))}
      </div>
      {activity.achievements_calculated_at && (
        <p className="text-xs text-base-content/60">
          Last calculated{" "}
          <time dateTime={activity.achievements_calculated_at}>
            {new Date(activity.achievements_calculated_at).toLocaleString()}
          </time>
        </p>
      )}
    </section>
  );
}
