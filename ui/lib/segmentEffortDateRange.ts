export const SEGMENT_EFFORT_DATE_PRESETS = [
  { value: "day", label: "Day" },
  { value: "week", label: "Week" },
  { value: "month", label: "Month" },
  { value: "year", label: "Year" },
] as const;

type EffortDatePreset = (typeof SEGMENT_EFFORT_DATE_PRESETS)[number]["value"];
export type EffortDateRange = { from: string; to: string };

export function effortDateBounds(
  preset: EffortDatePreset,
  now = new Date(),
): EffortDateRange {
  const from = new Date(now);
  from.setUTCHours(0, 0, 0, 0);
  const to = new Date(from);
  switch (preset) {
    case "day":
      to.setUTCDate(to.getUTCDate() + 1);
      break;
    case "week": {
      const daysSinceMonday = (from.getUTCDay() + 6) % 7;
      from.setUTCDate(from.getUTCDate() - daysSinceMonday);
      to.setUTCDate(to.getUTCDate() + 7 - daysSinceMonday);
      break;
    }
    case "month":
      from.setUTCDate(1);
      to.setUTCMonth(to.getUTCMonth() + 1, 1);
      break;
    case "year":
      from.setUTCMonth(0, 1);
      to.setUTCFullYear(to.getUTCFullYear() + 1, 0, 1);
      break;
  }
  return { from: from.toISOString(), to: to.toISOString() };
}
