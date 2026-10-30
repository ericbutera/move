import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { activityTypeNames } from "@/lib/activities/activityTypes";
import { activityIcons } from "@/lib/activities/activityIcons";
import type { ActivityType } from "@/lib/activities/types";
import OffRoadBikeIcon from "../icons/OffRoadBikeIcon";

export default function ActivitySportIcon({ type }: { type: ActivityType }) {
  const icon = activityIcons[type];
  const label = activityTypeNames[type];
  return (
    <span
      role="img"
      aria-label={label}
      title={label}
      className="inline-flex h-5 w-6 shrink-0 items-center justify-center"
    >
      {icon ? (
        <FontAwesomeIcon
          icon={icon}
          style={{ height: "100%", width: "100%" }}
          aria-hidden="true"
        />
      ) : (
        <OffRoadBikeIcon />
      )}
    </span>
  );
}
