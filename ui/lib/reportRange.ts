export const REPORT_RANGES = [
  { id: "all", label: "All time" },
  { id: "7", label: "7 Days" },
  { id: "28", label: "4 Weeks" },
  { id: "6m", label: "6 Months" },
  { id: "1y", label: "1 Year" },
  { id: "custom", label: "Custom" },
] as const;
export type ReportRange = (typeof REPORT_RANGES)[number]["id"];
export function localDate(date: Date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
}
function subtractMonths(end: Date, months: number) {
  const date = new Date(end);
  const day = date.getDate();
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
export function reportBounds(range: ReportRange, now = new Date()) {
  const end = localDate(now);
  if (range === "all") return { start_date: "", end_date: "" };
  if (range === "custom") return { start_date: end, end_date: end };
  let start = new Date(now);
  if (range === "6m" || range === "1y")
    start = subtractMonths(now, range === "6m" ? 6 : 12);
  else start.setDate(start.getDate() - Number(range) + 1);
  return { start_date: localDate(start), end_date: end };
}
export function shiftReportBounds(
  start: string,
  end: string,
  direction: number,
) {
  const first = new Date(`${start}T12:00:00Z`);
  const last = new Date(`${end}T12:00:00Z`);
  const days = Math.round((last.getTime() - first.getTime()) / 86400000) + 1;
  first.setUTCDate(first.getUTCDate() + direction * days);
  last.setUTCDate(last.getUTCDate() + direction * days);
  return {
    start_date: first.toISOString().slice(0, 10),
    end_date: last.toISOString().slice(0, 10),
  };
}
