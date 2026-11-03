import type { ActivitySummary } from "@/lib/activitySummary";
import ActivityCardHeader from "./ActivityCardHeader";
import ActivityMetricTiles from "./ActivityMetricTiles";
import ActivityRoutePreview from "./ActivityRoutePreview";

export default function ActivityListItem({
  activity,
}: {
  activity: ActivitySummary;
}) {
  return (
    <li className="rounded-box border border-base-300 bg-base-100 p-4 shadow-sm sm:p-5">
      <article className="grid gap-3">
        <ActivityRoutePreview activity={activity} />
        <div>
          <ActivityCardHeader activity={activity} />
          {/* Bike achievement chips await Move segment matching and rankings. */}
          <ActivityMetricTiles metrics={activity.metrics} />
        </div>
      </article>
    </li>
  );
}
