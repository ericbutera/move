import type { Activity } from "@/lib/activities/types";
import ActivitySummary from "./ActivitySummary";
import ActivityMetrics from "./ActivityMetrics";

export default function ActivityRow({ activity }: { activity: Activity }) {
  return (
    <li>
      <article
        id={`activity-${activity.id}`}
        className="rounded-box border border-base-300 bg-base-100 p-4 shadow-sm sm:p-5"
      >
        <div className="grid gap-3 sm:grid-cols-[8.5rem_minmax(0,1fr)] sm:items-start">
          <div className="flex h-24 items-center justify-center rounded-box border border-base-300 bg-base-200 text-sm text-base-content/60">
            No route
          </div>
          <div>
            <ActivitySummary activity={activity} />
            <ActivityMetrics />
          </div>
        </div>
      </article>
    </li>
  );
}
