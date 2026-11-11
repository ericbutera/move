import { TIME_BASES, TIME_LABELS } from "@/lib/reports";
import type { ReportState } from "@/lib/useReport";
import ReportSelect from "./ReportSelect";
const grouping = {
  key: "interval",
  label: "Graph grouping",
  options: [
    { value: "day", label: "Daily" },
    { value: "month", label: "Monthly" },
    { value: "year", label: "Yearly" },
  ],
};
const timeBasis = {
  key: "time_basis",
  label: "Activity time",
  options: TIME_BASES.map((value) => ({ value, label: TIME_LABELS[value] })),
};
export default function ReportOptions({ state }: { state: ReportState }) {
  const { filters, setFilters } = state;
  return (
    <>
      <ReportSelect
        field={timeBasis}
        value={filters.time_basis ?? "moving"}
        onChange={(value) =>
          setFilters({
            ...filters,
            time_basis: value as typeof filters.time_basis,
          })
        }
      />
      <ReportSelect
        field={grouping}
        value={filters.interval ?? "year"}
        onChange={(value) =>
          setFilters({ ...filters, interval: value as typeof filters.interval })
        }
      />
    </>
  );
}
