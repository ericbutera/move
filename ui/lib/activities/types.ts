import type { components } from "../openapi";

export type Activity = components["schemas"]["Activity"];
export type ActivityType = Activity["type"];
export type ImportCommand = components["schemas"]["ImportCommand"];
export type ImportResult = components["schemas"]["ImportResult"];
export const activityKeys = (userID: string) => ["activities", userID] as const;
export function activityTypeLabel(type: string) {
  return type.replaceAll("_", " ");
}
