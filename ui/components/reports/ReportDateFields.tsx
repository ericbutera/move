import type { ReportState } from "@/lib/useReport";
import ReportPeriodNavigation from "./ReportPeriodNavigation";
const fields = [
  { key: "start_date", label: "From" },
  { key: "end_date", label: "Through" },
] as const;
export default function ReportDateFields({ state }: { state: ReportState }) {
  return (
    <>
      <div className="col-span-full flex items-center justify-between gap-2">
        <span className="text-xs font-semibold">Custom date range</span>
        <ReportPeriodNavigation state={state} />
      </div>
      {fields.map(({ key, label }) => (
        <label key={key} className="fieldset min-w-0 w-full gap-1 py-0">
          <span className="fieldset-legend py-0 text-xs">{label}</span>
          <input
            type="date"
            className="input input-sm w-full"
            value={state.filters[key]}
            onChange={(event) => {
              state.setRange("custom");
              state.setFilters({ ...state.filters, [key]: event.target.value });
            }}
          />
        </label>
      ))}
    </>
  );
}
