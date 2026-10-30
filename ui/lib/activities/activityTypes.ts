import type { ActivityType } from "./types";

// Labels are maintained here; ActivityType comes from the generated OpenAPI contract.
// Record requires every API enum value and rejects extra keys during type checking.
export const activityTypeNames: Record<ActivityType, string> = {
  bike: "Cycling",
  road_bike: "Road cycling",
  mountain_bike: "Mountain biking",
  gravel_bike: "Gravel cycling",
  indoor_bike: "Indoor cycling",
  virtual_bike: "Virtual cycling",
  e_bike: "Electric cycling",
  e_mountain_bike: "Electric mountain biking",
  run: "Running",
  trail_run: "Trail running",
  virtual_run: "Virtual running",
  walk: "Walking",
  hike: "Hiking",
  swim: "Swimming",
  workout: "Workout",
  cyclocross: "Cyclocross",
  breathwork: "Breathwork",
  multisport: "Multisport",
  unknown: "Unknown",
};
export const activityTypes = Object.keys(activityTypeNames) as ActivityType[];
