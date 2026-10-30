import type { Activity } from "@/lib/activities/types";
import ActivitySportIcon from "./ActivitySportIcon";

export default function ActivitySummary({ activity }: { activity: Activity }) {
  return (
    <div className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-baseline sm:gap-x-4">
      <div className="flex min-w-0 items-baseline gap-2">
        <span className="flex h-6 shrink-0 items-center self-start">
          <ActivitySportIcon type={activity.type} />
        </span>
        <h3 className="min-w-0 flex-1 text-base font-semibold text-primary">
          {activity.title}
        </h3>
      </div>
      <div className="flex flex-wrap items-baseline gap-x-4 gap-y-1 text-sm text-base-content/60 sm:justify-end">
        <span>{activity.location || "Location unavailable"}</span>
        <time className="whitespace-nowrap" dateTime={activity.start}>
          {new Date(activity.start).toLocaleString(undefined, {
            dateStyle: "medium",
            timeStyle: "short",
          })}
        </time>
      </div>
    </div>
  );
}
