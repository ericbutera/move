import { faChevronDown, faLayerGroup } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { activityTypeNames } from "@/lib/activities/activityTypes";
import type { ActivityType } from "@/lib/activities/types";
import ActivitySportIcon from "./ActivitySportIcon";

export default function ActivityFilterLabel({
  value,
}: {
  value: ActivityType | "";
}) {
  return (
    <>
      <span aria-hidden="true">
        {value ? (
          <ActivitySportIcon type={value} />
        ) : (
          <span className="inline-flex h-5 w-6 items-center justify-center">
            <FontAwesomeIcon icon={faLayerGroup} aria-hidden="true" />
          </span>
        )}
      </span>
      {value ? activityTypeNames[value] : "All activity types"}
      <FontAwesomeIcon icon={faChevronDown} aria-hidden="true" />
    </>
  );
}
