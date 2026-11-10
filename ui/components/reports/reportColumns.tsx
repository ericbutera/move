import Link from "next/link";
import type { Column } from "../ui/dataGridColumns";
import type { ReportData, ReportDefinition, ReportEntry } from "@/lib/reports";
import { TIME_LABELS } from "@/lib/reports";
import { entryValue, reportValue } from "@/lib/reportFormatting";
import { sportLabel } from "@/lib/activitySummary";
import { formatDateTime } from "@/lib/dateFormatting";
import type { UnitSystem } from "@/lib/activityFormatting";
import ReportMetricCell from "./ReportMetricCell";
type Year = ReportData["years"][number];
export function reportYearColumns(
  basis: string,
  units: UnitSystem,
): Column<Year>[] {
  const metrics = [
    { key: "distance", label: "Distance" },
    { key: "average_distance", label: "Average distance per activity" },
    { key: "ascent", label: "Elevation gain" },
    { key: "time", label: TIME_LABELS[basis as keyof typeof TIME_LABELS] },
  ] as const;
  return [
    { key: "year", header: "Year", render: (year) => year.year },
    {
      key: "activities",
      header: "Activities",
      render: (year) => year.activities,
    },
    ...metrics.map(({ key, label }) => ({
      key,
      header: label,
      render: (year: Year) => (
        <ReportMetricCell
          metric={year[key]}
          kind={key}
          units={units}
          total={year.activities}
        />
      ),
    })),
  ];
}
export function reportActivityColumns(
  definition: ReportDefinition,
  units: UnitSystem,
  basis: string,
): Column<ReportEntry>[] {
  return [
    {
      key: "title",
      header: "Activity",
      render: (entry) => (
        <Link className="link link-primary" href={`/activities/${entry.id}`}>
          {entry.title}
        </Link>
      ),
    },
    {
      key: "sport",
      header: "Type",
      render: (entry) => sportLabel(entry.sport),
    },
    {
      key: "date",
      header: "Date",
      render: (entry) =>
        formatDateTime(entry.started_at, entry.utc_offset_seconds),
    },
    {
      key: "value",
      header: definition.title,
      render: (entry) =>
        reportValue(
          entryValue(entry, definition, basis),
          definition.metric,
          units,
        ),
    },
  ];
}
