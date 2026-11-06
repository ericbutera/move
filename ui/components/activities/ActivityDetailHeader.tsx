import { formatDateTime } from "@/lib/dateFormatting";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faClock, faLocationDot } from "@fortawesome/free-solid-svg-icons";
import ActivityHeaderActions from "./ActivityHeaderActions";
import type { ActivityDetails } from "@/lib/activityEdit";

export default function ActivityDetailHeader({
  activity,
}: {
  activity: ActivityDetails;
}) {
  return (
    <header className="flex flex-wrap items-start justify-between gap-4">
      <div className="min-w-0 max-w-full">
        <h1 className="break-words text-3xl font-semibold text-base-content">
          {activity.title}
        </h1>
        <p className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-base-content/70">
          {activity.location_name && (
            <span className="inline-flex items-center gap-1.5">
              <FontAwesomeIcon icon={faLocationDot} aria-hidden="true" />
              {activity.location_name}
            </span>
          )}
          <time
            dateTime={activity.started_at ?? undefined}
            className="inline-flex items-center gap-1.5"
          >
            <FontAwesomeIcon icon={faClock} aria-hidden="true" />
            {formatDateTime(activity.started_at, activity.utc_offset_seconds)}
          </time>
        </p>
      </div>
      <ActivityHeaderActions activity={activity} />
    </header>
  );
}
