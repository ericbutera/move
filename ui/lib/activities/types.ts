import type { components } from "../openapi";

export type Activity = components["schemas"]["Activity"];
export type ActivityType = Activity["type"];
export type ImportCommand = components["schemas"]["ImportCommand"];
export type ImportResult = Pick<
  components["schemas"]["ActivityImport"],
  "status" | "activity_id" | "duplicates"
>;
export function activityTypeLabel(type: string) {
  return type.replaceAll("_", " ");
}
