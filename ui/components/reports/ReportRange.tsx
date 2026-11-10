import { REPORT_RANGES } from "@/lib/reportRange";
import type { ReportState } from "@/lib/useReport";
import ReportSelect from "./ReportSelect";
import ReportPeriodNavigation from "./ReportPeriodNavigation";
import ReportDateFields from "./ReportDateFields";
const rangeField = {
  key: "range",
  label: "Date range",
  options: REPORT_RANGES.map((range) => ({
    value: range.id,
    label: range.label,
  })),
};
export default function ReportRange({ state }: { state: ReportState }) {
  return (
    <>
      <ReportSelect
        field={rangeField}
        value={state.range}
        onChange={(value) => state.selectRange(value as typeof state.range)}
        leading={<ReportPeriodNavigation state={state} />}
      />
      <ReportDateFields state={state} />
    </>
  );
}
