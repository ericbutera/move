import type { paths } from "./openapi";

export type ActivitySport = NonNullable<
  paths["/activities"]["get"]["parameters"]["query"]
>["sport"];
export const ACTIVITY_SPORT_OPTIONS = [
  "unknown",
  "multisport",
  "ride",
  "mountain_bike",
  "road_ride",
  "gravel_ride",
  "indoor_trainer_ride",
  "virtual_ride",
  "cyclocross_ride",
  "bmx_ride",
  "track_ride",
  "handcycle",
  "recumbent_ride",
  "velomobile",
  "mixed_surface_ride",
  "run",
  "walk",
  "hike",
  "swim",
] satisfies Array<NonNullable<ActivitySport>>;

export function parseActivitySport(value: string | null): ActivitySport {
  return ACTIVITY_SPORT_OPTIONS.find((sport) => sport === value);
}
