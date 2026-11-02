import Link from "next/link";
import {
  sportLabel,
  recordedTime,
  type ActivitySummary,
} from "@/lib/activitySummary";

export default function ActivityListItem({
  activity,
}: {
  activity: ActivitySummary;
}) {
  return (
    <li className="card bg-base-100 shadow-sm">
      <div className="card-body">
        <Link className="card-title link" href={`/activities/${activity.id}`}>
          {activity.title}
        </Link>
        <p>{sportLabel(activity.sport)}</p>
        <p>{recordedTime(activity.started_at, activity.utc_offset_seconds)}</p>
        <p>{activity.location_name || "Place unavailable"}</p>
      </div>
    </li>
  );
}
