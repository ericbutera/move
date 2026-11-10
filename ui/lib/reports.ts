import type { components, paths } from "./openapi";

export type ReportData = components["schemas"]["ReportData"];
export type ReportTotals = ReportData["totals"];
export type ReportMetric = ReportTotals["distance"];
export type ReportEntry = ReportData["entries"][number];
export type ReportQuery = NonNullable<
  paths["/reports"]["get"]["parameters"]["query"]
>;
export type ReportDefinition = {
  id: NonNullable<ReportQuery["report"]>;
  title: string;
  metric:
    keyof Omit<ReportTotals, "activities" | "average_distance"> | "activities";
  description: string;
};
export const REPORTS: ReportDefinition[] = [
  {
    id: "summary",
    title: "Summary",
    metric: "distance",
    description:
      "Yearly distance, average distance per activity, ascent and activity time.",
  },
  {
    id: "average-heart-rate",
    title: "Average Heart Rate",
    metric: "average_hr",
    description:
      "Arithmetic mean of saved activity average heart rates. Each activity with a heart rate has equal weight; this is not a sample-weighted or time-weighted average.",
  },
  {
    id: "max-heart-rate",
    title: "Max Heart Rate",
    metric: "max_hr",
    description:
      "Highest saved maximum heart rate among the selected activities.",
  },
  {
    id: "total-activity-time",
    title: "Total Activity Time",
    metric: "time",
    description:
      "Total saved duration using the selected time basis. Missing durations are excluded, without substituting a different time basis.",
  },
  {
    id: "total-distance",
    title: "Total Distance",
    metric: "distance",
    description: "Total saved distance across the selected activities.",
  },
  {
    id: "cycling-activities",
    title: "Cycling Activities",
    metric: "activities",
    description:
      "Number of cycling activities, including generic rides, cycling subtypes, indoor and virtual rides. Activity type selections further narrow this cycling population.",
  },
  {
    id: "total-ascent",
    title: "Total Ascent",
    metric: "ascent",
    description:
      "Total recorded elevation gain. This is saved ascent, without additional elevation correction.",
  },
];
export function findReport(id: string) {
  return REPORTS.find((report) => report.id === id);
}
export const TIME_BASES = ["moving", "timer", "elapsed"] as const;
export const TIME_LABELS = {
  moving: "Moving time",
  timer: "Timer time",
  elapsed: "Elapsed time",
};
export const REPORT_COLORS = [
  "#2563eb",
  "#dc2626",
  "#16a34a",
  "#9333ea",
  "#d97706",
  "#0891b2",
  "#db2777",
];
