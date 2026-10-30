import { activityTypes } from "@/lib/activities/activityTypes";
import type { ActivityType } from "@/lib/activities/types";
import ActivityFilterOption from "./ActivityFilterOption";

type Props = {
  id: string;
  anchor: string;
  value: ActivityType | "";
  onChange: (value: ActivityType | "") => void;
};
const options: (ActivityType | "")[] = ["", ...activityTypes];

export default function ActivityFilterOptions({
  id,
  anchor,
  value,
  onChange,
}: Props) {
  return (
    <ul
      id={id}
      popover="auto"
      style={{ positionAnchor: anchor }}
      className="activity-type-menu z-50 max-h-96 w-72 max-w-[calc(100vw-1rem)] overflow-y-auto rounded-box border border-base-300 bg-base-100 p-2 shadow-xl"
      aria-label="Activity types"
    >
      {options.map((type) => (
        <li key={type}>
          <ActivityFilterOption
            type={type}
            selected={value === type}
            onSelect={() => onChange(type)}
          />
        </li>
      ))}
    </ul>
  );
}
