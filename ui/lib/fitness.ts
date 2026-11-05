import type { components } from "./openapi";

export type FitnessDay = components["schemas"]["Day"];
export const fitnessRanges = [
  { value: "all", label: "All time" },
  { value: 3, label: "3 months" },
  { value: 6, label: "6 months" },
  { value: 12, label: "Year" },
  { value: 24, label: "2 years" },
] as const;
export type FitnessRangeValue = (typeof fitnessRanges)[number]["value"];

export function fitnessBounds(months: FitnessRangeValue, now: Date) {
  const end = now.toISOString().slice(0, 10);
  if (months === "all") return { all_time: true, end_date: end };
  const start = new Date(`${end}T00:00:00Z`);
  const day = start.getUTCDate();
  start.setUTCDate(1);
  start.setUTCMonth(start.getUTCMonth() - months);
  const last = new Date(
    Date.UTC(start.getUTCFullYear(), start.getUTCMonth() + 1, 0),
  ).getUTCDate();
  start.setUTCDate(Math.min(day, last));
  return { start_date: start.toISOString().slice(0, 10), end_date: end };
}

export function fitnessNumber(value?: number) {
  return value == null ? "--" : value.toFixed(1);
}
