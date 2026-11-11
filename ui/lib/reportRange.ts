import type { ReportQuery } from "./reports";
export const REPORT_RANGES = [
  { id: "1d", label: "Day", days: 1, interval: "day" },
  { id: "1w", label: "Week", days: 7, interval: "day" },
  { id: "1m", label: "Month", months: 1, interval: "day" },
  { id: "6m", label: "6 months", months: 6, interval: "month" },
  { id: "1y", label: "Year", months: 12, interval: "month" },
  { id: "2y", label: "2 years", months: 24, interval: "month" },
  { id: "3y", label: "3 years", months: 36, interval: "month" },
  { id: "5y", label: "5 years", months: 60, interval: "year" },
  { id: "10y", label: "10 years", months: 120, interval: "year" },
] as const;
export type ReportPreset = (typeof REPORT_RANGES)[number]["id"];
export type ReportRange = ReportPreset | "custom";
export function localDate(date: Date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
}
function subtractMonths(end: Date, months: number) {
  const date = new Date(end),
    day = date.getDate();
  date.setDate(1);
  date.setMonth(date.getMonth() - months);
  const lastDay = new Date(
    date.getFullYear(),
    date.getMonth() + 1,
    0,
  ).getDate();
  date.setDate(Math.min(day, lastDay));
  date.setDate(date.getDate() + 1);
  return date;
}
export function reportPreset(range: ReportPreset) {
  return REPORT_RANGES.find((preset) => preset.id === range)!;
}
export function reportBounds(range: ReportPreset, now = new Date()) {
  const preset = reportPreset(range);
  let start = new Date(now);
  if ("months" in preset) start = subtractMonths(now, preset.months);
  else start.setDate(start.getDate() - preset.days + 1);
  return { start_date: localDate(start), end_date: localDate(now) };
}
export function applyReportPreset(
  filters: ReportQuery,
  range: ReportPreset,
  now = new Date(),
): ReportQuery {
  return {
    ...filters,
    ...reportBounds(range, now),
    interval: reportPreset(range).interval,
  };
}
export function shiftReportBounds(
  start: string,
  end: string,
  direction: number,
) {
  const first = new Date(`${start}T12:00:00Z`),
    last = new Date(`${end}T12:00:00Z`);
  const days = Math.round((last.getTime() - first.getTime()) / 86400000) + 1;
  first.setUTCDate(first.getUTCDate() + direction * days);
  last.setUTCDate(last.getUTCDate() + direction * days);
  return {
    start_date: first.toISOString().slice(0, 10),
    end_date: last.toISOString().slice(0, 10),
  };
}
