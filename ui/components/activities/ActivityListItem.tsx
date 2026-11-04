import type { ActivitySummary } from "@/lib/activitySummary";
import ActivityCardHeader from "./ActivityCardHeader";
import ActivityMetricTiles from "./ActivityMetricTiles";
import ActivityAchievementHighlights from "./ActivityAchievementHighlights";
import ActivityMapRendererImage from "./ActivityMapRendererImage";
import ActivityRoutePreview from "./ActivityRoutePreview";

export default function ActivityListItem({
  activity,
  eagerPreview = false,
}: {
  activity: ActivitySummary;
  eagerPreview?: boolean;
}) {
  return (
    <li className="rounded-box border border-base-300 bg-base-100 p-4 shadow-sm sm:p-5">
      <article className="grid gap-3">
        {activity.has_preview ? (
          <ActivityMapRendererImage
            id={activity.id}
            title={activity.title}
            eager={eagerPreview}
          />
        ) : (
          <ActivityRoutePreview activity={activity} />
        )}
        <div>
          <ActivityCardHeader activity={activity} />
          <ActivityAchievementHighlights activity={activity} />
          <ActivityMetricTiles metrics={activity.metrics} />
        </div>
      </article>
    </li>
  );
}
