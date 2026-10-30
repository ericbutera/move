import {
  activityTypes,
  activityTypeNames,
} from "@/lib/activities/activityTypes";
import type { ActivityType } from "@/lib/activities/types";

type Props = {
  value: ActivityType | "";
  onChange: (value: ActivityType | "") => void;
};

export default function ActivityFilter({ value, onChange }: Props) {
  return (
    <label className="flex items-center gap-2">
      Sport
      <select
        className="select select-bordered"
        value={value}
        onChange={(event) => onChange(event.target.value as ActivityType | "")}
      >
        <option value="">All sports</option>
        {activityTypes.map((type) => (
          <option key={type} value={type}>
            {activityTypeNames[type]}
          </option>
        ))}
      </select>
    </label>
  );
}
