import { sportLabel } from "./activitySummary";

export type ActivitySportSelection =
  | { multiple?: false; value?: string; onChange: (value: string) => void }
  | { multiple: true; value: string[]; onChange: (value: string[]) => void };

export function selectActivitySport(
  selection: ActivitySportSelection,
  sport: string,
) {
  if (!selection.multiple) {
    selection.onChange(sport);
    return;
  }
  let values: string[] = [];
  if (sport)
    values = selection.value.includes(sport)
      ? selection.value.filter((value) => value !== sport)
      : [...selection.value, sport];
  selection.onChange(values);
}

export function activitySportSelectionSummary(
  value?: string | readonly string[],
) {
  const values =
    typeof value === "string" ? [value].filter(Boolean) : (value ?? []);
  const sport = values.length === 1 ? values[0] : undefined;
  const label = sport ? sportLabel(sport) : "All activity types";
  return {
    sport,
    label: values.length > 1 ? `${values.length} activity types` : label,
  };
}
