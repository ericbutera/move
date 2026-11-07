import type { FilterField } from "./listFilters";
import { ACTIVITY_SPORT_OPTIONS } from "./activitySports";

export const userFilters = [
  {
    key: "q",
    label: "Search users by name or email",
    placeholder: "Search name or email",
  },
  {
    key: "disabled",
    label: "Account status",
    options: [
      { value: "", label: "All statuses" },
      { value: "false", label: "Active" },
      { value: "true", label: "Disabled" },
    ],
  },
] satisfies FilterField[];

export const activityFilters = [
  {
    key: "q",
    label: "Search activities",
    placeholder: "Search title or activity ID",
  },
  { key: "user_id", label: "Activity owner ID", placeholder: "Any user ID" },
  {
    key: "source",
    label: "Activity source",
    options: [
      { value: "", label: "All sources" },
      { value: "file", label: "File" },
      { value: "strava", label: "Strava" },
      { value: "garmin", label: "Garmin" },
    ],
  },
  {
    key: "sport",
    label: "Activity sport",
    options: [
      { value: "", label: "All sports" },
      ...ACTIVITY_SPORT_OPTIONS.map((value) => ({
        value,
        label: value.replaceAll("_", " "),
      })),
    ],
  },
] satisfies FilterField[];

export const flagFilters = [
  { key: "q", label: "Search feature flags", placeholder: "Search flags" },
] satisfies FilterField[];
export const connectionFilters = [
  {
    key: "q",
    label: "Search connected users",
    placeholder: "Search name or email",
  },
] satisfies FilterField[];
export const receiptFilters = [
  { key: "user_id", label: "Integration user ID", placeholder: "Any user ID" },
  {
    key: "accepted",
    label: "Delivery status",
    options: [
      { value: "", label: "All statuses" },
      { value: "true", label: "Accepted" },
      { value: "false", label: "Pending acceptance" },
    ],
  },
] satisfies FilterField[];

export function optionalBoolean(
  value: string,
): "" | "true" | "false" | undefined {
  return value === "true" || value === "false" ? value : undefined;
}
