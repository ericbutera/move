import type { components } from "./openapi";
import { parseActivitySport, type ActivitySport } from "./activitySports";

export type ActivityDetails = components["schemas"]["ActivityDetails"];
export type ActivityPatch = components["schemas"]["ActivityPatch"];
export type ActivityDraft = {
  title: string;
  sport: NonNullable<ActivitySport>;
  activity_type: "training" | "race";
  location_name: string;
  description: string;
  private_notes: string;
  gear_name: string;
};
export type ChangeActivityDraft = <Key extends keyof ActivityDraft>(
  field: Key,
  value: ActivityDraft[Key],
) => void;

export function activityDraft(activity: ActivityDetails): ActivityDraft {
  return {
    title: activity.title,
    sport: parseActivitySport(activity.sport) ?? "unknown",
    activity_type: activity.activity_type === "race" ? "race" : "training",
    location_name: activity.location_name ?? "",
    description: activity.description,
    private_notes: activity.private_notes,
    gear_name: activity.gear_name,
  };
}

export function activityPatch(
  initial: ActivityDraft,
  draft: ActivityDraft,
): ActivityPatch {
  const patch: ActivityPatch = {};
  if (draft.title !== initial.title) patch.title = draft.title;
  if (draft.sport !== initial.sport) patch.sport = draft.sport;
  if (draft.activity_type !== initial.activity_type)
    patch.activity_type = draft.activity_type;
  if (draft.location_name !== initial.location_name)
    patch.location_name = draft.location_name;
  if (draft.description !== initial.description)
    patch.description = draft.description;
  if (draft.private_notes !== initial.private_notes)
    patch.private_notes = draft.private_notes;
  if (draft.gear_name !== initial.gear_name) patch.gear_name = draft.gear_name;
  return patch;
}
