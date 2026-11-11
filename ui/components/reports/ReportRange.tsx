import { REPORT_RANGES } from "@/lib/reportRange";
import type { ReportState } from "@/lib/useReport";
import ReportSelect from "./ReportSelect";
export default function ReportRange({ state }: { state: ReportState }) {
  const options = REPORT_RANGES.map((range) => ({
    value: String(range.id),
    label: String(range.label),
  }));
  if (state.range === "custom")
    options.push({ value: "custom", label: "Custom dates" });
  const field = { key: "range", label: "Time range", options };
  return (
    <ReportSelect
      field={field}
      value={state.range}
      onChange={(value) => state.selectRange(value as typeof state.range)}
    />
  );
}
