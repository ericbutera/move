import { faCheck, faLayerGroup } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { activityTypeNames } from "@/lib/activities/activityTypes";
import type { ActivityType } from "@/lib/activities/types";
import ActivitySportIcon from "./ActivitySportIcon";

type Props = {
  type: ActivityType | "";
  selected: boolean;
  onSelect: () => void;
};

export default function ActivityFilterOption({
  type,
  selected,
  onSelect,
}: Props) {
  return (
    <button
      type="button"
      aria-pressed={selected}
      className={`flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm hover:bg-base-200 focus:bg-base-200 ${selected ? "bg-base-200" : ""}`}
      onClick={onSelect}
    >
      <span aria-hidden="true">
        {type ? (
          <ActivitySportIcon type={type} />
        ) : (
          <span className="inline-flex h-5 w-6 items-center justify-center">
            <FontAwesomeIcon icon={faLayerGroup} aria-hidden="true" />
          </span>
        )}
      </span>
      <span className="min-w-0 flex-1">
        {type ? activityTypeNames[type] : "All activity types"}
      </span>
      {selected && <FontAwesomeIcon icon={faCheck} aria-hidden="true" />}
    </button>
  );
}
