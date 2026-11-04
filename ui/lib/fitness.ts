import type { components } from "./openapi";

export type FitnessDay = components["schemas"]["Day"];
export const fitnessRanges = [
  { months: 3, label: "3 months" },
  { months: 6, label: "6 months" },
  { months: 12, label: "Year" },
  { months: 24, label: "2 years" },
  { months: 120, label: "10 years" },
];

export function fitnessBounds(months: number, now: Date) {
  const end = now.toISOString().slice(0, 10);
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
