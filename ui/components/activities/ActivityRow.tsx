import { activityTypeLabel, type Activity } from "@/lib/activities/types";

export default function ActivityRow({ activity }: { activity: Activity }) {
  return (
    <li className="flex flex-wrap items-start justify-between gap-3 border-b border-base-300 py-4">
      <div>
        <h3 className="font-semibold">{activity.title}</h3>
        <time className="text-sm" dateTime={activity.start}>
          {new Date(activity.start).toLocaleString()}
        </time>
        <p className="text-sm text-base-content/60">
          {activity.location || "Location unavailable"}
        </p>
      </div>
      <span className="badge badge-outline capitalize">
        {activityTypeLabel(activity.type)}
      </span>
    </li>
  );
}
