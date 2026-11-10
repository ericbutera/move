import type { ReportState } from "@/lib/useReport";
const fields = [
  { key: "start_date", label: "From" },
  { key: "end_date", label: "Through" },
] as const;
export default function ReportDateFields({ state }: { state: ReportState }) {
  return (
    <>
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
