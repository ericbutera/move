import { formatDateTime } from "@/lib/dateFormatting";
import Link from "next/link";
import { type ActivitySummary } from "@/lib/activitySummary";
import ActivitySportIcon from "./ActivitySportIcon";

export default function ActivityCardHeader({
  activity,
}: {
  activity: ActivitySummary;
}) {
  return (
    <div className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-baseline sm:gap-x-4">
      <div className="flex min-w-0 items-baseline gap-2">
        <span className="flex h-6 shrink-0 items-center self-start">
          <ActivitySportIcon sport={activity.sport} />
        </span>
        <h3 className="min-w-0 flex-1 text-base font-semibold text-base-content">
          <Link
            href={`/activities/${activity.id}`}
            className="link link-hover link-primary no-underline"
          >
            {activity.title}
          </Link>
        </h3>
      </div>
      <div className="flex flex-wrap items-baseline gap-x-4 gap-y-1 text-sm text-base-content/60 sm:justify-end">
        {activity.location_name && <span>{activity.location_name}</span>}
        <time
          className="whitespace-nowrap"
          dateTime={activity.started_at ?? undefined}
        >
          {formatDateTime(activity.started_at, activity.utc_offset_seconds)}
        </time>
      </div>
    </div>
  );
}
